# CLAUDE.md - Evomem Development Guidelines

This file defines the strict architectural constraints, coding standards, and build/test commands for the Evomem Monorepo. Claude Code must read and adhere to these guidelines during all development tasks.

## 0. Read these first, in this order

1. **`docs/durum.md`** — where the work stands right now and what is next.
   Overwritten every session; start here. Turkish.
2. **This file** — the architectural constraints and the working rules.
3. **`docs/plan.md`** — the phase plan, with the boxes ticked and the
   deviations noted. Turkish.
4. **`docs/ilerleme.md`** — the chronological notebook. Read its last section
   for what the previous session did. Turkish.
5. **`docs/adr/`** — one record per decision, with the costs named. Read the
   relevant one before touching anything it covers. English.

## 1. Project Overview & Boundaries
* **Project Name:** Evomem (Open-source AI-Ready Memory Infrastructure)
* **Organization:** forgeprint
* **Repository Architecture:** Go + Flutter Monorepo
* **Core Philosophy:** Local-First, zero runtime dependencies for the core Go binary, low-memory footprint, and highly performant execution optimized for the local MacBook M5 hardware environment.
* **Isolation Rules:** Evomem is structurally and operationally isolated from the 'Charactly' and 'Pendra' repositories. This agent must strictly manage Evomem code base and only handle third-party context metadata belonging to external systems using the extensible fields provided.

## 2. Core Technology Stack
* **Backend & API Katmanı:** Go (Golang)
* **Memory & AI Connector:** Model Context Protocol (MCP) Server in Go
* **Mobile Layer:** Flutter (Dart)
* **Local Database:** SQLite (Pure Go driver, zero-CGO required: `modernc.org/sqlite` or equivalent)
* **Cloud Database:** PostgreSQL (Sync engine target)

## 3. Frequent Developer Commands
### Go Backend (core/api & core/mcp)
* Run all backend tests: `go test ./...`
* Build local binary: `go build -o dist/evomem ./cmd/evomem`
* Run format check: `go fmt ./...`

### One-time setup per clone
* **Enable the hooks: `git config core.hooksPath .githooks`** — this adds the
  DCO `Signed-off-by` trailer to every commit. `git commit` has no setting
  that does it: `format.signOff` only affects `format-patch`, and believing
  otherwise is how seventeen commits went out unsigned. The `dco` workflow
  refuses a pull request whose commits are missing it.

### Flutter Mobile App (apps/mobile)
* Fetch dependencies: `flutter pub get`
* Run development build: `flutter run`
* Execute mobile tests: `flutter test`
* **Check formatting: `dart format --output=none --set-exit-if-changed .`** —
  CI fails on this and `flutter analyze` does not catch it: format is not an
  analysis rule. The Go side's equivalent is `gofmt -l`.
* Trigger code generation (if drift/freezed is used): `dart run build_runner build --delete-conflicting-outputs`

## 4. Coding & Database Standards
* **Extensible Schema Strategy:** The core SQL schema contains fixed atomic pillars (`id`, `project_id`, `content`, `source_type`, `created_at`, `updated_at`). All platform-specific or source-specific attributes (Jira fields, Telegram metrics, Apple Shortcut variables) must be stored in the generic `metadata` JSON text column.
* **Do Not Modify Schema Destructively:** Claude Code must never write breaking migrations or alter the atomic fields without user prompt confirmation.
* **SQLite Connection Management:** To prevent data locking or corruption over file systems during concurrent background writes (e.g., streaming ingestion hooks via Telegram while local MCP client reads), configure the database connection pool to restrict database updates to a single writer thread (`Single Writer` pattern) and force `PRAGMA journal_mode=WAL;`.
* **String Utilities:** Prefer compact, lexical ordered identifiers like ULID over generic UUID for primary keys to optimize clustering indexing over SQLite B-Trees.
* **Go Style Rules:** Write idiomatic, clean Go code using explicit error handling. Avoid embedding complex external third-party routing or frameworks for the internal core unless requested.
* **Never write an external API or protocol detail from memory.** Before writing code against any third-party payload shape, header name, field name, error code or protocol revision — a webhook body, a bot API, MCP, an OAuth flow — check that system's current official documentation, cite the page and the date in the code or the report, and mark anything unverifiable as unverified. A field name guessed wrong fails silently: an absent field decodes as a zero value, not an error, so the mistake surfaces as missing data weeks later rather than as a failed build.
* **Do not guess at an ambiguity.** Ask. Do not bury the question in a code comment.
* **No code without a test.** Write the test before the code where that is possible (TDD is preferred).
* **Update `docs/ilerleme.md` and `docs/durum.md` at the end of every step.** `ilerleme.md` is appended to: what was done, what was decided, what is still open. `durum.md` is overwritten: where things stand now and what is next. An item that is done leaves `durum.md`; its account is in `ilerleme.md` and its ADR. When the step finishes something in `docs/plan.md`, tick its box there and note any deviation beside it. They are the notebook between sessions, and a session that does not update them has lost the work for the next one. Internal notes (`durum.md`, `ilerleme.md`, `plan.md`) are Turkish; public documents, code and comments are English.
* **Decisions are recorded, not re-argued.** Anything architectural goes in `docs/adr/` with the costs named. If a recorded decision looks unworkable, say why and wait for an answer rather than changing it.

## 5. Skills are generic; this repository is not

The seven skills under `.claude/skills/` were installed from the Forgeprint catalogue. They are good general advice and were not written for this repository. **Where a skill contradicts this file or a record in `docs/adr/`, the repository wins**, and the skill's rule is not a finding. Three corrections apply to every one of them:

* A skill's `docs/decisions/` is `docs/adr/` here. A skill's "ADR 0010" is the catalogue's own review standard, not this repository's ADR-0010; `docs/review-standards.md` and `docs/reviews/` do not exist here.
* Where a skill says to propose an answer and build on it, §4 applies instead: ask.
* A checklist row that needs a tool this repository does not have (ADR-0002) is not a gate. Adding the tool is a decision, with an ADR.

The known contradictions, each with the record that settles it: `.claude/rules/skills-go.md` (Go, security, tests) and `.claude/rules/skills-flutter.md` (Dart, Flutter, accessibility). Read the one that applies before acting on a skill. Do not edit the skills themselves: a reinstall would silently undo it.
