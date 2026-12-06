package recall

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/forgeprint/evomem/core/embed"
	"github.com/forgeprint/evomem/shared/database"
	"github.com/forgeprint/evomem/shared/models"
)

type fixture struct {
	Notes   map[string]string `json:"notes"`
	Queries []struct {
		Text string   `json:"text"`
		Want []string `json:"want"`
		Gap  string   `json:"gap"`
	} `json:"queries"`
}

func loadFixture(t *testing.T) fixture {
	t.Helper()
	raw, err := os.ReadFile("testdata/recall.json")
	if err != nil {
		t.Fatal(err)
	}
	var f fixture
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	return f
}

// The fixture is checked on every run, so a measurement never fails on a
// typo in a key.
func TestTheRecallFixtureIsWellFormed(t *testing.T) {
	f := loadFixture(t)
	if len(f.Notes) == 0 || len(f.Queries) == 0 {
		t.Fatal("an empty fixture")
	}
	for key, content := range f.Notes {
		if strings.TrimSpace(content) == "" {
			t.Errorf("note %q is empty", key)
		}
	}
	absent := 0
	for _, q := range f.Queries {
		if len(q.Want) == 0 {
			absent++
		}
		for _, key := range q.Want {
			if _, ok := f.Notes[key]; !ok {
				t.Errorf("query %q wants %q, which is not a note", q.Text, key)
			}
		}
	}
	if absent == 0 || absent == len(f.Queries) {
		t.Errorf("%d of %d queries want nothing: the fixture needs both kinds", absent, len(f.Queries))
	}
}

