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

# tree-sitter 0.25 discovers stdin input's language from the current grammar
# directory. Feeding the file on stdin is more reliable than filename-based
# discovery, which requires the parser to be installed in a parser directory.
cd "$grammar_dir"

if [ -n "${TREE_SITTER:-}" ]; then
    "$TREE_SITTER" highlight --html --css-classes \
        --config-path "$config" < "$input"
else
    npm exec --yes --package=tree-sitter-cli@0.25.10 -- tree-sitter \
        highlight --html --css-classes \
        --config-path "$config" < "$input"
fi
