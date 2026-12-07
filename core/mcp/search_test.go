package mcp

import (
	"context"
	"strings"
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

func TestSearchNotesUsesTheSearcherItWasGiven(t *testing.T) {
	s, db := newTestServer(t)
	n := &models.Note{ProjectID: "evomem", Content: "veritabanı kilitlendi", SourceType: models.SourceManual}
	if err := db.Create(context.Background(), n); err != nil {
		t.Fatal(err)
	}
	f := &fixedSearch{hits: []database.SearchHit{{Note: n, Snippet: "veritabanı kilitlendi"}}}
	s.SearchWith(f)

	result, isError := callTool(t, s, "search_notes", `{"query":"the database froze","project_id":"evomem"}`)
	if isError {
		t.Fatalf("tool error: %v", result)
	}
	if f.got.Text != "the database froze" || f.got.ProjectID != "evomem" {
		t.Fatalf("searched %+v", f.got)
	}
	if text := toolText(t, result); !strings.Contains(text, n.ID) {
		t.Fatalf("the hit is not in the answer:\n%s", text)
	}
}
