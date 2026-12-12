// Command evomem is the local entrypoint to the store.
//
// It exists at this stage so that the storage layer can be exercised by hand
// as well as by its tests. The MCP server and the HTTP entrypoint are
// subcommands added in later phases.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/forgeprint/evomem/core/mcp"
	"github.com/forgeprint/evomem/core/sync"
	"github.com/forgeprint/evomem/shared/audio"
	"github.com/forgeprint/evomem/shared/database"
	"github.com/forgeprint/evomem/shared/models"
)

// version is set by the linker in scripts/build.sh.
var version = "dev"

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stdin); err != nil {
		fmt.Fprintln(os.Stderr, "evomem:", err)
		os.Exit(1)
	}
}

const usage = `evomem - local-first memory for coding agents

usage:
  evomem version
  evomem init
  evomem add    -project <id> [-source <type>] [<text> | -]
  evomem search -query <text> [-project <id>] [-limit <n>]
  evomem embed  [-batch <n>]
  evomem duplicates [-project <id>] [-threshold <0-1>]
  evomem import [-project <id>] [-tainted] <folder>
  evomem export [-project <id>] <folder>
  evomem list   [-project <id>] [-limit <n>]
  evomem delete <id>
  evomem projects
  evomem review [-accept <id> | -reject <id>] [-status ]
  evomem endorse <id> [-dry-run]
  evomem clusters [-project <id>] [-show <id>] [-delete <id>]
  evomem connect [-add jira -project <id> -url <base> -account <email> -query <jql>]
                 [-add github -project <id> -query <owner/repo> [-url <enterprise api>]]
  evomem pull-sources
  evomem organize [-project <id>] [-dry-run]
  evomem tokens [-add <name> | -revoke <id>]
  evomem mcp    [-quiet]
  evomem serve  [-addr <host:port>]
  evomem sync   [-once] [-init-remote] [-interval <d>]
  evomem pull
  evomem restore [-confirm]
  evomem sync-status
  evomem transcribe [-batch <n>] [-dry-run] [-timeout <d>] [-retry <id>]
  evomem audio  [-convert]
  evomem archive [-months <n>] [-project <id>] [-vacuum] [-dry-run]

The mcp command speaks the Model Context Protocol on stdin and stdout; it is
what a coding agent starts, not something to run by hand. An agent can propose
a note through it, and review is where a person accepts or turns one down:
nothing an agent proposes is in memory until then.

clusters shows what an agent has grouped through the MCP tools. A grouping is
a label over notes that are already stored: it changes nothing a note says,
and deleting it takes the label off and leaves the notes.

organize is the other way to get one: a model connected with "connect -add
model" (an OpenAI-compatible server) or "connect -add anthropic" (Claude's
own API) is asked to group the notes nothing has grouped yet. It runs when it
is asked and never on a timer, it only ever adds groups, and with no model
connected it is off and no note leaves this machine. Pressing it does send
the text of those notes to whatever server the key points at.

Anything an adapter wrote is marked as coming from outside, and the MCP tools
tell a model so. endorse is how a person says they have read one and stand
behind it: the mark goes, the note records that it was there, and a machine
transcription stays marked as one. It cannot be undone.

tokens is how a device says it is yours. Evomem has no accounts and no
login: this is one person's memory on their own machine, and $EVOMEM_API_TOKEN
is the server's own key. A device token is one you can revoke on its own, so
losing a phone costs a phone rather than everything (ADR-0030). The secret is
shown once and the store keeps only a hash.

The store is $EVOMEM_DB, or ~/.evomem/evomem.db. With $EVOMEM_STORE_DSN set
it is that PostgreSQL instead, which is how the server runs; the file is what
a laptop uses, so the binary stays one thing with no runtime (ADR-0028).

$EVOMEM_STORE_DSN is not $EVOMEM_POSTGRES_DSN. The first is where the notes
live; the second is the mirror sync pushes them to.

serve reads its secrets from the environment, never from a flag:
  EVOMEM_API_TOKEN        bearer token for POST /ingest
  EVOMEM_PROJECT          project /ingest files a note under by default
  EVOMEM_TELEGRAM_SECRET  setWebhook's secret_token
  EVOMEM_TELEGRAM_PROJECT project Telegram notes are filed under
  EVOMEM_JIRA_SECRET      the Jira webhook's secret
  EVOMEM_JIRA_PROJECT     overrides the issue's own project key
  EVOMEM_ADDR             address to listen on
  EVOMEM_CORS_ORIGIN      origins a browser may call from; unset allows none
  EVOMEM_ACCESS_LOG       request lines: unset is stderr, off is none, a path
                          is a file kept to 10 MB plus one older
  EVOMEM_SECRET_KEY       32 bytes; what seals the tokens the panel stores

connect and pull-sources are the other direction of sync: a source somebody
else owns is pulled by calling their API, rather than waiting for a webhook.
A token is read from stdin and kept sealed in the store:
  EVOMEM_SECRET_KEY       32 bytes; what seals the stored tokens

sync reads its connection string from the environment for the same reason:
  EVOMEM_POSTGRES_DSN     postgres://user:password@host:5432/db

transcribe is off until it is given a service, and does nothing without one:
  EVOMEM_TRANSCRIPTION_URL       an OpenAI-compatible server; unset means off
  EVOMEM_TRANSCRIPTION_TOKEN     bearer token, if the service wants one
  EVOMEM_TRANSCRIPTION_MODEL     model name in the request (default whisper-1)
  EVOMEM_TRANSCRIPTION_LANGUAGE  ISO-639-1 hint, such as tr
  EVOMEM_TELEGRAM_BOT_TOKEN      needed to download what Telegram holds
  EVOMEM_TELEGRAM_API_URL        a self-hosted Bot API server, if not Telegram's

search finds notes by their words, and by their meaning too once a model is
configured; serve keeps every note's vector current in the background, and
embed does it once from here. With no model, search is by words alone and no
note text goes anywhere:
  EVOMEM_EMBEDDING_URL           an OpenAI-compatible server; unset means off
  EVOMEM_EMBEDDING_MODEL         model name (default snowflake-arctic-embed2:568m)
  EVOMEM_EMBEDDING_TOKEN         bearer token, if the server wants one
  EVOMEM_EMBEDDING_QUERY_PREFIX  put before a query, never a note (default
                                 "query: ", which that model wants)
  EVOMEM_EMBEDDING_MIN_SIMILARITY  how similar a note has to be to be found by
                                 meaning (default 0.25, measured for that model)

An endpoint whose secret is unset is not served at all.
`

