package embed

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// fakeServer answers /v1/embeddings the way the OpenAI document describes:
// data[].{index, embedding}. Each vector is [index-of-text, len(text)] so a
// test can tell which text a vector belongs to. reverse sends data in the
// opposite order, which the spec allows: the index is what matches them.
type fakeServer struct {
	mu       sync.Mutex
	requests []map[string]any
	headers  []http.Header
	reverse  bool
	status   int
	body     string
}

func (f *fakeServer) handler(t *testing.T) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/embeddings" {
			t.Errorf("%s %s, want POST /v1/embeddings", r.Method, r.URL.Path)
		}
		raw, _ := io.ReadAll(r.Body)
		var req map[string]any
		if err := json.Unmarshal(raw, &req); err != nil {
			t.Errorf("request is not JSON: %s", raw)
		}
		f.mu.Lock()
		f.requests = append(f.requests, req)
		f.headers = append(f.headers, r.Header.Clone())
		status, body, reverse := f.status, f.body, f.reverse
		f.mu.Unlock()

		if status != 0 {
			w.WriteHeader(status)
			io.WriteString(w, body)
			return
		}
		inputs, _ := req["input"].([]any)
		type item struct {
			Object    string    `json:"object"`
			Index     int       `json:"index"`
			Embedding []float32 `json:"embedding"`
		}
		data := make([]item, len(inputs))
		for i, in := range inputs {
			text, _ := in.(string)
			data[i] = item{"embedding", i, []float32{float32(i + 1), float32(len(text))}}
		}
		if reverse {
			for i, j := 0, len(data)-1; i < j; i, j = i+1, j-1 {
				data[i], data[j] = data[j], data[i]
			}
		}
		json.NewEncoder(w).Encode(map[string]any{
			"object": "list", "data": data, "model": req["model"],
			"usage": map[string]int{"prompt_tokens": 1, "total_tokens": 1},
		})
	})
}

func start(t *testing.T, f *fakeServer, cfg Config) *Client {
	t.Helper()
	srv := httptest.NewServer(f.handler(t))
	t.Cleanup(srv.Close)
	cfg.BaseURL = srv.URL
	c, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestNoURLMeansOff(t *testing.T) {
	_, err := New(Config{})
	if !errors.Is(err, ErrNotConfigured) {
		t.Fatalf("err %v, want ErrNotConfigured", err)
	}
}

func TestDocumentsSendsOnlyModelAndInput(t *testing.T) {
	f := &fakeServer{}
	c := start(t, f, Config{Model: "m1"})

	vecs, err := c.Documents(context.Background(), []string{"a", "bb"})
	if err != nil {
		t.Fatal(err)
	}
	if len(vecs) != 2 || vecs[0][1] != 1 || vecs[1][1] != 2 {
		t.Fatalf("vectors %v", vecs)
	}

	req := f.requests[0]
	// OpenAI's request schema is additionalProperties: false, so anything
	// beyond these two would be refused there.
	if len(req) != 2 || req["model"] != "m1" {
		t.Fatalf("request %v, want only model and input", req)
	}
	// A document carries no prefix.
	if in := req["input"].([]any); in[0] != "a" || in[1] != "bb" {
		t.Fatalf("input %v", in)
	}
	if got := f.headers[0].Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type %q", got)
	}
	if got := f.headers[0].Get("Authorization"); got != "" {
		t.Errorf("Authorization %q sent with no token", got)
	}
}

func TestTheIndexMatchesAVectorToItsText(t *testing.T) {
	f := &fakeServer{reverse: true}
	c := start(t, f, Config{Model: "m1"})

	vecs, err := c.Documents(context.Background(), []string{"a", "bb", "ccc"})
	if err != nil {
		t.Fatal(err)
	}
	for i, v := range vecs {
		if int(v[1]) != i+1 {
			t.Fatalf("vector %d belongs to text of length %v", i, v[1])
		}
	}
}

