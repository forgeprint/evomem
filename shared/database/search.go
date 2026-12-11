package database

import (
	"context"
	"fmt"
	"strings"
	"unicode"

	"github.com/forgeprint/evomem/shared/models"
)

// SearchQuery is one full-text search.
type SearchQuery struct {
	// Text is what a person typed. It is not an FTS5 expression and is
	// not treated as one; see ftsExpression.
	Text string

	// ProjectID narrows the search to one project when set.
	ProjectID string

	// SourceType narrows it to one source when set.
	SourceType models.SourceType

	// Prefix matches on the last word as a prefix, which is what
	// search-as-you-type needs.
	Prefix bool

	Limit  int
	Offset int
}

// SearchHit is a note that matched, with the part that matched.
type SearchHit struct {
	Note *models.Note `json:"note"`

	// Snippet is the matching stretch of the content with the matched
	// terms wrapped in SnippetOpen and SnippetClose.
	Snippet string `json:"snippet"`

	// Score ranks the hit, higher being a better match. It is BM25
	// negated: SQLite returns a smaller-is-better figure, and a caller
	// comparing two hits should not have to remember that.
	Score float64 `json:"score"`

	// Partial says the note holds all but one of the words: no note held
	// every one, and this is the next best answer (ADR-0045 §1). A reader
	// has to be told, because "these notes match" and "these notes hold
	// most of what you asked" are different answers.
	Partial bool `json:"partial,omitempty"`

	// MeaningOnly says the note was found by meaning and holds none of the
	// query as words or parts of words. The model can place a topic no
	// note covers next to the nearest note, so this is a guess at the
	// topic, not a match (ADR-0046). Set by core/recall.
	MeaningOnly bool `json:"meaning_only,omitempty"`

	// Similarity is the cosine similarity of the note to the query, for a
	// note found by meaning; zero otherwise.
	Similarity float64 `json:"similarity,omitempty"`
}

// How a snippet marks the matched terms. Square brackets rather than HTML,
// because the first consumer is an LLM reading plain text and the second is a
// terminal.
const (
	SnippetOpen  = "["
	SnippetClose = "]"

	// snippetTokens is how many tokens of context a snippet carries. 32 is
	// about a line and a half: enough to judge a hit, short enough that
	// twenty of them still fit in a prompt.
	snippetTokens = 32

	// A search falls back to all but one word only between these many
	// words. Below three, all but one is one word, and a note sharing one
	// ordinary word is how a search about nothing finds something
	// (ADR-0045 §6). Above eight, the expression — one group per word
	// left out — grows for little: a query that long is a sentence, and
	// the model is the better searcher for it.
	minFallbackTerms = 3
	maxFallbackTerms = 8
)

// Search runs a full-text query over the notes, best match first.
//
// Every word has to be in a note. When no note holds every one, a query of
// three to eight words is asked again for the notes that hold all but one,
// and those hits are marked Partial (ADR-0045 §1).
func (d *DB) Search(ctx context.Context, q SearchQuery) ([]SearchHit, error) {
	terms := searchTerms(q.Text)
	if len(terms) == 0 {
		// Nothing searchable was given. An empty expression is a
		// syntax error in both query languages, and a search for
		// nothing is not an error.
		return nil, nil
	}

	all := [][]string{terms}
	hits, err := d.search(ctx, all, q)
	if err != nil || len(hits) > 0 {
		return hits, err
	}
	groups := allButOne(terms)
	if q.Prefix || groups == nil {
		return nil, nil
	}
	if q.Offset > 0 {
		// An empty page past the full matches is not the same as no
		// full match at all.
		first := q
		first.Offset, first.Limit = 0, 1
		if any, err := d.search(ctx, all, first); err != nil || len(any) > 0 {
			return nil, err
		}
	}

	hits, err = d.search(ctx, groups, q)
	for i := range hits {
		hits[i].Partial = true
	}
	return hits, err
}

// allButOne is every way to leave one of the words out, or nil when the
// query is too short or too long to fall back. Words are compared without
// case, so "Kahve kahve falı" is two words and does not fall back to one.
func allButOne(terms []string) [][]string {
	seen := map[string]bool{}
	var distinct []string
	for _, term := range terms {
		key := strings.ToLower(term)
		if !seen[key] {
			seen[key] = true
			distinct = append(distinct, term)
		}
	}
	if len(distinct) < minFallbackTerms || len(distinct) > maxFallbackTerms {
		return nil
	}
	groups := make([][]string, len(distinct))
	for out := range distinct {
		for i, term := range distinct {
			if i != out {
				groups[out] = append(groups[out], term)
			}
		}
	}
	return groups
}

// search runs one query. A note matches when it holds every word of any one
// of the groups.
func (d *DB) search(ctx context.Context, groups [][]string, q SearchQuery) ([]SearchHit, error) {
	var query string
	var args []any
	if d.read.dialect == dialectPostgres {
		query, args = postgresSearch(groups, q)
	} else {
		query, args = sqliteSearch(groups, q)
	}

	rows, err := d.read.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("database: searching for %q: %w", q.Text, err)
	}
	defer rows.Close()

	var out []SearchHit
	for rows.Next() {
		var (
			n          models.Note
			sourceType string
			created    string
			updated    string
			metadata   string
			snippet    string
			rank       float64
		)
		if err := rows.Scan(&n.ID, &n.ProjectID, &n.Content, &sourceType,
			&created, &updated, &metadata, &snippet, &rank); err != nil {
			return nil, fmt.Errorf("database: searching for %q: %w", q.Text, err)
		}

		n.SourceType = models.SourceType(sourceType)
		if n.CreatedAt, err = parseTime(created); err != nil {
			return nil, err
		}
		if n.UpdatedAt, err = parseTime(updated); err != nil {
			return nil, err
		}
		if err := n.UnmarshalMetadata(metadata); err != nil {
			return nil, err
		}

		// Score is higher-is-better for the caller. SQLite's bm25 is
		// smaller-is-better and is negated; ts_rank_cd is already the
		// right way round.
		score := rank
		if d.read.dialect != dialectPostgres {
			score = -rank
		}
		out = append(out, SearchHit{Note: &n, Snippet: snippet, Score: score})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("database: searching for %q: %w", q.Text, err)
	}
	return out, nil
}

