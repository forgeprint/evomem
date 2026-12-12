#!/usr/bin/env bash
# Measures search on a fixed set of notes: full text alone against full text
# and meaning together (ADR-0043 §7, ADR-0045 §5). The fixture is
# core/recall/testdata/recall.json.
#
# Needs a model, so it is not part of ci.sh, which has to run offline. Point
# it at any OpenAI-compatible server:
#
#   EVOMEM_MEASURE_EMBEDDING_URL=http://127.0.0.1:11434 scripts/measure-recall.sh
#
# EVOMEM_MEASURE_MODEL picks the model (default snowflake-arctic-embed2:568m),
# EVOMEM_MEASURE_QUERY_PREFIX the query prefix (default "query: ") and
# EVOMEM_MEASURE_MIN_SIMILARITY the floor (default 0.25, the default model's).
# For another model, run it at a few floors and read the "absent topic" row:
# the floor that model needs is the lowest that leaves those queries empty.
#
# With no URL it measures full text alone, offline: the rows phase 13 changes
# (ADR-0045 §5). The report has one row per kind of query.
set -euo pipefail
cd "$(dirname "$0")/.."

if [ -z "${EVOMEM_MEASURE_EMBEDDING_URL:-}" ]; then
	echo "no EVOMEM_MEASURE_EMBEDDING_URL: measuring full text alone" >&2
	export EVOMEM_MEASURE_WORDS=1
fi

go test ./core/recall/ -run '^TestMeasureRecall$' -count=1 -v
