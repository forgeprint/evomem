package mcp

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/forgeprint/evomem/shared/database"
	"github.com/forgeprint/evomem/shared/models"
)

// post sends one body to the server's HTTP side with the given headers.
func post(t *testing.T, s *Server, body string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	return postCtx(t, s, context.Background(), body, headers)
}

func postCtx(t *testing.T, s *Server, ctx context.Context, body string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(body)).WithContext(ctx)
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Accept", "application/json, text/event-stream")
	for k, v := range headers {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	return w
}

// modernHeaders are what a 2026-07-28 client sends with a request.
func modernHeaders(method string) map[string]string {
	return map[string]string{"MCP-Protocol-Version": Modern, "Mcp-Method": method}
}

func modernBody(id int, method, extra string) string {
	params := "{" + modernMeta
	if extra != "" {
		params += "," + extra
	}
	return `{"jsonrpc":"2.0","id":` + itoa(id) + `,"method":"` + method + `","params":` + params + "}}"
}

func reply(t *testing.T, w *httptest.ResponseRecorder) decoded {
	t.Helper()
	if ct := w.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("Content-Type %q, want application/json (%s)", ct, w.Body)
	}
	var d decoded
	if err := json.Unmarshal(w.Body.Bytes(), &d); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, w.Body)
	}
	return d
}

func TestHTTPAnswersAModernToolCall(t *testing.T) {
	s, db := newTestServer(t)
	id := addNote(t, db, "evomem", "the writer pool has one connection", models.SourceManual)

	h := modernHeaders("tools/call")
	h["Mcp-Name"] = "search_notes"
	w := post(t, s, modernBody(1, "tools/call", `"name":"search_notes","arguments":{"query":"writer"}`), h)
	if w.Code != http.StatusOK {
		t.Fatalf("%d, want 200: %s", w.Code, w.Body)
	}
	d := reply(t, w)
	if d.Error != nil || d.Result["isError"] == true {
		t.Fatalf("not a successful result: %s", w.Body)
	}
	if !strings.Contains(toolText(t, d.Result), id) {
		t.Errorf("the note is not in the result: %s", w.Body)
	}
	if w.Header().Get("Mcp-Session-Id") != "" {
		t.Error("a session id was minted; this revision has none")
	}
}

func TestHTTPAcknowledgesANotificationWithNoBody(t *testing.T) {
	s, _ := newTestServer(t)
	w := post(t, s, `{"jsonrpc":"2.0","method":"notifications/cancelled","params":{`+modernMeta+`,"requestId":3}}`,
		modernHeaders("notifications/cancelled"))
	if w.Code != http.StatusAccepted || w.Body.Len() != 0 {
		t.Errorf("%d %q, want 202 and no body", w.Code, w.Body)
	}
}

func TestHTTPHasNoStreamAndNoSessionToEnd(t *testing.T) {
	s, _ := newTestServer(t)
	for _, method := range []string{http.MethodGet, http.MethodDelete} {
		w := httptest.NewRecorder()
		s.ServeHTTP(w, httptest.NewRequest(method, "/mcp", nil))
		if w.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s: %d, want 405", method, w.Code)
		}
		if w.Header().Get("Allow") != http.MethodPost {
			t.Errorf("%s: Allow %q", method, w.Header().Get("Allow"))
		}
	}
}

func TestHTTPRefusesAVersionItDoesNotSpeak(t *testing.T) {
	s, _ := newTestServer(t)
	for name, version := range map[string]string{"older": "2024-11-05", "newer": "2099-01-01"} {
		h := map[string]string{"MCP-Protocol-Version": version, "Mcp-Method": "tools/list"}
		w := post(t, s, modernBody(1, "tools/list", ""), h)
		if w.Code != http.StatusBadRequest {
			t.Errorf("%s: %d, want 400", name, w.Code)
			continue
		}
		d := reply(t, w)
		if d.Error == nil || d.Error.Code != codeUnsupportedProtocolVersion {
			t.Errorf("%s: %s, want UnsupportedProtocolVersionError", name, w.Body)
			continue
		}
		if supported, _ := d.Error.Data["supported"].([]any); len(supported) != len(Supported) {
			t.Errorf("%s: supported is %v", name, d.Error.Data["supported"])
		}
	}
}