func TestAQueryCarriesThePrefix(t *testing.T) {
	f := &fakeServer{}
	c := start(t, f, Config{Model: "m1", QueryPrefix: "query: "})

	if _, err := c.Query(context.Background(), "kilit"); err != nil {
		t.Fatal(err)
	}
	if in := f.requests[0]["input"].([]any); in[0] != "query: kilit" {
		t.Fatalf("input %v, want the prefix", in)
	}
}

func TestATokenIsSentAsBearer(t *testing.T) {
	f := &fakeServer{}
	c := start(t, f, Config{Model: "m1", Token: "sk-test"})
	if _, err := c.Query(context.Background(), "x"); err != nil {
		t.Fatal(err)
	}
	if got := f.headers[0].Get("Authorization"); got != "Bearer sk-test" {
		t.Fatalf("Authorization %q", got)
	}
}

func TestManyTextsGoInBatches(t *testing.T) {
	f := &fakeServer{}
	c := start(t, f, Config{Model: "m1", Batch: 2})

	texts := []string{"a", "bb", "ccc", "dddd", "eeeee"}
	vecs, err := c.Documents(context.Background(), texts)
	if err != nil {
		t.Fatal(err)
	}
	if len(f.requests) != 3 {
		t.Fatalf("%d requests, want 3", len(f.requests))
	}
	for i, v := range vecs {
		if int(v[1]) != len(texts[i]) {
			t.Fatalf("vector %d is for a text of length %v", i, v[1])
		}
	}
}

func TestAnErrorSaysWhatTheServerSaid(t *testing.T) {
	f := &fakeServer{status: http.StatusNotFound, body: `{"error":"model 'm1' not found"}`}
	c := start(t, f, Config{Model: "m1"})

	_, err := c.Query(context.Background(), "x")
	if err == nil || !strings.Contains(err.Error(), "404") || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("err %v, want the status and the body", err)
	}
}

func TestAnAnswerThatDoesNotAddUpIsRefused(t *testing.T) {
	for _, body := range []string{
		`{"data":[]}`,
		`{"data":[{"index":0,"embedding":[1]},{"index":0,"embedding":[1]}]}`,
		`{"data":[{"index":5,"embedding":[1]},{"index":1,"embedding":[1]}]}`,
		`{"data":[{"index":0,"embedding":[]},{"index":1,"embedding":[1]}]}`,
		`{"data":[{"index":0,"embedding":[1,2]},{"index":1,"embedding":[1]}]}`,
		`not json`,
	} {
		f := &fakeServer{status: http.StatusOK, body: body}
		c := start(t, f, Config{Model: "m1"})
		if _, err := c.Documents(context.Background(), []string{"a", "b"}); err == nil {
			t.Errorf("%s was accepted", body)
		}
	}
}

func TestNothingToEmbedSendsNothing(t *testing.T) {
	f := &fakeServer{}
	c := start(t, f, Config{Model: "m1"})
	vecs, err := c.Documents(context.Background(), nil)
	if err != nil || len(vecs) != 0 || len(f.requests) != 0 {
		t.Fatalf("vecs %v err %v requests %d", vecs, err, len(f.requests))
	}
}

func TestDefaults(t *testing.T) {
	c, err := New(Config{BaseURL: "http://x/"})
	if err != nil {
		t.Fatal(err)
	}
	if c.Model() != DefaultModel {
		t.Errorf("model %q", c.Model())
	}
	if c.endpoint != "http://x/v1/embeddings" {
		t.Errorf("endpoint %q: a trailing slash doubled", c.endpoint)
	}
}

func TestOnlyABadRequestIsARefusedInput(t *testing.T) {
	for status, want := range map[int]bool{400: true, 413: true, 422: true, 404: false, 429: false, 500: false} {
		f := &fakeServer{status: status, body: "no"}
		c := start(t, f, Config{Model: "m1"})
		_, err := c.Query(context.Background(), "x")
		if got := refusedInput(err); got != want {
			t.Errorf("%d: refusedInput %v, want %v", status, got, want)
		}
	}
	if refusedInput(errors.New("connection refused")) {
		t.Error("a network error read as a refused input")
	}
}
