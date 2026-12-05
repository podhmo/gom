#!/bin/sh
# Runs staticcheck over every module in the repository: the root
# module plus the nested modules `./...` never reaches (experiments/,
# testdata/sumtype, tutorial/). Modules with no Go packages (the
# tutorial fixtures hold only .gom sources) warn and pass.
#
# The tool is installed from `<pkg>@<version>` into a temp dir so it
# never enters go.mod. Both `make check-staticcheck` and the CI workflow call this
# script, so this comment block and the pinned version below are the
# single place to update. staticcheck releases track Go releases:
# bump TOOL when it starts complaining about a newer language version.
#
# Baseline: clean as of 2026-11-01 (v0.8.2, the 2026.2.2 release).
# A finding is a real gate failure — fix the code, or for a deliberate
# construct add `//lint:ignore <check> <reason>` at the site.

set -eu

GO=${GO:-go}
TOOL=honnef.co/go/tools/cmd/staticcheck@v0.8.2

# Build once, run the binary per module (see check-sumtype.sh).
# Pin every go invocation below (the install, and the `go list` the
# tool runs per module) to the toolchain the root module selects:
# outside the root module an older installed go would otherwise
# switch to a different release than the one the tool analyzes with.
GOTOOLCHAIN=$("$GO" env GOVERSION)
export GOTOOLCHAIN
bindir=$(mktemp -d)
trap 'rm -rf "$bindir"' EXIT
GOBIN="$bindir" "$GO" install "$TOOL"
STATICCHECK="$bindir/staticcheck"

# Modules are independent: lint them concurrently, then print each
# one's output in find order.
: >"$bindir/jobs"
i=0
for mod in $(find . -name go.mod | sort); do
	dir=$(dirname "$mod")
	# A module holding a .staticcheck-skip marker is a fixture that
	# cannot be linted at rest (e.g. testdata/multifile generates its
	# .go files during the e2e test, so its imports only resolve
	# after `gom build` ran).
	if [ -f "$dir/.staticcheck-skip" ]; then
		continue
	fi
	i=$((i + 1))
	(cd "$dir" && "$STATICCHECK" ./...) >"$bindir/out.$i" 2>&1 &
	echo "$! $i $dir" >>"$bindir/jobs"
done
failed=0
while read -r pid i dir; do
	wait "$pid" || failed=1
	[ "$dir" = "." ] || echo "== $dir"
	cat "$bindir/out.$i"
done <"$bindir/jobs"
[ "$failed" = 0 ] || exit 1
