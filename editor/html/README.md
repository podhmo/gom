# Gom HTML syntax highlighting

`gom-highlight.sh` renders one `.gom` or `.gomi` file as a standalone HTML
document on stdout. It is a thin wrapper around `tree-sitter highlight`; the
syntax highlighting itself is delegated to the tree-sitter CLI.

```sh
editor/html/gom-highlight.sh examples/module-layout/gom-app/main.gom > main.html
```

The output includes the small stylesheet generated from
[`tree-sitter-config.json`](tree-sitter-config.json). Highlighted tokens use
CSS classes derived from the standard capture names in
[`../../tree-sitter-gom/queries/highlights.scm`](../../tree-sitter-gom/queries/highlights.scm),
so the HTML can either be used as-is or restyled by replacing that stylesheet.

By default the script uses `tree-sitter-cli` 0.25.10 through `npm exec`. To
use an already installed compatible binary instead:

```sh
TREE_SITTER=/path/to/tree-sitter editor/html/gom-highlight.sh input.gom > input.html
```

The wrapper feeds the source to the CLI on stdin from `tree-sitter-gom/`.
This avoids depending on machine-wide tree-sitter parser discovery; the
repository-local grammar and query are always the ones used.
