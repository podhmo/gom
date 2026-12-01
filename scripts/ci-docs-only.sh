#!/bin/sh
# Print "true" when a pull request changes only conservative documentation
# paths. Unknowns are always answered "false" so CI falls back to full checks.
#
# Usage: scripts/ci-docs-only.sh <event-name> <pull-request-base-sha>

event=$1
base=$2

if [ "$event" != "pull_request" ] || [ -z "$base" ]; then
	echo false
	exit 0
fi

if ! files=$(git diff --name-only "$base"...HEAD 2>/dev/null); then
	echo false
	exit 0
fi
if [ -z "$files" ]; then
	echo false
	exit 0
fi

docs_only=true
while IFS= read -r file; do
	case "$file" in
	docs/* | README.md | TODO.md | TODO-archive.md | AGENTS.md | CLAUDE.md) ;;
	*)
		docs_only=false
		break
		;;
	esac
done <<EOF
$files
EOF

echo "$docs_only"
