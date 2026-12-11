// Package api is Evomem's HTTP entrypoint: the ingestion surface that
// adapters and automation triggers post to.
//
// It binds to the loopback interface by default. The webhook endpoints have
// to be reachable by Telegram and by Jira, which means a tunnel the user puts
// in front of it, and that is deliberate: this server has no TLS, no rate
// limiting and no account model, so it is not something to expose directly.
package api

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/forgeprint/evomem/core/api/adapters/jira"
	"github.com/forgeprint/evomem/core/api/adapters/telegram"
	"github.com/forgeprint/evomem/shared/database"
	"github.com/forgeprint/evomem/shared/models"
)

// DefaultAddr is where the server listens unless told otherwise. Loopback,
// not :8765, so a laptop on a café network is not running an open ingest
// endpoint by accident.
const DefaultAddr = "127.0.0.1:8765"

// Timeouts. An ingestion endpoint talks to the open internet through a
// tunnel, and a connection that is never closed is a connection that cannot
// be reused.
const (
	readTimeout     = 15 * time.Second
	writeTimeout    = 15 * time.Second
	idleTimeout     = 60 * time.Second
	shutdownTimeout = 10 * time.Second
)

// maxBody bounds a request body on the endpoints this package serves itself.
// The Jira adapter sets its own, because it has to buffer the whole body to
// check the signature.
const maxBody = 1 << 20

// Store is the part of the database this package needs.
type Store interface {
	Create(ctx context.Context, n *models.Note) error

	// Get is what the audio endpoint checks a note with before storing a
	// recording against its identifier, and what an edit reads before
	// changing it.
	Get(ctx context.Context, id string) (*models.Note, error)

	// Update replaces a note's content and metadata. Only PUT /notes/{id}
	// calls it (ADR-0019).
	Update(ctx context.Context, n *models.Note) error

	// Delete removes a note and leaves a tombstone, which is what carries
	// the deletion on to the cloud copy. Only DELETE /notes/{id} calls it
	// (ADR-0020).
	Delete(ctx context.Context, id string) error
}

// ChatProjectMap maps chat_id (string form of int64) to project_id.
// Empty map means all chats go to the default project.
type ChatProjectMap = telegram.ChatProjectMap

// Config is how a server is set up. Every secret is separate: a Telegram
// secret is chosen by setWebhook and a Jira secret by the webhook's own
// configuration, so there is no single credential that could cover both.
type Config struct {
	// Addr to listen on. Empty means DefaultAddr.
	Addr string

	// AccessLog is where one line per request goes, or nil for none.
	//
	// `evomem serve` points it at stderr. It exists because ten notes were
	// once deleted through this API and nothing could say by whom: the
	// store had the tombstones and the times, and there was no record of a
	// request anywhere (ADR-0035).
	AccessLog io.Writer

	// Token authenticates /ingest, the endpoint Apple Shortcuts and any
	// other automation posts to. Without it that endpoint is not served.
	Token string

	// DefaultProject is what /ingest files a note under when the request
	// does not say.
	DefaultProject string

	// TelegramSecret is the token passed to setWebhook's secret_token.
	// Without it, and a project, /telegram/webhook is not served.
	TelegramSecret  string
	TelegramProject string

	// TelegramChatProjects maps chat_id (string form of int64) to project_id.
	// If empty or nil, all chats use the default TelegramProject.
	TelegramChatProjects ChatProjectMap

	// JiraSecret is the secret configured on the Jira webhook. Without it
	// /jira/webhook is not served. JiraProject overrides the issue's own
	// project key and is normally empty.
	JiraSecret  string
	JiraProject string

	// CORSOrigins names the origins a browser may call the read side from,
	// comma-separated. Empty allows none: absent is off, not open, like
	// every other secret here. No wildcard is accepted — an endpoint that
	// serves somebody's memory to `*` is one any page they visit can read.
	CORSOrigins string

	// SecretKey seals the tokens the panel stores. Empty means the panel
	// can list and forget connections but cannot add one, and cannot pull:
	// without the key the stored tokens are unreadable (ADR-0025).
	SecretKey string

	// Pull runs every connection. Injected so this package does not import
	// the connectors: the panel's job is to ask, not to know how Jira
	// works. Nil means this server cannot pull.
	Pull PullFunc

	// Organize groups a project's ungrouped notes with the model somebody
	// connected in the panel. Injected for the same reason Pull is. Nil
	// means this server cannot group, which is different from no model
	// being connected: that is reported per request (ADR-0027).
	Organize OrganizeFunc

	// Recordings is where POST /ingest/audio puts an upload and where
	// GET /notes/{id}/audio reads one back. Nil means neither endpoint is
	// served: there is nowhere to put a recording, and ADR-0018 keeps
	// recordings only on the condition that deleting a note can reach
	// them.
	Recordings Recordings

	// MCP answers /mcp: the Model Context Protocol over Streamable HTTP,
	// for agents that cannot start `evomem mcp` on this machine
	// (ADR-0041). Nil means it is not served. Behind the same token as
	// every other route, and behind an Origin check before that.
	MCP http.Handler

	// Search answers GET /notes?q=. Nil means the store's own full-text
	// search; recall.Searcher adds ranking by meaning (ADR-0043).
	Search Searcher

	// OnWrite is called after a request that can change the store
	// answered with a success: something may need embedding. It is
	// called on the request's goroutine and must not block.
	OnWrite func()
}

