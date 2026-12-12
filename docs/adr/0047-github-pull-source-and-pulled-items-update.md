# ADR-0047: GitHub is the second pull source, and a pulled item updates the note it made

**Status:** accepted · **Date:** 2026-12-12 · **Amends:** ADR-0025 (what a second pull does)

## Context

The user chose GitHub issues and pull requests as Phase 9's second pull
source, on 2026-12-12.

Reading the first one showed a gap. `connect.Run` stores every item a puller
returns with `db.Create`. Jira's puller ends a full read with an empty cursor,
so the next run reads every issue again, and stores each one again. Every
`evomem pull-sources` has copied the whole query. A GitHub puller resuming
from `since` would do the same to every issue that changed.

## Decision

### 1. A pulled item carries its address, and a second pull updates in place

A puller puts the item's own address in the note's metadata as `source_ref`.
That is the address a person would open: Jira's `…/browse/EVO-12`, GitHub's
`html_url`.

Before storing, `Run` looks for a note with the same source type, project and
`source_ref`:

- **None:** the item is created, as before.
- **One, and every field the source sent is unchanged:** nothing is written.
  An endorsement (ADR-0021) on that note stands.
- **One, and something changed:** the note is updated in place. It keeps its
  id, gets the new content and metadata, and is tainted again. It is new
  third-party text that nobody has read.

A puller that sets no `source_ref` still creates every time. Nothing ships
like that now.

### 2. GitHub

- **What is pulled:** one repository per connection. `-query owner/repo`, as
  Jira takes JQL. Nothing is hard-coded about which repository.
- **Endpoint:** `GET /repos/{owner}/{repo}/issues` with `state=all`,
  `sort=updated`, `direction=asc`, `per_page=100`, and `since` from the
  cursor. That endpoint returns pull requests as well. A pull request is told
  apart by its `pull_request` key.
- **Base URL:** `https://api.github.com` unless `-url` names a GitHub
  Enterprise host.
- **Headers:**
  - `Accept: application/vnd.github+json`
  - `X-GitHub-Api-Version: 2026-03-10`
  - `Authorization: Bearer <token>`
- **Paging:** the `next` link of the `link` header is followed, at most 20
  pages a run. A link to another host is refused, so the token cannot be sent
  somewhere it was not given for.
- **Cursor:** the largest `updated_at` seen. The docs do not say whether
  `since` is inclusive, so the item at the boundary may come back. §1 makes
  that harmless.
- **The note:** the content is `#123: title`. The body, the state, the kind
  (issue or pull request), the author, the labels and the address go in the
  metadata, where they can be read without becoming the note's words. This
  is what Jira's puller does with its description.
- **Rate limit:** a `403` or `429` with `x-ratelimit-remaining: 0` fails the
  run with the reset time, and does not retry. Pulling is on demand
  (ADR-0025): the person asking can ask again.

All of the above is from docs.github.com, read on 2026-12-12:

- `rest/issues/issues#list-repository-issues`
- `using-pagination-in-the-rest-api`
- `authenticating-to-the-rest-api`
- `api-versions`
- `rate-limits-for-the-rest-api`

### 3. Apple Notes is a recipe, not a connector

There is no API to pull Apple Notes from (ADR-0025). A Shortcut on the
person's device sends a note to `/ingest` with `source: "shortcut"`, which
already works. Phase 9 adds the steps to `docs/api.md`. They are untested
here, because a Shortcut can only be built and run on the device.

## Consequences

### Costs accepted

- **A lookup per pulled item.** It reads `source_ref` out of the metadata
  JSON (`json_extract` on SQLite, `::jsonb ->>` on PostgreSQL) with no
  index. That is a scan, fine for stores of thousands of notes. An
  expression index is the step after.
- **A person's edit to a pulled note is lost** when the item changes at the
  source. The note mirrors the item.
- **A pulled note the person deleted comes back** if the item changes after
  the delete. Tombstones are not consulted. Removing the connection is how
  to stop a source.
- **Existing duplicates stay.** Notes Jira pulled before this have no
  `source_ref`, so they are not matched. Each later pull adds one more note
  per issue, which from then on updates in place. `evomem duplicates` lists
  the old copies.

### Not tried

- A real GitHub token. The puller is tested against `httptest` only. A real
  pull is the user's to try.
- A Shortcut on a real device.
