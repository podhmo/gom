#!/bin/sh
set -eu

out=${1:-bench/results/latest.txt}
count=${COUNT:-3}
benchtime=${BENCHTIME:-0.2s}
mkdir -p "$(dirname "$out")"

# Keep the measured artifact byte-fresh for the current compiler. Both
# commands write only the committed bench interface/generated pair.
go run ./cmd/gom info bench >/dev/null
go run ./cmd/gom build bench/bench.gom >/dev/null

go test ./bench -run '^$' -bench . -benchmem -count="$count" -benchtime="$benchtime" | tee "$out"
printf 'wrote %s\n' "$out" >&2
