package recall

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/forgeprint/evomem/shared/database"
	"github.com/forgeprint/evomem/shared/models"
)

type fakeEmbedder struct {
	vectors map[string][]float32
	err     error
	calls   int
}

func (f *fakeEmbedder) Model() string { return "m1" }

func (f *fakeEmbedder) Query(_ context.Context, text string) ([]float32, error) {
	f.calls++
	if f.err != nil {
		return nil, f.err
	}
	return f.vectors[text], nil
}

func store(t *testing.T) *database.DB {
	t.Helper()
	db, err := database.OpenMemory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

// note writes a note and, when v is given, its vector.
func note(t *testing.T, db *database.DB, content string, v ...float32) *models.Note {
	t.Helper()
	ctx := context.Background()
	n := &models.Note{ProjectID: "evomem", Content: content, SourceType: models.SourceManual}
	if err := db.Create(ctx, n); err != nil {
		t.Fatal(err)
	}
	if len(v) > 0 {
		if _, err := db.PutEmbedding(ctx, database.Embedding{
			NoteID: n.ID, Model: "m1", NoteUpdatedAt: n.UpdatedAt, Vector: v,
		}); err != nil {
			t.Fatal(err)
		}
	}
	return n
}

func ids(hits []database.SearchHit) []string {
	out := make([]string, len(hits))
	for i, h := range hits {
		out[i] = h.Note.ID
	}
	return out
}

func TestWithNoModelItIsFullText(t *testing.T) {
	db := store(t)
	a := note(t, db, "veritabanı kilitlendi", 1, 0)
	note(t, db, "kahve aldım", 0, 1)

	s := New(db, nil, nil)
	hits, err := s.Search(context.Background(), database.SearchQuery{Text: "kilitlendi"})
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 || hits[0].Note.ID != a.ID {
		t.Fatalf("hits %v", ids(hits))
	}
}

func TestANoteIsFoundByMeaningWithNoWordInCommon(t *testing.T) {
	db := store(t)
	locked := note(t, db, "veritabanı kilitlendi, düğüm çözülemedi", 1, 0)
	note(t, db, "kahve aldım", 0, 1)

	e := &fakeEmbedder{vectors: map[string][]float32{"the database froze": {0.9, 0.1}}}
	hits, err := New(db, e, nil).Search(context.Background(),
		database.SearchQuery{Text: "the database froze", ProjectID: "evomem"})
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) == 0 || hits[0].Note.ID != locked.ID {
		t.Fatalf("hits %v, want the locked database first", ids(hits))
	}
	// No words matched, so there is nothing to mark: the snippet is how the
	// note begins.
	if !strings.HasPrefix(hits[0].Snippet, "veritabanı kilitlendi") {
		t.Fatalf("snippet %q", hits[0].Snippet)
	}
}

func TestFoundBothWaysRanksAboveFoundOneWay(t *testing.T) {
	db := store(t)
	// Matches the word and is close in meaning.
	both := note(t, db, "deploy failed on the server", 0.8, 0.6)
	// Matches the word, far in meaning.
	word := note(t, db, "deploy the docs", 0, 1)
	// Close in meaning, no word in common.
	meaning := note(t, db, "the release broke production", 1, 0)

	e := &fakeEmbedder{vectors: map[string][]float32{"deploy": {1, 0}}}
	hits, err := New(db, e, nil).Search(context.Background(), database.SearchQuery{Text: "deploy"})
	if err != nil {
		t.Fatal(err)
	}
	got := ids(hits)
	if len(got) != 3 || got[0] != both.ID {
		t.Fatalf("order %v, want %s first (also %s, %s)", got, both.ID, word.ID, meaning.ID)
	}
}

func TestAModelThatIsDownLeavesFullText(t *testing.T) {
	db := store(t)
	a := note(t, db, "veritabanı kilitlendi", 1, 0)

	var log bytes.Buffer
	e := &fakeEmbedder{err: errors.New("connection refused")}
	hits, err := New(db, e, &log).Search(context.Background(), database.SearchQuery{Text: "kilitlendi"})
	if err != nil {
		t.Fatalf("a query failed because the model is down: %v", err)
	}
	if len(hits) != 1 || hits[0].Note.ID != a.ID {
		t.Fatalf("hits %v", ids(hits))
	}
	if !strings.Contains(log.String(), "connection refused") {
		t.Fatalf("log %q does not say why", log.String())
	}
}