// searchTerms turns what a person typed into words that are safe to put in a
// query language.
//
// Neither MATCH nor to_tsquery takes a string: AND, OR, NOT, parentheses,
// quotes and colons all mean something in one or both, and an unbalanced
// quote or a trailing operator comes back as a failed query. Text from a chat
// message or a webhook will contain those characters sooner or later, so none
// of it is passed through — every run of letters and digits is one term and
// everything else is dropped.
//
// The cost is that a user cannot write a search expression even deliberately.
// That is the right way round: the alternative is a search box that throws
// errors at apostrophes. It is also what makes the two builders below safe,
// since a term here cannot carry syntax into either language.
//
// ı is folded to i, as the SQLite index is (ADR-0003's amendment of
// 2026-12-06). PostgreSQL's unaccent folds it on its own, so folding it here
// as well changes nothing there.
func searchTerms(text string) []string {
	terms := strings.FieldsFunc(text, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})
	for i, term := range terms {
		terms[i] = strings.ReplaceAll(term, "ı", "i")
	}
	return terms
}

// sqliteSearch builds the FTS5 query (ADR-0005).
//
// Terms are double-quoted and joined by AND, so all of them have to appear;
// groups are parenthesised and joined by OR.
func sqliteSearch(groups [][]string, q SearchQuery) (string, []any) {
	ors := make([]string, len(groups))
	for g, terms := range groups {
		quoted := make([]string, len(terms))
		for i, term := range terms {
			quoted[i] = `"` + term + `"`
		}
		if q.Prefix {
			// Only the last term: the earlier ones are words the
			// user finished typing.
			quoted[len(quoted)-1] += `*`
		}
		ors[g] = "(" + strings.Join(quoted, " AND ") + ")"
	}

	query := `
		SELECT n.id, n.project_id, n.content, n.source_type, n.created_at, n.updated_at, n.metadata,
		       snippet(notes_fts, 0, ?, ?, '…', ?), bm25(notes_fts)
		FROM notes_fts
		JOIN notes n ON n.rowid = notes_fts.rowid
		WHERE notes_fts MATCH ?`
	args := []any{SnippetOpen, SnippetClose, snippetTokens, strings.Join(ors, " OR ")}

	query, args = narrow(query, args, q)
	query += ` ORDER BY bm25(notes_fts), n.created_at DESC LIMIT ? OFFSET ?`
	return query, append(args, clampLimit(q.Limit), max(0, q.Offset))
}

// postgresSearch builds the tsquery (ADR-0028).
//
// `&` is to_tsquery's AND and `|` its OR, so this matches the FTS5
// expression: all the terms of a group have to appear. `:*` is its prefix
// marker.
//
// The configuration is named in every call rather than left to
// default_text_search_config, because the GIN index was built over
// `to_tsvector('evomem', content)` and an index is only used when the
// expression matches exactly.
func postgresSearch(groups [][]string, q SearchQuery) (string, []any) {
	ors := make([]string, len(groups))
	for g, terms := range groups {
		ors[g] = strings.Join(terms, " & ")
		if q.Prefix {
			ors[g] += ":*"
		}
		ors[g] = "(" + ors[g] + ")"
	}
	joined := strings.Join(ors, " | ")

	// MinWords=1 so a one-word note still produces a headline, and
	// HighlightAll=false so a long note is cut rather than returned whole.
	const headlineOptions = "StartSel=" + SnippetOpen + ",StopSel=" + SnippetClose +
		",MaxWords=32,MinWords=1,ShortWord=0,HighlightAll=false"

	query := `
		SELECT n.id, n.project_id, n.content, n.source_type, n.created_at, n.updated_at, n.metadata,
		       ts_headline('evomem', n.content, q.q, ?),
		       ts_rank_cd(to_tsvector('evomem', n.content), q.q)
		FROM notes n, to_tsquery('evomem', ?) AS q(q)
		WHERE to_tsvector('evomem', n.content) @@ q.q`
	args := []any{headlineOptions, joined}

	query, args = narrow(query, args, q)
	// DESC: ts_rank_cd is higher-is-better, the opposite of bm25.
	query += ` ORDER BY ts_rank_cd(to_tsvector('evomem', n.content), q.q) DESC,
		n.created_at DESC LIMIT ? OFFSET ?`
	return query, append(args, clampLimit(q.Limit), max(0, q.Offset))
}

// narrow adds the filters both builders share.
func narrow(query string, args []any, q SearchQuery) (string, []any) {
	if q.ProjectID != "" {
		query += ` AND n.project_id = ?`
		args = append(args, q.ProjectID)
	}
	if q.SourceType != "" {
		query += ` AND n.source_type = ?`
		args = append(args, string(q.SourceType))
	}
	return query, args
}
