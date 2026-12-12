// Package recall finds notes by their words and by their meaning, and puts
// the two together (ADR-0043).
//
// By words means the word index first, then notes that hold every word only
// as part of a longer one (ADR-0045 §3). That list is the floor: with no
// model or a model that is down it is the whole answer, and a query that is
// half a word is the word index's prefix search and nothing else.
package recall

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"sort"
	"strings"
	"unicode"

	"github.com/forgeprint/evomem/shared/database"
	"github.com/forgeprint/evomem/shared/models"
)

// rrfK is the constant in reciprocal rank fusion, score = Σ 1/(k + rank).
// 60 is the value Cormack, Clarke and Büttcher used and found robust
// ("Reciprocal Rank Fusion outperforms Condorcet and individual rank
// learning methods", SIGIR 2009). It damps the difference between first and
// second place so that one list cannot dominate the other on its own.
const rrfK = 60

// openingRunes is how much of a note stands in for a snippet when it was
// found by meaning and has no matched words to show.
const openingRunes = 200

// DefaultMinSimilarity is the floor for the default model,
// snowflake-arctic-embed2:568m, from its measurement on 2026-12-06
// (ADR-0043 §5): no query about a topic absent from the notes came closer
// than 0.245 to any of them, so 0.25 answers those with nothing. A floor
// belongs to the model it was measured on, as the query prefix does.
const DefaultMinSimilarity = 0.25

// Embedder is the part of embed.Client this needs.
type Embedder interface {
	Model() string
	Query(ctx context.Context, text string) ([]float32, error)
}

// Store is the part of the database this needs.
type Store interface {
	Search(ctx context.Context, q database.SearchQuery) ([]database.SearchHit, error)
	SearchSubstring(ctx context.Context, q database.SearchQuery) ([]database.SearchHit, error)
	Embeddings(ctx context.Context, model string, scope database.EmbeddingScope) ([]database.Embedding, error)
	Get(ctx context.Context, id string) (*models.Note, error)
}

// Searcher answers a search with both rankings when it can.
type Searcher struct {
	store    Store
	embedder Embedder
	log      io.Writer

	// MinSimilarity is the cosine similarity a note has to exceed to be
	// a match by meaning at all. New leaves it at zero, which keeps out
	// only what is unrelated or points away from the query; a model's
	// own floor is measured (ADR-0043 §7) and set by the caller.
	MinSimilarity float64
}

// New returns a searcher. A nil embedder means full text only; a nil log
// discards the reasons a search fell back to it.
func New(store Store, embedder Embedder, log io.Writer) *Searcher {
	if log == nil {
		log = io.Discard
	}
	return &Searcher{store: store, embedder: embedder, log: log}
}

// Search has the shape of the store's own, so a caller can hold either.
func (s *Searcher) Search(ctx context.Context, q database.SearchQuery) ([]database.SearchHit, error) {
	// Half a word means nothing to a model, and asking one on every
	// keystroke would cost a request per letter. It is already part of a
	// word, so the substring index has nothing to add either.
	if q.Prefix {
		return s.store.Search(ctx, q)
	}
	if !hasWords(q.Text) {
		return nil, nil
	}

	limit, offset := pageOf(q)
	depth := offset + limit

	words, err := s.byWords(ctx, q, depth)
	if err != nil {
		return nil, err
	}
	if s.embedder == nil {
		return page(words, offset, limit), nil
	}

	near, sims, err := s.byMeaning(ctx, q, depth)
	if err != nil {
		// A query never fails because the model is down: the words
		// are still there to search.
		fmt.Fprintf(s.log, "recall: searching by words only: %v\n", err)
		return page(words, offset, limit), nil
	}

	wordIDs := make([]string, len(words))
	byID := make(map[string]database.SearchHit, len(words))
	for i, h := range words {
		wordIDs[i] = h.Note.ID
		byID[h.Note.ID] = h
	}

	scores := rrf(wordIDs, near)
	order := fuse(wordIDs, near)
	if offset >= len(order) {
		return nil, nil
	}
	order = order[offset:min(offset+limit, len(order))]

	out := make([]database.SearchHit, 0, len(order))
	for _, id := range order {
		hit, ok := byID[id]
		if !ok {
			n, err := s.store.Get(ctx, id)
			if errors.Is(err, database.ErrNotFound) {
				continue // deleted since its vector was read
			}
			if err != nil {
				return nil, err
			}
			hit = database.SearchHit{Note: n, Snippet: opening(n.Content), MeaningOnly: true}
		}
		hit.Score = scores[id]
		hit.Similarity = sims[id]
		out = append(out, hit)
	}
	return out, nil
}