func run(args []string, out io.Writer, in io.Reader) error {
	if len(args) == 0 {
		fmt.Fprint(out, usage)
		return nil
	}

	cmd, rest := args[0], args[1:]
	switch cmd {
	case "version":
		fmt.Fprintln(out, version)
		return nil
	case "help", "-h", "--help":
		fmt.Fprint(out, usage)
		return nil
	case "init":
		return cmdInit(out)
	case "add":
		return cmdAdd(rest, out, in)
	case "embed":
		return cmdEmbed(rest, out)
	case "duplicates":
		return cmdDuplicates(rest, out)
	case "import":
		return cmdImport(rest, out)
	case "export":
		return cmdExport(rest, out)
	case "search":
		return cmdSearch(rest, out)
	case "list":
		return cmdList(rest, out)
	case "projects":
		return cmdProjects(out)
	case "delete":
		return cmdDelete(rest, out)
	case "review":
		return cmdReview(rest, out)
	case "mcp":
		return cmdMCP(rest, out, in)
	case "serve":
		return cmdServe(rest, out)
	case "archive":
		return cmdArchive(rest, out)
	case "sync-status":
		return cmdSyncStatus(rest, out)
	case "transcribe":
		return cmdTranscribe(rest, out)
	case "audio":
		return cmdAudio(rest, out)
	case "endorse":
		return cmdEndorse(rest, out)
	case "clusters":
		return cmdClusters(rest, out)
	case "connect":
		return cmdConnect(rest, out, in)
	case "pull-sources":
		return cmdPullSources(rest, out)
	case "organize":
		return cmdOrganize(rest, out)
	case "tokens":
		return cmdTokens(rest, out)
	case "sync":
		return cmdSync(rest, out)
	case "pull":
		return cmdPull(rest, out)
	case "restore":
		return cmdRestore(rest, out)
	default:
		return fmt.Errorf("unknown command %q; run evomem help", cmd)
	}
}

func cmdPull(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("pull", flag.ContinueOnError)
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return errors.New("pull takes no arguments")
	}

	if os.Getenv("EVOMEM_POSTGRES_DSN") == "" {
		return errors.New("EVOMEM_POSTGRES_DSN is not set")
	}

	ctx := context.Background()

	remote, err := sync.OpenPostgres(ctx, os.Getenv("EVOMEM_POSTGRES_DSN"))
	if err != nil {
		return err
	}
	defer remote.Close()

	db, err := openStore()
	if err != nil {
		return err
	}
	defer db.Close()

	worker, err := sync.New(db, remote, sync.Config{})
	if err != nil {
		return err
	}

	cursor, err := worker.Pull(ctx)
	if err != nil {
		return err
	}

	fmt.Fprintf(out, "pulled: cursor now at %s %s\n", cursor.UpdatedAt.Format(time.RFC3339), cursor.ID)
	return nil
}

