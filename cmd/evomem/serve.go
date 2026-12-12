package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"

	"github.com/forgeprint/evomem/core/api"
	"github.com/forgeprint/evomem/core/connect"
	"github.com/forgeprint/evomem/core/embed"
	"github.com/forgeprint/evomem/core/mcp"
	"github.com/forgeprint/evomem/core/organize"
	"github.com/forgeprint/evomem/shared/database"
)

// cmdServe starts the HTTP server.
func cmdServe(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	addr := fs.String("addr", "", "address to listen on")
	if err := fs.Parse(args); err != nil {
		return err
	}

	// docker stop and systemd send SIGTERM. Caught, it lets requests in
	// flight finish and the deferred Close run; uncaught, it kills the
	// process where it stands. Caught from here, before anything is
	// printed, so there is no moment when the server says it is up and a
	// signal still kills it.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := openStore()
	if err != nil {
		return err
	}
	defer db.Close()

	// The same store over MCP, for an agent that cannot start `evomem mcp`
	// here (ADR-0041). Each request brings its own context; the one given
	// here is what stdio would use.
	mcpServer := mcp.New(ctx, db, version)

	requests, err := accessLog()
	if err != nil {
		return err
	}
	if f, ok := requests.(*logFile); ok {
		defer f.Close()
	}

	cfg := api.Config{
		Addr:                 getEnv("EVOMEM_ADDR", *addr),
		Token:                os.Getenv("EVOMEM_API_TOKEN"),
		DefaultProject:       os.Getenv("EVOMEM_PROJECT"),
		TelegramSecret:       os.Getenv("EVOMEM_TELEGRAM_SECRET"),
		TelegramProject:      os.Getenv("EVOMEM_TELEGRAM_PROJECT"),
		TelegramChatProjects: parseChatProjects(os.Getenv("EVOMEM_TELEGRAM_CHAT_PROJECTS")),
		JiraSecret:           os.Getenv("EVOMEM_JIRA_SECRET"),
		JiraProject:          os.Getenv("EVOMEM_JIRA_PROJECT"),
		CORSOrigins:          os.Getenv("EVOMEM_CORS_ORIGIN"),
		// One line per request, on stderr with everything else the
		// server says about itself, or in a file of its own that keeps
		// itself bounded. EVOMEM_ACCESS_LOG=off turns it off for somebody
		// who would rather not keep one (ADR-0035, ADR-0048).
		AccessLog: requests,
		SecretKey: os.Getenv("EVOMEM_SECRET_KEY"),
		Pull: func(ctx context.Context, key database.SecretKey) (connect.Result, error) {
			// The panel asks; this is where the connectors are named.
			return connect.Run(ctx, db, key, connect.Pullers(), io.Discard)
		},
		Organize: func(ctx context.Context, key database.SecretKey, project string, dryRun bool) (api.OrganizeResult, error) {
			// The panel asks; this is where the model is named.
			connections, err := db.Connections(ctx)
			if err != nil {
				return api.OrganizeResult{}, err
			}
			model, err := organize.FromConnection(connections, key)
			if errors.Is(err, organize.ErrNotConfigured) {
				return api.OrganizeResult{}, api.ErrNoModel
			}
			if err != nil {
				return api.OrganizeResult{}, err
			}
			r, err := organize.Run(ctx, db, model, project, dryRun, io.Discard)
			return api.OrganizeResult{
				Offered: r.Offered, Created: r.Created, Grouped: r.Grouped,
				Invented: r.Invented, Dropped: r.Dropped,
			}, err
		},
		Recordings: recordings(),
		MCP:        mcpServer,
	}

	// Search by meaning, and the worker that keeps it current, when a
	// model is configured (ADR-0043). Off, both are the store's own
	// full-text search and nothing runs in the background.
	searcher, client := searcherFor(db, os.Stderr)
	cfg.Search = searcher
	mcpServer.SearchWith(searcher)
	var worker sync.WaitGroup
	if client != nil {
		w := embed.NewWorker(db, client, os.Stderr)
		cfg.OnWrite = w.Notify
		worker.Add(1)
		go func() {
			defer worker.Done()
			w.Run(ctx)
		}()
		// The store closes after the worker has stopped, not under it.
		defer worker.Wait()
		defer stop()
	}

	server, err := api.New(db, cfg)
	if err != nil {
		return err
	}

	// Which memory this is serving, for the same reason the MCP server
	// says it: two processes on one machine can quietly open two
	// different stores.
	fmt.Fprintf(out, "store: %s\n", db.Path())
	// Listen before saying so: the line is what a supervisor or a test
	// waits for, and with port 0 it is the only place the port appears.
	if err := server.Listen(); err != nil {
		return err
	}
	fmt.Fprintf(out, "serving on %s\n", server.Addr())
	for _, r := range server.Routes() {
		fmt.Fprintf(out, "  %s\n", r)
	}

	return server.Serve(ctx)
}

func parseChatProjects(s string) api.ChatProjectMap {
	if s == "" {
		return nil
	}
	var m api.ChatProjectMap
	if err := json.Unmarshal([]byte(s), &m); err != nil {
		// Invalid JSON falls back to empty map
		return nil
	}
	return m
}

// getEnv prefers the environment, falling back to a flag's value.
func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// accessLog is where request lines go: stderr, nowhere when
// EVOMEM_ACCESS_LOG is "off", or the file it names, rotated at
// accessLogMaxBytes. stderr is left to whatever holds it, Docker or journald,
// to bound; a file only this process can (ADR-0048).
//
// On by default. The cost of keeping it is a line per request on stderr; the
// cost of not keeping it was a day when ten notes were deleted through the
// API and the only honest answer to "by whom" was that nothing had recorded
// it.
func accessLog() (io.Writer, error) {
	where := strings.TrimSpace(os.Getenv("EVOMEM_ACCESS_LOG"))
	switch {
	case strings.EqualFold(where, "off"):
		return nil, nil
	case where == "":
		return os.Stderr, nil
	}
	return openLogFile(where, accessLogMaxBytes)
}
