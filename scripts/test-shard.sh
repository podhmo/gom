#!/bin/sh
# Prints the root-module packages that belong to test shard <index>
# of <count>, one import path per line. The CI test job runs one
# shard per runner: a warm `go test -race ./...` is CPU-bound on a
# 4-vCPU runner, so splitting the packages over runners divides the
# wall time (docs/sketch/ja/2026-12-05-ci-test-bottlenecks.md).
#
# Every package lands in exactly one shard. Packages are assigned
# greedily, heaviest first, to the currently lightest shard. The
# weights are rough CPU seconds of `go test -race` per package
# (measured 2026-12-05, child processes included); unlisted packages
# weigh 1. Stale weights only unbalance the shards — they never drop
# a package.
#
# Usage: sh scripts/test-shard.sh <index> <count>

set -eu

idx=${1:?usage: test-shard.sh <index> <count>}
count=${2:?usage: test-shard.sh <index> <count>}
GO=${GO:-go}

"$GO" list ./... | awk -v idx="$idx" -v count="$count" '
BEGIN {
	w["internal/build"] = 48
	w["cmd/gom"] = 35
	w["tutorial"] = 14
	w["internal/goimport"] = 11
	w["internal/format"] = 8
	w["examples/linkcheck"] = 4
	w["examples/gist-cli"] = 4
	w["examples/rgrep"] = 3
	w["internal/fuzzutil"] = 4
	w["internal/diag"] = 3
	w["examples/module-layout"] = 2
}
{
	key = $0
	sub(/^github\.com\/podhmo\/gom\/?/, "", key)
	n++
	pkg[n] = $0
	wt[n] = (key in w) ? w[key] : 1
}
END {
	# insertion sort by weight, descending; ties keep list order
	for (i = 1; i <= n; i++) ord[i] = i
	for (i = 2; i <= n; i++) {
		j = i
		while (j > 1 && wt[ord[j]] > wt[ord[j-1]]) {
			t = ord[j]; ord[j] = ord[j-1]; ord[j-1] = t
			j--
		}
	}
	for (s = 0; s < count; s++) load[s] = 0
	for (i = 1; i <= n; i++) {
		best = 0
		for (s = 1; s < count; s++) if (load[s] < load[best]) best = s
		load[best] += wt[ord[i]]
		if (best == idx) print pkg[ord[i]]
	}
}'
