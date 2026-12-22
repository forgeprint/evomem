# ADR-0051: the server says when to use it, and ping belongs to the legacy era

**Status:** accepted · **Date:** 2026-12-22 · **Amends:** ADR-0041 (one HTTP
status, one error code)

## Context

Faz 14 in `docs/plan.md` checked the MCP server against the 2026-07-28
revision, reading the pages again rather than trusting earlier notes. The
result is the table in `docs/mcp.md`. Three rows needed a decision or
corrected something written down. All pages were read on 2026-12-22, under
<https://modelcontextprotocol.io/specification/2026-07-28/>.

## Decision

### 1. `instructions`, the same text in both eras

`server/discover` and `initialize` may each carry `instructions`, "natural-
language guidance for LLMs on how to use this server" (`server/discover`,
and `basic/lifecycle` in 2025-11-25). This server sent none. A client that
defers tools leaves a model with their names alone, which do not say that
this is the user's memory or when to look in it.

The user approved the wording. Its first sentence says when to look, it names
only tools that exist, and a test holds it to 600 characters, because it
occupies every session's context whether or not a tool is ever called.

### 2. `ping` is answered in the legacy era only

2025-11-25 requires an empty reply to `ping`. 2026-07-28 removed the method
(`changelog`, major change 5). Over HTTP a method that is not implemented is
404 with -32601, so a modern `ping` is that, and -32601 over stdio.

### 3. A request missing a required `_meta` field is 400 over HTTP

ADR-0041 says the specification names no status for a JSON-RPC error outside
the four it lists. There is a fifth: a request missing a required `_meta`
field gets -32602 and "on HTTP, the response status MUST be 400"
(`basic/index`, "Per-request protocol fields"). This server answered 200.
Any other -32602, such as a tool that does not exist, still has no status
named and stays 200.

### 4. A missing `MCP-Protocol-Version` header is -32020

ADR-0041 §3 answered it 400 with -32022, `UnsupportedProtocolVersion`. The
revision's "Server Validation" section lists a missing required header under
`HeaderMismatch`, -32020. The status was right and the code was not. The user
approved following the specification on 2026-12-22. The message still names the
versions spoken here. A version that is present and unknown stays -32022.

## Costs

- **A modern client that still sends `ping` now gets an error.** Whether any
  does was not checked. Such a client is outside its own revision, but it
  worked yesterday.
- **The instructions are a request, not a control.** Whether a client shows
  them to its model, or cuts them, is the client's business. That they make
  a model consult the memory more often has not been measured.
- **They are static.** They cannot say which projects exist, which is also
  why they can be cached as public.

## Not decided here

- **`notifications/cancelled` over stdio.** Seeing one means reading while a
  request runs, which changes ADR-0040.
- **Rate limiting tool calls.** The revision asks it of every server; this
  one has none.
