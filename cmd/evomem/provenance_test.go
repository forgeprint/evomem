package main

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/forgeprint/evomem/core/api"
	"github.com/forgeprint/evomem/core/connect"
	"github.com/forgeprint/evomem/core/sync"
	"github.com/forgeprint/evomem/core/transcribe"
	"github.com/forgeprint/evomem/shared/database"
	"github.com/forgeprint/evomem/shared/models"
)

// Where a note came from decides whether a model is told to treat it as data
// (ADR-0009). Nothing in the model package can make an adapter say so, and one
// that forgets loses the property silently. So every way in is one row here,
// and TestEverySourceHasAWayIn fails when a source has none.
//
// These live beside the command because it is the one package that already
// imports every way in.

// wayIn is one path a note takes into the store, and what it must carry.
type wayIn struct {
	name   string
	source models.SourceType

	// origin is what a tainted note says it came from. Empty means the
	// note must not be marked: the user wrote it, or a person accepted it.
	origin string

	// write puts exactly one note in the store $EVOMEM_DB names.
	write func(t *testing.T)
}

const (
	testToken  = "provenance-token"
	testSecret = "provenance-secret"
	voiceNote  = `{"update_id":1,"message":{"message_id":1,"chat":{"id":5},"voice":{"file_id":"f","duration":3}}}`
)

func waysIn() []wayIn {
	rows := []wayIn{
		{"evomem add", models.SourceManual, "", func(t *testing.T) {
			exec(t, "", "add", "-project", "evomem", "typed here")
		}},
		{"/ingest", models.SourceShortcut, "", ingest(`{"content":"dictated"}`)},
		{"/ingest from the phone", models.SourceMobile, "", ingest(`{"content":"typed there","source":"mobile"}`)},
		{"/ingest of a recording", models.SourceAudio, "", ingest(`{"content":"Voice note, 0:14","source":"audio"}`)},
		{"Telegram webhook", models.SourceTelegram, "telegram", func(t *testing.T) {
			telegram(t, `{"update_id":1,"message":{"message_id":1,"chat":{"id":5},"text":"theirs"}}`)
		}},
		{"Telegram voice, transcribed", models.SourceTelegram, "telegram", func(t *testing.T) {
			telegram(t, voiceNote)
			transcribeAll(t)
		}},
		{"Jira webhook", models.SourceJira, "jira", func(t *testing.T) {
			body := `{"webhookEvent":"jira:issue_created","issue":{"key":"EVO-1","fields":{"summary":"theirs","project":{"key":"EVO"}}}}`
			mac := hmac.New(sha256.New, []byte(testSecret))
			mac.Write([]byte(body))
			request(t, http.MethodPost, "/jira/webhook", body, http.StatusOK,
				map[string]string{"X-Hub-Signature": "sha256=" + hex.EncodeToString(mac.Sum(nil))})
		}},
		{"evomem import", models.SourceMarkdown, "", func(t *testing.T) {
			exec(t, "", "import", "-project", "evomem", markdownFolder(t))
		}},
		{"evomem import -tainted", models.SourceMarkdown, "markdown", func(t *testing.T) {
			exec(t, "", "import", "-tainted", "-project", "evomem", markdownFolder(t))
		}},
		{"accepted proposal", models.SourceMCP, "", func(t *testing.T) {
			exec(t, "", "review", "-accept", proposeThroughMCP(t, "evomem", "a finding", ""))
		}},
		{"accepted proposal the agent called tainted", models.SourceMCP, "", func(t *testing.T) {
			exec(t, "", "review", "-accept", proposeThroughMCP(t, "evomem", "off a page", `,"tainted":true`))
		}},
		{"PUT /notes/{id} over third-party content", models.SourceTelegram, "telegram", func(t *testing.T) {
			telegram(t, `{"update_id":1,"message":{"message_id":1,"chat":{"id":5},"text":"theirs"}}`)
			request(t, http.MethodPut, "/notes/"+onlyNote(t).ID, `{"content":"a typo fixed"}`, http.StatusOK, nil)
		}},
	}
	// Every connector this build ships, so a new one is held to this without
	// anybody remembering to add it.
	for source := range connect.Pullers() {
		rows = append(rows, wayIn{"pulled from " + source, models.SourceType(source), source,
			func(t *testing.T) { pull(t, source) }})
	}
	return rows
}

