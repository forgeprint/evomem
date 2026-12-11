package database

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/forgeprint/evomem/shared/models"
)

// Embedding is one note's vector, as one model made it from one version of
// the note (ADR-0043).
type Embedding struct {
	NoteID string

	// Model is the name the vector was asked for under. A vector is only
	// comparable with vectors from the same model, so a different name
	// makes it stale.
	Model string

	// NoteUpdatedAt is the note's updated_at when its content was read to
	// be embedded. A note edited since then no longer matches, and its
	// vector describes text that is not there any more.
	NoteUpdatedAt time.Time

	// Vector is stored as a unit vector, so that cosine similarity is a
	// dot product.
	Vector []float32
}

// PutEmbedding stores a note's vector, replacing whatever it had.
//
// It reports false, and stores nothing, when the note is gone or has been
// edited since NoteUpdatedAt. Both happen in ordinary use — a worker reads a
// note, somebody edits or deletes it, the model answers — and neither is an
// error: the edited note is stale again and the sweep finds it.
//
// The check is in the statement rather than read first and written after, so
// there is no moment between the two in which the note can change.
func (d *DB) PutEmbedding(ctx context.Context, e Embedding) (bool, error) {
	id, err := models.NormalizeULID(e.NoteID)
	if err != nil {
		return false, err
	}
	if e.Model == "" {
		return false, errors.New("database: an embedding needs the model that made it")
	}
	unit, err := normalise(e.Vector)
	if err != nil {
		return false, err
	}

	// WHERE on the SELECT is also what SQLite needs to read ON CONFLICT
	// here as the upsert clause rather than as part of a join.
	res, err := d.write.ExecContext(ctx, `
		INSERT INTO note_embeddings(note_id, model, note_updated_at, dims, vector, embedded_at)
		SELECT id, ?, updated_at, ?, ?, ? FROM notes WHERE id = ? AND updated_at = ?
		ON CONFLICT(note_id) DO UPDATE SET
			model = excluded.model,
			note_updated_at = excluded.note_updated_at,
			dims = excluded.dims,
			vector = excluded.vector,
			embedded_at = excluded.embedded_at`,
		e.Model, len(unit), encodeVector(unit), formatTime(time.Now()),
		id, formatTime(e.NoteUpdatedAt))
	if err != nil {
		return false, fmt.Errorf("database: storing the embedding of %s: %w", id, err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("database: storing the embedding of %s: %w", id, err)
	}
	return affected > 0, nil
}

// EmbeddingScope narrows Embeddings the way SearchQuery narrows a search, so
// that the two halves of a hybrid search look at the same notes.
type EmbeddingScope struct {
	ProjectID  string
	SourceType models.SourceType
}

// Embeddings returns the current vectors from one model, within scope. An
// empty scope is every note.
//
// Current means made by this model from what the note says now. A stale
// vector is left out rather than offered: ranking a note by what it used to
// say is worse than finding it by its words alone.
func (d *DB) Embeddings(ctx context.Context, model string, scope EmbeddingScope) ([]Embedding, error) {
	query := `SELECT e.note_id, e.model, e.note_updated_at, e.vector
		FROM note_embeddings e
		JOIN notes n ON n.id = e.note_id AND n.updated_at = e.note_updated_at
		WHERE e.model = ?`
	args := []any{model}
	if scope.ProjectID != "" {
		query += ` AND n.project_id = ?`
		args = append(args, scope.ProjectID)
	}
	if scope.SourceType != "" {
		query += ` AND n.source_type = ?`
		args = append(args, string(scope.SourceType))
	}

	rows, err := d.read.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("database: reading embeddings: %w", err)
	}
	defer rows.Close()

	var out []Embedding
	for rows.Next() {
		var (
			e       Embedding
			updated string
			blob    []byte
		)
		if err := rows.Scan(&e.NoteID, &e.Model, &updated, &blob); err != nil {
			return nil, fmt.Errorf("database: reading embeddings: %w", err)
		}
		if e.NoteUpdatedAt, err = parseTime(updated); err != nil {
			return nil, fmt.Errorf("database: reading embeddings: %w", err)
		}
		if e.Vector, err = decodeVector(blob); err != nil {
			return nil, fmt.Errorf("database: reading the embedding of %s: %w", e.NoteID, err)
		}
		out = append(out, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("database: reading embeddings: %w", err)
	}
	return out, nil
}

// StaleForEmbedding returns notes that have no current vector from model:
// none at all, one from another model, or one made before the note was last
// changed. Most recently changed first, so a note somebody just wrote is
// searchable by meaning before an old one that never was.
func (d *DB) StaleForEmbedding(ctx context.Context, model string, limit int) ([]*models.Note, error) {
	rows, err := d.read.QueryContext(ctx, `SELECT `+prefixed(noteColumns, "n")+`
		FROM notes n
		LEFT JOIN note_embeddings e
			ON e.note_id = n.id AND e.model = ? AND e.note_updated_at = n.updated_at
		WHERE e.note_id IS NULL
		ORDER BY n.updated_at DESC, n.id DESC
		LIMIT ?`, model, clampLimit(limit))
	if err != nil {
		return nil, fmt.Errorf("database: listing notes to embed: %w", err)
	}
	defer rows.Close()

	var out []*models.Note
	for rows.Next() {
		n, err := scanNote(rows)
		if err != nil {
			return nil, fmt.Errorf("database: listing notes to embed: %w", err)
		}
		out = append(out, n)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("database: listing notes to embed: %w", err)
	}
	return out, nil
}

// EmbeddingCoverage is how many notes have a current vector from model, out
// of how many there are, for a status line.
func (d *DB) EmbeddingCoverage(ctx context.Context, model string) (current, total int, err error) {
	err = d.read.QueryRowContext(ctx, `SELECT
		(SELECT COUNT(*) FROM note_embeddings e
			JOIN notes n ON n.id = e.note_id AND n.updated_at = e.note_updated_at
			WHERE e.model = ?),
		(SELECT COUNT(*) FROM notes)`, model).Scan(&current, &total)
	if err != nil {
		return 0, 0, fmt.Errorf("database: counting embeddings: %w", err)
	}
	return current, total, nil
}

// normalise scales v to unit length. A zero vector has no direction, so it
// cannot be compared with anything and is refused rather than stored.
func normalise(v []float32) ([]float32, error) {
	if len(v) == 0 {
		return nil, errors.New("database: an empty vector")
	}
	var sum float64
	for _, x := range v {
		if math.IsNaN(float64(x)) || math.IsInf(float64(x), 0) {
			return nil, errors.New("database: a vector with a value that is not a number")
		}
		sum += float64(x) * float64(x)
	}
	if sum == 0 {
		return nil, errors.New("database: a zero vector has no direction")
	}
	norm := math.Sqrt(sum)
	out := make([]float32, len(v))
	for i, x := range v {
		out[i] = float32(float64(x) / norm)
	}
	return out, nil
}

// encodeVector writes little-endian float32s: the same bytes on every
// platform and in both databases, which is what lets the column be a plain
// BLOB or BYTEA instead of an extension's type.
func encodeVector(v []float32) []byte {
	b := make([]byte, 4*len(v))
	for i, x := range v {
		binary.LittleEndian.PutUint32(b[4*i:], math.Float32bits(x))
	}
	return b
}

func decodeVector(b []byte) ([]float32, error) {
	if len(b)%4 != 0 {
		return nil, fmt.Errorf("a vector of %d bytes is not float32s", len(b))
	}
	v := make([]float32, len(b)/4)
	for i := range v {
		v[i] = math.Float32frombits(binary.LittleEndian.Uint32(b[4*i:]))
	}
	return v, nil
}
