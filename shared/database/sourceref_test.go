package database

import (
	"context"
	"errors"
	"testing"

	"github.com/forgeprint/evomem/shared/models"
)

// A pulled item is found again by its address, within its source and its
// project only (ADR-0047).
func TestNoteBySourceRef(t *testing.T) {
	db := openTemp(t)
	ctx := context.Background()

	pulled := &models.Note{ProjectID: "evomem", Content: "#12: sync worker", SourceType: "github",
		Metadata: map[string]any{MetaSourceRef: "https://github.com/o/r/issues/12"}}
	otherProject := &models.Note{ProjectID: "pendra", Content: "#12: sync worker", SourceType: "github",
		Metadata: map[string]any{MetaSourceRef: "https://github.com/o/r/issues/12"}}
	otherSource := &models.Note{ProjectID: "evomem", Content: "EVO-12", SourceType: "jira",
		Metadata: map[string]any{MetaSourceRef: "https://github.com/o/r/issues/12"}}
	for _, n := range []*models.Note{pulled, otherProject, otherSource} {
		if err := db.Create(ctx, n); err != nil {
			t.Fatal(err)
		}
	}

	got, err := db.NoteBySourceRef(ctx, "github", "evomem", "https://github.com/o/r/issues/12")
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != pulled.ID {
		t.Errorf("found %s, want %s", got.ID, pulled.ID)
	}

	if _, err := db.NoteBySourceRef(ctx, "github", "evomem", "https://github.com/o/r/issues/13"); !errors.Is(err, ErrNotFound) {
		t.Errorf("an address nothing has: %v, want ErrNotFound", err)
	}
	if _, err := db.NoteBySourceRef(ctx, "github", "evomem", ""); !errors.Is(err, ErrNotFound) {
		t.Errorf("an empty address: %v, want ErrNotFound", err)
	}
}
