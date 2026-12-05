#!/bin/sh
# Validates scripts/race-targets.txt against Go AST concurrency signals.
# The scanner parses only Go syntax, so generated Go embedded in string
# literals is invisible; testdata/ and nested experiments modules are
# outside the root-package race-split decision.

set -eu
GO=${GO:-go}
"$GO" run ./internal/tool/raceaudit -root . -registry scripts/race-targets.txt >/dev/null
