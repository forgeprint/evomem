package connect

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/forgeprint/evomem/shared/database"
)

// fakeGitHub serves pages of issues. Every page but the last names the next
// in a link header, as docs.github.com describes (read 2026-12-12).
type fakeGitHub struct {
	srv   *httptest.Server
	pages [][]map[string]any
	seen  []*http.Request
	// status, when set, is what every request is answered with.
	status  int
	headers map[string]string
	// next overrides the next link, to point it somewhere else.
	next string
}

func newFakeGitHub(t *testing.T, pages ...[]map[string]any) *fakeGitHub {
	t.Helper()
	f := &fakeGitHub{pages: pages}
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.seen = append(f.seen, r)
		for k, v := range f.headers {
			w.Header().Set(k, v)
		}
		if f.status != 0 {
			w.WriteHeader(f.status)
			_, _ = w.Write([]byte(`{"message":"API rate limit exceeded"}`))
			return
		}
		page := 1
		fmt.Sscan(r.URL.Query().Get("page"), &page)
		if page > len(f.pages) {
			_, _ = w.Write([]byte(`[]`))
			return
		}
		if page < len(f.pages) {
			next := f.next
			if next == "" {
				q := r.URL.Query()
				q.Set("page", fmt.Sprint(page+1))
				next = f.srv.URL + r.URL.Path + "?" + q.Encode()
			}
			w.Header().Set("Link", `<`+next+`>; rel="next", <`+f.srv.URL+`/x?page=9>; rel="last"`)
		}
		body, _ := json.Marshal(f.pages[page-1])
		_, _ = w.Write(body)
	}))
	t.Cleanup(f.srv.Close)
	return f
}

func githubConnection(url, cursor string) *database.Connection {
	return &database.Connection{
		SourceType: "github",
		ProjectID:  "evomem",
		BaseURL:    url,
		Query:      "forgeprint/evomem",
		Cursor:     cursor,
	}
}

func ghIssue(number int, title string, body any, updated string) map[string]any {
	return map[string]any{
		"number":     number,
		"title":      title,
		"body":       body,
		"html_url":   fmt.Sprintf("https://github.com/forgeprint/evomem/issues/%d", number),
		"state":      "open",
		"created_at": "2026-12-01T10:00:00Z",
		"updated_at": updated,
		"user":       map[string]any{"login": "someone"},
		"labels":     []any{map[string]any{"name": "bug"}, "plain"},
	}
}

func TestGitHubSendsWhatTheVendorDocuments(t *testing.T) {
	f := newFakeGitHub(t, []map[string]any{ghIssue(1, "one", "body", "2026-12-02T10:00:00Z")})
	if _, _, err := NewGitHubPuller().Pull(context.Background(), githubConnection(f.srv.URL, "2026-12-01T00:00:00Z"), "gh-token"); err != nil {
		t.Fatal(err)
	}
	if len(f.seen) != 1 {
		t.Fatalf("%d requests", len(f.seen))
	}
	r := f.seen[0]
	if r.URL.Path != "/repos/forgeprint/evomem/issues" {
		t.Errorf("path %s", r.URL.Path)
	}
	q := r.URL.Query()
	for k, want := range map[string]string{
		"state": "all", "sort": "updated", "direction": "asc", "per_page": "100",
		"since": "2026-12-01T00:00:00Z",
	} {
		if got := q.Get(k); got != want {
			t.Errorf("%s = %q, want %q", k, got, want)
		}
	}
	for k, want := range map[string]string{
		"Accept":               "application/vnd.github+json",
		"X-GitHub-Api-Version": "2026-03-10",
		"Authorization":        "Bearer gh-token",
	} {
		if got := r.Header.Get(k); got != want {
			t.Errorf("header %s = %q, want %q", k, got, want)
		}
	}
}

// With no cursor yet, everything is asked for: no since.
func TestGitHubFirstPullHasNoSince(t *testing.T) {
	f := newFakeGitHub(t, []map[string]any{})
	if _, _, err := NewGitHubPuller().Pull(context.Background(), githubConnection(f.srv.URL, ""), "t"); err != nil {
		t.Fatal(err)
	}
	if _, ok := f.seen[0].URL.Query()["since"]; ok {
		t.Error("a first pull sent since")
	}
}

func TestGitHubFollowsTheNextLinkAndKeepsTheLatestUpdate(t *testing.T) {
	f := newFakeGitHub(t,
		[]map[string]any{ghIssue(1, "one", nil, "2026-12-02T10:00:00Z"), ghIssue(2, "two", "b", "2026-12-03T10:00:00Z")},
		[]map[string]any{ghIssue(3, "three", "c", "2026-12-04T10:00:00Z")},
	)
	notes, cursor, err := NewGitHubPuller().Pull(context.Background(), githubConnection(f.srv.URL, ""), "t")
	if err != nil {
		t.Fatal(err)
	}
	if len(notes) != 3 || len(f.seen) != 2 {
		t.Fatalf("%d notes over %d requests, want 3 over 2", len(notes), len(f.seen))
	}
	if cursor != "2026-12-04T10:00:00Z" {
		t.Errorf("cursor %q, want the latest updated_at", cursor)
	}
}

