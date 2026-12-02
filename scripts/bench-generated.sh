#!/bin/sh
set -eu

out=${1:-bench/results/latest.txt}
count=${COUNT:-3}
benchtime=${BENCHTIME:-0.2s}
benchre=${BENCHRE:-.}
runs=${RUNS:-1}
mkdir -p "$(dirname "$out")"

# Keep the measured artifact byte-fresh for the current compiler. Both
# commands write only the committed bench interface/generated pair. Leave
# stdout visible: gom diagnostics are written there when regeneration fails.
go run ./cmd/gom info bench
go run ./cmd/gom build bench/bench.gom

tmpout=$(mktemp)
tmperr=$(mktemp)
trap 'rm -f "$tmpout" "$tmperr"' EXIT
status=0
: >"$tmpout"
run=1
while [ "$run" -le "$runs" ]; do
  go test ./bench -run '^$' -bench "$benchre" -benchmem -count="$count" -benchtime="$benchtime" >>"$tmpout" 2>"$tmperr" || status=$?
  cat "$tmperr" >&2
  : >"$tmperr"
  if [ "$status" -ne 0 ]; then
    break
  fi
  run=$((run + 1))
done
cat "$tmpout" | tee "$out"
if [ "$status" -ne 0 ]; then
  exit "$status"
fi
printf 'wrote %s\n' "$out" >&2
