package api

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/forgeprint/evomem/shared/database"
	"github.com/forgeprint/evomem/shared/models"
)

func propose(t *testing.T, db *database.DB, content string, tainted bool) string {
	t.Helper()
	p := &database.Proposal{ProjectID: "evomem", Content: content, Reason: "worth keeping", ProposedBy: "claude 1"}
	if tainted {
		p.Metadata = map[string]any{models.MetaTainted: true}
	}
	if err := db.Propose(context.Background(), p); err != nil {
		t.Fatal(err)
	}
	return p.ID
}

type listedProposal struct {
	ID         string `json:"id"`
	Content    string `json:"content"`
	Reason     string `json:"reason"`
	ProposedBy string `json:"proposed_by"`
	Status     string `json:"status"`
	Tainted    bool   `json:"tainted"`
}

func listProposals(t *testing.T, h http.Handler, query string) []listedProposal {
	t.Helper()
	w := do(h, authed(t, http.MethodGet, "/proposals"+query, token))
	if w.Code != http.StatusOK {
		t.Fatalf("GET /proposals%s: %d %s", query, w.Code, w.Body)
	}
	var body struct {
		Proposals []listedProposal `json:"proposals"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	return body.Proposals
}

func TestTheQueueShowsWhatTheTerminalShowed(t *testing.T) {
	h, db := newServer(t, panelConfig())
	propose(t, db, "from a web page", true)
	propose(t, db, "from the project", false)

	list := listProposals(t, h, "")
	if len(list) != 2 {
		t.Fatalf("%d proposals, want 2", len(list))
	}
	tainted := 0
	for _, p := range list {
		if p.Reason != "worth keeping" || p.ProposedBy != "claude 1" || p.Status != database.ProposalPending {
			t.Errorf("a proposal is missing what a person decides on: %+v", p)
		}
		if p.Tainted {
			tainted++
		}
	}
	if tainted != 1 {
		t.Errorf("%d proposals say they are tainted, want 1", tainted)
	}

	if w := do(h, authed(t, http.MethodGet, "/proposals?status=maybe", token)); w.Code != http.StatusBadRequest {
		t.Errorf("an unknown status: %d, want 400", w.Code)
	}
}

func TestAcceptingOverHTTPSaysWhichDeviceSaidYes(t *testing.T) {
	h, db := newServer(t, panelConfig())
	id := propose(t, db, "keep this", false)
	phone := mintToken(t, h, "phone")

	w := post(t, h, "/proposals/"+id+"/accept", "", phone)
	if w.Code != http.StatusOK {
		t.Fatalf("accept: %d %s", w.Code, w.Body)
	}
	var body struct {
		Note struct {
			ID       string         `json:"id"`
			Metadata map[string]any `json:"metadata"`
		} `json:"note"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Note.Metadata["accepted_by"] != "phone" {
		t.Errorf("accepted_by is %v, want phone", body.Note.Metadata["accepted_by"])
	}
	if _, err := db.Get(context.Background(), body.Note.ID); err != nil {
		t.Errorf("the note is not in memory: %v", err)
	}

	if w := post(t, h, "/proposals/"+id+"/accept", "", phone); w.Code != http.StatusConflict {
		t.Errorf("accepting again: %d, want 409", w.Code)
	}
	if len(listProposals(t, h, "")) != 0 {
		t.Error("an accepted proposal is still in the queue")
	}
}

func TestRejectingOverHTTPKeepsTheRecord(t *testing.T) {
	h, db := newServer(t, panelConfig())
	id := propose(t, db, "not this", false)

	if w := post(t, h, "/proposals/"+id+"/reject", "", token); w.Code != http.StatusNoContent {
		t.Fatalf("reject: %d %s", w.Code, w.Body)
	}
	if n, _ := db.Count(context.Background(), database.ListOptions{}); n != 0 {
		t.Errorf("a rejection made %d notes", n)
	}
	if got := listProposals(t, h, "?status=rejected"); len(got) != 1 || got[0].ID != id {
		t.Errorf("rejected: %+v", got)
	}
	if w := post(t, h, "/proposals/"+id+"/reject", "", token); w.Code != http.StatusConflict {
		t.Errorf("rejecting again: %d, want 409", w.Code)
	}
}

func TestDecidingWhatIsNotThere(t *testing.T) {
	h, _ := newServer(t, panelConfig())
	for _, action := range []string{"accept", "reject"} {
		if w := post(t, h, "/proposals/not-a-ulid/"+action, "", token); w.Code != http.StatusBadRequest {
			t.Errorf("%s a bad id: %d, want 400", action, w.Code)
		}
		if w := post(t, h, "/proposals/"+models.NewULID()+"/"+action, "", token); w.Code != http.StatusNotFound {
			t.Errorf("%s a missing one: %d, want 404", action, w.Code)
		}
	}
}

func TestTheQueueNeedsTheToken(t *testing.T) {
	h, db := newServer(t, panelConfig())
	id := propose(t, db, "guarded", false)
	if w := do(h, authed(t, http.MethodGet, "/proposals", "")); w.Code != http.StatusUnauthorized {
		t.Errorf("listing without a token: %d", w.Code)
	}
	if w := post(t, h, "/proposals/"+id+"/accept", "", ""); w.Code != http.StatusUnauthorized {
		t.Errorf("accepting without a token: %d", w.Code)
	}
}

// With the access log off the name still reaches the note: it is not the
// log's to carry.
func TestAcceptedByDoesNotDependOnTheLog(t *testing.T) {
	cfg := panelConfig()
	cfg.AccessLog = nil
	h, db := newServer(t, cfg)
	id := propose(t, db, "quietly", false)
	w := post(t, h, "/proposals/"+id+"/accept", "", token)
	if w.Code != http.StatusOK {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	var body struct {
		Note struct {
			Metadata map[string]any `json:"metadata"`
		} `json:"note"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &body)
	if body.Note.Metadata["accepted_by"] != "environment" {
		t.Errorf("accepted_by is %v, want environment", body.Note.Metadata["accepted_by"])
	}
}
