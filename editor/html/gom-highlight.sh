#!/bin/sh
set -eu

if [ "$#" -ne 1 ] || [ "$1" = "-h" ] || [ "$1" = "--help" ]; then
    cat >&2 <<'EOF'
Usage: editor/html/gom-highlight.sh FILE.gom > FILE.html

Render one Gom source file as standalone HTML with tree-sitter syntax
highlighting. Set TREE_SITTER to a tree-sitter executable to use an existing
installation instead of downloading tree-sitter-cli 0.25.10 through npm.
EOF
    exit 2
fi

input=$1
case "$input" in
    /*) ;;
    *) input=$(pwd)/$input ;;
esac

if [ ! -f "$input" ]; then
    echo "gom-highlight.sh: not a file: $input" >&2
    exit 2
fi

root=$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)
grammar_dir=$root/tree-sitter-gom
config=$root/editor/html/tree-sitter-config.json

tree_sitter=${TREE_SITTER:-}
case "$tree_sitter" in
    /*) ;;
    */*) tree_sitter=$(pwd)/$tree_sitter ;;
esac

# Stage the result so a failed highlighter still fails before writing HTML.
TMPDIR=$(CDPATH= cd -- "${TMPDIR:-/tmp}" && pwd)
export TMPDIR
html=$(mktemp "$TMPDIR/gom-highlight.XXXXXX")
trap 'rm -f -- "$html"' 0

# tree-sitter 0.25 discovers stdin input's language from the current grammar
# directory. Feeding the file on stdin is more reliable than filename-based
# discovery, which requires the parser to be installed in a parser directory.
cd "$grammar_dir"

if [ -n "$tree_sitter" ]; then
    "$tree_sitter" highlight --html --css-classes \
        --config-path "$config" < "$input" > "$html"
else
    npm exec --yes --package=tree-sitter-cli@0.25.10 -- tree-sitter \
        highlight --html --css-classes \
        --config-path "$config" < "$input" > "$html"
fi

# The CLI emits UTF-8 but leaves the HTML encoding unspecified.
sed '/^<head>$/a\
  <meta charset="utf-8">
' "$html"