func cmdRestore(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("restore", flag.ContinueOnError)
	confirm := fs.Bool("confirm", false, "confirm this destructive operation")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return errors.New("restore takes no arguments")
	}
	if !*confirm {
		return errors.New("restore is destructive; pass -confirm to proceed")
	}

	if os.Getenv("EVOMEM_POSTGRES_DSN") == "" {
		return errors.New("EVOMEM_POSTGRES_DSN is not set")
	}

	ctx := context.Background()

	remote, err := sync.OpenPostgres(ctx, os.Getenv("EVOMEM_POSTGRES_DSN"))
	if err != nil {
		return err
	}
	defer remote.Close()

	db, err := openStore()
	if err != nil {
		return err
	}
	defer db.Close()

	worker, err := sync.New(db, remote, sync.Config{})
	if err != nil {
		return err
	}

	if err := worker.Restore(ctx); err != nil {
		return err
	}

	fmt.Fprintln(out, "restored from remote")
	return nil
}

func cmdInit(out io.Writer) error {
	db, err := openStore()
	if err != nil {
		return err
	}
	defer db.Close()

	fmt.Fprintf(out, "store ready at %s\n", db.Path())
	return nil
}

func cmdAdd(args []string, out io.Writer, in io.Reader) error {
	fs := flag.NewFlagSet("add", flag.ContinueOnError)
	project := fs.String("project", "", "project the note belongs to")
	source := fs.String("source", string(models.SourceManual), "what produced the note")
	if err := fs.Parse(args); err != nil {
		return err
	}

	content, err := readContent(fs.Args(), in)
	if err != nil {
		return err
	}

	db, err := openStore()
	if err != nil {
		return err
	}
	defer db.Close()

	n := &models.Note{
		ProjectID:  *project,
		Content:    content,
		SourceType: models.SourceType(*source),
	}
	if err := db.Create(context.Background(), n); err != nil {
		return err
	}
	fmt.Fprintln(out, n.ID)
	return nil
}

func readContent(args []string, in io.Reader) (string, error) {
	if len(args) == 1 && args[0] == "-" {
		data, err := io.ReadAll(in)
		if err != nil {
			return "", fmt.Errorf("reading standard input: %w", err)
		}
		return strings.TrimSpace(string(data)), nil
	}
	if len(args) == 0 {
		return "", errors.New("no text given; pass it as an argument or pipe it with -")
	}
	return strings.Join(args, " "), nil
}

func cmdSearch(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("search", flag.ContinueOnError)
	query := fs.String("query", "", "what to search for")
	project := fs.String("project", "", "narrow to one project")
	limit := fs.Int("limit", 20, "how many hits at most")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *query == "" {
		return errors.New("-query is required")
	}

	db, err := openStore()
	if err != nil {
		return err
	}
	defer db.Close()

	searcher, _ := searcherFor(db, os.Stderr)
	hits, err := searcher.Search(context.Background(), database.SearchQuery{
		Text:      *query,
		ProjectID: *project,
		Limit:     *limit,
	})
	if err != nil {
		return err
	}
	if hits == nil {
		hits = []database.SearchHit{}
	}
	return writeJSON(out, hits)
}

func cmdList(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("list", flag.ContinueOnError)
	project := fs.String("project", "", "narrow to one project")
	source := fs.String("source", "", "narrow to one source")
	limit := fs.Int("limit", 20, "how many notes at most")
	if err := fs.Parse(args); err != nil {
		return err
	}

	db, err := openStore()
	if err != nil {
		return err
	}
	defer db.Close()

	notes, err := db.List(context.Background(), database.ListOptions{
		ProjectID:  *project,
		SourceType: models.SourceType(*source),
		Limit:      *limit,
	})
	if err != nil {
		return err
	}
	if notes == nil {
		notes = []*models.Note{}
	}
	return writeJSON(out, notes)
}

func cmdProjects(out io.Writer) error {
	db, err := openStore()
	if err != nil {
		return err
	}
	defer db.Close()

	projects, err := db.Projects(context.Background())
	if err != nil {
		return err
	}
	if projects == nil {
		projects = []database.ProjectSummary{}
	}
	return writeJSON(out, projects)
}

