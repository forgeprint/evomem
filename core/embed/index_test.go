package embed

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/forgeprint/evomem/shared/database"
	"github.com/forgeprint/evomem/shared/models"
)

// fakeDocs makes [len(text), 1] for every text, and refuses any text listed
// in bad — as a vendor refuses one input and with it the whole request.
type fakeDocs struct {
	mu    sync.Mutex
	calls [][]string
	bad   map[string]bool
	down  error
}

func (f *fakeDocs) Model() string { return "m1" }

func (f *fakeDocs) Documents(_ context.Context, texts []string) ([][]float32, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, append([]string(nil), texts...))
	if f.down != nil {
		return nil, f.down
	}
	out := make([][]float32, len(texts))
	for i, t := range texts {
		if f.bad[t] {
			return nil, &StatusError{Status: 400, Body: "input refused"}
		}
		out[i] = []float32{float32(len([]rune(t))), 1}
	}
	return out, nil
}

func memStore(t *testing.T) *database.DB {
	t.Helper()
	db, err := database.OpenMemory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func write(t *testing.T, db *database.DB, content string) *models.Note {
	t.Helper()
	n := &models.Note{ProjectID: "evomem", Content: content, SourceType: models.SourceManual}
	if err := db.Create(context.Background(), n); err != nil {
		t.Fatal(err)
	}
	return n
}

func coverage(t *testing.T, db *database.DB) (int, int) {
	t.Helper()
	current, total, err := db.EmbeddingCoverage(context.Background(), "m1")
	if err != nil {
		t.Fatal(err)
	}
	return current, total
}

func TestASweepEmbedsEveryStaleNote(t *testing.T) {
	db := memStore(t)
	for _, c := range []string{"a", "bb", "ccc", "dddd", "eeeee"} {
		write(t, db, c)
	}
	docs := &fakeDocs{}

	r, err := Sweep(context.Background(), db, docs, 2)
	if err != nil {
		t.Fatal(err)
	}
	if r.Embedded != 5 {
		t.Fatalf("embedded %d, want 5", r.Embedded)
	}
	if current, total := coverage(t, db); current != 5 || total != 5 {
		t.Fatalf("coverage %d of %d", current, total)
	}
	// Nothing is stale, so a second sweep asks nothing.
	before := len(docs.calls)
	if _, err := Sweep(context.Background(), db, docs, 2); err != nil {
		t.Fatal(err)
	}
	if len(docs.calls) != before {
		t.Fatal("a sweep with nothing stale asked the model")
	}
}

func TestOneRefusedNoteDoesNotHoldBackTheRest(t *testing.T) {
	db := memStore(t)
	write(t, db, "fine")
	write(t, db, "refused")
	write(t, db, "also fine")
	docs := &fakeDocs{bad: map[string]bool{"refused": true}}

	r, err := Sweep(context.Background(), db, docs, 10)
	if err != nil {
		t.Fatal(err)
	}
	if r.Embedded != 2 || r.Failed != 1 {
		t.Fatalf("result %+v, want 2 embedded and 1 failed", r)
	}
}

func TestAModelThatIsDownIsAnError(t *testing.T) {
	db := memStore(t)
	write(t, db, "a")
	write(t, db, "b")
	docs := &fakeDocs{down: errors.New("connection refused")}

	_, err := Sweep(context.Background(), db, docs, 10)
	if err == nil || !strings.Contains(err.Error(), "connection refused") {
		t.Fatalf("err %v", err)
	}
	// Down is down: not one request per note to find that out.
	if len(docs.calls) != 1 {
		t.Fatalf("%d requests to a model that is down", len(docs.calls))
	}
}

func TestALongNoteIsCutBeforeItIsSent(t *testing.T) {
	db := memStore(t)
	write(t, db, strings.Repeat("ğ", maxInputRunes+100))
	docs := &fakeDocs{}

	if _, err := Sweep(context.Background(), db, docs, 10); err != nil {
		t.Fatal(err)
	}
	if got := len([]rune(docs.calls[0][0])); got != maxInputRunes {
		t.Fatalf("sent %d runes, want %d", got, maxInputRunes)
	}
}

func TestTheWorkerEmbedsWhatIsWrittenWhenNotified(t *testing.T) {
	db := memStore(t)
	docs := &fakeDocs{}
	var log bytes.Buffer
	w := NewWorker(db, docs, &syncWriter{w: &log})
	w.Interval = time.Hour // only a notification can wake it in time

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { w.Run(ctx); close(done) }()

	write(t, db, "written after the worker started")
	w.Notify()

	deadline := time.Now().Add(5 * time.Second)
	for {
		if current, _ := coverage(t, db); current == 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the note was not embedded after a notification")
		}
		time.Sleep(10 * time.Millisecond)
	}

	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the worker did not stop when its context ended")
	}
}

func TestNotifyNeverBlocks(t *testing.T) {
	w := NewWorker(nil, &fakeDocs{}, nil)
	for range 1000 {
		w.Notify() // nobody is running the worker
	}
}

type syncWriter struct {
	mu sync.Mutex
	w  *bytes.Buffer
}

func (s *syncWriter) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.w.Write(p)
}