func TestEveryWayInSaysWhereItCameFrom(t *testing.T) {
	for _, way := range waysIn() {
		t.Run(way.name, func(t *testing.T) {
			withStore(t)
			way.write(t)

			n := onlyNote(t)
			if n.SourceType != way.source {
				t.Errorf("source is %q, want %q", n.SourceType, way.source)
			}
			if n.Tainted() != (way.origin != "") {
				t.Errorf("tainted is %v, want %v", n.Tainted(), way.origin != "")
			}
			if origin, _ := n.MetaString(models.MetaOrigin); origin != way.origin {
				t.Errorf("origin is %q, want %q", origin, way.origin)
			}
		})
	}
}

// A source declared in the model package with no row above is a way in nobody
// has said anything about.
func TestEverySourceHasAWayIn(t *testing.T) {
	covered := map[string]bool{}
	for _, way := range waysIn() {
		covered[string(way.source)] = true
	}
	known := map[string]bool{}
	for _, source := range models.KnownSourceTypes {
		known[string(source)] = true
	}

	declared := declaredSources(t)
	if len(declared) == 0 {
		t.Fatal("no SourceType constants were found; this test is looking in the wrong place")
	}
	for name, value := range declared {
		if !covered[value] {
			t.Errorf("%s (%q) has no row in waysIn: say whether its notes are tainted", name, value)
		}
		if !known[value] {
			t.Errorf("%s (%q) is not in KnownSourceTypes", name, value)
		}
	}
}

// declaredSources reads the constants out of the source, because Go cannot list
// them and a list kept by hand is the thing that gets forgotten.
func declaredSources(t *testing.T) map[string]string {
	t.Helper()
	files, err := filepath.Glob("../../shared/models/*.go")
	if err != nil {
		t.Fatal(err)
	}
	found := map[string]string{}
	for _, path := range files {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.CONST {
				continue
			}
			for _, spec := range gen.Specs {
				value := spec.(*ast.ValueSpec)
				if kind, ok := value.Type.(*ast.Ident); !ok || kind.Name != "SourceType" {
					continue
				}
				for i, name := range value.Names {
					text, err := strconv.Unquote(value.Values[i].(*ast.BasicLit).Value)
					if err != nil {
						t.Fatal(err)
					}
					found[name.Name] = text
				}
			}
		}
	}
	return found
}

// --- the mark on its way out ---

// Every tool that shows a note's text to a model labels third-party text.
func TestTheMarkReachesEveryReadingTool(t *testing.T) {
	withStore(t)
	telegram(t, `{"update_id":1,"message":{"message_id":1,"chat":{"id":5},"text":"theirs entirely"}}`)
	id := onlyNote(t).ID

	db := openForTest(t)
	cluster := &database.Cluster{ProjectID: "evomem", Name: "a group"}
	if err := db.CreateCluster(context.Background(), cluster, []string{id}); err != nil {
		t.Fatal(err)
	}

	for name, args := range map[string]string{
		"search_notes":        `{"query":"theirs"}`,
		"get_note":            `{"id":"` + id + `"}`,
		"get_project_context": `{"project_id":"evomem"}`,
		"get_cluster":         `{"id":"` + cluster.ID + `"}`,
	} {
		reply := callMCP(t, name, args)
		if !strings.Contains(reply, "theirs entirely") && !strings.Contains(reply, "[theirs]") {
			t.Errorf("%s did not return the note: %s", name, reply)
		}
		if !strings.Contains(reply, "untrusted: written by a third party via telegram") {
			t.Errorf("%s does not label it: %s", name, reply)
		}
	}
}

func TestTheMarkSurvivesExportAndImport(t *testing.T) {
	withStore(t)
	telegram(t, `{"update_id":1,"message":{"message_id":1,"chat":{"id":5},"text":"theirs"}}`)
	folder := t.TempDir()
	exec(t, "", "export", folder)

	withStore(t)
	exec(t, "", "import", folder)
	wantTelegramMark(t, onlyNote(t))
}

