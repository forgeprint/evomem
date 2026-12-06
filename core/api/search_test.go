package api

import (
	"context"
	"net/http"
	"testing"

	"github.com/forgeprint/evomem/shared/database"
	"github.com/forgeprint/evomem/shared/models"
)

type fixedSearch struct {
	hits []database.SearchHit
	got  database.SearchQuery
}

func (f *fixedSearch) Search(_ context.Context, q database.SearchQuery) ([]database.SearchHit, error) {
	f.got = q
	return f.hits, nil
}

func TestASearchGoesToTheConfiguredSearcher(t *testing.T) {
	cfg := fullConfig()
	n := &models.Note{ID: "01M95KME32K0Q36CJ9C0GYYR7F", ProjectID: "evomem",
		Content: "veritabanı kilitlendi", SourceType: models.SourceManual}
	f := &fixedSearch{hits: []database.SearchHit{{Note: n, Snippet: "veritabanı kilitlendi"}}}
	cfg.Search = f
	h, _ := newServer(t, cfg)

	w := get(t, h, "/notes?q=the+database+froze&project=evomem&source=manual&limit=3&offset=6", token)
	if w.Code != http.StatusOK {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	payload := decode[struct {
		Hits []database.SearchHit `json:"hits"`
	}](t, w)
	if len(payload.Hits) != 1 || payload.Hits[0].Note.ID != n.ID {
		t.Fatalf("hits %+v", payload.Hits)
	}
	want := database.SearchQuery{Text: "the database froze", ProjectID: "evomem",
		SourceType: models.SourceManual, Limit: 3, Offset: 6}
	if f.got != want {
		t.Fatalf("searched %+v, want %+v", f.got, want)
	}
}

func TestAWriteThatSucceededIsAnnounced(t *testing.T) {
	cfg := fullConfig()
	var wrote int
	cfg.OnWrite = func() { wrote++ }
	h, _ := newServer(t, cfg)

	if w := ingest(t, h, `{"content":"keep this"}`, "application/json", token, ""); w.Code/100 != 2 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if wrote != 1 {
		t.Fatalf("announced %d times after one ingest", wrote)
	}

	// A read writes nothing, and a refused write wrote nothing.
	get(t, h, "/notes", token)
	ingest(t, h, `{"content":"x"}`, "application/json", "wrong", "")
	ingest(t, h, `{}`, "application/json", token, "")
	if wrote != 1 {
		t.Fatalf("announced %d times, want still 1", wrote)
	}
}
