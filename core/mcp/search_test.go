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

// A note found by meaning alone is a guess at the topic, not a match, and the
// answer says so (ADR-0046).
func TestSearchNotesSaysWhenAHitIsByMeaningAlone(t *testing.T) {
	s, db := newTestServer(t)
	ctx := context.Background()
	coffee := &models.Note{ProjectID: "evomem", Content: "ofise kahve makinesi geldi", SourceType: models.SourceManual}
	words := &models.Note{ProjectID: "evomem", Content: "kahve falı baktırdım", SourceType: models.SourceManual}
	for _, n := range []*models.Note{coffee, words} {
		if err := db.Create(ctx, n); err != nil {
			t.Fatal(err)
		}
	}

	s.SearchWith(&fixedSearch{hits: []database.SearchHit{
		{Note: coffee, Snippet: "ofise kahve makinesi geldi", MeaningOnly: true, Similarity: 0.406},
	}})
	result, _ := callTool(t, s, "search_notes", `{"query":"kahve falı"}`)
	text := toolText(t, result)
	if strings.Contains(text, "matching") {
		t.Errorf("a meaning-only answer is called matching:\n%s", text)
	}
	for _, want := range []string{"by meaning alone", "0.41", "may not be about it"} {
		if !strings.Contains(text, want) {
			t.Errorf("the answer does not say %q:\n%s", want, text)
		}
	}
	structured := result["structuredContent"].([]any)[0].(map[string]any)
	if structured["meaning_only"] != true || structured["similarity"] != 0.406 {
		t.Errorf("structured hit %v", structured)
	}

	s.SearchWith(&fixedSearch{hits: []database.SearchHit{{Note: words, Snippet: "kahve falı baktırdım"}}})
	result, _ = callTool(t, s, "search_notes", `{"query":"kahve falı"}`)
	if text := toolText(t, result); strings.Contains(text, "by meaning alone") {
		t.Errorf("a word match is called meaning-only:\n%s", text)
	}
}
