package api

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/forgeprint/evomem/shared/database"
	"github.com/forgeprint/evomem/shared/models"
)

// Proposals is the review queue: what agents suggested, and the decision on
// each (ADR-0042).
//
// Its own interface, like Connections: the methods that turn a suggestion
// into memory should say so in the type they ask for.
type Proposals interface {
	Proposals(ctx context.Context, opts database.ProposalOptions) ([]*database.Proposal, error)
	AcceptProposal(ctx context.Context, id, by string) (*models.Note, error)
	RejectProposal(ctx context.Context, id string) error
}

// proposalView is a proposal with its tainted claim said out loud, so the
// panel does not have to know which metadata key holds it.
type proposalView struct {
	*database.Proposal
	Tainted bool `json:"tainted"`
}

// handleListProposals answers what is waiting, or what was decided.
func (s *Server) handleListProposals(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	status := strings.TrimSpace(q.Get("status"))
	switch status {
	case "", database.ProposalPending, database.ProposalAccepted, database.ProposalRejected:
	default:
		http.Error(w, "status is pending, accepted or rejected", http.StatusBadRequest)
		return
	}
	limit := 0
	if raw := q.Get("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 0 {
			http.Error(w, "limit has to be a whole number", http.StatusBadRequest)
			return
		}
		limit = n
	}

	proposals, err := s.proposals.Proposals(r.Context(), database.ProposalOptions{
		Status: status, ProjectID: strings.TrimSpace(q.Get("project")), Limit: limit,
	})
	if err != nil {
		http.Error(w, "could not list the proposals", http.StatusInternalServerError)
		return
	}
	views := make([]proposalView, 0, len(proposals))
	for _, p := range proposals {
		views = append(views, proposalView{Proposal: p, Tainted: p.Tainted()})
	}
	writeReadJSON(w, map[string]any{"proposals": views})
}

// handleAcceptProposal turns a proposal into a note, recording which token
// said yes.
func (s *Server) handleAcceptProposal(w http.ResponseWriter, r *http.Request) {
	note, err := s.proposals.AcceptProposal(r.Context(), r.PathValue("id"), authorisedAs(r))
	if err != nil {
		writeDecisionError(w, err)
		return
	}
	writeReadJSON(w, map[string]any{"note": note})
}

// handleRejectProposal turns one down. The row is kept (ADR-0013).
func (s *Server) handleRejectProposal(w http.ResponseWriter, r *http.Request) {
	if err := s.proposals.RejectProposal(r.Context(), r.PathValue("id")); err != nil {
		writeDecisionError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func writeDecisionError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, models.ErrInvalidULID):
		http.Error(w, "the path has to name a proposal id", http.StatusBadRequest)
	case errors.Is(err, database.ErrNotFound):
		http.Error(w, "there is no such proposal", http.StatusNotFound)
	case errors.Is(err, database.ErrProposalDecided):
		http.Error(w, "this proposal was already decided", http.StatusConflict)
	default:
		http.Error(w, "could not decide the proposal", http.StatusInternalServerError)
	}
}