// No header at all is a missing required header, which the revision puts under
// HeaderMismatch rather than under an unsupported version (ADR-0051 §4).
func TestHTTPRefusesARequestWithNoVersionHeader(t *testing.T) {
	s, _ := newTestServer(t)
	w := post(t, s, modernBody(1, "tools/list", ""), map[string]string{"Mcp-Method": "tools/list"})
	if w.Code != http.StatusBadRequest {
		t.Errorf("%d, want 400", w.Code)
	}
	if d := reply(t, w); d.Error == nil || d.Error.Code != codeHeaderMismatch {
		t.Errorf("%s, want code %d", w.Body, codeHeaderMismatch)
	}
}

// The headers exist so that something in front of the server can route on
// them without reading the body; a server that let them disagree would make
// that something wrong.
func TestHTTPRefusesHeadersThatDisagreeWithTheBody(t *testing.T) {
	s, _ := newTestServer(t)
	body := modernBody(1, "tools/call", `"name":"list_projects","arguments":{}`)

	cases := map[string]struct {
		body    string
		headers map[string]string
	}{
		"method":    {body, map[string]string{"MCP-Protocol-Version": Modern, "Mcp-Method": "tools/list", "Mcp-Name": "list_projects"}},
		"no method": {body, map[string]string{"MCP-Protocol-Version": Modern, "Mcp-Name": "list_projects"}},
		"name":      {body, map[string]string{"MCP-Protocol-Version": Modern, "Mcp-Method": "tools/call", "Mcp-Name": "search_notes"}},
		"no name":   {body, map[string]string{"MCP-Protocol-Version": Modern, "Mcp-Method": "tools/call"}},
		"version in _meta": {
			`{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{"_meta":{"io.modelcontextprotocol/protocolVersion":"2025-11-25","io.modelcontextprotocol/clientCapabilities":{}}}}`,
			modernHeaders("tools/list"),
		},
	}
	for name, tc := range cases {
		w := post(t, s, tc.body, tc.headers)
		if w.Code != http.StatusBadRequest {
			t.Errorf("%s: %d, want 400 (%s)", name, w.Code, w.Body)
			continue
		}
		if d := reply(t, w); d.Error == nil || d.Error.Code != codeHeaderMismatch {
			t.Errorf("%s: %s, want code %d", name, w.Body, codeHeaderMismatch)
		}
	}
}

func TestHTTPDecodesAnEncodedName(t *testing.T) {
	s, _ := newTestServer(t)
	h := modernHeaders("tools/call")
	h["Mcp-Name"] = "=?base64?" + base64.StdEncoding.EncodeToString([]byte("list_projects")) + "?="
	w := post(t, s, modernBody(1, "tools/call", `"name":"list_projects","arguments":{}`), h)
	if w.Code != http.StatusOK {
		t.Errorf("%d, want 200: %s", w.Code, w.Body)
	}
}

func TestHTTPSaysWhenAMethodDoesNotExist(t *testing.T) {
	s, _ := newTestServer(t)
	w := post(t, s, modernBody(1, "resources/list", ""), modernHeaders("resources/list"))
	if w.Code != http.StatusNotFound {
		t.Errorf("%d, want 404", w.Code)
	}
	if d := reply(t, w); d.Error == nil || d.Error.Code != codeMethodNotFound {
		t.Errorf("%s, want -32601", w.Body)
	}
}

// A request missing a required _meta field is malformed, and the revision
// names its status: 400 with -32602. Any other -32602, such as a tool that
// does not exist, has no status named and stays 200 (ADR-0041).
func TestHTTPRefusesARequestMissingRequiredMeta(t *testing.T) {
	s, _ := newTestServer(t)

	w := post(t, s, `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{"_meta":{`+
		`"io.modelcontextprotocol/protocolVersion":"2026-07-28"}}}`, modernHeaders("tools/list"))
	if w.Code != http.StatusBadRequest {
		t.Errorf("no clientCapabilities: %d, want 400", w.Code)
	}
	if d := reply(t, w); d.Error == nil || d.Error.Code != codeInvalidParams {
		t.Errorf("no clientCapabilities: %s, want %d", w.Body, codeInvalidParams)
	}

	h := modernHeaders("tools/call")
	h["Mcp-Name"] = "nope"
	w = post(t, s, modernBody(2, "tools/call", `"name":"nope","arguments":{}`), h)
	if w.Code != http.StatusOK {
		t.Errorf("an unknown tool: %d, want 200", w.Code)
	}
}