// byWords is the lexical list, at most depth long: what the word index
// found, then what holds every word only as part of a longer one, newest
// first. A word match ranks above a substring match because it is the
// stronger evidence; one list rather than two, so that fusing it with the
// meanings weighs words and meaning as ADR-0043 measured them.
//
// When the word index found only notes missing a word, a note that holds
// that word inside another is missing nothing: it comes first, and is not
// partial.
func (s *Searcher) byWords(ctx context.Context, q database.SearchQuery, depth int) ([]database.SearchHit, error) {
	wide := q
	wide.Offset, wide.Limit = 0, depth
	words, err := s.store.Search(ctx, wide)
	if err != nil {
		return nil, err
	}
	parts, err := s.store.SearchSubstring(ctx, wide)
	switch {
	case errors.Is(err, database.ErrSubstringOff):
		// Words are still there to search, as when the model is down.
		fmt.Fprintf(s.log, "recall: %v\n", err)
	case err != nil:
		return nil, err
	}

	// A note in both lists keeps its place in the first, and with it
	// that list's snippet and mark.
	first, rest := words, parts
	if len(words) > 0 && words[0].Partial {
		first, rest = parts, words
	}

	out := make([]database.SearchHit, 0, min(depth, len(first)+len(rest)))
	seen := make(map[string]bool, cap(out))
	for _, h := range append(first, rest...) {
		if len(out) == depth {
			break
		}
		if seen[h.Note.ID] {
			continue
		}
		seen[h.Note.ID] = true
		out = append(out, h)
	}
	return out, nil
}

// byMeaning ranks the notes in scope by cosine similarity to the query, best
// first, at most depth of them, with the similarity of each.
func (s *Searcher) byMeaning(ctx context.Context, q database.SearchQuery, depth int) ([]string, map[string]float64, error) {
	query, err := s.embedder.Query(ctx, q.Text)
	if err != nil {
		return nil, nil, err
	}
	unit, ok := unitLength(query)
	if !ok {
		return nil, nil, errors.New("the model answered a vector with no direction")
	}
	vectors, err := s.store.Embeddings(ctx, s.embedder.Model(),
		database.EmbeddingScope{ProjectID: q.ProjectID, SourceType: q.SourceType})
	if err != nil {
		return nil, nil, err
	}

	type scored struct {
		id  string
		sim float64
	}
	var ranked []scored
	for _, v := range vectors {
		// A vector of another size came from a model this one is not;
		// a dot product across the two would be a number with no
		// meaning.
		if len(v.Vector) != len(unit) {
			continue
		}
		var dot float64
		for i, x := range v.Vector {
			dot += float64(x) * unit[i]
		}
		if dot <= s.MinSimilarity {
			continue
		}
		ranked = append(ranked, scored{v.NoteID, dot})
	}
	sort.Slice(ranked, func(i, j int) bool {
		if ranked[i].sim != ranked[j].sim {
			return ranked[i].sim > ranked[j].sim
		}
		return ranked[i].id > ranked[j].id
	})
	if len(ranked) > depth {
		ranked = ranked[:depth]
	}
	out := make([]string, len(ranked))
	sims := make(map[string]float64, len(ranked))
	for i, r := range ranked {
		out[i] = r.id
		sims[r.id] = r.sim
	}
	return out, sims, nil
}

// rrf scores every id that appears in any list by reciprocal rank fusion.
func rrf(lists ...[]string) map[string]float64 {
	scores := map[string]float64{}
	for _, list := range lists {
		for i, id := range list {
			scores[id] += 1 / float64(rrfK+i+1)
		}
	}
	return scores
}

// fuse orders every id by its fused score, best first. A tie goes to the id
// that ranked higher anywhere, then to the earlier list, so the order does not
// depend on map iteration.
func fuse(lists ...[]string) []string {
	scores := rrf(lists...)
	best := map[string][2]int{} // best rank, then the first list it is in
	for l, list := range lists {
		for i, id := range list {
			b, seen := best[id]
			switch {
			case !seen:
				best[id] = [2]int{i, l}
			case i < b[0]:
				best[id] = [2]int{i, b[1]}
			}
		}
	}
	ids := make([]string, 0, len(scores))
	for id := range scores {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool {
		a, b := ids[i], ids[j]
		if scores[a] != scores[b] {
			return scores[a] > scores[b]
		}
		if best[a][0] != best[b][0] {
			return best[a][0] < best[b][0]
		}
		if best[a][1] != best[b][1] {
			return best[a][1] < best[b][1]
		}
		return a > b
	})
	return ids
}

// pageOf is the store's own clamping, so a hybrid page is the size a
// full-text page would have been.
func pageOf(q database.SearchQuery) (limit, offset int) {
	limit = q.Limit
	switch {
	case limit <= 0:
		limit = 50
	case limit > 1000:
		limit = 1000
	}
	return limit, max(q.Offset, 0)
}

func page(hits []database.SearchHit, offset, limit int) []database.SearchHit {
	if offset >= len(hits) {
		return nil
	}
	return hits[offset:min(offset+limit, len(hits))]
}

func unitLength(v []float32) ([]float64, bool) {
	var sum float64
	for _, x := range v {
		sum += float64(x) * float64(x)
	}
	if sum == 0 {
		return nil, false
	}
	norm := math.Sqrt(sum)
	out := make([]float64, len(v))
	for i, x := range v {
		out[i] = float64(x) / norm
	}
	return out, true
}

func hasWords(s string) bool {
	return strings.IndexFunc(s, func(r rune) bool {
		return unicode.IsLetter(r) || unicode.IsDigit(r)
	}) >= 0
}

// opening is how a note begins, cut at a word where it can be.
func opening(content string) string {
	content = strings.Join(strings.Fields(content), " ")
	runes := []rune(content)
	if len(runes) <= openingRunes {
		return content
	}
	cut := string(runes[:openingRunes])
	if i := strings.LastIndexByte(cut, ' '); i > openingRunes/2 {
		cut = cut[:i]
	}
	return cut + "…"
}
