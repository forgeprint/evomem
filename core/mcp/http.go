package mcp

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

// The Streamable HTTP transport, both eras, with no session (ADR-0041).
//
// Verified against the specification on 2026-12-06:
// https://modelcontextprotocol.io/specification/2026-07-28/basic/transports/streamable-http.md
// https://modelcontextprotocol.io/specification/2025-11-25/basic/transports.md
//
// Authentication and Origin are the caller's: core/api wraps this handler in
// the same token check as every other route, and refuses an Origin it was not
// told about before that.

// codeHeaderMismatch is the 2026-07-28 code for a standard header that is
// missing or disagrees with the body.
const codeHeaderMismatch = -32020

// Request headers the transport defines.
const (
	headerProtocolVersion = "MCP-Protocol-Version"
	headerMethod          = "Mcp-Method"
	headerName            = "Mcp-Name"
)

// ServeHTTP answers one POST to the MCP endpoint.
//
// Every request is placed in an era by what it carries, never by what an
// earlier one did: there is no session here, so there is nothing to have
// remembered it in.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// No stream to open with GET, and no session to end with DELETE.
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "the MCP endpoint takes POST", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(io.LimitReader(r.Body, maxLineBytes+1))
	if err != nil || len(body) > maxLineBytes {
		writeHTTPError(w, http.StatusBadRequest, nil, errf(codeInvalidRequest, "the body could not be read whole"))
		return
	}

	// One request or notification per POST. A batch is an array, which
	// does not decode into one, and is refused with everything else that
	// is not a single JSON-RPC message.
	var req request
	if err := json.Unmarshal(body, &req); err != nil {
		writeHTTPError(w, http.StatusBadRequest, nil, errf(codeParse, "the body is not one JSON-RPC message"))
		return
	}
	if req.JSONRPC != "2.0" || req.Method == "" {
		writeHTTPError(w, http.StatusBadRequest, req.ID, errf(codeInvalidRequest, "not a JSON-RPC 2.0 request"))
		return
	}

	c := &call{ctx: r.Context()}
	if rpcErr := placeInEra(c, r.Header, req); rpcErr != nil {
		writeHTTPError(w, http.StatusBadRequest, req.ID, rpcErr)
		return
	}

	// A notification is acknowledged and nothing else. None of the ones
	// a client may send needs this server to act; a cancellation over
	// HTTP is the client hanging up, which the context already sees.
	if req.isNotification() {
		w.WriteHeader(http.StatusAccepted)
		return
	}

	result, era, rpcErr := s.dispatch(c, req)
	if rpcErr != nil {
		status := http.StatusOK
		switch {
		case rpcErr.Code == codeMethodNotFound:
			status = http.StatusNotFound
		case rpcErr.Code == codeUnsupportedProtocolVersion, rpcErr.malformed:
			status = http.StatusBadRequest
		}
		// Any other JSON-RPC error goes back as 200 with the error in
		// the body: neither revision names a status for it (ADR-0041,
		// ADR-0051).
		writeHTTPError(w, status, req.ID, rpcErr)
		return
	}
	writeHTTP(w, http.StatusOK, resultResponse(req.ID, result, era, s.info))
}

// placeInEra decides which revision one HTTP request belongs to, and checks
// that what its headers say agrees with its body.
func placeInEra(c *call, h http.Header, req request) *rpcError {
	version := h.Get(headerProtocolVersion)

	switch {
	case req.Method == "initialize":
		// A legacy client's opening, sent before it has a version to
		// put in a header.
		c.legacy = true
		return nil

	case version == Legacy:
		c.legacy = true
		return nil

	case version == Modern:
		return checkModernHeaders(h, req)

	case version == "":
		// A required header that is missing, which has its own code
		// (ADR-0051 §4). It names the versions spoken here all the same:
		// a client too old to know the header has only this to go on.
		return errf(codeHeaderMismatch, "%s is required; this server speaks %s",
			headerProtocolVersion, strings.Join(Supported, " and "))

	default:
		return &rpcError{
			Code:    codeUnsupportedProtocolVersion,
			Message: "Unsupported protocol version",
			Data:    map[string]any{"supported": Supported, "requested": version},
		}
	}
}

// checkModernHeaders holds a 2026-07-28 request to its headers: they exist so
// that something in front of the server can route on them without reading
// the body, and a server that let them disagree would make it wrong.
func checkModernHeaders(h http.Header, req request) *rpcError {
	if got := h.Get(headerMethod); got != req.Method {
		return errf(codeHeaderMismatch, "%s is %q but the body's method is %q", headerMethod, got, req.Method)
	}

	var p struct {
		Name string                     `json:"name"`
		Meta map[string]json.RawMessage `json:"_meta"`
	}
	if len(req.Params) > 0 {
		_ = json.Unmarshal(req.Params, &p)
	}

	var inMeta string
	if raw, ok := p.Meta[metaProtocolVersion]; ok {
		_ = json.Unmarshal(raw, &inMeta)
	}
	if inMeta != Modern {
		return errf(codeHeaderMismatch, "%s is %q but _meta.%s is %q",
			headerProtocolVersion, Modern, metaProtocolVersion, inMeta)
	}

	if req.Method == "tools/call" {
		name, err := decodeHeaderValue(h.Get(headerName))
		if err != nil || name != p.Name {
			return errf(codeHeaderMismatch, "%s does not match the tool being called, %q", headerName, p.Name)
		}
	}
	return nil
}

// decodeHeaderValue undoes the encoding a client must use for a value that
// is not plain ASCII: =?base64?{value}?=.
func decodeHeaderValue(v string) (string, error) {
	inner, ok := strings.CutPrefix(v, "=?base64?")
	if !ok {
		return v, nil
	}
	inner, ok = strings.CutSuffix(inner, "?=")
	if !ok {
		return v, nil
	}
	decoded, err := base64.StdEncoding.DecodeString(inner)
	if err != nil {
		return "", err
	}
	return string(decoded), nil
}

func writeHTTPError(w http.ResponseWriter, status int, id json.RawMessage, e *rpcError) {
	writeHTTP(w, status, errorResponse(id, e))
}

func writeHTTP(w http.ResponseWriter, status int, msg any) {
	data, err := json.Marshal(msg)
	if err != nil {
		http.Error(w, "could not encode the reply", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(data)
}