// ping is gone from 2026-07-28, so over HTTP it is a method that does not
// exist: 404.
func TestHTTPHasNoModernPing(t *testing.T) {
	s, _ := newTestServer(t)
	if w := post(t, s, modernBody(1, "ping", ""), modernHeaders("ping")); w.Code != http.StatusNotFound {
		t.Errorf("%d, want 404", w.Code)
	}
}

func TestHTTPRefusesWhatIsNotOneRequest(t *testing.T) {
	s, _ := newTestServer(t)
	for name, body := range map[string]string{
		"not json": `nonsense`,
		"a batch":  "[" + modernBody(1, "tools/list", "") + "]",
		"not rpc":  `{"id":1,"method":"tools/list"}`,
	} {
		if w := post(t, s, body, modernHeaders("tools/list")); w.Code != http.StatusBadRequest {
			t.Errorf("%s: %d, want 400", name, w.Code)
		}
	}
}

// A legacy client opens with initialize and is given no session; after that
// its header is what says which era it is in. Nothing an HTTP request does
// is remembered for the next one.
func TestHTTPServesALegacyClientWithoutASession(t *testing.T) {
	s, _ := newTestServer(t)

	w := post(t, s, `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{}}}`, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("initialize: %d %s", w.Code, w.Body)
	}
	if v := reply(t, w).Result["protocolVersion"]; v != Legacy {
		t.Errorf("initialize answered %v", v)
	}
	if w.Header().Get("Mcp-Session-Id") != "" {
		t.Error("a session id was minted")
	}

	legacy := `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`
	w = post(t, s, legacy, map[string]string{"MCP-Protocol-Version": Legacy})
	if w.Code != http.StatusOK || reply(t, w).Error != nil {
		t.Errorf("a legacy request with its header: %d %s", w.Code, w.Body)
	}

	// Without the header it is not legacy by having said hello earlier.
	if w = post(t, s, legacy, nil); w.Code != http.StatusBadRequest {
		t.Errorf("a legacy request without its header: %d, want 400", w.Code)
	}

	// And stdio did not learn anything from HTTP's handshake either.
	if d := send(t, s, legacy); d == nil || d.Error == nil {
		t.Error("an HTTP initialize put the stdio side into the legacy era")
	}
}

// A client that hangs up has cancelled its request, and the query it was
// waiting for must not run on regardless.
func TestHTTPRunsTheToolOnTheRequestsContext(t *testing.T) {
	s, db := newTestServer(t)
	addNote(t, db, "evomem", "something to find", models.SourceManual)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	h := modernHeaders("tools/call")
	h["Mcp-Name"] = "search_notes"
	w := postCtx(t, s, ctx, modernBody(1, "tools/call", `"name":"search_notes","arguments":{"query":"something"}`), h)
	d := reply(t, w)
	if d.Result["isError"] != true {
		t.Errorf("the query ran on a cancelled request: %s", w.Body)
	}
}

// Two requests at once each carry their own sender's name into what they
// propose; nothing about one request lives where the other can overwrite it.
func TestHTTPKeepsEachRequestsClientToItself(t *testing.T) {
	s, db := newTestServer(t)
	propose := func(client, content string) {
		body := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"_meta":{` +
			`"io.modelcontextprotocol/protocolVersion":"2026-07-28",` +
			`"io.modelcontextprotocol/clientCapabilities":{},` +
			`"io.modelcontextprotocol/clientInfo":{"name":"` + client + `","version":"1"}},` +
			`"name":"propose_note","arguments":{"project_id":"evomem","content":"` + content + `"}}}`
		h := modernHeaders("tools/call")
		h["Mcp-Name"] = "propose_note"
		if w := post(t, s, body, h); w.Code != http.StatusOK {
			t.Errorf("%s: %d %s", client, w.Code, w.Body)
		}
	}
	done := make(chan bool)
	go func() { propose("first", "one thing"); done <- true }()
	go func() { propose("second", "another thing"); done <- true }()
	<-done
	<-done

	pending, err := db.Proposals(context.Background(), database.ProposalOptions{})
	if err != nil {
		t.Fatal(err)
	}
	by := map[string]string{}
	for _, p := range pending {
		by[p.Content] = p.ProposedBy
	}
	if !strings.HasPrefix(by["one thing"], "first") || !strings.HasPrefix(by["another thing"], "second") {
		t.Errorf("proposals were labelled %v", by)
	}
}