// Searcher answers a search. The store is one.
type Searcher interface {
	Search(ctx context.Context, q database.SearchQuery) ([]database.SearchHit, error)
}

// Server is the HTTP entrypoint.
type Server struct {
	http        *http.Server
	listener    net.Listener // set by Listen
	store       Store
	reader      Reader
	search      Searcher
	syncer      Syncer
	connections Connections
	proposals   Proposals
	recordings  Recordings
	puller      PullFunc
	organizer   OrganizeFunc
	tokens      Tokens
	groupings   Groupings
	cfg         Config

	// routes is what was actually served, for the caller to report. A
	// silently missing endpoint is the failure this makes visible.
	routes []string
}

// New builds a server. An endpoint whose secret is missing is not registered
// at all, so the failure is a 404 at a known address rather than an open way
// to write to the user's memory.
//
// It is an error for nothing at all to be configured: a server with no
// endpoint is never what the user meant.
func New(store Store, cfg Config) (*Server, error) {
	if store == nil {
		return nil, errors.New("api: no store")
	}
	if cfg.Addr == "" {
		cfg.Addr = DefaultAddr
	}

	s := &Server{store: store, cfg: cfg}
	// Every caller passes a *database.DB, which is both. Taking them as two
	// interfaces is what keeps each half honest about what it touches.
	if reader, ok := store.(Reader); ok {
		s.reader = reader
		s.search = reader
	}
	if cfg.Search != nil {
		s.search = cfg.Search
	}
	if syncer, ok := store.(Syncer); ok {
		s.syncer = syncer
	}
	if connections, ok := store.(Connections); ok {
		s.connections = connections
	}
	if proposals, ok := store.(Proposals); ok {
		s.proposals = proposals
	}
	if tokens, ok := store.(Tokens); ok {
		s.tokens = tokens
	}
	if groupings, ok := store.(Groupings); ok {
		s.groupings = groupings
	}
	s.puller = cfg.Pull
	s.organizer = cfg.Organize
	mux := http.NewServeMux()

	// Unauthenticated on purpose, and says nothing but that the process is
	// up. It is what a tunnel and a launch agent check.
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		fmt.Fprintln(w, `{"status":"ok"}`)
	})

	if cfg.Token != "" {
		mux.Handle("POST /ingest", s.authenticated(http.HandlerFunc(s.handleIngest)))
		s.routes = append(s.routes, "POST /ingest")

		// An edit is a different act from an arrival, so it is a different
		// method on a different path rather than a third body shape on
		// /ingest (ADR-0019). Same token: one credential already meant
		// arbitrary writes.
		mux.Handle("PUT /notes/{id}", s.authenticated(http.HandlerFunc(s.handleEdit)))
		s.routes = append(s.routes, "PUT /notes/{id}")

		// The first irreversible thing this token can do (ADR-0020).
		mux.Handle("DELETE /notes/{id}", s.authenticated(http.HandlerFunc(s.handleDelete)))
		s.routes = append(s.routes, "DELETE /notes/{id}")

		// The review queue (ADR-0042): what agents proposed, and the
		// decision. No MCP tool reaches these; a token does.
		if s.proposals != nil {
			mux.Handle("GET /proposals", s.authenticated(http.HandlerFunc(s.handleListProposals)))
			mux.Handle("POST /proposals/{id}/accept", s.authenticated(http.HandlerFunc(s.handleAcceptProposal)))
			mux.Handle("POST /proposals/{id}/reject", s.authenticated(http.HandlerFunc(s.handleRejectProposal)))
			s.routes = append(s.routes,
				"GET /proposals", "POST /proposals/{id}/accept", "POST /proposals/{id}/reject")
		}

		// MCP for agents elsewhere (ADR-0041). GET and DELETE reach the
		// handler too, so the 405 is the transport's own answer.
		if cfg.MCP != nil {
			h := knownOrigin(corsOrigins(cfg.CORSOrigins), s.authenticated(cfg.MCP))
			for _, route := range []string{"POST /mcp", "GET /mcp", "DELETE /mcp"} {
				mux.Handle(route, h)
				s.routes = append(s.routes, route)
			}
		}

		// The read side (ADR-0024). Only when the store can answer: every
		// caller passes a *database.DB, and a store that cannot read is a
		// test double that should not advertise routes it has not got.
		// The panel (ADR-0026). The one route set that holds other
		// people's credentials.
		if s.connections != nil {
			mux.Handle("GET /connections", s.authenticated(http.HandlerFunc(s.handleListConnections)))
			mux.Handle("POST /connections", s.authenticated(http.HandlerFunc(s.handleConnect)))
			mux.Handle("DELETE /connections/{id}", s.authenticated(http.HandlerFunc(s.handleForget)))
			mux.Handle("POST /connections/pull", s.authenticated(http.HandlerFunc(s.handlePull)))
			s.routes = append(s.routes,
				"GET /connections", "POST /connections",
				"DELETE /connections/{id}", "POST /connections/pull")

			// Which devices can get in (ADR-0030). Beside the
			// connections because the panel manages both, and
			// behind the same token: a credential that could not
			// make another one would need a second way in.
			if s.tokens != nil {
				mux.Handle("GET /tokens", s.authenticated(http.HandlerFunc(s.handleListTokens)))
				mux.Handle("POST /tokens", s.authenticated(http.HandlerFunc(s.handleNewToken)))
				mux.Handle("DELETE /tokens/{id}", s.authenticated(http.HandlerFunc(s.handleRevokeToken)))
				s.routes = append(s.routes,
					"GET /tokens", "POST /tokens", "DELETE /tokens/{id}")
			}

			// The other button (ADR-0027). Registered beside the
			// pull because it reads the same keyring, and it is
			// the panel that presses both.
			mux.Handle("POST /organize", s.authenticated(http.HandlerFunc(s.handleOrganize)))
			s.routes = append(s.routes, "POST /organize")
		}

		if s.reader != nil {
			mux.Handle("GET /notes", s.authenticated(http.HandlerFunc(s.handleListNotes)))
			mux.Handle("GET /clusters", s.authenticated(http.HandlerFunc(s.handleListClusters)))
			mux.Handle("GET /clusters/{id}", s.authenticated(http.HandlerFunc(s.handleGetCluster)))

			// Changing one, for the app. The authority split is
			// unchanged: a cluster still lives on the server, and
			// this is a client asking it to change one — the same
			// act the MCP agent already performs, through a
			// different door (ADR-0024's amendment).
			if s.groupings != nil {
				mux.Handle("PUT /clusters/{id}", s.authenticated(http.HandlerFunc(s.handleEditCluster)))
				mux.Handle("DELETE /clusters/{id}", s.authenticated(http.HandlerFunc(s.handleDeleteCluster)))
				s.routes = append(s.routes,
					"PUT /clusters/{id}", "DELETE /clusters/{id}")
			}
			s.routes = append(s.routes,
				"GET /notes", "GET /clusters", "GET /clusters/{id}")
		}

		// The pull side, for a device keeping a copy rather than
		// looking at a view (ADR-0034). Behind the same token as
		// everything else that reads.
		if s.syncer != nil {
			mux.Handle("GET /sync/notes", s.authenticated(http.HandlerFunc(s.handlePullNotes)))
			mux.Handle("GET /sync/deletions", s.authenticated(http.HandlerFunc(s.handlePullDeletions)))
			s.routes = append(s.routes, "GET /sync/notes", "GET /sync/deletions")
		}

		// Only with somewhere to put a recording. Served under the
		// same token as /ingest, because it is the second half of one
		// upload by one sender (ADR-0018), and not wrapped in
		// `authenticated`: that bounds the body at 1 MiB, and this is
		// the one endpoint that may not be.
		if cfg.Recordings != nil {
			s.recordings = cfg.Recordings
			mux.Handle("POST /ingest/audio", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				who, ok := s.authorized(r)
				if !ok {
					http.Error(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				s.handleAudio(w, withWho(r, who))
			}))
			// Reading one back is ordinary: the token guards it
			// like every other read (ADR-0029).
			mux.Handle("GET /notes/{id}/audio",
				s.authenticated(http.HandlerFunc(s.handleGetAudio)))
			s.routes = append(s.routes,
				"POST /ingest/audio", "GET /notes/{id}/audio")
		}
	}

	if cfg.TelegramSecret != "" && cfg.TelegramProject != "" {
		h, err := telegram.New(store, cfg.TelegramSecret, cfg.TelegramProject, cfg.TelegramChatProjects)
		if err != nil {
			return nil, err
		}
		mux.Handle("POST /telegram/webhook", limitBody(h))
		s.routes = append(s.routes, "POST /telegram/webhook")
	}

	if cfg.JiraSecret != "" {
		h, err := jira.New(store, cfg.JiraSecret, cfg.JiraProject)
		if err != nil {
			return nil, err
		}
		// No limitBody here: the adapter has to read the whole body to
		// check the signature and bounds it itself.
		mux.Handle("POST /jira/webhook", h)
		s.routes = append(s.routes, "POST /jira/webhook")
	}

	if len(s.routes) == 0 {
		return nil, errors.New("api: nothing is configured; set a token or an adapter secret")
	}

	// Outermost, so a request that never reaches a route — a 404, a
	// refused token — is recorded too. Those are the ones somebody asks
	// about afterwards.
	handler := logRequests(cfg.AccessLog, withCORS(announceWrites(cfg.OnWrite, mux), corsOrigins(cfg.CORSOrigins)))

	s.http = &http.Server{
		Addr:              cfg.Addr,
		Handler:           handler,
		ReadTimeout:       readTimeout,
		ReadHeaderTimeout: readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
	}
	return s, nil
}