// TestMeasureRecall compares full text with the hybrid on the fixture
// against a real model. It needs one, so it runs only from
// scripts/measure-recall.sh, never from ci.sh (ADR-0043 §7).
func TestMeasureRecall(t *testing.T) {
	url := os.Getenv("EVOMEM_MEASURE_EMBEDDING_URL")
	if url == "" {
		t.Skip("set EVOMEM_MEASURE_EMBEDDING_URL; see scripts/measure-recall.sh")
	}
	prefix, ok := os.LookupEnv("EVOMEM_MEASURE_QUERY_PREFIX")
	if !ok {
		prefix = embed.DefaultQueryPrefix
	}
	client, err := embed.New(embed.Config{
		BaseURL: url, Model: os.Getenv("EVOMEM_MEASURE_MODEL"), QueryPrefix: prefix,
	})
	if err != nil {
		t.Fatal(err)
	}

	f := loadFixture(t)
	db := store(t)
	ctx := context.Background()
	keyOf := map[string]string{}
	for key, content := range f.Notes {
		n := &models.Note{ProjectID: "fixture", Content: content, SourceType: models.SourceManual}
		if err := db.Create(ctx, n); err != nil {
			t.Fatal(err)
		}
		keyOf[n.ID] = key
	}
	r, err := embed.Sweep(ctx, db, client, 0)
	if err != nil {
		t.Fatal(err)
	}
	if r.Embedded != len(f.Notes) {
		t.Fatalf("embedded %d of %d notes", r.Embedded, len(f.Notes))
	}

	const k = 5
	floor := DefaultMinSimilarity
	if raw, ok := os.LookupEnv("EVOMEM_MEASURE_MIN_SIMILARITY"); ok {
		if floor, err = strconv.ParseFloat(raw, 64); err != nil {
			t.Fatalf("EVOMEM_MEASURE_MIN_SIMILARITY: %v", err)
		}
	}
	words := New(db, nil, nil)
	both := New(db, client, nil)
	both.MinSimilarity = floor

	vectors, err := db.Embeddings(ctx, client.Model(), database.EmbeddingScope{ProjectID: "fixture"})
	if err != nil {
		t.Fatal(err)
	}

	var report strings.Builder
	fmt.Fprintf(&report, "model %s, %d dimensions, query prefix %q, floor %.2f\n",
		client.Model(), len(vectors[0].Vector), prefix, floor)
	fmt.Fprintf(&report, "%d notes, %d queries, top %d\n\n", len(f.Notes), len(f.Queries), k)
	fmt.Fprintf(&report, "%-40s %-11s %-11s %-6s %-6s %s\n",
		"query", "words r/rr", "hybrid r/rr", "want", "other", "gap")

	var (
		recallWords, recallBoth, mrrWords, mrrBoth float64
		answered                                   int
		wantSims, otherSims, absentSims            []float64
		absentWords, absentBoth                    int
	)
	for _, q := range f.Queries {
		// Cosine of the query to the notes it wants, and to the best
		// of the rest: the gap between the two is what a floor has to
		// sit in.
		qv, err := client.Query(ctx, q.Text)
		if err != nil {
			t.Fatal(err)
		}
		unit, _ := unitLength(qv)
		wanted := map[string]bool{}
		for _, w := range q.Want {
			wanted[w] = true
		}
		bestWant, bestOther := math.Inf(-1), math.Inf(-1)
		for _, v := range vectors {
			var dot float64
			for i, x := range v.Vector {
				dot += float64(x) * unit[i]
			}
			if wanted[keyOf[v.NoteID]] {
				wantSims = append(wantSims, dot)
				bestWant = math.Max(bestWant, dot)
			} else {
				bestOther = math.Max(bestOther, dot)
			}
		}

		if len(q.Want) == 0 {
			absentSims = append(absentSims, bestOther)
			hw := hits(t, words, q.Text, k)
			hb := hits(t, both, q.Text, k)
			absentWords += hw
			absentBoth += hb
			fmt.Fprintf(&report, "%-40s %-11s %-11s %-6s %6.3f %s\n", q.Text,
				fmt.Sprintf("%d hits", hw), fmt.Sprintf("%d hits", hb), "-", bestOther, q.Gap)
			continue
		}
		otherSims = append(otherSims, bestOther)
		answered++
		rw, mw := score(t, words, q.Text, q.Want, keyOf, k)
		rb, mb := score(t, both, q.Text, q.Want, keyOf, k)
		recallWords += rw
		recallBoth += rb
		mrrWords += mw
		mrrBoth += mb
		fmt.Fprintf(&report, "%-40s %4.2f/%4.2f   %4.2f/%4.2f   %6.3f %6.3f %s\n",
			q.Text, rw, mw, rb, mb, bestWant, bestOther, q.Gap)
	}
	n := float64(answered)
	fmt.Fprintf(&report, "\nover the %d queries that want a note:\n", answered)
	fmt.Fprintf(&report, "  recall@%d  words %.3f  hybrid %.3f\n", k, recallWords/n, recallBoth/n)
	fmt.Fprintf(&report, "  MRR       words %.3f  hybrid %.3f\n", mrrWords/n, mrrBoth/n)
	fmt.Fprintf(&report, "over the %d queries about nothing in the notes:\n", len(f.Queries)-answered)
	fmt.Fprintf(&report, "  hits returned  words %d  hybrid %d\n", absentWords, absentBoth)

	fmt.Fprintf(&report, "\nquery to note similarity\n")
	fmt.Fprintf(&report, "  to a wanted note           %s\n", spread(wantSims))
	fmt.Fprintf(&report, "  best unwanted, per query   %s\n", spread(otherSims))
	fmt.Fprintf(&report, "  best, absent topic         %s\n", spread(absentSims))

	// Every note in the fixture is about something different, so how
	// similar two distinct notes get is a floor a duplicate threshold has
	// to be above. Not the threshold itself: there are no true duplicates
	// here to set it from.
	var sims []float64
	for i := range vectors {
		for j := i + 1; j < len(vectors); j++ {
			var dot float64
			for x := range vectors[i].Vector {
				dot += float64(vectors[i].Vector[x]) * float64(vectors[j].Vector[x])
			}
			sims = append(sims, dot)
		}
	}
	fmt.Fprintf(&report, "  note to note, distinct     %s\n", spread(sims))

	t.Log("\n" + report.String())
}

func hits(t *testing.T, s *Searcher, text string, k int) int {
	t.Helper()
	h, err := s.Search(context.Background(), database.SearchQuery{Text: text, ProjectID: "fixture", Limit: k})
	if err != nil {
		t.Fatal(err)
	}
	return len(h)
}

func spread(xs []float64) string {
	if len(xs) == 0 {
		return "-"
	}
	s := append([]float64(nil), xs...)
	sort.Float64s(s)
	at := func(p float64) float64 { return s[int(math.Round(p*float64(len(s)-1)))] }
	return fmt.Sprintf("min %.3f  p25 %.3f  median %.3f  p75 %.3f  max %.3f",
		s[0], at(0.25), at(0.5), at(0.75), s[len(s)-1])
}

// score is recall at k — how many of the wanted notes are in the first k —
// and the reciprocal rank of the first one found.
func score(t *testing.T, s *Searcher, text string, want []string, keyOf map[string]string, k int) (recall, rr float64) {
	t.Helper()
	hits, err := s.Search(context.Background(), database.SearchQuery{Text: text, ProjectID: "fixture", Limit: k})
	if err != nil {
		t.Fatal(err)
	}
	wanted := map[string]bool{}
	for _, w := range want {
		wanted[w] = true
	}
	found := 0
	for i, h := range hits {
		if wanted[keyOf[h.Note.ID]] {
			found++
			if rr == 0 {
				rr = 1 / float64(i+1)
			}
		}
	}
	return float64(found) / float64(len(want)), rr
}