func cmdDelete(args []string, out io.Writer) error {
	if len(args) != 1 {
		return errors.New("delete takes one note id")
	}

	db, err := openStore()
	if err != nil {
		return err
	}
	defer db.Close()

	if err := db.Delete(context.Background(), args[0]); err != nil {
		return err
	}
	fmt.Fprintf(out, "deleted %s\n", args[0])
	return nil
}

// writeJSON is the only output format for anything structured. A note's
// content is arbitrary text, so a column layout would need escaping rules
// that JSON already has.
//
// Callers pass an empty slice rather than a nil one: a consumer parsing this
// should get [] for no results, never null.
func writeJSON(out io.Writer, v any) error {
	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func cmdMCP(args []string, out io.Writer, in io.Reader) error {
	fs := flag.NewFlagSet("mcp", flag.ContinueOnError)
	quiet := fs.Bool("quiet", false, "suppress stderr output")
	if err := fs.Parse(args); err != nil {
		return err
	}

	db, err := openStore()
	if err != nil {
		return err
	}
	defer db.Close()

	if !*quiet {
		fmt.Fprintf(os.Stderr, "evomem %s: MCP server on stdio\n", version)
		// Which memory this opened, every time. An agent pointed at a
		// laptop's file while the server writes to PostgreSQL reads an
		// empty store, and an empty store looks exactly like somebody
		// who has written nothing — the failure is silent unless this
		// line exists.
		fmt.Fprintf(os.Stderr, "store: %s\n", db.Path())
		if msg := reviewReminder(context.Background(), db); msg != "" {
			fmt.Fprintln(os.Stderr, msg)
		}
	}

	// The protocol owns stdout; anything the server says about itself went
	// to stderr above.
	server := mcp.New(context.Background(), db, version)
	log := io.Writer(os.Stderr)
	if *quiet {
		log = io.Discard
	}
	searcher, _ := searcherFor(db, log)
	server.SearchWith(searcher)
	return server.Serve(in, out)
}

// storeDSNEnv names the PostgreSQL the store lives in.
//
// Deliberately not EVOMEM_POSTGRES_DSN, which already means something else:
// the mirror core/sync pushes notes into (ADR-0012). Two different databases
// in two different roles, and one name for both would be a configuration
// mistake nobody could see — a laptop mirroring its notes into the server's
// store, or a server mirroring its store into itself.
const storeDSNEnv = "EVOMEM_STORE_DSN"

func openStore() (*database.DB, error) {
	db, err := openBackend()
	if err != nil {
		return nil, err
	}
	// So that deleting a note deletes its recording. Every command gets
	// this, not only the ones that delete: ADR-0018 keeps recordings after
	// transcription only on the condition that a delete reaches them, and
	// a command that forgot to wire it up would quietly break that.
	db.SetFiles(recordings())
	return db, nil
}

// openBackend picks the store this process talks to (ADR-0028).
//
// A DSN means PostgreSQL, which is what the server in Docker has. Nothing
// means the SQLite file, which is what a laptop running `evomem mcp` or
// `evomem add` has, and what keeps that a single binary with no runtime.
func openBackend() (*database.DB, error) {
	if dsn := os.Getenv(storeDSNEnv); dsn != "" {
		return database.OpenPostgres(context.Background(), dsn)
	}
	return database.Open(storePath())
}

func storePath() string {
	if dbPath := os.Getenv("EVOMEM_DB"); dbPath != "" {
		return dbPath
	}
	home, err := os.UserHomeDir()
	if err != nil {
		// Nothing useful to fall back to, and Open will say so with
		// the path it tried.
		return "evomem.db"
	}
	return filepath.Join(home, ".evomem", "evomem.db")
}

// recordings is the one place the audio directory is decided: beside the
// database, wherever that is.
//
// It converts what it is given into the one format every client can play,
// when there is an ffmpeg to do it with (ADR-0036). There usually is not:
// `evomem` is one static binary with no runtime dependencies, and a local
// install has whatever the machine happens to have. The server's image
// carries one on purpose. Either way the recording is kept.
func recordings() *audio.Store {
	store := audio.StoreBeside(storePath())
	converter := audio.FFmpeg{}
	if !converter.Available() {
		return store
	}
	return store.WithConverter(converter, func(noteID, from, to string, err error) {
		if err != nil {
			fmt.Fprintf(os.Stderr, "audio: %s stays %s: %v\n", noteID, from, err)
			return
		}
		fmt.Fprintf(os.Stderr, "audio: %s converted %s to %s\n", noteID, from, to)
	})
}