// Routes is what the server serves, in the order it registered them.
func (s *Server) Routes() []string { return s.routes }

// Addr is where the server listens.
func (s *Server) Addr() string { return s.cfg.Addr }

// Handler exposes the mux, for tests.
func (s *Server) Handler() http.Handler { return s.http.Handler }

// ListenAndServe is Listen, then Serve.
func (s *Server) ListenAndServe(ctx context.Context) error {
	if err := s.Listen(); err != nil {
		return err
	}
	return s.Serve(ctx)
}

// Listen binds the address. After it returns, Addr is the address bound and
// a connection to it waits to be served rather than being refused, so a
// caller can announce the address and the announcement is true.
func (s *Server) Listen() error {
	listener, err := net.Listen("tcp", s.cfg.Addr)
	if err != nil {
		return fmt.Errorf("api: listening on %s: %w", s.cfg.Addr, err)
	}
	// A port of 0 means the kernel chose one, and the caller has to be
	// able to find out which.
	s.cfg.Addr = listener.Addr().String()
	if s.http != nil {
		s.http.Addr = s.cfg.Addr
	}
	s.listener = listener
	return nil
}

// Serve serves on what Listen bound until ctx is cancelled, then stops,
// giving requests in flight a moment to finish.
func (s *Server) Serve(ctx context.Context) error {
	listener := s.listener
	if listener == nil {
		return errors.New("api: Serve before Listen")
	}

	errs := make(chan error, 1)
	go func() {
		err := s.http.Serve(listener)
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
		errs <- err
	}()

	select {
	case err := <-errs:
		return err
	case <-ctx.Done():
		stop, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()
		return s.http.Shutdown(stop)
	}
}

