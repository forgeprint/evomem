---
paths:
  - "core/**"
  - "shared/**"
  - "cmd/**"
  - "scripts/**"
  - "go.mod"
  - "docker/**"
  - ".github/**"
---

# Where the Go, security and QA skills do not apply here

`go-senior-architect`, `go-backend-engineer`, `security-reviewer` and
`qa-automation-lead` are generic. Each row below is a place where one of them
contradicts a decision this repository has recorded. The repository wins; do
not report the left column as a finding, and do not "fix" the code towards it.
Checked against the skills as installed on 2026-10-08/09, on 2026-12-05.

## Layout and tooling

| The skill says | Here | Settled by |
| - | - | - |
| ADRs live in `docs/decisions/` and have an "Alternatives considered" section | `docs/adr/`; the header is `**Status:** … · **Date:** … · **Amends:** …` | CLAUDE.md §0 |
| No package named `models`; everything not public lives under `internal/` | `shared/models` is the data model; there is no `internal/` | ADR-0002, ADR-0006 |
| No package-level mutable state | `shared/models/ulid.go` keeps it on purpose, to order identifiers within a millisecond | ADR-0006 |
| `context.Context` is never a struct field; `context.Background()` only in `main` | `core/mcp/server.go` keeps one as stdio's base; each request carries its own in a `call`, and over HTTP that is `r.Context()` | ADR-0040, ADR-0041 |
| Linters pinned with `tool` directives in `go.mod`; staticcheck, govulncheck, golangci-lint, `.golangci.yml` | None. The gate is `scripts/ci.sh`: gofmt, `go vet`, `go test`, cross-compile, gitleaks. It has to run offline | ADR-0002, ADR-0011, ADR-0028 |
| `go test -race` in CI | Runs, in a job of its own (`scripts/test-race.sh`), not in `ci.sh`: it needs cgo | ADR-0048 |
| goleak in `TestMain`, testify, testcontainers | Standard-library table tests only — "including for tests" | ADR-0002 |
| Gin, validator v10, `errgroup` | `net/http` only; `sync.WaitGroup` | CLAUDE.md §4, ADR-0002 |
| Targets Go 1.27 | `go.mod` and CI say 1.26 | `go.mod` |

## Database

| The skill says | Here | Settled by |
| - | - | - |
| One pool per process, sized from configuration | Two pools over one SQLite file; the writer is `SetMaxOpenConns(1)` | ADR-0004 |
| pgxpool, `pool_max_conns` | pgx through `database/sql` | ADR-0011 |
| `$1` placeholders only | SQLite uses `?`; the two dialects are rewritten between | ADR-0028 |
| A real engine in a container; an in-memory database is refused | `database.OpenMemory()` is the real SQLite engine in memory mode. PostgreSQL tests are env-gated and run from `scripts/test-postgres.sh` | ADR-0011 |
| Integration tests on every commit | The PostgreSQL suite runs in a CI job of its own, not in `ci.sh`, which stays offline | ADR-0048 |
| Unit tests never touch a database or the disk | Most package tests open SQLite. That is the design | ADR-0004 |

## HTTP

| The skill says | Here | Settled by |
| - | - | - |
| `DisallowUnknownFields()` on every decoder | Not on the Telegram and Jira webhooks: a field the sender adds must not become a 400 | ADR-0010 |
| Errors as `application/problem+json` | `http.Error`, plain text | practice |
| `log/slog` JSON logs | `fmt.Fprintf` to an `io.Writer`; one access line per request | ADR-0035 |
| `/healthz` and `/readyz`, Kubernetes probes, pprof | `/healthz` only; launchd, systemd and compose | ADR-0010 |
| An OpenAPI document checked in CI | `docs/api.md` | practice |

## Security review

A mechanical review with `security-reviewer` produces false findings unless
these are known first.

| The skill says | Here | Settled by |
| - | - | - |
| Tokens expire | They live until revoked | ADR-0030 |
| The tenant comes from the token, never the URL or body | There is one user. `project_id` is a label, not a boundary | ADR-0030 |
| Authentication failures are rate limited; TLS everywhere | No rate limiting and no TLS in the binary; a tunnel in front does both | ADR-0010 |
| A missing secret fails startup | A missing secret means that endpoint is not registered | ADR-0010 |
| Standards in `docs/review-standards.md`; reports in `docs/reviews/`; "CLAUDE.md §5c", "rule 23" | None of these exist here. They are the catalogue's own repository | — |

The threat model is `SECURITY.md`. Third-party text is tainted (ADR-0009), and
that is the property a review of a new adapter has to check.
