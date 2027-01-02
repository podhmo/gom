> [!NOTE]
> Gom is under active development and is not yet complete. Syntax,
> semantics, generated code, and the command-line interface may change
> without notice.

# Gom

Gom is a statically typed, expression-oriented functional language that
transpiles to Go. The generated code is not meant to be clean, idiomatic
Go, but it is meant to be readable enough for a human to inspect and
debug. Gom combines ML-style features — sum types, exhaustive pattern
matching, curried functions, and Hindley–Milner type inference — with
direct calls into Go packages. It is most useful as a decision-heavy
component inside a Go system rather than as a blanket replacement for Go;
see [Why Gom](docs/why.md) for the adoption fit and weak-fit boundaries.

```gom
package main

import go "fmt"

type Shape =
  | Circle (radius: Float)
  | Rect (w: Float) (h: Float)

fn area (s: Shape) -> Float = match s {
  Circle r -> 3.14159 * r * r
  Rect w h -> w * h
}

fn main () -> Unit = {
  ignore (fmt.Println (area (Rect 2.0 3.0)))
  ()
}
```

`gom build main.gom` writes `main.go`, which you can run with the Go
toolchain. Curried functions become nested `func` values, ADTs become
sealed interfaces with variant structs, and `//line` directives point back
to the `.gom` source. The output is a debuggable artifact, not source to
maintain by hand.

## Install

Go 1.27 or newer is required. Install the v0.2.0 toolchain with:

```sh
go install github.com/podhmo/gom/cmd/gom@v0.2.0
export PATH="$(go env GOPATH)/bin:$PATH"  # if GOBIN is set, use that instead
gom version
```

`gom version` prints the main module version recorded in the binary. For a
release binary it is `v0.2.0`; a binary built from a source checkout prints
`(devel)` or an unpublished VCS pseudo-version derived from the nearest prior
release tag. Use
`go version -m "$(command -v gom)"` when the VCS revision or full build
settings are needed.

A release-installed binary makes `gom init` and module-less `gom run`
use the exact `github.com/podhmo/gom v0.2.0` module dependency. A binary
built from a source checkout instead uses a local `replace` to that
checkout (or `GOM_TOOLCHAIN_ROOT`), which is intended for development.

v0.2.0 is the first release whose `gom info` uses positive-only
regeneration by default. Do not regenerate a positive-only interface
with v0.1.1 or older; the older toolchain can treat omitted members as
new and mass-publish them.

## Quick start

`gom run` is the zero-config path for one program. It compiles the package
directory's `.gom` sources, writes generated `.go` beside them, links a
temporary binary, and executes it:

```sh
cat > main.gom <<'EOF'
package main

import go "fmt"

fn main () -> Unit = {
  ignore (fmt.Println "hello")
  ()
}
EOF

gom run .
```

For a project, create its module files with `gom init` — the canonical project
template for v0.2.0:

```sh
gom init -dir hello example.com/hello
cd hello
gom run .
```

The detailed module-resolution, checksum, existing-module, and rollback rules
stay in the language spec and the [project layout guide](skills/gom-agent-guide/references/project-layout.md);
this README intentionally keeps only the minimal path.

To work on the compiler or run the repository tutorial locally:

```sh
go build -o ./gom ./cmd/gom

cd tutorial/01-hello
../../gom build main.gom
go run .
```

Tutorial steps share this repository's Go module. `tutorial/run.sh` and
`go test ./tutorial/` assemble a scratch module per step with a `replace`
directive that points generated code at this repository.

The public documentation entrypoint is <https://podhmo.github.io/gom/>, which
links to the rendered tutorial at <https://podhmo.github.io/gom/tutorial/>.
It is the latest-only, unversioned documentation site generated from `main`;
there is no release-fixed or hybrid versioned documentation site
([decision](docs/decisions/2026-12-02-public-docs-latest-only.md)). The tutorial
is regenerated and deployed by the Tutorial Pages workflow when tutorial inputs
change on `main`; generated HTML is not committed.

## Project layout and generated artifacts

`gom init` is the starting point for a new project. `examples/module-layout/`
is **not** a copy template; it is a reference example showing how a publishable
library, Gom/Go consumers, and committed generated artifacts can be arranged.

