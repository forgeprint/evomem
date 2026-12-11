# ADR-0040: the MCP server keeps the process's context

**Status:** accepted, amended by [ADR-0041](0041-mcp-over-http.md) · **Date:** 2026-12-06

## Context

Go's usual rule is that a `context.Context` is passed down a call and never
kept in a struct, because a context belongs to one request and a struct
outlives it.

`core/mcp.Server` keeps one. Every tool's query runs on `s.ctx`, set once by
`mcp.New`. The choice was made when the server was written (ADR-0007) and
explained in a comment beside the field, but never recorded, and the Go
skills installed in this repository flag it as a defect. This record is the
answer to that flag.

## Decision

**The server holds the process's context and every query runs on it.**

The transport is stdio: one client, one pipe, requests answered one at a time
in the order they arrive. Nothing in that transport scopes a request — no
connection that closes when the caller goes away, no deadline the caller
sent. A per-request context would have to be made up by the server, and the
only thing it could be derived from is the process's own.

So the struct carries what there is, and the tools do not each take a
parameter that would always hold the same value. `mcp.New` takes the context
rather than calling `context.Background()` itself, so the caller decides what
ends the server; today `cmd/evomem` passes `context.Background()`, and the
server ends when stdin closes.

> **Amended 2026-12-06.** ADR-0041 made the context per request, as the
> second cost below said it would have to be. Over HTTP a query runs on
> `r.Context()`; over stdio it still runs on the process's context, which is
> all that transport has.

## Costs

- **No query can be cancelled on its own.** Nothing ties a query to the
  request that asked for it, so there is nothing a per-request cancellation
  or deadline could reach. A slow search runs to the end. On a personal store
  this has not mattered; on a large one it would.
- **It is wrong the moment there is a second transport.** An HTTP transport
  (Faz 7 in `docs/plan.md`) has a request scope: `r.Context()` ends when the
  client hangs up. Serving MCP over HTTP with this struct would throw that
  away. That work has to change this decision — thread a context through
  `dispatch` into the tools — not work around it. This is the reason the
  record exists.
- **The usual Go review rule does not apply here, and a reviewer has to know
  that.** `.claude/rules/skills-go.md` points here.
