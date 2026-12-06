package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/forgeprint/evomem/core/recall"
	"github.com/forgeprint/evomem/shared/database"
)

// fakeEmbedder answers /v1/embeddings with [1, 0] for anything about a
// database that stopped, and [0, 1] for everything else.
func fakeEmbedder(t *testing.T) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Model string   `json:"model"`
			Input []string `json:"input"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		type item struct {
			Index     int       `json:"index"`
			Embedding []float32 `json:"embedding"`
		}
		data := make([]item, len(req.Input))
		for i, text := range req.Input {
			v := []float32{0, 1}
			if strings.Contains(text, "kilit") || strings.Contains(text, "froze") {
				v = []float32{1, 0}
			}
			data[i] = item{i, v}
		}
		json.NewEncoder(w).Encode(map[string]any{"data": data, "model": req.Model})
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func TestEmbedIsOffWithoutAModel(t *testing.T) {
	withStore(t)
	t.Setenv("EVOMEM_EMBEDDING_URL", "")
	got := exec(t, "", "embed")
	if !strings.Contains(got, "off") || !strings.Contains(got, "EVOMEM_EMBEDDING_URL") {
		t.Errorf("got %q", got)
	}
}

func TestEmbedThenSearchFindsByMeaning(t *testing.T) {
	withStore(t)
	t.Setenv("EVOMEM_EMBEDDING_URL", fakeEmbedder(t))
	exec(t, "", "add", "-project", "evomem", "veritabanı kilitlendi")
	exec(t, "", "add", "-project", "evomem", "kahve aldım")

	got := exec(t, "", "embed")
	if !strings.Contains(got, "2 embedded") || !strings.Contains(got, "2 of 2") {
		t.Fatalf("got %q", got)
	}

	out := exec(t, "", "search", "-query", "the database froze")
	var hits []struct {
		Note struct {
			Content string `json:"content"`
		} `json:"note"`
	}
	if err := json.Unmarshal([]byte(out), &hits); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if len(hits) == 0 || hits[0].Note.Content != "veritabanı kilitlendi" {
		t.Fatalf("hits %s", out)
	}
}

func TestDuplicatesListsIdenticalNotesWithoutAModel(t *testing.T) {
	withStore(t)
	t.Setenv("EVOMEM_EMBEDDING_URL", "")
	exec(t, "", "add", "-project", "evomem", "the tunnel has to be running")
	exec(t, "", "add", "-project", "evomem", "the tunnel has to be running")
	exec(t, "", "add", "-project", "pendra", "the tunnel has to be running")

	got := exec(t, "", "duplicates")
	if strings.Count(got, "\n  identical ") != 1 {
		t.Fatalf("want one identical pair, in evomem only:\n%s", got)
	}
	if !strings.Contains(got, "EVOMEM_EMBEDDING_URL") {
		t.Errorf("it does not say similar notes need a model:\n%s", got)
	}
	if !strings.Contains(got, "nothing was deleted") {
		t.Errorf("it does not say it changed nothing:\n%s", got)
	}
}

func TestDuplicatesFindsSimilarNotesWithAModel(t *testing.T) {
	withStore(t)
	t.Setenv("EVOMEM_EMBEDDING_URL", fakeEmbedder(t))
	exec(t, "", "add", "-project", "evomem", "veritabanı kilitlendi")
	exec(t, "", "add", "-project", "evomem", "the database froze")
	exec(t, "", "embed")

	got := exec(t, "", "duplicates", "-project", "evomem")
	if !strings.Contains(got, "1.00") || !strings.Contains(got, "veritabanı kilitlendi") {
		t.Fatalf("want the similar pair:\n%s", got)
	}
}

func TestTheSimilarityFloorIsReadFromTheEnvironment(t *testing.T) {
	db, err := database.OpenMemory()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	t.Setenv("EVOMEM_EMBEDDING_URL", "http://127.0.0.1:1")
	for _, c := range []struct {
		value string
		set   bool
		want  float64
		said  bool
	}{
		{set: false, want: recall.DefaultMinSimilarity},
		{value: "", set: true, want: recall.DefaultMinSimilarity},
		{value: "0.4", set: true, want: 0.4},
		{value: "0", set: true, want: 0},
		{value: "abc", set: true, want: recall.DefaultMinSimilarity, said: true},
		{value: "1", set: true, want: recall.DefaultMinSimilarity, said: true},
		{value: "-1.5", set: true, want: recall.DefaultMinSimilarity, said: true},
		{value: "NaN", set: true, want: recall.DefaultMinSimilarity, said: true},
	} {
		if c.set {
			t.Setenv("EVOMEM_EMBEDDING_MIN_SIMILARITY", c.value)
		} else {
			os.Unsetenv("EVOMEM_EMBEDDING_MIN_SIMILARITY")
		}
		var log strings.Builder
		s, _ := searcherFor(db, &log)
		if s.MinSimilarity != c.want {
			t.Errorf("%q: floor %v, want %v", c.value, s.MinSimilarity, c.want)
		}
		if said := strings.Contains(log.String(), "EVOMEM_EMBEDDING_MIN_SIMILARITY"); said != c.said {
			t.Errorf("%q: log %q", c.value, log.String())
		}
	}
}
