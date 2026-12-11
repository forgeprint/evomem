package database

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/forgeprint/evomem/shared/models"
)

// minSubstringRunes is the shortest part a substring search can look for.
// A trigram index has nothing shorter to look up: "Substrings consisting of
// fewer than 3 unicode characters do not match any rows when used with a
// full-text query" (sqlite.org/fts5.html, read 2026-12-11), and pg_trgm
// falls back to scanning every row.
const minSubstringRunes = 3

// ErrSubstringOff is what SearchSubstring answers when the store could not
// build its index. The store opens without it (postgresSubstringSchema).
var ErrSubstringOff = errors.New("database: part-of-word search is off")

// substringSnippetRunes is how much text a substring snippet keeps on each
// side of the match.
const substringSnippetRunes = 80

// SearchSubstring finds notes that contain every part of the query inside a
// word: veritaban in Veritabanı, tok in secret_token (ADR-0045 §3). A query
// with a part shorter than three characters finds nothing here: leaving the
// part out would answer "every part" with "some parts", which is the
// fallback ADR-0045 §1 measured and refused. Newest first: a substring
// match carries no relevance that both backends can compute alike.
//
// It is a second list beside Search, not a replacement. Prefix searches do
// not use it: a prefix is already part of a word.
func (d *DB) SearchSubstring(ctx context.Context, q SearchQuery) ([]SearchHit, error) {
	if d.substringOff != nil {
		return nil, d.substringOff
	}
	parts := substringTerms(q.Text)
	if len(parts) == 0 {
		return nil, nil
	}

	var query string
	var args []any
	if d.read.dialect == dialectPostgres {
		query = `
			SELECT n.id, n.project_id, n.content, n.source_type, n.created_at, n.updated_at, n.metadata
			FROM notes n
			WHERE ` + strings.Repeat(`n.content ILIKE ? AND `, len(parts)-1) + `n.content ILIKE ?`
		for _, part := range parts {
			// A part is letters and digits only (searchTerms), so it
			// carries no LIKE wildcard to escape.
			args = append(args, "%"+part+"%")
		}
	} else {
		quoted := make([]string, len(parts))
		for i, part := range parts {
			quoted[i] = `"` + part + `"`
		}
		query = `
			SELECT n.id, n.project_id, n.content, n.source_type, n.created_at, n.updated_at, n.metadata
			FROM notes_tri
			JOIN notes n ON n.rowid = notes_tri.rowid
			WHERE notes_tri MATCH ?`
		args = append(args, strings.Join(quoted, " AND "))
	}
	query, args = narrow(query, args, q)
	query += ` ORDER BY n.created_at DESC, n.id DESC LIMIT ? OFFSET ?`
	args = append(args, clampLimit(q.Limit), max(0, q.Offset))

	rows, err := d.read.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("database: searching for part of %q: %w", q.Text, err)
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
		)
		if err := rows.Scan(&n.ID, &n.ProjectID, &n.Content, &sourceType, &created, &updated, &metadata); err != nil {
			return nil, fmt.Errorf("database: searching for part of %q: %w", q.Text, err)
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
		out = append(out, SearchHit{Note: &n, Snippet: substringSnippet(n.Content, parts)})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("database: searching for part of %q: %w", q.Text, err)
	}
	return out, nil
}

// substringTerms splits a query as searchTerms does. It returns nil when a
// part is too short to look up. It does not fold ı to i, which the word index does: the
// substring index keeps ı, so a query with ı has to keep it to find it. It
// folds İ to i, as the substring index and PostgreSQL's ILIKE both do.
func substringTerms(text string) []string {
	var parts []string
	for _, term := range strings.FieldsFunc(text, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	}) {
		term = strings.ReplaceAll(term, "İ", "i")
		if utf8.RuneCountInString(term) < minSubstringRunes {
			return nil
		}
		parts = append(parts, term)
	}
	return parts
}

// substringSnippet is the stretch of content around the first part found,
// marked as Search marks a word. Neither backend's snippet function knows
// where a trigram match starts, so this finds it again.
//
// The match is found case-insensitively, İ as i. When lowering the content
// still changes its length, the offsets no longer line up and the snippet is
// the start of the note, unmarked.
func substringSnippet(content string, parts []string) string {
	runes := []rune(content)
	lower := []rune(strings.ToLower(strings.ReplaceAll(content, "İ", "i")))
	if len(lower) != len(runes) {
		return cut(runes, 0, 0)
	}
	for _, part := range parts {
		p := []rune(strings.ToLower(part))
		if at := indexRunes(lower, p); at >= 0 {
			return cut(runes, at, len(p))
		}
	}
	return cut(runes, 0, 0)
}

// cut keeps substringSnippetRunes on each side of runes[at:at+n] and marks
// that stretch when n > 0.
func cut(runes []rune, at, n int) string {
	start := max(0, at-substringSnippetRunes)
	end := min(len(runes), at+n+substringSnippetRunes)
	var b strings.Builder
	if start > 0 {
		b.WriteString("…")
	}
	b.WriteString(string(runes[start:at]))
	if n > 0 {
		b.WriteString(SnippetOpen + string(runes[at:at+n]) + SnippetClose)
	}
	b.WriteString(string(runes[at+n : end]))
	if end < len(runes) {
		b.WriteString("…")
	}
	return b.String()
}

func indexRunes(s, sub []rune) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		match := true
		for j := range sub {
			if s[i+j] != sub[j] {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	return -1
}
