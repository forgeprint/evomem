# ADR-0042: proposals are decided from the panel too

**Status:** accepted · **Date:** 2026-12-06 · **Amends:** ADR-0013

## Context

ADR-0013 made a proposal memory only when a person accepts it, and made the
only way to accept one `evomem review`, at a terminal. The terminal was
standing in for "a person": nothing else could run it.

Since then the server's store moved to PostgreSQL (ADR-0028), and with
ADR-0041 the agents proposing are as likely to be Claude on a phone as Claude
Code on the laptop. Reviewing now means a shell with `EVOMEM_STORE_DSN` set,
on a machine that can reach the database. A queue that hard to reach is the
bottleneck ADR-0013 warned about: "a queue nobody reads is a feature nobody
has."

The user chose, on 2026-12-06, to open accepting and rejecting to the HTTP
API and the panel.

## Decision

### Three routes, behind the token

| Route | What it does |
| - | - |
| `GET /proposals` | the queue: pending by default, `?status=` and `?project=` to narrow it |
| `POST /proposals/{id}/accept` | the proposal becomes a note; the note comes back |
| `POST /proposals/{id}/reject` | the proposal is turned down and kept |

A proposal decided already is 409, one that does not exist 404, an id that is
not one 400. There is still no accept-with-edit (ADR-0013).

### No MCP tool decides

The tool set does not change. An agent reaching the memory over MCP —
stdio or `/mcp` — can propose and cannot accept. What changes is that a
client holding a token can accept over HTTP.

### Who accepted is written down

The note an accepted proposal becomes carries `accepted_by` in its metadata:
the name of the token that accepted it, or `terminal` for `evomem review`.
Beside `proposed_by` and `proposal_id`, so the provenance says which device
said yes as well as which agent asked. A rejection records nothing new: the
proposal row has no column for it, and adding one is a schema change this
does not need.

### A decision is taken once

Two devices pressing accept at the same moment must not make two notes.
Until now `AcceptProposal` read the status, created the note, then closed the
proposal; at a terminal the gap was academic, over HTTP it is a double tap.
Deciding now claims the row first, with an update that only succeeds while
it is still pending, and creates the note after. If creating the note fails,
the claim is released.

### The panel shows what the terminal showed

The reason the agent gave, who proposed it, and its own `tainted` claim,
where the person deciding reads it before the buttons. Accept and reject,
nothing else.

## Costs

- **A token is now enough to put something into memory through the review
  queue.** Before this, an agent able to propose still needed a person at a
  terminal. Now anything holding a token can propose over MCP and accept
  over HTTP. An agent given a token in its shell — or the token entered into
  a claude.ai connector, which is held by Anthropic — can do both halves.
  Tokens have no scopes (ADR-0030), so the remedy is a token per client and
  revoking the one that misbehaves. `accepted_by` is what makes it visible
  afterwards; nothing prevents it beforehand.
- **"A person accepted it" is now an assumption about who holds the token**,
  not a fact about the path the note took. `accepted_by` names the token,
  not a human.
- **A rejection is not attributed.**