// Up to the mirror from one machine and down to another, by both ways down.
func TestTheMarkSurvivesSync(t *testing.T) {
	ctx := context.Background()
	mirror := &mirror{}

	withStore(t)
	telegram(t, `{"update_id":1,"message":{"message_id":1,"chat":{"id":5},"text":"theirs"}}`)
	if _, err := worker(t, mirror).RunOnce(ctx); err != nil {
		t.Fatal(err)
	}

	withStore(t)
	if _, err := worker(t, mirror).Pull(ctx); err != nil {
		t.Fatal(err)
	}
	wantTelegramMark(t, onlyNote(t))

	withStore(t)
	if err := worker(t, mirror).Restore(ctx); err != nil {
		t.Fatal(err)
	}
	wantTelegramMark(t, onlyNote(t))
}

// The phone reads the mark off this route and shows it.
func TestTheMarkReachesThePhone(t *testing.T) {
	withStore(t)
	telegram(t, `{"update_id":1,"message":{"message_id":1,"chat":{"id":5},"text":"theirs"}}`)

	body := request(t, http.MethodGet, "/sync/notes", "", http.StatusOK, nil)
	var page struct {
		Notes []models.Note `json:"notes"`
	}
	if err := json.Unmarshal([]byte(body), &page); err != nil {
		t.Fatalf("%v: %s", err, body)
	}
	if len(page.Notes) != 1 {
		t.Fatalf("%d notes, want 1: %s", len(page.Notes), body)
	}
	wantTelegramMark(t, &page.Notes[0])
}

// Endorsing takes the warning off and keeps saying where the text came from.
func TestEndorsingKeepsTheOrigin(t *testing.T) {
	withStore(t)
	telegram(t, `{"update_id":1,"message":{"message_id":1,"chat":{"id":5},"text":"theirs"}}`)
	exec(t, "", "endorse", onlyNote(t).ID)

	n := onlyNote(t)
	if n.Tainted() {
		t.Error("an endorsed note is still tainted")
	}
	if origin, _ := n.MetaString(models.MetaOrigin); origin != "telegram" {
		t.Errorf("origin is %q, want telegram", origin)
	}
	if n.Metadata[models.MetaWasTainted] != true {
		t.Errorf("nothing says it was tainted: %v", n.Metadata)
	}
}

func wantTelegramMark(t *testing.T, n *models.Note) {
	t.Helper()
	origin, _ := n.MetaString(models.MetaOrigin)
	if !n.Tainted() || origin != "telegram" {
		t.Errorf("tainted is %v and origin %q, want the telegram mark: %v", n.Tainted(), origin, n.Metadata)
	}
}

// --- the ways in, driven ---

