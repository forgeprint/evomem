# ADR-0049: a read-only copy of the groupings on the phone

**Status:** accepted · **Date:** 2026-12-12 · **Amends:** ADR-0024 §1

## Context

ADR-0024 §1 put clusters on the server only and named the cost: "clusters
are not available offline. A phone with no signal shows the notes it holds
and no groupings at all". Phase 10 asked whether that should change. The user
chose, on 2026-12-12, the smallest change that removes the cost: a
**read-only** copy on the phone. An edit stays online-only, so there is still
nothing to merge and no conflict rule to write; and with a store of eleven
notes, no bound on what is pulled.

## Decision

- **The phone keeps the last answers, not clusters.** What `GET /clusters`
  and `GET /clusters/{id}` returned is stored as received, in a new table
  `cluster_cache` (schema 7, added, nothing changed). Its key is the server
  address and the path, so one server's copy is never shown as another's, and
  one project's never as another's.
- **The copy is used only when the server gave no answer.** That means no
  connection, or no reply in time. A server that answers with a refusal (401,
  500) is reachable; showing a copy then would hide what it said, so the
  failure stands as before.
- **A copy says it is one, and is read-only.** Both screens show a banner
  with the time of the server's answer. Rename, delete and "take out of this
  group" are disabled until the server answers again. Nothing queues.
- **An edit's answer replaces the copy; a delete forgets it.** The server
  answers an edit with what the grouping now is, so the copy is never older
  than the last change made from this phone.
- **A write to the copy that fails is not an error.** It costs the next
  offline view, not this one.

The conflict-rule and pull-bound boxes in the plan are struck rather than
ticked: they do not arise under this decision.

## Costs

- **Other people's text is now on the phone at rest.** A grouping's notes
  include whatever was pulled from Jira or GitHub, tainted or not. The marks
  travel with them and the screen shows them as before, but uninstalling the
  app, or the platform's backup of its data, now covers them.
- **The copy can be wrong without knowing it.** A grouping changed by the
  agent or on another device since the copy was taken shows as it was. The
  banner gives its age; it cannot say what changed.
- **A grouping opened on the list but never opened in detail has no detail
  copy.** Only what was looked at while online is kept. Fetching every
  detail eagerly would make the list cost one request per group.
- **Nothing expires.** A copy from months ago is shown with its date rather
  than dropped. Expiry would be a number with nothing to measure it against.
- **Schema 7 on the phone.** Additive, and the upgrade test from schema 3
  covers it, but a build older than this one cannot open the store again.
