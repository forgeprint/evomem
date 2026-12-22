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
		Kind string   `json:"kind"`
		Gap  string   `json:"gap"`
	} `json:"queries"`
}

// kinds are the rows of the report. A query with no kind is one of
// ADR-0043's and goes in one of the first two; a phase 13 query names the
// gap it aims at (ADR-0045 §5).
var kinds = []string{
	"adr-0043", "adr-0043-absent",
	"part-of-word", "identifier", "path", "typo", "extra-word",
	"absent-shared-word", "absent-substring",
}

// kindOf is the row a query is reported in.
func kindOf(kind string, want []string) string {
	switch {
	case kind != "":
		return kind
	case len(want) == 0:
		return "adr-0043-absent"
	default:
		return "adr-0043"
	}
}

func isAbsent(kind string) bool { return strings.Contains(kind, "absent") }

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
	known := map[string]bool{}
	for _, k := range kinds {
		known[k] = true
	}
	absent := 0
	for _, q := range f.Queries {
		if len(q.Want) == 0 {
			absent++
		}
		kind := kindOf(q.Kind, q.Want)
		if !known[kind] {
			t.Errorf("query %q has an unknown kind %q", q.Text, q.Kind)
		}
		if isAbsent(kind) != (len(q.Want) == 0) {
			t.Errorf("query %q: an absent kind wants nothing, and only an absent kind does", q.Text)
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

// tally is one row of the report.
type tally struct {
	queries                 int
	recallWords, recallBoth float64
	mrrWords, mrrBoth       float64
	hitsWords, hitsBoth     int
	meaningOnly             int // of hitsBoth, found by meaning alone (ADR-0046)

	// How many queries came back with anything at all. For an absent
	// topic that is a leak; for an answerable one its absence is a miss.
	answeredWords, answeredBoth int
}

// TestMeasureRecall compares full text with the hybrid on the fixture. The
// hybrid needs a real model, so this runs only from scripts/measure-recall.sh,
// never from ci.sh (ADR-0043 §7). With EVOMEM_MEASURE_WORDS=1 and no model it
// measures full text alone, which is what phase 13 is about (ADR-0045 §5).
func TestMeasureRecall(t *testing.T) {
	url := os.Getenv("EVOMEM_MEASURE_EMBEDDING_URL")
	if url == "" && os.Getenv("EVOMEM_MEASURE_WORDS") != "1" {
		t.Skip("set EVOMEM_MEASURE_EMBEDDING_URL or EVOMEM_MEASURE_WORDS=1; see scripts/measure-recall.sh")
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

	const k = 5
	words := New(db, nil, nil)

	// Everything below that needs a model is left out when there is none.
	var (
		client  *embed.Client
		asked   *onceEach
		both    *Searcher
		vectors []database.Embedding
		prefix  string
		floor   = DefaultMinSimilarity
	)
	if url != "" {
		var ok bool
		if prefix, ok = os.LookupEnv("EVOMEM_MEASURE_QUERY_PREFIX"); !ok {
			prefix = embed.DefaultQueryPrefix
		}
		var err error
		client, err = embed.New(embed.Config{
			BaseURL: url, Model: os.Getenv("EVOMEM_MEASURE_MODEL"), QueryPrefix: prefix,
		})
		if err != nil {
			t.Fatal(err)
		}
		r, err := embed.Sweep(ctx, db, client, 0)
		if err != nil {
			t.Fatal(err)
		}
		if r.Embedded != len(f.Notes) {
			t.Fatalf("embedded %d of %d notes", r.Embedded, len(f.Notes))
		}
		if raw, ok := os.LookupEnv("EVOMEM_MEASURE_MIN_SIMILARITY"); ok {
			if floor, err = strconv.ParseFloat(raw, 64); err != nil {
				t.Fatalf("EVOMEM_MEASURE_MIN_SIMILARITY: %v", err)
			}
		}
		asked = &onceEach{Embedder: client, answers: map[string][]float32{}}
		both = New(db, asked, nil)
		both.MinSimilarity = floor
		if vectors, err = db.Embeddings(ctx, client.Model(), database.EmbeddingScope{ProjectID: "fixture"}); err != nil {
			t.Fatal(err)
		}
	}

	var report strings.Builder
	if client != nil {
		fmt.Fprintf(&report, "model %s, %d dimensions, query prefix %q, floor %.2f\n",
			client.Model(), len(vectors[0].Vector), prefix, floor)
	} else {
		fmt.Fprintf(&report, "no model: full text only\n")
	}
	fmt.Fprintf(&report, "%d notes, %d queries, top %d\n\n", len(f.Notes), len(f.Queries), k)
	fmt.Fprintf(&report, "%-40s %-18s %-11s %-11s %-6s %-6s %s\n",
		"query", "kind", "words r/rr", "hybrid r/rr", "want", "other", "gap")

	rows := map[string]*tally{}
	for _, kind := range kinds {
		rows[kind] = &tally{}
	}
	var wantSims, otherSims, absentSims []float64
	var judged []judgement

	for _, q := range f.Queries {
		kind := kindOf(q.Kind, q.Want)
		row := rows[kind]
		row.queries++

		// Cosine of the query to the notes it wants, and to the best
		// of the rest: the gap between the two is what a floor has to
		// sit in.
		bestWant, bestOther := math.NaN(), math.NaN()
		if client != nil {
			qv, err := asked.Query(ctx, q.Text)
			if err != nil {
				t.Fatal(err)
			}
			unit, _ := unitLength(qv)
			wanted := map[string]bool{}
			for _, w := range q.Want {
				wanted[w] = true
			}
			bestWant, bestOther = math.Inf(-1), math.Inf(-1)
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
		}

		if len(q.Want) == 0 {
			hw, _ := hits(t, words, q.Text, k)
			row.hitsWords += hw
			row.answeredWords += min(hw, 1)
			hybrid := "-"
			if both != nil {
				absentSims = append(absentSims, bestOther)
				hb, mo := hits(t, both, q.Text, k)
				row.hitsBoth += hb
				row.answeredBoth += min(hb, 1)
				judged = append(judged, judge(t, both, q.Text, nil, keyOf, k))
				row.meaningOnly += mo
				hybrid = fmt.Sprintf("%d hits", hb)
			}
			fmt.Fprintf(&report, "%-40s %-18s %-11s %-11s %-6s %s %s\n", q.Text, kind,
				fmt.Sprintf("%d hits", hw), hybrid, "-", similarity(bestOther), q.Gap)
			continue
		}

		rw, mw := score(t, words, q.Text, q.Want, keyOf, k)
		row.recallWords += rw
		row.mrrWords += mw
		found, _ := hits(t, words, q.Text, k)
		row.answeredWords += min(found, 1)
		hybrid := "-"
		if both != nil {
			otherSims = append(otherSims, bestOther)
			rb, mb := score(t, both, q.Text, q.Want, keyOf, k)
			row.recallBoth += rb
			row.mrrBoth += mb
			found, _ := hits(t, both, q.Text, k)
			row.answeredBoth += min(found, 1)
			judged = append(judged, judge(t, both, q.Text, q.Want, keyOf, k))
			hybrid = fmt.Sprintf("%4.2f/%4.2f", rb, mb)
		}
		fmt.Fprintf(&report, "%-40s %-18s %4.2f/%4.2f   %-11s %s %s %s\n",
			q.Text, kind, rw, mw, hybrid, similarity(bestWant), similarity(bestOther), q.Gap)
	}

	fmt.Fprintf(&report, "\nby kind, top %d\n", k)
	fmt.Fprintf(&report, "%-20s %3s  %-22s %s\n", "kind", "n", "words", "hybrid")
	for _, kind := range kinds {
		row := rows[kind]
		if row.queries == 0 {
			continue
		}
		n := float64(row.queries)
		if isAbsent(kind) {
			hybrid := "-"
			if both != nil {
				hybrid = fmt.Sprintf("%d hits, %d by meaning alone", row.hitsBoth, row.meaningOnly)
			}
			fmt.Fprintf(&report, "%-20s %3d  %-22s %s\n", kind, row.queries,
				fmt.Sprintf("%d hits", row.hitsWords), hybrid)
			continue
		}
		hybrid := "-"
		if both != nil {
			hybrid = fmt.Sprintf("recall %.3f  MRR %.3f", row.recallBoth/n, row.mrrBoth/n)
		}
		fmt.Fprintf(&report, "%-20s %3d  %-22s %s\n", kind, row.queries,
			fmt.Sprintf("recall %.3f  MRR %.3f", row.recallWords/n, row.mrrWords/n), hybrid)
	}

	fmt.Fprintf(&report, "\nanswered or not, top %d\n", k)
	fmt.Fprintf(&report, "%-20s %3s  %-34s %s\n", "kind", "n", "words", "hybrid")
	for _, kind := range kinds {
		row := rows[kind]
		if row.queries == 0 {
			continue
		}
		line := func(answered, returned int) string {
			if isAbsent(kind) {
				return fmt.Sprintf("leaked %d (%.0f%%), %.1f notes each", answered,
					percent(answered, row.queries), float64(returned)/float64(row.queries))
			}
			empty := row.queries - answered
			return fmt.Sprintf("empty %d (%.0f%%)", empty, percent(empty, row.queries))
		}
		hybrid := "-"
		if both != nil {
			hybrid = line(row.answeredBoth, row.hitsBoth)
		}
		fmt.Fprintf(&report, "%-20s %3d  %-34s %s\n", kind, row.queries, line(row.answeredWords, row.hitsWords), hybrid)
	}

	if both != nil {
		// What a cutoff on notes found by meaning alone would buy and
		// cost, applied to what the search returned. A note that shares
		// words is never cut. It starts at the floor the run used: below
		// it there is nothing to see.
		fmt.Fprintf(&report, "\ncutoff on meaning-only hits (hybrid)\n")
		fmt.Fprintf(&report, "%-8s %-8s %-8s %s\n", "cutoff", "recall", "leaked", "empty")
		for cutoff := floor; cutoff < 0.8; cutoff += 0.05 {
			recall, leaked, empty := atCutoff(judged, cutoff)
			fmt.Fprintf(&report, "%-8.2f %-8.3f %-8s %s\n", cutoff, recall,
				fmt.Sprintf("%.0f%%", 100*leaked), fmt.Sprintf("%.0f%%", 100*empty))
		}
	}

	if client != nil {
		fmt.Fprintf(&report, "\nquery to note similarity\n")
		fmt.Fprintf(&report, "  to a wanted note           %s\n", spread(wantSims))
		fmt.Fprintf(&report, "  best unwanted, per query   %s\n", spread(otherSims))
		fmt.Fprintf(&report, "  best, absent topic         %s\n", spread(absentSims))

		// Every note in the fixture is about something different, so how
		// similar two distinct notes get is a floor a duplicate threshold
		// has to be above. Not the threshold itself: there are no true
		// duplicates here to set it from.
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
	}

	t.Log("\n" + report.String())
}

// onceEach asks the model about a query once and remembers the answer. The
// report searches for each query several times, and a search whose model call
// times out falls back to words without failing, which on a slow machine
// would be measured as if the model had answered.
type onceEach struct {
	Embedder
	answers map[string][]float32
}

func (o *onceEach) Query(ctx context.Context, text string) ([]float32, error) {
	if v, ok := o.answers[text]; ok {
		return v, nil
	}
	v, err := o.Embedder.Query(ctx, text)
	if err == nil {
		o.answers[text] = v
	}
	return v, err
}

// judgement is what one search returned, in the terms a cutoff needs.
type judgement struct {
	wanted int
	hits   []judgedHit
}

type judgedHit struct {
	wanted bool

	// similarity is set for a hit found by meaning alone, and +Inf for one
	// that shares words, which no cutoff on meaning removes.
	similarity float64
}

func judge(t *testing.T, s *Searcher, text string, want []string, keyOf map[string]string, k int) judgement {
	t.Helper()
	found, err := s.Search(context.Background(), database.SearchQuery{Text: text, ProjectID: "fixture", Limit: k})
	if err != nil {
		t.Fatal(err)
	}
	wanted := map[string]bool{}
	for _, w := range want {
		wanted[w] = true
	}
	j := judgement{wanted: len(want)}
	for _, h := range found {
		hit := judgedHit{wanted: wanted[keyOf[h.Note.ID]], similarity: math.Inf(1)}
		if h.MeaningOnly {
			hit.similarity = h.Similarity
		}
		j.hits = append(j.hits, hit)
	}
	return j
}

// atCutoff drops the hits under the cutoff and says what is left: the mean
// recall of answerable queries, the share of absent-topic queries that still
// return something, and the share of answerable ones that return nothing.
func atCutoff(judged []judgement, cutoff float64) (recall, leaked, empty float64) {
	var answerable, absent float64
	for _, j := range judged {
		kept, found := 0, 0
		for _, h := range j.hits {
			if h.similarity < cutoff {
				continue
			}
			kept++
			if h.wanted {
				found++
			}
		}
		if j.wanted == 0 {
			absent++
			leaked += float64(min(kept, 1))
			continue
		}
		answerable++
		recall += float64(found) / float64(j.wanted)
		empty += float64(1 - min(kept, 1))
	}
	if answerable > 0 {
		recall, empty = recall/answerable, empty/answerable
	}
	if absent > 0 {
		leaked /= absent
	}
	return recall, leaked, empty
}

func percent(part, whole int) float64 { return 100 * float64(part) / float64(whole) }

// The arithmetic is checked on every run, without a model.
func TestAtCutoff(t *testing.T) {
	byWords := math.Inf(1)
	judged := []judgement{
		{wanted: 2, hits: []judgedHit{{true, byWords}, {true, 0.40}, {false, 0.30}}},
		{wanted: 1, hits: []judgedHit{{true, 0.50}}},
		{wanted: 0, hits: []judgedHit{{false, 0.35}}},
		{wanted: 0},
	}
	for _, c := range []struct{ cutoff, recall, leaked, empty float64 }{
		{0.25, 1, 0.5, 0},
		{0.40, 1, 0, 0},
		{0.45, 0.75, 0, 0},
		{0.60, 0.25, 0, 0.5},
	} {
		recall, leaked, empty := atCutoff(judged, c.cutoff)
		if recall != c.recall || leaked != c.leaked || empty != c.empty {
			t.Errorf("at %.2f: recall %v leaked %v empty %v, want %v %v %v",
				c.cutoff, recall, leaked, empty, c.recall, c.leaked, c.empty)
		}
	}
	if r, l, e := atCutoff(nil, 0.5); r != 0 || l != 0 || e != 0 {
		t.Errorf("nothing judged gave %v %v %v", r, l, e)
	}
}

// similarity prints a cosine, or a dash when there was no model to take one.
func similarity(x float64) string {
	if math.IsNaN(x) {
		return "     -"
	}
	return fmt.Sprintf("%6.3f", x)
}

// hits counts what a search returns, and how many of those were found by
// meaning alone.
func hits(t *testing.T, s *Searcher, text string, k int) (int, int) {
	t.Helper()
	h, err := s.Search(context.Background(), database.SearchQuery{Text: text, ProjectID: "fixture", Limit: k})
	if err != nil {
		t.Fatal(err)
	}
	meaningOnly := 0
	for _, x := range h {
		if x.MeaningOnly {
			meaningOnly++
		}
	}
	return len(h), meaningOnly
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
