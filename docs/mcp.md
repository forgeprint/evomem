# The Evomem MCP server

`evomem mcp` speaks the Model Context Protocol on stdin and stdout. A coding
agent starts it as a subprocess; it is not something to run by hand, except to
test it (see below). `evomem serve` answers the same tools over HTTP, on
`/mcp`, for an agent somewhere else (see [Over HTTP](#over-http-from-elsewhere)).

It implements both protocol eras: `2026-07-28` (stateless, per-request `_meta`,
`server/discover`) and `2025-11-25` (the `initialize` handshake). See
[ADR-0007](adr/0007-mcp-without-an-sdk.md) for why both.

## Tools

Ten tools. Four read notes and one proposes a note; nothing an agent sends
becomes a note without a person
([ADR-0008](adr/0008-read-only-tools.md),
[ADR-0013](adr/0013-proposals-need-a-person.md)). The other five group notes
into clusters, and those **do** write, immediately: a cluster is a label over
notes, it changes nothing a note says, and deleting it undoes it
([ADR-0023](adr/0023-clusters.md)).

### Notes

| Tool | Arguments | Returns |
| - | - | - |
| `search_notes` | `query`, and optionally `project_id`, `source_type`, `prefix`, `limit` | matching notes, best first, with the matching stretch marked; with a model configured, also notes that match by meaning ([below](#searching-by-meaning)) |
| `get_note` | `id`, and optionally `offset`, `length` | one note: whole up to 20,000 characters, otherwise in pieces with `total_chars` and the next `offset` |
| `get_project_context` | `project_id`, and optionally `source_type`, `limit`, `offset` | the project's notes, newest first, with `total` and the next `offset` |
| `list_projects` | none | every project with notes, a count, and when the newest was written |
| `propose_note` | `project_id`, `content`, and optionally `reason`, `tainted` | a proposal id, and `"remembered": false` |

### When a model is told to look

`server/discover` and `initialize` both carry `instructions`: a few sentences
saying what this memory is and when to search it, for a client that shows a
model only the tools' names. The text is in `core/mcp/instructions.go`.

### Clusters

| Tool | Arguments | Returns |
| - | - | - |
| `list_clusters` | optionally `project_id` | the groupings, most recently changed first, with their size |
| `get_cluster` | `id` | one grouping and its notes, newest first |
| `create_cluster` | `project_id`, `name`, and optionally `summary`, `note_ids` | the new cluster |
| `update_cluster` | `id`, and optionally `name`, `summary`, `add_note_ids`, `remove_note_ids` | the cluster as it now stands |
| `delete_cluster` | `id` | confirmation; the notes stay |

A person sees and edits the same clusters with `evomem clusters` and in the
app.

`query` is not a query language: operators and punctuation are stripped and
every word has to appear. When no note holds every one, a query of three to
eight words comes back with the notes that hold all but one, each marked
`partial` and the text saying so ([ADR-0045](adr/0045-recall-without-a-model-and-long-notes.md) §1).
Part of a word is found too: `veritaban` finds `Veritabanı` (§3). All results are bounded, and a note cut at 2000
characters is flagged `truncated` with a pointer to `get_note`.

A note longer than 20,000 characters (a Markdown file can be up to 4 MiB)
comes from `get_note` in pieces: each says `characters A to B of N` and the
offset to ask for next, and carries `total_chars`, `offset` and
`next_offset`. Offsets and lengths count characters, not bytes. A note that
fits comes whole, with none of these
([ADR-0045](adr/0045-recall-without-a-model-and-long-notes.md) §2).

## Configuring a client

### Give the client a binary that stays put

A client runs whatever is at the path it was given, every time it starts. So
the path has to be somewhere nothing else cleans up. Install the release:

```sh
sh scripts/install.sh            # into ~/.local/bin, checked against SHA256SUMS
```

or build from source and copy the result out of the tree:

```sh
./scripts/build.sh
install -m 755 dist/evomem ~/.local/bin/evomem
```

**Do not register `dist/evomem` itself.** `dist/` is gitignored, so a fresh
checkout has no binary, and `scripts/release.sh` runs `rm -rf dist`, so
cutting a release deletes the one that was there. Either way the client fails
before it says anything useful:

```text
evomem (ENOENT): no such file or directory, posix_spawn '…/dist/evomem'
```

That is not the server refusing; it is the file not being there.

An installed binary does not update itself. After a release you want the
client to see, run `install.sh` again — the client runs the binary on disk,
not the source.

### When it starts and the connection closes

```text
evomem (CONNECTION_CLOSED): Connection closed
```

The binary ran and exited before the handshake, which means it could not open
its store. The client shows nothing more; the reason is on stderr, and running
the registered command by hand prints it:

```sh
EVOMEM_STORE_DSN='…' ~/.local/bin/evomem mcp </dev/null
```

A `password authentication failed` there does not have to mean the password is
wrong. If the port in the DSN is published by some other project's PostgreSQL
— because this stack's `db` container lost the port to it and is down — the
server is authenticating against a database that has never heard of it. Check
who holds the port before changing the secret:

```sh
docker ps --format '{{.Names}}\t{{.Ports}}' | grep 5432
```

`POSTGRES_PORT` in `.env` moves this stack's database to a free port; the DSN
in the client's registration has to move with it.

### Pointing it at the right store

The server needs the binary and, optionally, a store. Without one it opens
`~/.evomem/evomem.db`.

- `EVOMEM_DB` for a local SQLite file.
- **`EVOMEM_STORE_DSN`** for the PostgreSQL the server uses (ADR-0028). If
  your notes live in the Docker setup, this is the one you want: with only
  `EVOMEM_DB` the client reads an empty or stale local file and reports, with
  complete confidence, that you have no notes.

Either way `evomem mcp` prints the store it opened on stderr, so the answer to
"which memory is this" is in the client's own logs:

```text
evomem dev: MCP server on stdio
store: postgres://127.0.0.1:5432/evomem
```

### Claude Code

```sh
claude mcp add evomem -- /absolute/path/to/evomem mcp
```

### A client configured by JSON

```json
{
  "mcpServers": {
    "evomem": {
      "command": "/absolute/path/to/evomem",
      "args": ["mcp"],
      "env": { "EVOMEM_STORE_DSN": "postgres://user:pass@127.0.0.1:5432/evomem?sslmode=disable" }
    }
  }
}
```

An absolute path, because the client's working directory is its own.

The DSN carries a password. A client's configuration file is on disk in the
clear, so this is a credential in a second place — worth knowing, and worth
using a PostgreSQL role that can reach nothing else.

## Over HTTP, from elsewhere

`evomem serve` answers the same tools on `POST /mcp`, over the Streamable
HTTP transport, for an agent that cannot start `evomem mcp` on this machine
— Claude on the web, the desktop app or a phone. It is the server's own
store, so there is no second configuration to get wrong
([ADR-0041](adr/0041-mcp-over-http.md)).

The credential is a device token, sent as `Authorization: Bearer`. Make one
for each client, so each can be revoked alone:

```sh
evomem tokens -add claude.ai
```

### Claude Code

```sh
claude mcp add --transport http evomem http://127.0.0.1:8787/mcp \
  --header "Authorization: Bearer evm_…"
```

### Claude (web, desktop, mobile)

A custom connector, with the token as a static `Authorization: Bearer`
header. Claude connects from Anthropic's cloud, not from the device, so the
URL has to be public HTTPS on port 443: put a tunnel in front of
`evomem serve`, as for the webhooks. The binary serves no TLS of its own.

**The tunnel exposes everything the token can do**, not only `/mcp`: reading
every note, and through the other routes, writing. That was already true for
the webhooks' tunnel.

### What it answers

- Both protocol eras, with no session. A request is placed in an era by its
  `MCP-Protocol-Version` header, or by being `initialize`; nothing is
  remembered between requests. A request with neither is a 400 that lists
  the versions spoken here.
- On 2026-07-28 the `Mcp-Method` and `Mcp-Name` headers have to match the
  body, and `_meta`'s version has to match the header; otherwise 400, code
  -32020.
- A notification is 202. `GET` and `DELETE` are 405: there is no stream and
  no session.
- An `Origin` header, when present, has to be one of `EVOMEM_CORS_ORIGIN`'s,
  or the answer is 403 before the token is looked at.
- A client that hangs up cancels the query it was waiting for.

```sh
M='"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":{}}'
curl -s http://127.0.0.1:8787/mcp \
  -H "Authorization: Bearer $TOKEN" \
  -H 'MCP-Protocol-Version: 2026-07-28' -H 'Mcp-Method: tools/list' \
  -d "{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"tools/list\",\"params\":{$M}}"
```

- A request missing a required `_meta` field is 400, code -32602
  ([ADR-0051](adr/0051-the-server-says-when-to-use-it.md)). A method that does
  not exist is 404, code -32601.

## Conformance to 2026-07-28

What the revision's changelog and the pages it changed require of a server
with tools and nothing else, read on 2026-12-22. Requirements on clients, and
on resources, prompts, subscriptions, extensions and OAuth, which this server
does not offer, are left out.

| Requirement | Here | Held by |
| - | - | - |
| No session; nothing inferred from an earlier request | yes | `TestModernRequestNeedsProtocolVersion`, `TestHTTPServesALegacyClientWithoutASession` |
| `server/discover` is implemented | yes | `TestDiscover` |
| `ttlMs` ≥ 0 and `cacheScope` on `server/discover` | yes | `TestDiscoverCarriesCachingHints` |
| `ttlMs` and `cacheScope` on `tools/list` | yes | `TestListTools` |
| Every result carries `resultType` | yes | `TestModernResultCarriesResultTypeAndServerInfo` |
| An unsupported version is -32022 with the supported list, 400 over HTTP | yes | `TestUnsupportedProtocolVersion`, `TestHTTPRefusesAVersionItDoesNotSpeak` |
| A missing required `_meta` field is -32602, 400 over HTTP | yes | `TestModernRequestNeedsClientCapabilities`, `TestHTTPRefusesARequestMissingRequiredMeta` |
| `ping` is gone | yes; answered in the legacy era only | `TestPingIsAnsweredInTheLegacyEraOnly`, `TestHTTPHasNoModernPing` |
| A notification is not answered; 202 over HTTP | yes | `TestNotificationsAreNotAnswered`, `TestHTTPAcknowledgesANotificationWithNoBody` |
| One message per line on stdout, and nothing else there | yes | `TestOneMessagePerLine` |
| An unknown method is 404 with -32601 over HTTP | yes | `TestHTTPSaysWhenAMethodDoesNotExist` |
| Headers that disagree with the body are 400 with -32020; encoded values are decoded first | yes | `TestHTTPRefusesHeadersThatDisagreeWithTheBody`, `TestHTTPDecodesAnEncodedName` |
| A missing `MCP-Protocol-Version` header is 400 with -32020 | **partly**: 400, but -32022 (ADR-0041 §3) | `TestHTTPRefusesAVersionItDoesNotSpeak` |
| A bad `Origin` is 403 | yes | `TestMCPRefusesAnOriginItWasNotToldAbout` |
| A client that disconnects has cancelled its request | yes | `TestHTTPRunsTheToolOnTheRequestsContext` |
| Over stdio, no message is sent for a cancelled request | **no** (ADR-0040) | — |
| Tool calls are rate limited | **no** | — |
| `inputSchema` is a JSON Schema object | yes | `TestListTools` |
| 2025-11-25: a handshake asking for another version is offered one spoken here | yes | `TestAnOlderHandshakeIsOfferedTheLegacyRevision` |
| `x-mcp-header`, `outputSchema`, multi round-trip requests | not used | — |

## Testing it from a terminal

The protocol is newline-delimited JSON, so a pipe is enough. Every modern
request must carry its version and the client's capabilities:

```sh
M='"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":{}}'

printf '%s\n' \
  "{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"server/discover\",\"params\":{$M}}" \
  "{\"jsonrpc\":\"2.0\",\"id\":2,\"method\":\"tools/list\",\"params\":{$M}}" \
  "{\"jsonrpc\":\"2.0\",\"id\":3,\"method\":\"tools/call\",\"params\":{$M,\"name\":\"list_projects\",\"arguments\":{}}}" \
  | evomem mcp -quiet
```

A legacy client opens with the handshake and sends no `_meta` after it:

```sh
printf '%s\n' \
  '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{}}}' \
  '{"jsonrpc":"2.0","method":"notifications/initialized"}' \
  '{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"list_projects","arguments":{}}}' \
  | evomem mcp -quiet
```

`-quiet` suppresses the one line on stderr that names the store. stdout carries
nothing but protocol messages either way.

## Searching by meaning

With `EVOMEM_EMBEDDING_URL` set, `search_notes` ranks by meaning as well as by
words, over stdio and over HTTP alike: "the database froze" finds
"veritabanı kilitlendi". The two rankings are merged; a note found only by
meaning has no matched words, so its snippet is how it begins. A `prefix`
search stays by words, and a model that is down leaves search by words rather
than failing it. A note has to be similar enough to count
(`EVOMEM_EMBEDDING_MIN_SIMILARITY`, 0.25 by default), so that a search about
something nobody wrote can still come back empty and mean "not in memory".
That is likelier, not promised: in a large store an unrelated note can come
close enough. A note that shares no word with the query is marked
`meaning_only`, with its `similarity`, and the text says it may not be about
the query ([ADR-0046](adr/0046-a-hit-found-by-meaning-alone-is-marked.md)).
See [api.md](api.md#searching-by-meaning) and
[ADR-0043](adr/0043-semantic-search-beside-full-text.md).

`evomem mcp` on a laptop reads the same variable. The compose file's model is
not published to the host, so a laptop has to point at a model of its own —
or search by words, which is what it does with the variable unset.

## Proposing

`propose_note` is the only tool that writes text, and what it writes is not memory.
A proposal goes into its own table: it cannot be searched, cannot be read back
by `get_note`, does not appear in `get_project_context`, and is never pushed to
the PostgreSQL mirror. The only path into `notes` is a person deciding, in a
terminal:

```sh
evomem review                    # what is waiting
evomem review -accept <id>       # store it as a note
evomem review -reject <id>       # turn it down
```

or on the panel's Proposals screen, which calls `GET /proposals` and
`POST /proposals/{id}/accept` on `evomem serve` ([api.md](api.md),
[ADR-0042](adr/0042-proposals-are-decided-from-the-panel-too.md)). No MCP tool accepts or rejects, over stdio or HTTP.

The queue holds at most 200 pending proposals; going over is a tool error that
tells the agent to stop rather than to rephrase. An identical proposal that is
still pending returns the one already waiting rather than a second.

`tainted` is the agent's own declaration that the content came from outside the
project — a web page, a chat message, someone else's document. It is
self-declared because the agent is the only party that knows, and
`evomem review` prints it where the person deciding will read it.

An accepted note is **not** marked tainted even if the proposal was: a person
read it and said yes. The claim is kept as `proposed_tainted` in the note's
metadata, next to `proposed_by` and `proposal_id`, and `accepted_by` says which
token accepted it — `terminal` for `evomem review`.

## What it does not do

No resources, no prompts, no sampling: `capabilities` says `tools` and nothing
else, and `listChanged` is `false` because the set is fixed at build time.

No tool writes a note, and there is no accept-with-edit: accept a proposal
as it stands, or reject it and write your own with `evomem add`. See
[ADR-0013](adr/0013-proposals-need-a-person.md).
