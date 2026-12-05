#!/bin/sh
# Runs go-check-sumtype over every module in the repository, including
# the deliberate-failure canary (TODO B-3; docs/design.md section 2.4;
# docs/sketch/2026-11-02-sumtype-check-selection.md).
#
# The tool is installed from `<pkg>@<version>` into a temp dir so it
# never enters go.mod. Both `make check-sumtype` and the CI workflow call this
# script, so this comment block and the pinned version below are the
# single place to update.

set -eu

GO=${GO:-go}
TOOL=github.com/alecthomas/go-check-sumtype/cmd/go-check-sumtype@v0.5.0

# Build the tool once and run the binary in each module: a `go run
# <pkg>@<version>` per module re-resolved the tool module (and could
# trigger a toolchain switch in a module with an older go directive)
# about two dozen times per check.
# Pin every go invocation below (the install, and the `go list` the
# tool runs per module) to the toolchain the root module selects:
# outside the root module an older installed go would otherwise
# switch to a different release than the one the tool analyzes with.
GOTOOLCHAIN=$("$GO" env GOVERSION)
export GOTOOLCHAIN
bindir=$(mktemp -d)
trap 'rm -rf "$bindir"' EXIT
GOBIN="$bindir" "$GO" install "$TOOL"
SUMTYPE="$bindir/go-check-sumtype"

# With the default (-default-signifies-exhaustive=true) a `default`
# clause that does not panic would silence the check. Passing false
# keeps every switch verified; the conventional
# `default: panic("unreachable")` keeps the check active either way.
FLAGS="-default-signifies-exhaustive=false"

# Root module.
"$SUMTYPE" $FLAGS ./...

# Nested modules under experiments/ — the same set check-experiments
# covers. internal/ sealed interfaces are checked by the root ./...
# run above; experiments keep their own annotations.
# The modules are small and independent: analyze them concurrently,
# then print each one's output in order.
if [ -d experiments ]; then
	: >"$bindir/jobs"
	i=0
	for mod in $(find experiments -name go.mod | sort); do
		dir=$(dirname "$mod")
		i=$((i + 1))
		(cd "$dir" && "$SUMTYPE" $FLAGS ./...) >"$bindir/out.$i" 2>&1 &
		echo "$! $i $dir" >>"$bindir/jobs"
	done
	failed=0
	while read -r pid i dir; do
		wait "$pid" || failed=1
		echo "== $dir"
		cat "$bindir/out.$i"
	done <"$bindir/jobs"
	[ "$failed" = 0 ] || exit 1
fi

# Canary: testdata/sumtype is a nested module with two fixtures.
# ./exhaustive must stay clean (positive control) and ./nonexhaustive
# MUST fail, proving that a missing variant really breaks the check.
canary=testdata/sumtype
(cd "$canary" && "$SUMTYPE" $FLAGS ./exhaustive)
if out=$(cd "$canary" && "$SUMTYPE" $FLAGS ./nonexhaustive 2>&1); then
	echo "check-sumtype canary: $canary/nonexhaustive unexpectedly passed" >&2
	exit 1
fi
echo "$out"
if ! echo "$out" | grep -q "missing cases for Shape_Rect"; then
	echo "check-sumtype canary: failure did not report missing Shape_Rect" >&2
	exit 1
fi
echo "check-sumtype canary: missing-variant detection confirmed"