`foo.gom` generates `foo.go` beside it. Never edit or hand-write over that
generated file. Tests in ordinary `foo.gom` write their internal test half as
`foo__internal_test.go`; a file-level `foo_test.gom` is test-only source and
writes the natural `foo_test.go`. A CLI meant for `go install` is the deliberate
exception to the repository examples' temporary-output practice: commit
`cmd/NAME/main.go`, keep `go.mod` on a versioned `github.com/podhmo/gom` dependency when publishing,
and regenerate/check the artifact before tagging. Consumers then run
`go install MODULE/cmd/NAME@VERSION` without installing the Gom compiler.
The repository uses generated `.go` differently by purpose:

| Use | Policy |
| --- | --- |
| Tutorial outputs | Ignored; the `.gom` inputs are the source of truth |
| Publishable library artifacts | Committed so Go-only consumers do not need the compiler |
| Publishable CLI artifacts | Committed under `cmd/NAME` so consumers can use `go install MODULE/cmd/NAME@VERSION` |
| Consumer examples | Committed as teaching artifacts and checked for freshness |
| Repository CLI examples | Built into temporary output; generated `.go` is not committed |

## Commands

| Command | Purpose |
| --- | --- |
| `gom build` | Compile `.gom` files to `.go` |
| `gom check` | Type-check and pattern-check without emitting code |
| `gom test` | Compile and run tests in ordinary `.gom` and `_test.gom` files |
| `gom run` | Compile and execute a `package main` program |
| `gom init` | Create the initial `go.mod`/`main.gom` pair |
| `gom fmt` | Format `.gom` files (no configuration) |
| `gom fix` | Apply diagnostic fixes marked safe |
| `gom info` | Generate `.gomi` interface drafts or inspect stdlib interfaces |
| `gom list` | List importable stdlib short names |
| `gom guide` | Print or copy the embedded language guides |
| `gom dump` | Print a compiler phase's IR (developer tool) |
| `gom explain` | Explain error codes and search language concept cards |
| `gom schema` | Print the JSON Schema of the message stream |
| `gom inspect` | Inspect types and definitions at exact positions (`hover` / `peek-def`, repeatable `--loc`) |
| `gom surface` | Print the compiler-owned generated-Go surface inventory as deterministic JSON |
| `gom extern audit` | Audit `//gom:noescape` extern callback backing implementations against a project-local reviewed registry |
| `gom version` | Print the compiler binary's module version |

Diagnostics are JSON Lines by default; add `-format text` or set
`GOM_REPORT_FORMAT=text` for a human-readable rendering.

## Where to look

| Topic | File |
| --- | --- |
| Executable language tour | [`tutorial/README.md`](tutorial/README.md) |
| Adoption fit and weak-fit boundaries | [`docs/why.md`](docs/why.md) |
| Migrating from Go to Gom (Japanese) | [`docs/ja/go-to-gom-migration.md`](docs/ja/go-to-gom-migration.md) |
| Practical guide for agents and newcomers (syntax tour, common mistakes) | [`skills/gom-agent-guide/SKILL.md`](skills/gom-agent-guide/SKILL.md) |
| Post-adoption design judgment guide | [`skills/idiomatic-gom/SKILL.md`](skills/idiomatic-gom/SKILL.md) |
| Normative language spec (Japanese) | [`docs/spec.md`](docs/spec.md) |
| Formal grammar | [`docs/grammar.ebnf`](docs/grammar.ebnf) |
| Compiler design and implementation principles | [`docs/design.md`](docs/design.md) |
| Diagnostic catalog | [`docs/error-codes.md`](docs/error-codes.md) |
| Design decisions and their rationale | [`docs/decisions/`](docs/decisions/) |
| Known spec/implementation gaps and open concerns | [`docs/implementation-gaps.md`](docs/implementation-gaps.md), [`docs/implementation-gaps-archive.md`](docs/implementation-gaps-archive.md), [`docs/problems/`](docs/problems/) |
| A larger example program (Gist CLI) | [`examples/gist-cli/README.md`](examples/gist-cli/README.md) |
| Concurrent link checker example | [`examples/linkcheck/README.md`](examples/linkcheck/README.md) |
| Recursive grep / cancellation example | [`examples/rgrep/README.md`](examples/rgrep/README.md) |
| Module boundary reference example (library, consumers, artifacts) | [`examples/module-layout/README.md`](examples/module-layout/README.md) |
| Repository layout and development commands | [`skills/gom-compiler-dev/SKILL.md`](skills/gom-compiler-dev/SKILL.md) |

The compiler itself is written in Go. Sources flow through
`syntax` → `resolve` → `check` → `pattern` → `lower` → `codegen` under
[`internal/`](internal/), with the CLI in [`cmd/gom/`](cmd/gom/) and runtime
support for generated code in [`rt/`](rt/) and [`stdlib/`](stdlib/).