func TestTypingAheadIsFullText(t *testing.T) {
	db := store(t)
	note(t, db, "veritabanı kilitlendi", 1, 0)
	e := &fakeEmbedder{vectors: map[string][]float32{"kilit": {1, 0}}}

	if _, err := New(db, e, nil).Search(context.Background(),
		database.SearchQuery{Text: "kilit", Prefix: true}); err != nil {
		t.Fatal(err)
	}
	// Half a word means nothing to a model; asking it on every keystroke
	// would cost a request per letter.
	if e.calls != 0 {
		t.Fatalf("the model was asked %d times for a prefix search", e.calls)
	}
}

func TestPagingWalksTheFusedList(t *testing.T) {
	db := store(t)
	var want []string
	for i, v := range [][]float32{{1, 0}, {0.9, 0.1}, {0.7, 0.3}, {0.5, 0.5}} {
		n := note(t, db, "note "+string(rune('a'+i)), v...)
		want = append(want, n.ID)
	}
	e := &fakeEmbedder{vectors: map[string][]float32{"zzz": {1, 0}}}
	s := New(db, e, nil)

	var got []string
	for offset := 0; offset < 4; offset += 2 {
		hits, err := s.Search(context.Background(),
			database.SearchQuery{Text: "zzz", Limit: 2, Offset: offset})
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, ids(hits)...)
	}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("pages %v, want %v", got, want)
	}
}

func TestAVectorOfAnotherSizeIsSkipped(t *testing.T) {
	db := store(t)
	note(t, db, "three numbers", 1, 0, 0)
	two := note(t, db, "two numbers", 1, 0)

	e := &fakeEmbedder{vectors: map[string][]float32{"zzz": {1, 0}}}
	hits, err := New(db, e, nil).Search(context.Background(), database.SearchQuery{Text: "zzz"})
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 || hits[0].Note.ID != two.ID {
		t.Fatalf("hits %v, want only the comparable one", ids(hits))
	}
}

func TestBelowTheFloorIsNotAMatch(t *testing.T) {
	db := store(t)
	close := note(t, db, "close", 1, 0)
	note(t, db, "unrelated", -1, 0)

	e := &fakeEmbedder{vectors: map[string][]float32{"zzz": {1, 0}}}
	s := New(db, e, nil)
	s.MinSimilarity = 0.5
	hits, err := s.Search(context.Background(), database.SearchQuery{Text: "zzz"})
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 || hits[0].Note.ID != close.ID {
		t.Fatalf("hits %v", ids(hits))
	}
}

func TestEmptyTextFindsNothingAndAsksNothing(t *testing.T) {
	db := store(t)
	note(t, db, "x", 1, 0)
	e := &fakeEmbedder{}
	hits, err := New(db, e, nil).Search(context.Background(), database.SearchQuery{Text: "  ?! "})
	if err != nil || len(hits) != 0 || e.calls != 0 {
		t.Fatalf("hits %v err %v calls %d", ids(hits), err, e.calls)
	}
}

func TestFuseIsReciprocalRank(t *testing.T) {
	got := fuse([]string{"a", "b"}, []string{"b", "c"})
	// b: 1/62 + 1/61; a: 1/61; c: 1/62.
	if strings.Join(got, "") != "bac" {
		t.Fatalf("fused %v, want b a c", got)
	}
}

// Part of a word is found with no model at all, by the substring index
// (ADR-0045 §3).
func TestWithNoModelPartOfAWordIsFound(t *testing.T) {
	db := store(t)
	a := note(t, db, "Veritabanı kilitlendi")
	note(t, db, "kahve aldım")

	hits, err := New(db, nil, nil).Search(context.Background(), database.SearchQuery{Text: "veritaban"})
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 || hits[0].Note.ID != a.ID {
		t.Fatalf("hits %v, want %s", ids(hits), a.ID)
	}
	if !strings.Contains(hits[0].Snippet, "[Veritaban]ı") {
		t.Errorf("snippet %q does not mark the part", hits[0].Snippet)
	}
}