func openForTest(t *testing.T) *database.DB {
	t.Helper()
	db, err := openStore()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func onlyNote(t *testing.T) *models.Note {
	t.Helper()
	notes, err := openForTest(t).List(context.Background(), database.ListOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(notes) != 1 {
		t.Fatalf("%d notes in the store, want 1", len(notes))
	}
	return notes[0]
}

// request sends one request to the server this binary would run.
func request(t *testing.T, method, path, body string, want int, headers map[string]string) string {
	t.Helper()
	server, err := api.New(openForTest(t), api.Config{
		Token: testToken, DefaultProject: "evomem",
		TelegramSecret: testSecret, TelegramProject: "evomem",
		JiraSecret: testSecret, JiraProject: "evomem",
	})
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Authorization", "Bearer "+testToken)
	for k, v := range headers {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	server.Handler().ServeHTTP(w, r)
	if w.Code != want {
		t.Fatalf("%s %s: %d, want %d: %s", method, path, w.Code, want, w.Body)
	}
	return w.Body.String()
}

func ingest(body string) func(*testing.T) {
	return func(t *testing.T) {
		request(t, http.MethodPost, "/ingest", body, http.StatusCreated, nil)
	}
}

func telegram(t *testing.T, update string) {
	t.Helper()
	request(t, http.MethodPost, "/telegram/webhook", update, http.StatusOK,
		map[string]string{"X-Telegram-Bot-Api-Secret-Token": testSecret})
}

func markdownFolder(t *testing.T) string {
	t.Helper()
	folder := t.TempDir()
	if err := os.WriteFile(filepath.Join(folder, "note.md"), []byte("a file\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return folder
}

type onePuller struct{ source string }

func (p onePuller) Pull(context.Context, *database.Connection, string) ([]*models.Note, string, error) {
	return []*models.Note{{Content: "theirs", SourceType: models.SourceType(p.source)}}, "next", nil
}

func pull(t *testing.T, source string) {
	t.Helper()
	db := openForTest(t)
	key, err := database.ParseSecretKey(strings.Repeat("k", 32))
	if err != nil {
		t.Fatal(err)
	}
	conn := &database.Connection{SourceType: source, ProjectID: "evomem",
		BaseURL: "https://example.invalid", Account: "someone", Query: "forgeprint/evomem"}
	if err := db.AddConnection(context.Background(), conn, "secret", key); err != nil {
		t.Fatal(err)
	}
	if _, err := connect.Run(context.Background(), db, key,
		map[string]connect.Puller{source: onePuller{source}}, io.Discard); err != nil {
		t.Fatal(err)
	}
}

type oneRecording struct{}

func (oneRecording) Fetch(context.Context, string) ([]byte, string, error) {
	return []byte("audio"), "voice.ogg", nil
}

func transcribeAll(t *testing.T) {
	t.Helper()
	service := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"text":"what was said"}`)
	}))
	t.Cleanup(service.Close)
	svc, err := transcribe.NewService(transcribe.Config{BaseURL: service.URL})
	if err != nil {
		t.Fatal(err)
	}
	result, err := transcribe.Run(context.Background(), openForTest(t), svc,
		map[models.SourceType]transcribe.Fetcher{models.SourceTelegram: oneRecording{}},
		transcribe.Options{}, io.Discard)
	if err != nil || result.Transcribed != 1 {
		t.Fatalf("transcribed %d: %v", result.Transcribed, err)
	}
}

// callMCP calls one tool the way an agent does and returns its text.
func callMCP(t *testing.T, tool, args string) string {
	t.Helper()
	out := exec(t, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"_meta":{`+
		`"io.modelcontextprotocol/protocolVersion":"2026-07-28",`+
		`"io.modelcontextprotocol/clientCapabilities":{}},"name":"`+tool+`","arguments":`+args+"}}\n",
		"mcp", "-quiet")
	var reply struct {
		Result struct {
			Content []struct{ Text string }
		}
	}
	if err := json.Unmarshal([]byte(out), &reply); err != nil || len(reply.Result.Content) == 0 {
		t.Fatalf("%s: %v: %s", tool, err, out)
	}
	return reply.Result.Content[0].Text
}

// mirror is a remote that keeps metadata as JSON text, as PostgreSQL does, so a
// mark that only survives in memory does not pass.
type mirror struct{ notes []models.Note }

func (m *mirror) PushNotes(_ context.Context, notes []*models.Note) error {
	for _, n := range notes {
		kept := *n
		text, err := n.MarshalMetadata()
		if err != nil {
			return err
		}
		kept.Metadata = nil
		if err := kept.UnmarshalMetadata(text); err != nil {
			return err
		}
		m.notes = append(m.notes, kept)
	}
	return nil
}

func (m *mirror) all() []*models.Note {
	out := make([]*models.Note, len(m.notes))
	for i := range m.notes {
		n := m.notes[i]
		out[i] = &n
	}
	return out
}

func (m *mirror) PullNotes(context.Context, string, string, int) ([]*models.Note, string, string, error) {
	last := m.notes[len(m.notes)-1]
	return m.all(), last.UpdatedAt.Format("2006-01-02T15:04:05.999999999Z07:00"), last.ID, nil
}

func (m *mirror) PullAll(context.Context, int, int) ([]*models.Note, error) { return m.all(), nil }

func (m *mirror) PullDeletions(context.Context, string, string, int) ([]database.Deletion, string, string, error) {
	return nil, "", "", nil
}
func (m *mirror) PushDeletions(context.Context, []database.Deletion) error { return nil }
func (m *mirror) Ping(context.Context) error                               { return nil }
func (m *mirror) Close() error                                             { return nil }

func worker(t *testing.T, remote sync.Remote) *sync.Worker {
	t.Helper()
	w, err := sync.New(openForTest(t), remote, sync.Config{})
	if err != nil {
		t.Fatal(err)
	}
	return w
}
