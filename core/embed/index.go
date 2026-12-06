package embed

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/forgeprint/evomem/shared/database"
	"github.com/forgeprint/evomem/shared/models"
)

// maxInputRunes caps what is sent for one note. OpenAI refuses an input over
// 8192 tokens outright, where Ollama truncates by default. 8000 runes stays
// under that limit for Turkish and English text with room to spare, and
// notes are rarely that long.
const maxInputRunes = 8000

// DefaultInterval is how often the worker looks for stale notes when nothing
// has woken it: a note written by another process — `evomem add`, a second
// server on the same store — is found within this long.
const DefaultInterval = time.Minute

// Store is the part of the database indexing needs.
type Store interface {
	StaleForEmbedding(ctx context.Context, model string, limit int) ([]*models.Note, error)
	PutEmbedding(ctx context.Context, e database.Embedding) (bool, error)
}

// Documents is the part of Client indexing needs.
type Documents interface {
	Model() string
	Documents(ctx context.Context, texts []string) ([][]float32, error)
}

// Result says what a sweep did.
type Result struct {
	// Embedded notes now have a current vector.
	Embedded int

	// Changed notes were edited or deleted while their vector was being
	// made. Not stored; an edited one is stale again and the next sweep
	// takes it.
	Changed int

	// Failed notes were refused by the model one at a time. They are
	// tried again on every sweep.
	Failed int
}

// Sweep embeds every stale note, batch at a time, until none is left or the
// model stops answering.
func Sweep(ctx context.Context, store Store, docs Documents, batch int) (Result, error) {
	if batch <= 0 {
		batch = DefaultBatch
	}
	var total Result
	// A note the model refuses stays stale, so it comes back first in the
	// next batch. Remembering it for the length of this sweep is what
	// keeps one refused note from being asked about for ever.
	refused := map[string]bool{}
	for {
		if err := ctx.Err(); err != nil {
			return total, err
		}
		notes, err := store.StaleForEmbedding(ctx, docs.Model(), batch+len(refused))
		if err != nil {
			return total, err
		}
		var todo []*models.Note
		for _, n := range notes {
			if !refused[n.ID] {
				todo = append(todo, n)
			}
		}
		if len(todo) == 0 {
			return total, nil
		}
		if len(todo) > batch {
			todo = todo[:batch]
		}

		r, err := embedBatch(ctx, store, docs, todo, refused)
		total.Embedded += r.Embedded
		total.Changed += r.Changed
		total.Failed += r.Failed
		if err != nil {
			return total, err
		}
	}
}

// embedBatch asks for one batch at once. If the model refuses what it was
// sent, the notes are asked about one at a time, so that one input a vendor
// will not take does not hold back the others. Any other failure is the model
// not being there, and is returned without asking again.
func embedBatch(ctx context.Context, store Store, docs Documents, notes []*models.Note, refused map[string]bool) (Result, error) {
	var r Result
	texts := make([]string, len(notes))
	for i, n := range notes {
		texts[i] = cut(n.Content)
	}

	vectors, err := docs.Documents(ctx, texts)
	if err != nil {
		if !refusedInput(err) {
			return r, err
		}
		for _, n := range notes {
			one, err := docs.Documents(ctx, []string{cut(n.Content)})
			if refusedInput(err) {
				refused[n.ID] = true
				r.Failed++
				continue
			}
			if err != nil {
				return r, err
			}
			if err := store1(ctx, store, docs.Model(), n, one[0], &r); err != nil {
				return r, err
			}
		}
		return r, nil
	}

	for i, n := range notes {
		if err := store1(ctx, store, docs.Model(), n, vectors[i], &r); err != nil {
			return r, err
		}
	}
	return r, nil
}

func store1(ctx context.Context, store Store, model string, n *models.Note, v []float32, r *Result) error {
	stored, err := store.PutEmbedding(ctx, database.Embedding{
		NoteID: n.ID, Model: model, NoteUpdatedAt: n.UpdatedAt, Vector: v,
	})
	if err != nil {
		return err
	}
	if stored {
		r.Embedded++
	} else {
		r.Changed++
	}
	return nil
}

func cut(s string) string {
	runes := []rune(s)
	if len(runes) <= maxInputRunes {
		return s
	}
	return string(runes[:maxInputRunes])
}

// Worker keeps vectors current in the background (ADR-0043 §4). It sweeps
// when it starts, when it is notified, and every Interval.
type Worker struct {
	store Store
	docs  Documents
	log   io.Writer
	wake  chan struct{}

	// Interval between sweeps nobody asked for. DefaultInterval if zero.
	Interval time.Duration

	// Batch is how many notes one request carries. DefaultBatch if zero.
	Batch int
}

// NewWorker returns a worker that has not started.
func NewWorker(store Store, docs Documents, log io.Writer) *Worker {
	if log == nil {
		log = io.Discard
	}
	return &Worker{store: store, docs: docs, log: log, wake: make(chan struct{}, 1)}
}

// Notify asks for a sweep soon. It never blocks: a sweep already pending
// covers this one too, because a sweep takes whatever is stale when it runs.
func (w *Worker) Notify() {
	select {
	case w.wake <- struct{}{}:
	default:
	}
}

// Run sweeps until ctx ends. After a failure it waits for the next interval
// rather than the next notification, so a model that is down is not asked
// again on every write.
func (w *Worker) Run(ctx context.Context) {
	interval := w.Interval
	if interval <= 0 {
		interval = DefaultInterval
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	var failedAt time.Time
	sweep := func() {
		r, err := Sweep(ctx, w.store, w.docs, w.Batch)
		if r.Embedded > 0 || r.Failed > 0 {
			fmt.Fprintf(w.log, "embed: %d embedded, %d refused by the model\n", r.Embedded, r.Failed)
		}
		if err != nil && ctx.Err() == nil {
			fmt.Fprintf(w.log, "embed: %v; trying again in %s\n", err, interval)
			failedAt = time.Now()
			return
		}
		failedAt = time.Time{}
	}

	sweep()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			sweep()
		case <-w.wake:
			if !failedAt.IsZero() && time.Since(failedAt) < interval {
				continue
			}
			sweep()
		}
	}
}