// authenticated requires the environment's token or a device token.
func (s *Server) authenticated(next http.Handler) http.Handler {
	return limitBody(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		who, ok := s.authorized(r)
		if !ok {
			// No WWW-Authenticate challenge: there is nothing for a
			// browser to prompt for, and this is not a login.
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		r = withWho(r, who)
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), authorisedAsKey{}, who)))
	}))
}

type authorisedAsKey struct{}

// authorisedAs is the name the request's token was let in as: the device
// token's, or `environment`. A handler that records who did something reads
// it here rather than from the access log, which may be off.
func authorisedAs(r *http.Request) string {
	who, _ := r.Context().Value(authorisedAsKey{}).(string)
	return who
}

// authorized checks the bearer token in constant time.
// authorized accepts the environment's token or an unrevoked device token
// (ADR-0030).
//
// The environment's is checked first and in constant time: it is the common
// case for the machine's own tooling, and it is the one that has to keep
// working so there is a way to make the first device token.
// It also returns a name for whoever was let in, for the access log: the
// name on the device token, or `environment` for the one in the server's own
// configuration. Never the token or any part of it.
func (s *Server) authorized(r *http.Request) (string, bool) {
	header := r.Header.Get("Authorization")
	scheme, presented, found := strings.Cut(header, " ")
	if !found || !strings.EqualFold(scheme, "Bearer") {
		return "", false
	}
	if constantTimeEqual(presented, s.cfg.Token) {
		return "environment", true
	}
	if s.tokens == nil {
		return "", false
	}

	token, err := s.tokens.TokenFor(r.Context(), presented)
	if err != nil {
		// Not found, revoked, or the store is unreachable. All three
		// mean the same thing to a request: no.
		return "", false
	}
	// Recorded so a person revoking one can tell which device is which.
	// A failure here must not refuse a request that was authorised.
	_ = s.tokens.TouchToken(r.Context(), token)
	return token.Name, true
}

// limitBody caps what a handler can be made to read.
func limitBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, maxBody)
		next.ServeHTTP(w, r)
	})
}

// readBody reads a bounded body, reporting a payload that was too large
// distinctly from one that could not be read.
func readBody(w http.ResponseWriter, r *http.Request) ([]byte, bool) {
	data, err := io.ReadAll(r.Body)
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			http.Error(w, "payload too large", http.StatusRequestEntityTooLarge)
			return nil, false
		}
		http.Error(w, "could not read the request", http.StatusBadRequest)
		return nil, false
	}
	return data, true
}

// secretKey reads the key the panel seals tokens with.
func (s *Server) secretKey() (database.SecretKey, error) {
	return database.ParseSecretKey(s.cfg.SecretKey)
}
