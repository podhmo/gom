---
name: gom-compiler-dev
description: Operational knowledge for developing the Gom compiler in this repository — spec/golden test fixtures, tutorial and benchmark harnesses, repo layout, and which docs are normative. Use when editing the compiler, adding spec fixtures or golden files, updating the tutorial, or working under testdata/. NOT for distribution — assumes the podhmo/gom repository is the working directory. For writing .gom user code, use gom-agent-guide instead.
---

# Gom compiler-repo development

Working knowledge for changing the language/compiler itself. Read
`gom-agent-guide` for how to *write* `.gom` code — this file covers
only what is repo-internal. `AGENTS.md` holds the working rules
(document taxonomy, decision workflow, implementation rules); this
file is the operational detail behind them.

## What to trust (this repo)

- **`docs/spec.md`** is normative for user-visible behavior — it is
  written in Japanese; `gom-agent-guide` is the English operational
  summary.
- **`docs/grammar.ebnf`** is the formal grammar.
- **`docs/error-codes.md`** is the generated catalog of every
  diagnostic code.
- **`docs/design.md`** is normative for compiler internals; §3 holds
  the canonical directory map and §7 the verification policy.
- **`tutorial/01-hello` … `27-extern-shim`** are executable,
  current examples — prefer copying them over inventing syntax.
- **`docs/implementation-gaps.md`** lists known spec↔implementation
  divergences — check it when "the spec says X but check says Y",
  and record new divergences there rather than editing spec to
  match implementation.
- **`docs/problems/`** catalogs unresolved ambiguities an LLM will
  hit — several entries in `gom-agent-guide`'s mistakes section
  come from there.
- **`docs/ja/release-runbook.md`** is the maintainer checklist for a
  toolchain release: artifact freshness gates, tag/proxy smoke, and
  rollback/retract policy.

## Add or edit a compiler spec-fixture

A spec rule → a case in `testdata/spec/`: `<name>.gom` plus
`<name>.expected.json` holding the expected diagnostics. A
package-unit rule (sibling files sharing scope) → a directory case:
`testdata/spec/<name>/` holding the member `.gom` files plus a bare
`expected.json` — all members compile as one unit. Regenerate
with `go test ./internal/build -run Spec -update`. Generated-Go
changes → `testdata/golden/` (directory cases produce one golden
per member file). `internal/gomtest` is the harness library, not
the driver; `go test ./internal/build` runs the suites.

## Repo checks

`make check` = gofmt + `go vet` + `go test -race` + sumtype +
staticcheck + experiments. The contract for any change:

```sh
gofmt -l .        # must print nothing
go vet ./...      # clean
go test ./...     # green
```

Suite map:

- `go test ./internal/build` drives `testdata/spec` and
  `testdata/golden` (TestSpec/TestGolden in `harness_test.go`;
  `-update` rewrites expectations).
- `go test ./skills` compiles every `gom`-fenced code block in
  `skills/` docs (`fail[=CODE]` asserts a diagnostic, `skip` opts
  out, `gomi` checks an interface file) and asserts every
  `skills/<name>/` is exposed via `.devin/skills/<name>` symlink.
- `testdata/dump`/`testdata/fmt` hold phase-IR and formatter
  goldens; `testdata/multifile`, `testdata/gocall`,
  `testdata/goiface`, `testdata/sumtype`, `testdata/voidhost` are
  scratch-module/host fixtures (see `docs/design.md` §3).

## Running the tutorial

```sh
cd tutorial/01-hello && gom build main.gom && go run .
tutorial/run.sh          # build + run + diff every chapter
go test ./tutorial/      # same drive as a Go test
```

For reading rather than execution, `sh scripts/tutorial-html.sh`
renders the same README/fixture sources into the disposable,
gitignored `tutorial/_site/` static site. Serve it locally (for
example `python3 -m http.server 8765 --directory tutorial/_site`)
and open `http://127.0.0.1:8765/`; regenerate after tutorial
source changes.

`tutorial/10-errors/badmatch.gom` is intentionally broken — the
only chapter that fails `gom check` (E0301 demo). Ordinary chapters
are single-package scratch-module examples; `26-packages-tooling`
is the multi-package capstone, so the harness compiles it with
`gom run tutorial/26-packages-tooling` from the repo root and
verifies that `gom info` regenerates its nested
`fraction/fraction.gomi` byte-for-byte. Root-level handwritten
`.go` shims (for example `27-extern-shim/shim.go`) are copied into
the scratch module; generated files whose names correspond to
same-directory `.gom` sources, plus `*_test.go`, are rebuilt
instead.

## Benchmarks and examples

Generated-code benchmark pairs in `bench/` are local-only:

```sh
sh scripts/bench-generated.sh /tmp/gom-bench.txt
python3 scripts/bench-ratio.py /tmp/gom-bench.txt
```

They are not CI thresholds. `examples/` holds use-case fixtures —
`gist-cli` (a complete CLI program with a Go host bridge) and
`module-layout` (publishable Gom library + Gom/Go consumers; if a
module path ends in a hyphenated non-identifier such as
`gom-textkit`, the Gom consumer needs an explicit alias like
`import textkit "example.com/gom-textkit"`).

## Repo layout

Canonical map: `docs/design.md` §3. In short: `cmd/gom/` is the
CLI (thin over `internal/`), `internal/` is the compiler
(`syntax` → `resolve` → `check` → `pattern` → `lower` → `codegen`,
`diag` + `types` shared), `rt/` + `stdlib/` are the runtime and
builtin-type support used by generated Go, and `testdata/` holds
the file-based suites listed above.
