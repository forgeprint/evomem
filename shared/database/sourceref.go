package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/forgeprint/evomem/shared/models"
)

// MetaSourceRef is the metadata key a pulled note keeps its item's address
// under: the page a person would open, such as a Jira issue's browse link or
// a GitHub issue's html_url. A second pull finds the note by it (ADR-0047).
const MetaSourceRef = "source_ref"

// NoteBySourceRef finds the note a source made for the item at ref, within
// one source type and one project. ErrNotFound when there is none.
//
// It reads the key out of the metadata JSON with no index, so it is a scan;
// ADR-0047 accepts that for the size a personal store is.
func (d *DB) NoteBySourceRef(ctx context.Context, sourceType, projectID, ref string) (*models.Note, error) {
	if ref == "" {
		return nil, fmt.Errorf("%w: no source address", ErrNotFound)
	}
	extract := `json_extract(metadata, '$.` + MetaSourceRef + `')`
	if d.read.dialect == dialectPostgres {
		extract = `(metadata::jsonb ->> '` + MetaSourceRef + `')`
	}
	row := d.read.QueryRowContext(ctx, `SELECT `+noteColumns+` FROM notes
		WHERE source_type = ? AND project_id = ? AND `+extract+` = ?
		ORDER BY created_at, id LIMIT 1`, sourceType, projectID, ref)
	n, err := scanNote(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: nothing from %s at %s", ErrNotFound, sourceType, ref)
	}
	if err != nil {
		return nil, fmt.Errorf("database: finding %s: %w", ref, err)
	}
	return n, nil
}
