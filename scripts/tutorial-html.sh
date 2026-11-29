#!/bin/sh
set -eu
out=${1:-tutorial/_site}
go run ./internal/tool/tutorialsite -out "$out"
printf 'wrote %s
' "$out" >&2
