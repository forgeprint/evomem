// Package embed turns text into vectors by asking a model over HTTP
// (ADR-0043).
//
// Evomem is the client here. With no URL configured the feature is off:
// search is full text alone and no note text goes anywhere.
package embed

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	// DefaultModel is the model the compose file runs (ADR-0043 §1):
	// Turkish is in its model card's language list, it has an 8K context,
	// and it is Apache-2.0.
	DefaultModel = "snowflake-arctic-embed2:568m"

	// DefaultQueryPrefix is what DefaultModel's card says a query carries
	// and a document does not: `query: `, lower case, one trailing space.
	// Read from config_sentence_transformers.json on Hugging Face,
	// 2026-12-06. It belongs to the model, so changing the model without
	// changing this lowers quality with no error.
	DefaultQueryPrefix = "query: "

	// DefaultBatch is how many texts go in one request. OpenAI's limit is
	// 2048 inputs; a small batch keeps one slow request from holding a
	// whole sweep and keeps a CPU-bound local model responsive.
	DefaultBatch = 32

	// DefaultTimeout bounds one request.
	DefaultTimeout = 2 * time.Minute

	// maxResponse bounds what is read back: 32 texts of 4096 numbers as
	// JSON is a few megabytes, and an answer far beyond that is not one.
	maxResponse = 64 << 20
)

// ErrNotConfigured is what New returns with no URL. It is the feature being
// off, not a failure.
var ErrNotConfigured = errors.New("embed: no model configured")

// Config is how a model is reached.
type Config struct {
	// BaseURL of an OpenAI-compatible server, without the path. Empty
	// means off.
	BaseURL string

	// Token for the Authorization header, when the server wants one. A
	// local one does not.
	Token string

	// Model names the model in the request. DefaultModel when empty.
	Model string

	// QueryPrefix is put in front of a query, never a document. The
	// caller decides whether DefaultQueryPrefix applies: an empty value
	// here means no prefix.
	QueryPrefix string

	// Batch is how many texts go in one request. DefaultBatch when zero.
	Batch int

	// Timeout bounds one request. DefaultTimeout when zero.
	Timeout time.Duration
}

// Client asks one model for vectors.
//
// The wire format is from OpenAI's own OpenAPI document
// (openai/openai-openapi, openapi.yaml, info.version 2.3.0, read 2026-12-06):
// POST /v1/embeddings with `model` and `input`, which may be an array of
// strings; the reply's `data[]` holds `{index, embedding}`. The request
// schema is additionalProperties: false, so nothing else is sent. Ollama
// documents the same endpoint with the same two fields
// (docs.ollama.com/api/openai-compatibility, read the same day).
type Client struct {
	cfg      Config
	endpoint string
	client   *http.Client
}

// New returns a client, or ErrNotConfigured when there is no URL.
func New(cfg Config) (*Client, error) {
	base := strings.TrimSpace(cfg.BaseURL)
	if base == "" {
		return nil, ErrNotConfigured
	}
	if cfg.Model == "" {
		cfg.Model = DefaultModel
	}
	if cfg.Batch <= 0 {
		cfg.Batch = DefaultBatch
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = DefaultTimeout
	}
	return &Client{
		cfg:      cfg,
		endpoint: strings.TrimRight(base, "/") + "/v1/embeddings",
		client:   &http.Client{Timeout: cfg.Timeout},
	}, nil
}

// Model is the name vectors are stored under. Two vectors are comparable
// only if this is the same for both.
func (c *Client) Model() string { return c.cfg.Model }

// Documents embeds note text, in order: the vector at i is for texts[i].
func (c *Client) Documents(ctx context.Context, texts []string) ([][]float32, error) {
	out := make([][]float32, 0, len(texts))
	for start := 0; start < len(texts); start += c.cfg.Batch {
		end := min(start+c.cfg.Batch, len(texts))
		vecs, err := c.post(ctx, texts[start:end])
		if err != nil {
			return nil, err
		}
		if len(out) > 0 && len(vecs[0]) != len(out[0]) {
			return nil, fmt.Errorf("embed: the model answered %d numbers, then %d", len(out[0]), len(vecs[0]))
		}
		out = append(out, vecs...)
	}
	return out, nil
}

// Query embeds what somebody searched for, with the query prefix.
func (c *Client) Query(ctx context.Context, text string) ([]float32, error) {
	vecs, err := c.post(ctx, []string{c.cfg.QueryPrefix + text})
	if err != nil {
		return nil, err
	}
	return vecs[0], nil
}

type request struct {
	Model string   `json:"model"`
	Input []string `json:"input"`
}

type response struct {
	Data []struct {
		Index     *int      `json:"index"`
		Embedding []float32 `json:"embedding"`
	} `json:"data"`
}

func (c *Client) post(ctx context.Context, texts []string) ([][]float32, error) {
	body, err := json.Marshal(request{Model: c.cfg.Model, Input: texts})
	if err != nil {
		return nil, fmt.Errorf("embed: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("embed: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if c.cfg.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.cfg.Token)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("embed: %w", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxResponse))
	if err != nil {
		return nil, fmt.Errorf("embed: reading the answer: %w", err)
	}
	if resp.StatusCode/100 != 2 {
		return nil, &StatusError{URL: c.endpoint, Status: resp.StatusCode, Body: brief(raw)}
	}

	var parsed response
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, fmt.Errorf("embed: the answer is not JSON: %w", err)
	}
	return place(parsed, len(texts))
}

// place puts each vector where its index says. The spec does not promise the
// order of data[], so the index is what matches a vector to its text, and an
// answer that does not account for every text exactly once is refused rather
// than guessed at.
func place(r response, n int) ([][]float32, error) {
	if len(r.Data) != n {
		return nil, fmt.Errorf("embed: %d vectors for %d texts", len(r.Data), n)
	}
	out := make([][]float32, n)
	for _, d := range r.Data {
		if d.Index == nil || *d.Index < 0 || *d.Index >= n {
			return nil, errors.New("embed: a vector with no index or one out of range")
		}
		if out[*d.Index] != nil {
			return nil, fmt.Errorf("embed: two vectors for text %d", *d.Index)
		}
		if len(d.Embedding) == 0 {
			return nil, fmt.Errorf("embed: an empty vector for text %d", *d.Index)
		}
		out[*d.Index] = d.Embedding
	}
	for i := 1; i < n; i++ {
		if len(out[i]) != len(out[0]) {
			return nil, fmt.Errorf("embed: vectors of %d and %d numbers in one answer", len(out[0]), len(out[i]))
		}
	}
	return out, nil
}

// StatusError is an answer that was not a success.
type StatusError struct {
	URL    string
	Status int
	Body   string
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("embed: %s answered %d: %s", e.URL, e.Status, e.Body)
}

// refusedInput reports whether err is the model refusing what it was sent,
// as opposed to not being there to ask. Only these say something about the
// input: 400 a bad request, 413 too large, 422 unprocessable. A 404 is a
// model that has not been pulled, and a 429 or a 5xx is the server.
func refusedInput(err error) bool {
	var s *StatusError
	if !errors.As(err, &s) {
		return false
	}
	switch s.Status {
	case 400, 413, 422:
		return true
	}
	return false
}

func brief(b []byte) string {
	s := strings.TrimSpace(string(b))
	if len(s) > 300 {
		s = s[:300] + "…"
	}
	return s
}
