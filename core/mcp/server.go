package mcp

import (
	"context"
	"encoding/json"

	"github.com/forgeprint/evomem/shared/database"
)

// Server answers one stdio connection over a store.
type Server struct {
	db   *database.DB
	info Implementation

	// search answers search_notes. The store's own full-text search
	// unless SearchWith gave it one that also ranks by meaning
	// (ADR-0043).
	search Searcher

	// ctx is what stdio requests run on. That transport, as this server
	// implements it, has no request scope, so the process's context is the
	// only one there is. HTTP requests bring their own (ADR-0041).
	ctx context.Context

	// legacy records that this stdio process has been opened with an
	// initialize handshake. It is the one piece of connection state the
	// server keeps, and only the legacy era over stdio is entitled to it:
	// the modern protocol forbids inferring anything from a previous
	// request, and HTTP has no session to infer it from.
	legacy bool
}

// call is what one request carries through the server, so that nothing
// about one request is kept where a concurrent one could overwrite it.
type call struct {
	// ctx bounds every query the request's tools run. Over HTTP it ends
	// when the client hangs up, which the specification treats as
	// cancelling the request.
	ctx context.Context

	// legacy means the request may omit _meta: it belongs to the legacy
	// era, by a handshake over stdio or by its header over HTTP.
	legacy bool

	// client is how the sender named itself, used as a label on a
	// proposal. A client says what it likes; nothing is decided by it.
	client string
}

// New returns a server over a store.
func New(ctx context.Context, db *database.DB, version string) *Server {
	if ctx == nil {
		ctx = context.Background()
	}
	return &Server{
		db:     db,
		info:   Implementation{Name: "evomem", Version: version},
		ctx:    ctx,
		search: db,
	}
}

// Searcher is what search_notes asks. *database.DB is one; recall.Searcher,
// which adds ranking by meaning, is the other.
type Searcher interface {
	Search(ctx context.Context, q database.SearchQuery) ([]database.SearchHit, error)
}

// SearchWith makes search_notes ask s instead of the store. Called once,
// before the server answers anything.
func (s *Server) SearchWith(search Searcher) {
	if search != nil {
		s.search = search
	}
}

// dispatch routes one request and returns the result together with the era it
// was answered in.
func (s *Server) dispatch(c *call, req request) (map[string]any, string, *rpcError) {
	// An initialize request is how a legacy client opens. Whether that
	// opening is remembered is the transport's business.
	if req.Method == "initialize" {
		result, err := s.initialize(req.Params)
		return result, Legacy, err
	}

	era, err := s.era(c, req.Params)
	if err != nil {
		return nil, "", err
	}

	switch req.Method {
	case "server/discover":
		return s.discover(), era, nil
	case "tools/list":
		return s.listTools(), era, nil
	case "tools/call":
		result, err := s.callTool(c, req.Params)
		return result, era, err
	case "ping":
		// Removed in 2026-07-28, required before it (ADR-0051).
		if era == Legacy {
			return map[string]any{}, era, nil
		}
	}
	return nil, "", errf(codeMethodNotFound, "unknown method %q", req.Method)
}

// era decides which revision a request is speaking, and rejects it when the
// answer is neither.
func (s *Server) era(c *call, raw json.RawMessage) (string, *rpcError) {
	var p params
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &p); err != nil {
			return "", errf(codeInvalidParams, "params is not an object")
		}
	}

	version := ""
	if v, ok := p.Meta[metaProtocolVersion]; ok {
		_ = json.Unmarshal(v, &version)
	}

	if version == "" {
		// No per-request version. Only a client that has already shaken
		// hands is entitled to that.
		if c.legacy {
			return Legacy, nil
		}
		err := errf(codeInvalidParams,
			"_meta.%s is required; a legacy client must send initialize first", metaProtocolVersion)
		err.malformed = true
		return "", err
	}

	if version != Modern && version != Legacy {
		// The specification's own shape for this, so a modern client
		// knows to retry rather than to fall back to initialize.
		return "", &rpcError{
			Code:    codeUnsupportedProtocolVersion,
			Message: "Unsupported protocol version",
			Data:    map[string]any{"supported": Supported, "requested": version},
		}
	}

	// clientCapabilities is required on every modern request. A server
	// must not assume a capability the client has not declared, so an
	// absent field is malformed rather than an empty set.
	if _, ok := p.Meta[metaClientCapabilities]; !ok {
		err := errf(codeInvalidParams, "_meta.%s is required", metaClientCapabilities)
		err.malformed = true
		return "", err
	}
	return Modern, nil
}

// discover is how a modern client learns what this server speaks without
// committing to a version. The specification requires every server to
// implement it, and to say how long the answer may be cached: it is the same
// for every caller, so it is as public as the tool list and expires with it.
func (s *Server) discover() map[string]any {
	return map[string]any{
		"supportedVersions": Supported,
		"serverInfo":        s.info,
		"capabilities":      s.capabilities(),
		"instructions":      instructions,
		"cacheScope":        "public",
		"ttlMs":             toolCacheTTLMillis,
	}
}

// capabilities says what this server offers. Tools and nothing else: no
// resources, no prompts, no sampling.
//
// listChanged is false because the tool set is fixed at build time. Saying
// otherwise would promise notifications that never come.
func (s *Server) capabilities() map[string]any {
	return map[string]any{"tools": map[string]any{"listChanged": false}}
}

type initializeParams struct {
	ProtocolVersion string `json:"protocolVersion"`
}

// initialize answers a legacy client.
//
// The version echoed back is the client's when this server speaks it, and the
// newest legacy revision otherwise; a legacy client has no way to fall
// forward, so the reply has to be something it can work with or an error it
// can show a person.
func (s *Server) initialize(raw json.RawMessage) (map[string]any, *rpcError) {
	var p initializeParams
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &p)
	}

	version := Legacy
	if p.ProtocolVersion == Legacy {
		version = p.ProtocolVersion
	}
	return map[string]any{
		"protocolVersion": version,
		"capabilities":    s.capabilities(),
		"serverInfo":      s.info,
		"instructions":    instructions,
	}, nil
}
