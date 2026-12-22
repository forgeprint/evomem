# ADR-0041: MCP over HTTP, behind a device token

**Status:** accepted, amended by [ADR-0051](0051-the-server-says-when-to-use-it.md) · **Date:** 2026-12-06 · **Amends:** ADR-0007, ADR-0010,
ADR-0030, ADR-0040

## Context

The memory is meant to be offered to Claude, Claude Code and other agent
platforms (`docs/plan.md`, Faz 7). Until now it was offered over stdio only:
an agent on the same machine starts `evomem mcp`, which opens the store
directly. Claude on the web, on the desktop app and on a phone cannot do
that, and the server's notes live in PostgreSQL behind `evomem serve`
(ADR-0028), so an stdio client configured without `EVOMEM_STORE_DSN` reads an
empty file and says so with confidence.

What the other side needs, checked on 2026-12-06:

- **MCP 2026-07-28, Streamable HTTP**
  (<https://modelcontextprotocol.io/specification/2026-07-28/basic/transports/streamable-http.md>):
  one endpoint that takes POST; no sessions (`Mcp-Session-Id` is ignored,
  never minted); every POST carries `MCP-Protocol-Version`, `Mcp-Method`, and
  on `tools/call` `Mcp-Name`, and a header that does not match the body is a
  400 with code -32020. A notification is answered 202 with no body, an
  unknown version 400, an unknown method 404 with -32601, GET and DELETE 405.
  The server **must** validate `Origin` and answer 403 to a bad one. A
  client that disconnects has cancelled its request. Authorization is
  optional; when offered it is OAuth 2.1.
- **MCP 2025-11-25, Streamable HTTP**
  (<https://modelcontextprotocol.io/specification/2025-11-25/basic/transports.md>):
  the session id is a server's **may**; after `initialize` the client sends
  `MCP-Protocol-Version` on every request; an unsupported value is a 400.
- **Claude's custom connectors**
  (<https://claude.com/docs/connectors/building/authentication.md>, and the
  support article "Get started with custom connectors using remote MCP"):
  Claude connects from Anthropic's cloud, not the user's device, to a public
  HTTPS address on port 443, over Streamable HTTP. Besides OAuth it accepts
  **static headers**, including `Authorization: Bearer`, on custom connectors
  on every plan. A directory listing has further requirements, OAuth among
  them.
- **Claude Code** (<https://code.claude.com/docs/en/mcp>):
  `claude mcp add --transport http <name> <url> --header "Authorization: Bearer …"`.

Not found in any of these: which protocol revision claude.ai speaks over
HTTP, and the HTTP status of a JSON-RPC error other than the four named above.

## Decision

The user chose each of these on 2026-12-06.

### 1. `POST /mcp` on `evomem serve`

Same port, same store, same token check, same access log as the rest of the
API. Not a second listener: one process, one tunnel, one place where "which
memory is this" has an answer. stdio stays as it is.

`GET` and `DELETE` on `/mcp` are 405; there is no stream to open and no
session to end.

### 2. The device token is the credential

`Authorization: Bearer <token>`, checked exactly like every other route: the
environment's token or an unrevoked device token (ADR-0030). Claude takes it
as a static header; Claude Code takes it with `--header`. A token made for
the purpose — `evomem tokens -add claude.ai` — is revoked on its own.

No OAuth. It would mean writing an authorization server by hand (ADR-0002):
PKCE, metadata documents, token issuance, refresh. It is what a directory
listing would need, and nobody has asked for one.

### 3. Both eras, per request

A request is placed in an era by what it carries, never by what came before
it, because HTTP here has no session to remember anything in:

| The request | Era |
| - | - |
| `initialize` | legacy; answered, and nothing is kept |
| `MCP-Protocol-Version: 2026-07-28` | modern; `_meta` must agree with it, and `Mcp-Method` / `Mcp-Name` must match the body |
| `MCP-Protocol-Version: 2025-11-25` | legacy, without `_meta` |
| any other version, or none | 400, `UnsupportedProtocolVersionError` with the supported list |

> **Amended 2026-12-22.** None is 400 with `HeaderMismatch`, -32020. See
> ADR-0051 §4.

A legacy client gets no session id, which its revision allows. So the one
piece of state stdio keeps — that `initialize` was seen — does not exist on
this transport.

### 4. `Origin`: absent is allowed, present has to be listed

A request from Anthropic's cloud or from Claude Code is not a browser and
sends none. A browser always does, and the attack the rule exists for — a
page rebinding a hostname to this server — comes from a browser. So a
present `Origin` has to be one of `EVOMEM_CORS_ORIGIN`'s, or the answer is
403 before authentication is looked at.

### 5. The context is per request (changes ADR-0040)

Every tool call now runs on a context handed to it with the request. Over
HTTP it is `r.Context()`, so a client hanging up cancels the query, as the
revision requires. Over stdio it is still the process's context: nothing in
that transport, as this server implements it, scopes a request.

`proposed_by` (ADR-0013) is carried with the request too, rather than kept
on the server, where two concurrent requests would overwrite each other's.

### 6. TLS stays outside the binary

claude.ai needs HTTPS on 443. A tunnel provides it, as it already does for
the webhooks (ADR-0010). The binary still serves plain HTTP on loopback.

### 7. Every tool is annotated

`readOnlyHint` and `destructiveHint` on all ten, plus `idempotentHint` where
it is true, so a client can tell reading from writing before it calls. The
specification says a client must treat annotations from an untrusted server
as untrusted; they are a description, not a control.

## Costs

- **The memory is reachable from the internet** for as long as a tunnel is
  up, guarded by one bearer token. Anybody holding it can read every note and
  write clusters and proposals. That was already true of `GET /notes`; it is
  now true of the tool an agent uses, which reads more per call.
- **The token is held by a third party.** A static header on a claude.ai
  connector is stored by Anthropic. Revoking it here is the remedy, and is
  why it should be a token of its own.
- **No directory listing.** That needs OAuth. A record that overturns
  decision 2 is where that goes.
- **The legacy era over HTTP is built on reading, not on a client.** No
  legacy HTTP client was available to test against; the table above is the
  specification's text and this server's tests.
- **A JSON-RPC error that is not one of the four the specification names is
  answered 200 with the error in the body.** The specification names no
  status for it. Unverified against a real client.

  > **Amended 2026-12-22.** It names a fifth: a request missing a required
  > `_meta` field is 400. See ADR-0051 §3.
- **ADR-0030's first reason no longer holds as written.** It said a sign-in
  on HTTP would leave MCP's door open because MCP does not go through HTTP.
  Now one of MCP's two doors does, and that door has the token. The stdio
  door is unchanged: whoever can run `evomem mcp` against the store has it.
- **Cancellation over stdio is still not implemented.** The 2026-07-28
  revision asks a stdio client to send `notifications/cancelled`; this server
  ignores it and finishes the query.
