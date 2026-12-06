package recall

import (
	"context"
	"crypto/sha256"
	"sort"
	"strings"

	"github.com/forgeprint/evomem/shared/database"
	"github.com/forgeprint/evomem/shared/models"
)

// DefaultDuplicateThreshold is the cosine similarity at or above which two
// notes are listed as likely the same. A guess until it is measured
// (ADR-0043 §6), and recorded there when it is.
const DefaultDuplicateThreshold = 0.92

// DuplicateStore is the part of the database finding duplicates needs.
type DuplicateStore interface {
	List(ctx context.Context, opts database.ListOptions) ([]*models.Note, error)
	Embeddings(ctx context.Context, model string, scope database.EmbeddingScope) ([]database.Embedding, error)
}

// Pair is two notes that look like the same note.
type Pair struct {
	A, B *models.Note

	// Identical is the same text once whitespace is set aside. Found
	// without a model.
	Identical bool

	// Similarity is the cosine of their vectors, 1 for an identical pair.
	Similarity float64
}

// Duplicates lists the pairs of notes in a project that are identical, and,
// with a model, those whose similarity is at or above threshold. Most similar
// first. It changes nothing: a delete cannot be undone (ADR-0020), and a copy
// on a phone is not a mistake to remove behind anybody's back.
//
// Every pair is compared, so this is quadratic in the project's size. A
// thousand notes is half a million dot products, which is a second; it is a
// command somebody runs, not a request.
func Duplicates(ctx context.Context, store DuplicateStore, model, projectID string, threshold float64) ([]Pair, error) {
	notes, err := allNotes(ctx, store, projectID)
	if err != nil {
		return nil, err
	}
	byID := make(map[string]*models.Note, len(notes))
	for _, n := range notes {
		byID[n.ID] = n
	}

	var pairs []Pair
	seen := map[[2]string]bool{}
	add := func(p Pair) {
		k := [2]string{p.A.ID, p.B.ID}
		if k[0] > k[1] {
			k[0], k[1] = k[1], k[0]
		}
		if !seen[k] {
			seen[k] = true
			pairs = append(pairs, p)
		}
	}

	groups := map[[32]byte][]*models.Note{}
	for _, n := range notes {
		h := sha256.Sum256([]byte(strings.Join(strings.Fields(n.Content), " ")))
		groups[h] = append(groups[h], n)
	}
	for _, group := range groups {
		for i := 0; i < len(group); i++ {
			for j := i + 1; j < len(group); j++ {
				add(Pair{A: group[i], B: group[j], Identical: true, Similarity: 1})
			}
		}
	}

	if model != "" {
		vectors, err := store.Embeddings(ctx, model, database.EmbeddingScope{ProjectID: projectID})
		if err != nil {
			return nil, err
		}
		for i := 0; i < len(vectors); i++ {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			for j := i + 1; j < len(vectors); j++ {
				a, b := vectors[i], vectors[j]
				if len(a.Vector) != len(b.Vector) {
					continue
				}
				var dot float64
				for k := range a.Vector {
					dot += float64(a.Vector[k]) * float64(b.Vector[k])
				}
				if dot < threshold {
					continue
				}
				na, nb := byID[a.NoteID], byID[b.NoteID]
				if na == nil || nb == nil {
					continue // written or deleted since the list was read
				}
				add(Pair{A: na, B: nb, Similarity: min(dot, 1)})
			}
		}
	}

	sort.SliceStable(pairs, func(i, j int) bool {
		if pairs[i].Similarity != pairs[j].Similarity {
			return pairs[i].Similarity > pairs[j].Similarity
		}
		return pairs[i].Identical && !pairs[j].Identical
	})
	return pairs, nil
}

func allNotes(ctx context.Context, store DuplicateStore, projectID string) ([]*models.Note, error) {
	const page = 1000
	var out []*models.Note
	for offset := 0; ; offset += page {
		notes, err := store.List(ctx, database.ListOptions{ProjectID: projectID, Limit: page, Offset: offset})
		if err != nil {
			return nil, err
		}
		out = append(out, notes...)
		if len(notes) < page {
			return out, nil
		}
	}
}
