#!/usr/bin/env bash
# The tests again, under the race detector (ADR-0048).
#
# Not part of ci.sh. The detector needs cgo, and on Linux a C compiler: "The
# race detector requires cgo to be enabled, and on non-Darwin systems
# requires an installed C compiler" (go.dev/doc/articles/race_detector, read
# 2026-12-12). ci.sh has to run on any machine, and the binary it builds is
# CGO_ENABLED=0 (ADR-0001). This builds nothing that ships: cgo is on for the
# instrumented test binaries only.
set -euo pipefail
cd "$(dirname "$0")/.."

echo "==> go test -race"
CGO_ENABLED=1 go test -race ./... "$@"
