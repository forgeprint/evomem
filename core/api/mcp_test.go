package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/forgeprint/evomem/shared/database"
)

func newStore(t *testing.T) *database.DB {
	t.Helper()
	db, err := database.OpenMemory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func mintToken(t *testing.T, h http.Handler, name string) string {
	t.Helper()
	w := post(t, h, "/tokens", `{"name":"`+name+`"}`, token)
	if w.Code != http.StatusCreated {
		t.Fatalf("minting %s: %d %s", name, w.Code, w.Body)
	}
	var made struct {
		Secret string `json:"secret_shown_once"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &made); err != nil || made.Secret == "" {
		t.Fatalf("no secret came back: %v %s", err, w.Body)
	}
	return made.Secret
}

// reached records that a request got past everything core/api puts in front
// of the MCP handler. What the handler does is core/mcp's business.
type reached struct{ hit bool }

func (h *reached) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	h.hit = true
	w.WriteHeader(http.StatusOK)
}

func mcpServer(t *testing.T, origins string) (http.Handler, *reached, *Server) {
	t.Helper()
	db := newStore(t)
	h := &reached{}
	cfg := panelConfig()
	cfg.MCP = h
	cfg.CORSOrigins = origins
	s, err := New(db, cfg)
	if err != nil {
		t.Fatal(err)
	}
	return s.Handler(), h, s
}

func mcpPost(t *testing.T, h http.Handler, bearer, origin string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(`{}`))
	if bearer != "" {
		r.Header.Set("Authorization", "Bearer "+bearer)
	}
	if origin != "" {
		r.Header.Set("Origin", origin)
	}
	return do(h, r)
}

func TestMCPIsBehindTheToken(t *testing.T) {
	h, mcp, _ := mcpServer(t, "")
	for name, bearer := range map[string]string{"none": "", "wrong": "not-the-token"} {
		mcp.hit = false
		if w := mcpPost(t, h, bearer, ""); w.Code != http.StatusUnauthorized || mcp.hit {
			t.Errorf("%s: %d, reached %v; want 401 and not reached", name, w.Code, mcp.hit)
		}
	}
	if w := mcpPost(t, h, token, ""); w.Code != http.StatusOK || !mcp.hit {
		t.Errorf("with the token: %d, reached %v", w.Code, mcp.hit)
	}
}

func TestMCPTakesADeviceToken(t *testing.T) {
	h, mcp, _ := mcpServer(t, "")
	minted := mintToken(t, h, "claude.ai")
	if w := mcpPost(t, h, minted, ""); w.Code != http.StatusOK || !mcp.hit {
		t.Errorf("a device token: %d, reached %v", w.Code, mcp.hit)
	}
}

// A browser always sends Origin, and a page rebinding a hostname to this
// server is a browser; Claude's cloud and Claude Code are not, and send none.
func TestMCPRefusesAnOriginItWasNotToldAbout(t *testing.T) {
	h, mcp, _ := mcpServer(t, "http://localhost:8080")

	if w := mcpPost(t, h, token, "https://evil.example"); w.Code != http.StatusForbidden || mcp.hit {
		t.Errorf("an unknown origin: %d, reached %v; want 403", w.Code, mcp.hit)
	}
	// Refused before the token is looked at, so a page cannot use the
	// answer to tell a good token from a bad one.
	if w := mcpPost(t, h, "", "https://evil.example"); w.Code != http.StatusForbidden {
		t.Errorf("an unknown origin with no token: %d, want 403", w.Code)
	}
	if w := mcpPost(t, h, token, "http://localhost:8080"); w.Code != http.StatusOK {
		t.Errorf("a configured origin: %d", w.Code)
	}
	if w := mcpPost(t, h, token, ""); w.Code != http.StatusOK {
		t.Errorf("no origin: %d", w.Code)
	}
}

func TestMCPAnswersEveryMethodItIsAskedWith(t *testing.T) {
	h, mcp, s := mcpServer(t, "")
	for _, route := range []string{"POST /mcp", "GET /mcp", "DELETE /mcp"} {
		if !slices.Contains(s.Routes(), route) {
			t.Errorf("%s is not listed", route)
		}
	}
	// GET and DELETE reach the handler, which says 405 itself: the
	// transport's answer, not the mux's.
	r := httptest.NewRequest(http.MethodGet, "/mcp", nil)
	r.Header.Set("Authorization", "Bearer "+token)
	do(h, r)
	if !mcp.hit {
		t.Error("GET did not reach the MCP handler")
	}
}

func TestMCPIsNotServedWithoutAHandler(t *testing.T) {
	s, err := New(newStore(t), panelConfig())
	if err != nil {
		t.Fatal(err)
	}
	if slices.Contains(s.Routes(), "POST /mcp") {
		t.Error("/mcp is served with no MCP handler configured")
	}
}