// The token goes only to the host it was given for, whatever a link says.
func TestGitHubRefusesANextLinkToAnotherHost(t *testing.T) {
	f := newFakeGitHub(t,
		[]map[string]any{ghIssue(1, "one", "a", "2026-12-02T10:00:00Z")},
		[]map[string]any{ghIssue(2, "two", "b", "2026-12-03T10:00:00Z")},
	)
	var leaked []string
	elsewhere := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		leaked = append(leaked, r.Header.Get("Authorization"))
		_, _ = w.Write([]byte(`[]`))
	}))
	defer elsewhere.Close()
	f.next = elsewhere.URL + "/repos/forgeprint/evomem/issues?page=2"

	_, cursor, err := NewGitHubPuller().Pull(context.Background(), githubConnection(f.srv.URL, "c0"), "t")
	if len(leaked) != 0 {
		t.Fatalf("the token went to another host: %v", leaked)
	}
	if err == nil || !strings.Contains(err.Error(), strings.TrimPrefix(elsewhere.URL, "http://")) {
		t.Fatalf("err %v, want a refusal naming the host", err)
	}
	if cursor != "c0" {
		t.Errorf("cursor %q moved on a failed pull", cursor)
	}
}

func TestGitHubSaysWhenItIsRateLimited(t *testing.T) {
	f := newFakeGitHub(t)
	f.status = http.StatusForbidden
	f.headers = map[string]string{"X-Ratelimit-Remaining": "0", "X-Ratelimit-Reset": "1797000000"}
	_, cursor, err := NewGitHubPuller().Pull(context.Background(), githubConnection(f.srv.URL, "c0"), "t")
	if err == nil || !strings.Contains(err.Error(), "rate limit") || !strings.Contains(err.Error(), "2026") {
		t.Fatalf("err %v, want a rate limit with the reset time", err)
	}
	if cursor != "c0" {
		t.Errorf("cursor %q", cursor)
	}
}

func TestGitHubReportsWhatTheServerSaid(t *testing.T) {
	f := newFakeGitHub(t)
	f.status = http.StatusNotFound
	_, _, err := NewGitHubPuller().Pull(context.Background(), githubConnection(f.srv.URL, ""), "secret-token")
	if err == nil || !strings.Contains(err.Error(), "404") {
		t.Fatalf("err %v", err)
	}
	if strings.Contains(err.Error(), "secret-token") {
		t.Error("the token is in the error")
	}
}

func TestGitHubRefusesAQueryThatIsNotARepository(t *testing.T) {
	for _, q := range []string{"", "evomem", "a/b/c", "a/", "/b", "a b/c"} {
		conn := githubConnection("http://127.0.0.1:1", "")
		conn.Query = q
		if _, _, err := NewGitHubPuller().Pull(context.Background(), conn, "t"); err == nil {
			t.Errorf("query %q was accepted", q)
		}
	}
}

func TestAGitHubItemBecomesAReadableNote(t *testing.T) {
	pr := ghIssue(7, "Fix the sync", "It retried forever.", "2026-12-05T08:30:00Z")
	pr["pull_request"] = map[string]any{"html_url": "https://github.com/forgeprint/evomem/pull/7"}
	pr["html_url"] = "https://github.com/forgeprint/evomem/pull/7"
	pr["state"] = "closed"
	f := newFakeGitHub(t, []map[string]any{ghIssue(1, "Bare issue", nil, "2026-12-02T10:00:00Z"), pr})

	notes, _, err := NewGitHubPuller().Pull(context.Background(), githubConnection(f.srv.URL, ""), "t")
	if err != nil {
		t.Fatal(err)
	}
	if len(notes) != 2 {
		t.Fatalf("%d notes", len(notes))
	}
	issue, pull := notes[0], notes[1]

	if issue.Content != "#1: Bare issue" || string(issue.SourceType) != "github" {
		t.Errorf("issue note %q %q", issue.Content, issue.SourceType)
	}
	if kind, _ := issue.MetaString("github_kind"); kind != "issue" {
		t.Errorf("issue kind %q", kind)
	}
	if _, ok := issue.Metadata["github_body"]; ok {
		t.Error("a null body became metadata")
	}

	if pull.Content != "#7: Fix the sync" {
		t.Errorf("content %q", pull.Content)
	}
	for k, want := range map[string]string{
		database.MetaSourceRef: "https://github.com/forgeprint/evomem/pull/7",
		"github_kind":          "pull_request",
		"github_repo":          "forgeprint/evomem",
		"github_state":         "closed",
		"github_author":        "someone",
		"github_body":          "It retried forever.",
		"github_labels":        "bug, plain",
	} {
		if got, _ := pull.MetaString(k); got != want {
			t.Errorf("%s = %q, want %q", k, got, want)
		}
	}
	if got := pull.CreatedAt.Format("2006-01-02T15:04:05Z"); got != "2026-12-01T10:00:00Z" {
		t.Errorf("created at %s, want the item's created_at", got)
	}
}

// Both commands that pull name their pullers in one place.
func TestPullersNamesEverySource(t *testing.T) {
	p := Pullers()
	for _, source := range []string{"jira", "github"} {
		if p[source] == nil {
			t.Errorf("no puller for %s", source)
		}
	}
}
