package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/forgeprint/evomem/shared/database"
	"github.com/forgeprint/evomem/shared/models"
)

// storedNote puts one note in the store through /ingest and returns the
// identifier the server minted, which is what an edit addresses.
func storedNote(t *testing.T, h http.Handler, body string) string {
	t.Helper()
	w := ingest(t, h, body, "application/json", token, "")
	if w.Code != http.StatusCreated {
		t.Fatalf("storing the note: %d %s", w.Code, w.Body)
	}
	var reply struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &reply); err != nil {
		t.Fatal(err)
	}
	return reply.ID
}

func edit(t *testing.T, h http.Handler, id, body, bearer string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(http.MethodPut, "/notes/"+id, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	if bearer != "" {
		r.Header.Set("Authorization", "Bearer "+bearer)
	}
	return do(h, r)
}

func TestEditReplacesWhatTheNoteSays(t *testing.T) {
	h, db := newServer(t, fullConfig())
	id := storedNote(t, h, `{"project":"evomem","content":"first wording"}`)

	w := edit(t, h, id, `{"content":"  second wording  "}`, token)
	if w.Code != http.StatusOK {
		t.Fatalf("%d %s", w.Code, w.Body)
	}

	note, err := db.Get(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	// Trimmed, like every other way content enters the store.
	if note.Content != "second wording" {
		t.Errorf("content = %q", note.Content)
	}
}

// The identifier, the project and the source are what a note is.
func TestEditDoesNotChangeWhatTheNoteIs(t *testing.T) {
	h, db := newServer(t, fullConfig())
	id := storedNote(t, h, `{"project":"evomem","content":"first","source":"shortcut"}`)

	before, err := db.Get(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}

	w := edit(t, h, id,
		`{"content":"second","project":"somewhere-else","source":"telegram","id":"01M4D3H3HNMFM69N4MHNAYBZ1Z"}`,
		token)
	if w.Code != http.StatusOK {
		t.Fatalf("%d %s", w.Code, w.Body)
	}

	after, err := db.Get(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	if after.ID != before.ID {
		t.Errorf("id changed to %s", after.ID)
	}
	if after.ProjectID != before.ProjectID {
		t.Errorf("project changed to %s", after.ProjectID)
	}
	if after.SourceType != before.SourceType {
		t.Errorf("source changed to %s", after.SourceType)
	}
	if after.CreatedAt != before.CreatedAt {
		t.Errorf("created_at changed")
	}
}

// updated_at is half of the sync cursor, so the server sets it rather than
// taking a clock it does not own from the body.
func TestEditMovesUpdatedAtForwardItself(t *testing.T) {
	h, db := newServer(t, fullConfig())
	id := storedNote(t, h, `{"project":"evomem","content":"first"}`)
	before, err := db.Get(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}

	w := edit(t, h, id, `{"content":"second","updated_at":"1999-01-01T00:00:00Z"}`, token)
	if w.Code != http.StatusOK {
		t.Fatalf("%d %s", w.Code, w.Body)
	}

	after, err := db.Get(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	if !after.UpdatedAt.After(before.UpdatedAt) {
		t.Errorf("updated_at went from %s to %s", before.UpdatedAt, after.UpdatedAt)
	}
}

func TestEditReplacesMetadataAndCanLeaveContentAlone(t *testing.T) {
	h, db := newServer(t, fullConfig())
	id := storedNote(t, h, `{"project":"evomem","content":"the words","metadata":{"pinned":true}}`)

	w := edit(t, h, id, `{"metadata":{"pinned":false,"colour":"red"}}`, token)
	if w.Code != http.StatusOK {
		t.Fatalf("%d %s", w.Code, w.Body)
	}

	note, err := db.Get(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	if note.Content != "the words" {
		t.Errorf("content = %q; metadata-only edit changed it", note.Content)
	}
	if note.Metadata["pinned"] != false || note.Metadata["colour"] != "red" {
		t.Errorf("metadata = %v", note.Metadata)
	}
}

// A note the mirror no longer has is reported, never recreated: a delete that
// undoes itself on the next sync is the worst outcome available (ADR-0019).
func TestEditOfAMissingNoteIs404AndWritesNothing(t *testing.T) {
	h, db := newServer(t, fullConfig())

	before, err := db.Count(t.Context(), database.ListOptions{})
	if err != nil {
		t.Fatal(err)
	}

	w := edit(t, h, "01M4D3H3HNMFM69N4MHNAYBZ1Z", `{"content":"resurrect me"}`, token)
	if w.Code != http.StatusNotFound {
		t.Fatalf("%d %s", w.Code, w.Body)
	}

	after, err := db.Count(t.Context(), database.ListOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if after != before {
		t.Errorf("a 404 created a note: %d then %d", before, after)
	}
}

func TestEditRefusesWhatItCannotActOn(t *testing.T) {
	h, _ := newServer(t, fullConfig())
	id := storedNote(t, h, `{"project":"evomem","content":"first"}`)

	for name, body := range map[string]string{
		"neither field": `{}`,
		"empty content": `{"content":"   "}`,
		"not an object": `[]`,
		"not json":      `nonsense`,
		"null content":  `{"content":null}`,
	} {
		w := edit(t, h, id, body, token)
		if w.Code != http.StatusBadRequest {
			t.Errorf("%s: %d, want 400 (%s)", name, w.Code, w.Body)
		}
	}
}

func TestEditRefusesAnIdentifierItCannotTrust(t *testing.T) {
	h, _ := newServer(t, fullConfig())
	for _, id := range []string{"not-a-ulid", "..%2F..%2Fetc", "01M4D3H3HNMFM69N4MHNAYBZ"} {
		w := edit(t, h, id, `{"content":"x"}`, token)
		if w.Code != http.StatusBadRequest {
			t.Errorf("id %q: %d, want 400", id, w.Code)
		}
	}
}

func TestEditRejectsBadCredentials(t *testing.T) {
	h, db := newServer(t, fullConfig())
	id := storedNote(t, h, `{"project":"evomem","content":"first"}`)

	for _, bearer := range []string{"", "wrong-token", token + "x"} {
		w := edit(t, h, id, `{"content":"second"}`, bearer)
		if w.Code != http.StatusUnauthorized {
			t.Errorf("bearer %q: %d, want 401", bearer, w.Code)
		}
	}

	note, err := db.Get(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	if note.Content != "first" {
		t.Errorf("an unauthorized request changed the note to %q", note.Content)
	}
}

// No token, no endpoint — the posture every endpoint in this package shares.
func TestEditIsNotServedWithoutAToken(t *testing.T) {
	h, _ := newServer(t, Config{TelegramSecret: telegramSecret, TelegramProject: "evomem"})
	if w := edit(t, h, "01M4D3H3HNMFM69N4MHNAYBZ1Z", `{"content":"x"}`, token); w.Code != http.StatusNotFound {
		t.Errorf("%d, want 404", w.Code)
	}
}

// An edit arrives under the user's own token, like /ingest, so it is not
// third-party text and carries no taint.
func TestEditDoesNotTaintTheNote(t *testing.T) {
	h, db := newServer(t, fullConfig())
	id := storedNote(t, h, `{"project":"evomem","content":"first"}`)

	if w := edit(t, h, id, `{"content":"second"}`, token); w.Code != http.StatusOK {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	note, err := db.Get(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	if note.Tainted() {
		t.Error("an edit under the user's own token was marked tainted")
	}
}

// Where a note came from, and whether a person endorsed it, are not a client's
// to say. A body that leaves the marks out does not clear them, one that
// states them does not set them, and everything else is replaced as before
// (ADR-0052).
func TestEditKeepsTheProvenanceTheStoreHolds(t *testing.T) {
	marks := func(n *models.Note) map[string]any {
		return map[string]any{
			"tainted": n.Metadata["tainted"], "origin": n.Metadata["origin"],
			"was_tainted": n.Metadata["was_tainted"], "endorsed_at": n.Metadata["endorsed_at"],
		}
	}
	bodies := map[string]string{
		"left out":  `{"metadata":{"colour":"red"}}`,
		"null":      `{"metadata":null}`,
		"set false": `{"metadata":{"colour":"red","tainted":false,"origin":"me"}}`,
		"claimed":   `{"metadata":{"tainted":true,"origin":"x","was_tainted":true,"endorsed_at":"2020-01-01T00:00:00Z"}}`,
	}
	for state, prepare := range map[string]func(*models.Note){
		"tainted":  func(n *models.Note) { n.MarkTainted("jira") },
		"endorsed": func(n *models.Note) { n.MarkTainted("jira"); n.Endorse(time.Now()) },
		"own":      func(*models.Note) {},
	} {
		for name, body := range bodies {
			t.Run(state+", "+name, func(t *testing.T) {
				h, db := newServer(t, fullConfig())
				n := &models.Note{ProjectID: "evomem", Content: "words", SourceType: models.SourceJira,
					Metadata: map[string]any{"pinned": true}}
				prepare(n)
				if err := db.Create(t.Context(), n); err != nil {
					t.Fatal(err)
				}
				want := marks(n)

				if w := edit(t, h, n.ID, body, token); w.Code != http.StatusOK && name != "null" {
					t.Fatalf("%d %s", w.Code, w.Body)
				}
				got, err := db.Get(t.Context(), n.ID)
				if err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(marks(got), want) {
					t.Errorf("marks are %v, want %v", marks(got), want)
				}
				if _, kept := got.Metadata["pinned"]; kept && name != "null" {
					t.Errorf("the rest of the metadata was not replaced: %v", got.Metadata)
				}
			})
		}
	}
}

func TestRoutesNameTheEditEndpoint(t *testing.T) {
	db, err := database.OpenMemory()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s, err := New(db, fullConfig())
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, route := range s.Routes() {
		if route == "PUT /notes/{id}" {
			found = true
		}
	}
	if !found {
		t.Errorf("routes = %v", s.Routes())
	}
}

func remove(t *testing.T, h http.Handler, id, bearer string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(http.MethodDelete, "/notes/"+id, nil)
	if bearer != "" {
		r.Header.Set("Authorization", "Bearer "+bearer)
	}
	return do(h, r)
}

func TestDeleteRemovesTheNoteAndLeavesATombstone(t *testing.T) {
	h, db := newServer(t, fullConfig())
	id := storedNote(t, h, `{"project":"evomem","content":"to delete"}`)

	if w := remove(t, h, id, token); w.Code != http.StatusNoContent {
		t.Fatalf("%d %s", w.Code, w.Body)
	}

	if _, err := db.Get(t.Context(), id); !errors.Is(err, database.ErrNotFound) {
		t.Errorf("the note is still there: %v", err)
	}
	// The tombstone is what carries the deletion on to the cloud copy; a
	// delete without one would be indistinguishable from a note that was
	// never here.
	deletions, _, err := db.PendingDeletions(t.Context(), database.Cursor{}, 10)
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, one := range deletions {
		if one.ID == id {
			found = true
		}
	}
	if !found {
		t.Errorf("no tombstone for %s: %v", id, deletions)
	}
}

// Reported, not silently accepted — the store's own rule. The phone reads it
// as "already gone" (ADR-0020).
func TestDeleteOfAMissingNoteIs404(t *testing.T) {
	h, _ := newServer(t, fullConfig())
	if w := remove(t, h, "01M4D3H3HNMFM69N4MHNAYBZ1Z", token); w.Code != http.StatusNotFound {
		t.Errorf("%d, want 404", w.Code)
	}
}

func TestDeleteIsNotRepeatable(t *testing.T) {
	h, _ := newServer(t, fullConfig())
	id := storedNote(t, h, `{"project":"evomem","content":"to delete"}`)

	if w := remove(t, h, id, token); w.Code != http.StatusNoContent {
		t.Fatalf("first: %d", w.Code)
	}
	// The second says the identifier is no longer a note, which is the
	// truthful answer and the one the phone acts on.
	if w := remove(t, h, id, token); w.Code != http.StatusNotFound {
		t.Errorf("second: %d, want 404", w.Code)
	}
}

func TestDeleteRefusesAnIdentifierItCannotTrust(t *testing.T) {
	h, _ := newServer(t, fullConfig())
	for _, id := range []string{"not-a-ulid", "01M4D3H3HNMFM69N4MHNAYBZ"} {
		if w := remove(t, h, id, token); w.Code != http.StatusBadRequest {
			t.Errorf("id %q: %d, want 400", id, w.Code)
		}
	}
}

func TestDeleteRejectsBadCredentials(t *testing.T) {
	h, db := newServer(t, fullConfig())
	id := storedNote(t, h, `{"project":"evomem","content":"keep me"}`)

	for _, bearer := range []string{"", "wrong-token", token + "x"} {
		if w := remove(t, h, id, bearer); w.Code != http.StatusUnauthorized {
			t.Errorf("bearer %q: %d, want 401", bearer, w.Code)
		}
	}
	if _, err := db.Get(t.Context(), id); err != nil {
		t.Errorf("an unauthorized request deleted the note: %v", err)
	}
}

func TestDeleteIsNotServedWithoutAToken(t *testing.T) {
	h, _ := newServer(t, Config{TelegramSecret: telegramSecret, TelegramProject: "evomem"})
	if w := remove(t, h, "01M4D3H3HNMFM69N4MHNAYBZ1Z", token); w.Code != http.StatusNotFound {
		t.Errorf("%d, want 404", w.Code)
	}
}

func TestRoutesNameTheDeleteEndpoint(t *testing.T) {
	db, err := database.OpenMemory()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s, err := New(db, fullConfig())
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, route := range s.Routes() {
		if route == "DELETE /notes/{id}" {
			found = true
		}
	}
	if !found {
		t.Errorf("routes = %v", s.Routes())
	}
}
