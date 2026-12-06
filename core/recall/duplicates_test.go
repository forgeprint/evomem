package recall

import (
	"context"
	"testing"

	"github.com/forgeprint/evomem/shared/database"
	"github.com/forgeprint/evomem/shared/models"
)

func pairKey(p Pair) string {
	a, b := p.A.ID, p.B.ID
	if a > b {
		a, b = b, a
	}
	return a + "|" + b
}

func key(a, b *models.Note) string {
	x, y := a.ID, b.ID
	if x > y {
		x, y = y, x
	}
	return x + "|" + y
}

func TestIdenticalNotesArePairedWithoutAModel(t *testing.T) {
	db := store(t)
	a := note(t, db, "the tunnel has to be running")
	b := note(t, db, "  the tunnel has  to be running\n")
	note(t, db, "something else")

	pairs, err := Duplicates(context.Background(), db, "", "evomem", 0.92)
	if err != nil {
		t.Fatal(err)
	}
	if len(pairs) != 1 || pairKey(pairs[0]) != key(a, b) || !pairs[0].Identical {
		t.Fatalf("pairs %+v", pairs)
	}
}

func TestSimilarNotesArePairedAboveTheThreshold(t *testing.T) {
	db := store(t)
	a := note(t, db, "veritabanı kilitlendi", 1, 0)
	b := note(t, db, "the database locked up", 0.99, 0.14)
	note(t, db, "kahve aldım", 0, 1)

	pairs, err := Duplicates(context.Background(), db, "m1", "evomem", 0.92)
	if err != nil {
		t.Fatal(err)
	}
	if len(pairs) != 1 || pairKey(pairs[0]) != key(a, b) || pairs[0].Identical {
		t.Fatalf("pairs %+v", pairs)
	}
	if pairs[0].Similarity < 0.92 || pairs[0].Similarity > 1 {
		t.Fatalf("similarity %v", pairs[0].Similarity)
	}
}

func TestAnIdenticalPairIsNotListedTwice(t *testing.T) {
	db := store(t)
	note(t, db, "same", 1, 0)
	note(t, db, "same", 1, 0)

	pairs, err := Duplicates(context.Background(), db, "m1", "evomem", 0.92)
	if err != nil {
		t.Fatal(err)
	}
	if len(pairs) != 1 || !pairs[0].Identical {
		t.Fatalf("pairs %+v, want one identical pair", pairs)
	}
}

func TestDuplicatesStayInsideTheProject(t *testing.T) {
	db := store(t)
	note(t, db, "same")
	other := &models.Note{ProjectID: "pendra", Content: "same", SourceType: models.SourceManual}
	if err := db.Create(context.Background(), other); err != nil {
		t.Fatal(err)
	}

	pairs, err := Duplicates(context.Background(), db, "", "evomem", 0.92)
	if err != nil {
		t.Fatal(err)
	}
	if len(pairs) != 0 {
		t.Fatalf("a note in another project was paired: %+v", pairs)
	}
}

func TestMostSimilarFirst(t *testing.T) {
	db := store(t)
	note(t, db, "a", 1, 0)
	note(t, db, "b", 0.95, 0.31) // ~0.95 to a
	note(t, db, "c", 0.999, 0.04)

	pairs, err := Duplicates(context.Background(), db, "m1", "evomem", 0.9)
	if err != nil {
		t.Fatal(err)
	}
	for i := 1; i < len(pairs); i++ {
		if pairs[i].Similarity > pairs[i-1].Similarity {
			t.Fatalf("not ordered: %v then %v", pairs[i-1].Similarity, pairs[i].Similarity)
		}
	}
}

var _ DuplicateStore = (*database.DB)(nil)
