# ADR-0048: operating it — race detector and PostgreSQL in CI, bounded logs, backups, an image and an installer

**Status:** accepted · **Date:** 2026-12-12 · **Amends:** ADR-0001, ADR-0011, ADR-0028, ADR-0035

## Context

Phase 12 of the plan asks what running evomem for months needs that it does
not have. Five answers, decided with the user on 2026-12-12: the race detector
in CI and no other linter; the PostgreSQL tests in CI; the access log bounded;
a written backup; a published image on GHCR and a way to install the binary.
Homebrew was not asked about; a tap is a second public repository, so the
default is an install script in this one.

## Decision

### 1. `-race` in CI, as a job of its own

`scripts/test-race.sh` runs `CGO_ENABLED=1 go test -race ./...`, and
`ci.yml` runs it in a `race` job. Not in `ci.sh`: "The race detector requires
cgo to be enabled, and on non-Darwin systems requires an installed C
compiler" (go.dev/doc/articles/race_detector, read 2026-12-12), and `ci.sh`
must run on any machine. **ADR-0001 is unchanged for everything that ships:**
the binary, the release and the image are still `CGO_ENABLED=0`. cgo is on
only for the instrumented test binaries.

Its first run found one race, in a test (`TestListenAndServeStopsOnContextCancel`
read `Addr` while another goroutine bound it). It also catches what the plain
suite cannot: deleting the lock in the new log file is invisible to
`go test` and is seven failures under `-race`.

No staticcheck: the user chose `-race` alone, and ADR-0002 stands.

### 2. The PostgreSQL suite in CI

A `postgres` job runs `scripts/test-postgres.sh` unchanged, with the runner's
Docker. ADR-0011 and ADR-0028 kept it out of CI because `ci.sh` has to run
offline; that reason is about `ci.sh`, and it still holds there. A job beside
it does not touch it.

### 3. Logs are bounded where they are kept

- **Docker:** every compose service uses the `json-file` driver with
  `max-size: 10m` and `max-file: 3`. Its default `max-size` is "-1
  (unlimited)" (docs.docker.com/engine/logging/drivers/json-file, read
  2026-12-12).
- **systemd:** journald trims by size on its own, by default to 10% of the
  file system capped at 4G (journald.conf(5), read 2026-12-12). Nothing to add.
- **launchd and a bare process:** `EVOMEM_ACCESS_LOG` may name a file. The
  process writes it and moves it to `.1` past 10 MB, replacing the one
  before. It is done in the process because it cannot be done outside it:
  launchd opens `StandardErrorPath` once, and `newsyslog` renaming the file
  leaves the process writing to the renamed one. The plist sets it.

### 4. Backups are `pg_dump -Fc` and the recordings volume

`docs/docker.md` has the commands. They were run once against a throwaway
PostgreSQL holding an evomem store: over an existing store, and into an empty
one. The recordings copy was not exercised.

### 5. The image on GHCR, the binary by a script

- `.github/workflows/image.yml`, on a `v*` tag only: `linux/amd64` and
  `linux/arm64`, pushed as `ghcr.io/forgeprint/evomem:<tag>` and `:latest`,
  with a provenance attestation pushed beside it. Actions are pinned to
  commits; their inputs were read from each `action.yml` at that commit.
- The Dockerfile's build stage now runs on the build platform and cross-
  compiles, so the arm64 Go build is native. Checked locally: both platforms
  build, and the amd64 image runs an x86_64 binary.
- `scripts/install.sh` downloads the binary for this machine and the
  release's `SHA256SUMS`, and refuses one whose checksum differs or is not
  listed. `scripts/test-install.sh` proves the refusals against a fake release
  on disk, offline, from `ci.sh`.

## Costs

- **CI takes longer, and two jobs need the network.** The race job runs the
  whole suite again, slower; the postgres job pulls an image. A registry
  outage now turns a pull request red for a reason unrelated to it.
- **The race detector's results depend on scheduling.** A race in a path the
  tests do not run concurrently is still not found; green means "none seen",
  not "none".
- **Rotation keeps 20 MB, and the oldest lines are gone.** ADR-0035's record
  of who asked now ends somewhere. It was unbounded before, which was not a
  feature either.
- **`latest` on the image moves.** Somebody pinning `:latest` gets whatever
  was tagged last. The version tag does not move.
- **The GHCR package starts private** — "When you first publish a package,
  the default visibility is private" (docs.github.com, read 2026-12-12).
  Making it public is a setting on the package page, and the user's call.
- **The install script trusts GitHub twice.** The binary and its checksum come
  from the same release, so the checksum proves the download is intact, not
  that the release is honest. The attestation from ADR-0017 is what speaks to
  that, and the script does not check it: `gh attestation verify` needs `gh`.
- **The tag download URL is not in GitHub's documentation.** The "latest"
  form is; `releases/download/<tag>/<file>` was confirmed by downloading
  v0.1.1 with the script on 2026-12-12, not by a page.
- **Unexercised until a tag:** `image.yml` has never run. The first tag is
  where it is tested, and a failure there blocks nothing else: `release.yml`
  is a separate workflow.