// A note found as a word and as part of a word ranks above one found only
// as part of a word.
func TestAWordRanksAbovePartOfAWord(t *testing.T) {
	db := store(t)
	// The word match is the older one, so newest first would put it
	// second.
	word := note(t, db, "deploy failed on the server")
	part := note(t, db, "deployment notes for the release")

	hits, err := New(db, nil, nil).Search(context.Background(), database.SearchQuery{Text: "deploy"})
	if err != nil {
		t.Fatal(err)
	}
	got := ids(hits)
	if len(got) != 2 || got[0] != word.ID || got[1] != part.ID {
		t.Fatalf("order %v, want %s then %s", got, word.ID, part.ID)
	}
}

// A note missing a word is partial, unless the word is there as part of
// another: then every word is in the note after all.
func TestPartOfAWordIsNotAMissingWord(t *testing.T) {
	db := store(t)
	note(t, db, "telegram webhook secret mismatched again")

	hits, err := New(db, nil, nil).Search(context.Background(),
		database.SearchQuery{Text: "telegram webhook secret mismatch"})
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 {
		t.Fatalf("%d hits", len(hits))
	}
	if hits[0].Partial {
		t.Error("a note holding every word, one as part of another, is marked partial")
	}
}

type noSubstrings struct{ *database.DB }

func (noSubstrings) SearchSubstring(context.Context, database.SearchQuery) ([]database.SearchHit, error) {
	return nil, database.ErrSubstringOff
}

// A store with part-of-word search off still searches by words, and says why
// the rest is missing.
func TestAStoreWithoutSubstringsSearchesByWords(t *testing.T) {
	db := store(t)
	a := note(t, db, "veritabanı kilitlendi")

	var log bytes.Buffer
	hits, err := New(noSubstrings{db}, nil, &log).Search(context.Background(), database.SearchQuery{Text: "kilitlendi"})
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 || hits[0].Note.ID != a.ID {
		t.Fatalf("hits %v", ids(hits))
	}
	if !strings.Contains(log.String(), "part-of-word search is off") {
		t.Errorf("log %q does not say why", log.String())
	}
}

// A note found by meaning alone shares no word with the query, and may not
// be about it: the hybrid can answer a topic no note covers with the
// nearest one (ADR-0046). It is marked, with its similarity; a note found by
// its words is not.
func TestANoteFoundByMeaningAloneIsMarked(t *testing.T) {
	db := store(t)
	locked := note(t, db, "veritabanı kilitlendi", 0.6, 0.8)
	coffee := note(t, db, "the database froze over coffee", 1, 0)

	e := &fakeEmbedder{vectors: map[string][]float32{"the database froze": {0.6, 0.8}}}
	hits, err := New(db, e, nil).Search(context.Background(), database.SearchQuery{Text: "the database froze"})
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]database.SearchHit{}
	for _, h := range hits {
		byID[h.Note.ID] = h
	}
	m, ok := byID[locked.ID]
	if !ok || !m.MeaningOnly {
		t.Fatalf("the note found by meaning alone is not marked: %+v", m)
	}
	if m.Similarity < 0.99 || m.Similarity > 1.01 {
		t.Errorf("similarity %v, want 1", m.Similarity)
	}
	w, ok := byID[coffee.ID]
	if !ok || w.MeaningOnly {
		t.Fatalf("a note found by its words is marked meaning only: %+v", w)
	}
	if w.Similarity < 0.59 || w.Similarity > 0.61 {
		t.Errorf("a note found both ways has similarity %v, want 0.6", w.Similarity)
	}
}

// With no model nothing is found by meaning, so nothing is marked.
func TestWithNoModelNothingIsMeaningOnly(t *testing.T) {
	db := store(t)
	note(t, db, "veritabanı kilitlendi")
	hits, err := New(db, nil, nil).Search(context.Background(), database.SearchQuery{Text: "kilitlendi"})
	if err != nil || len(hits) != 1 {
		t.Fatalf("%d hits, %v", len(hits), err)
	}
	if hits[0].MeaningOnly || hits[0].Similarity != 0 {
		t.Errorf("hit %+v", hits[0])
	}
}
