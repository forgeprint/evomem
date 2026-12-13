# Evomem

Open-source, AI-ready memory infrastructure. Local-first: one static Go binary
with no runtime dependencies, a local SQLite store, and a Model Context
Protocol server so coding agents can search and recall project context.

## Layout

```text
apps/web, apps/mobile   the Flutter and web clients
core/api, core/mcp      the HTTP entrypoint and the MCP server
shared/models           the data model
shared/database         the SQLite store
docs                    the plan and the decision records
```

## Using it from a coding agent

```sh
claude mcp add evomem -- /absolute/path/to/evomem mcp
```

Or, over HTTP from `evomem serve`, with a device token — which is also how
Claude on the web, desktop or phone reaches it, through a tunnel:

```sh
claude mcp add --transport http evomem http://127.0.0.1:8787/mcp \
  --header "Authorization: Bearer evm_…"
```

Search is by words and, once a model is configured, by meaning too: "the
database froze" finds "veritabanı kilitlendi". `docker compose up` runs the
model beside the server, so no note leaves the machine for it; see
[docs/api.md](docs/api.md#searching-by-meaning).

Four tools read — `search_notes`, `get_note`, `get_project_context`,
`list_projects` — and `propose_note` suggests one. Five more group notes into
clusters (`list_clusters`, `get_cluster`, `create_cluster`, `update_cluster`,
`delete_cluster`); a cluster is a label, so those take effect at once. Nothing
an agent proposes is remembered until a person accepts it:

```sh
evomem review                 # what an agent suggested
evomem review -accept <id>    # store it as a note
```

or on the panel's Proposals screen.

See [docs/mcp.md](docs/mcp.md).

## Ingesting from elsewhere

```sh
evomem serve
```

`POST /ingest` for Apple Shortcuts and anything else, plus Telegram and Jira
webhook endpoints. Each needs its own secret in the environment, and an
endpoint whose secret is unset is not served. See [docs/api.md](docs/api.md).

### Markdown folders

```sh
evomem import -project vault ~/Obsidian/Vault   # every .md under it
evomem export ~/evomem-notes                    # one file per note
```

Import skips hidden folders such as `.obsidian` and `.git`, and does not
follow links. A file that matches a note's content exactly is not imported
again. A vault's own properties, such as `tags`, are kept with the note but
are not searched.

Export writes `<project>/<date>-<id>.md`, with the note in `evomem_`
properties at the top, and deletes nothing. Importing an exported file
matches it to its note by id. If the file was edited after export, the
edit comes back in, unless the note here is newer.

A file whose note was deleted here is skipped, not restored. On a machine
that syncs, run `evomem pull` before importing an old export: otherwise its
older copies are pushed over newer ones.

Notes are imported as your own. Pass `-tainted` for a folder somebody else
wrote. Every file then becomes a new, tainted note, and no `evomem_` line is
trusted. See
[ADR-0044](docs/adr/0044-markdown-import-and-export.md).

## Syncing and archiving

```sh
evomem sync -init-remote   # create the mirror's schema
evomem sync                # push changes every five minutes
evomem archive -dry-run    # what would be thinned out
```

`evomem sync` pushes one way: the local file is the authority and PostgreSQL
is a mirror. `evomem pull` and `evomem restore` bring the mirror's notes back.
Archiving holds back anything not yet synced. See [docs/sync.md](docs/sync.md).

## Installing

On macOS or Linux, the latest published release, checked against its
`SHA256SUMS`, into `~/.local/bin` (read the script first; it is short):

```sh
curl -fsSLO https://raw.githubusercontent.com/forgeprint/evomem/main/scripts/install.sh
sh install.sh            # or: sh install.sh v0.2.0
```

The phone app is installed from here onto your own phone, not from a store:
[docs/phone.md](docs/phone.md).

The server is also an image, `ghcr.io/forgeprint/evomem`, for amd64 and arm64,
published from a tag with a provenance attestation beside it (ADR-0048).

## Running it continuously

```sh
cp .env.example .env     # fill in three secrets
docker compose up -d
```

The web app on <http://localhost:8080>, the server on
<http://localhost:8787>, PostgreSQL beside them — all published on loopback.
The server keeps its notes in PostgreSQL; the phone keeps SQLite so it works
with no network and pushes one way into the server (ADR-0028). The command
line and `evomem mcp` use a file unless `EVOMEM_STORE_DSN` names that
PostgreSQL: an MCP client configured without it reads an empty file and
reports, confidently, that there are no notes. See
[docs/mcp.md](docs/mcp.md#pointing-it-at-the-right-store).

[docs/docker.md](docs/docker.md) has the rest.

## Building

```sh
./scripts/build.sh   # dist/evomem, CGO_ENABLED=0
./scripts/test.sh    # gofmt, go vet, go test
./scripts/ci.sh      # everything CI runs

./scripts/test-postgres.sh   # the sync transport and the store, on PostgreSQL
./scripts/test-race.sh       # the tests under the race detector; needs cgo
```

CI runs the last two as jobs of their own (ADR-0048).

Go 1.26 or newer. Nothing else: dependencies are vendored, so a build needs no
network and no module cache.

## Contributing

Commits are signed off under the [DCO](DCO); `./scripts/ci.sh` is every check
CI runs. See [CONTRIBUTING.md](CONTRIBUTING.md), and
[SECURITY.md](SECURITY.md) for the threat model and how to report a
vulnerability privately.

Decisions live in [docs/adr](docs/adr). The ones worth knowing before reading
the code: [ADR-0002](docs/adr/0002-no-new-dependencies.md) on dependencies,
[ADR-0009](docs/adr/0009-tainted-content.md) on third-party content reaching a
model, and [ADR-0012](docs/adr/0012-one-way-sync.md) on why sync goes one way.

## License

[Apache License 2.0](LICENSE).
