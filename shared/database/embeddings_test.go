package database

import (
	"context"
	"math"
	"testing"

	"github.com/forgeprint/evomem/shared/models"
)

func embedNote(t *testing.T, db *DB, project, content string) *models.Note {
	t.Helper()
	n := &models.Note{ProjectID: project, Content: content, SourceType: models.SourceManual}
	if err := db.Create(context.Background(), n); err != nil {
		t.Fatal(err)
	}
	return n
}

func put(t *testing.T, db *DB, n *models.Note, model string, v []float32) bool {
	t.Helper()
	stored, err := db.PutEmbedding(context.Background(), Embedding{
		NoteID: n.ID, Model: model, NoteUpdatedAt: n.UpdatedAt, Vector: v,
	})
	if err != nil {
		t.Fatal(err)
	}
	return stored
}

func staleIDs(t *testing.T, db *DB, model string) map[string]bool {
	t.Helper()
	notes, err := db.StaleForEmbedding(context.Background(), model, 100)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]bool{}
	for _, n := range notes {
		out[n.ID] = true
	}
	return out
}

func TestAnEmbeddingIsStoredNormalisedAndReadBack(t *testing.T) {
	db := openTemp(t)
	ctx := context.Background()
	n := embedNote(t, db, "evomem", "the writer pool has one connection")

	if !put(t, db, n, "m1", []float32{3, 4}) {
		t.Fatal("not stored")
	}

	got, err := db.Embeddings(ctx, "m1", EmbeddingScope{ProjectID: "evomem"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].NoteID != n.ID || got[0].Model != "m1" {
		t.Fatalf("got %+v", got)
	}
	// Stored as a unit vector, so cosine similarity is a dot product.
	want := []float32{0.6, 0.8}
	for i, x := range got[0].Vector {
		if math.Abs(float64(x-want[i])) > 1e-6 {
			t.Fatalf("vector %v, want %v", got[0].Vector, want)
		}
	}
}

func TestAZeroVectorIsRefused(t *testing.T) {
	db := openTemp(t)
	n := embedNote(t, db, "evomem", "x")
	_, err := db.PutEmbedding(context.Background(), Embedding{
		NoteID: n.ID, Model: "m1", NoteUpdatedAt: n.UpdatedAt, Vector: []float32{0, 0},
	})
	if err == nil {
		t.Fatal("a zero vector has no direction and was stored")
	}
}

func TestANoteWithNoVectorIsStaleUntilItHasOne(t *testing.T) {
	db := openTemp(t)
	a := embedNote(t, db, "evomem", "a")
	b := embedNote(t, db, "evomem", "b")

	if s := staleIDs(t, db, "m1"); !s[a.ID] || !s[b.ID] {
		t.Fatalf("stale %v, want both", s)
	}
	put(t, db, a, "m1", []float32{1, 0})
	if s := staleIDs(t, db, "m1"); s[a.ID] || !s[b.ID] {
		t.Fatalf("stale %v, want only b", s)
	}
}

func TestEditingANoteMakesItsVectorStale(t *testing.T) {
	db := openTemp(t)
	ctx := context.Background()
	n := embedNote(t, db, "evomem", "before")
	put(t, db, n, "m1", []float32{1, 0})

	n.Content = "after"
	if err := db.Update(ctx, n); err != nil {
		t.Fatal(err)
	}

	// A vector of what the note used to say is not offered for what it
	// says now.
	got, err := db.Embeddings(ctx, "m1", EmbeddingScope{ProjectID: "evomem"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("a vector of the old content was offered: %+v", got)
	}
	if !staleIDs(t, db, "m1")[n.ID] {
		t.Fatal("the edited note is not queued to be embedded again")
	}
}

func TestAVectorOfAnOlderVersionIsNotStored(t *testing.T) {
	db := openTemp(t)
	ctx := context.Background()
	n := embedNote(t, db, "evomem", "before")
	old := n.UpdatedAt

	n.Content = "after"
	if err := db.Update(ctx, n); err != nil {
		t.Fatal(err)
	}

	// The worker read the note, the note was edited, the vector came back:
	// it describes text that is no longer there.
	stored, err := db.PutEmbedding(ctx, Embedding{
		NoteID: n.ID, Model: "m1", NoteUpdatedAt: old, Vector: []float32{1, 0},
	})
	if err != nil {
		t.Fatal(err)
	}
	if stored {
		t.Fatal("a vector of the previous content was stored as current")
	}
}

func TestAVectorForANoteThatIsNotThereIsNotStored(t *testing.T) {
	db := openTemp(t)
	n := embedNote(t, db, "evomem", "x")
	if err := db.Delete(context.Background(), n.ID); err != nil {
		t.Fatal(err)
	}
	if put(t, db, n, "m1", []float32{1, 0}) {
		t.Fatal("stored a vector for a deleted note")
	}
}

func TestAnotherModelsVectorIsStale(t *testing.T) {
	db := openTemp(t)
	ctx := context.Background()
	n := embedNote(t, db, "evomem", "x")
	put(t, db, n, "m1", []float32{1, 0})

	got, err := db.Embeddings(ctx, "m2", EmbeddingScope{ProjectID: "evomem"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("m1's vector offered as m2's: %+v", got)
	}
	if !staleIDs(t, db, "m2")[n.ID] {
		t.Fatal("changing the model did not queue the note again")
	}

	// One vector per note: the new model's replaces the old.
	put(t, db, n, "m2", []float32{0, 1})
	if got, _ := db.Embeddings(ctx, "m1", EmbeddingScope{}); len(got) != 0 {
		t.Fatalf("m1's vector is still there: %+v", got)
	}
}

func TestDeletingANoteTakesItsVector(t *testing.T) {
	db := openTemp(t)
	ctx := context.Background()
	n := embedNote(t, db, "evomem", "x")
	put(t, db, n, "m1", []float32{1, 0})

	if err := db.Delete(ctx, n.ID); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := db.read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM note_embeddings`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("%d vectors left for a deleted note", count)
	}
}

func TestEmbeddingsAreNarrowedLikeASearch(t *testing.T) {
	db := openTemp(t)
	ctx := context.Background()
	a := embedNote(t, db, "evomem", "a")
	b := embedNote(t, db, "pendra", "b")
	put(t, db, a, "m1", []float32{1, 0})
	put(t, db, b, "m1", []float32{0, 1})

	one, err := db.Embeddings(ctx, "m1", EmbeddingScope{ProjectID: "evomem"})
	if err != nil {
		t.Fatal(err)
	}
	if len(one) != 1 || one[0].NoteID != a.ID {
		t.Fatalf("got %+v, want only a", one)
	}
	all, err := db.Embeddings(ctx, "m1", EmbeddingScope{})
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 2 {
		t.Fatalf("got %d, want both", len(all))
	}

	c := &models.Note{ProjectID: "evomem", Content: "c", SourceType: models.SourceTelegram}
	if err := db.Create(ctx, c); err != nil {
		t.Fatal(err)
	}
	put(t, db, c, "m1", []float32{1, 1})
	telegram, err := db.Embeddings(ctx, "m1", EmbeddingScope{SourceType: models.SourceTelegram})
	if err != nil {
		t.Fatal(err)
	}
	if len(telegram) != 1 || telegram[0].NoteID != c.ID {
		t.Fatalf("got %+v, want only the telegram note", telegram)
	}
}

func TestEmbeddingCoverage(t *testing.T) {
	db := openTemp(t)
	ctx := context.Background()
	a := embedNote(t, db, "evomem", "a")
	embedNote(t, db, "evomem", "b")
	put(t, db, a, "m1", []float32{1, 0})

	current, total, err := db.EmbeddingCoverage(ctx, "m1")
	if err != nil {
		t.Fatal(err)
	}
	if current != 1 || total != 2 {
		t.Fatalf("coverage %d of %d, want 1 of 2", current, total)
	}
}
