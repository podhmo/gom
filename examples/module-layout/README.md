# Module layout reference: publishable Gom library plus consumers

This directory is a **reference example**, not a project template. For a new
project, use `gom init`; that command is the canonical project template. This
example exists to show the module boundary that the CLI examples do not show:
one publishable Gom library consumed both from Gom and from handwritten Go,
with the generated artifacts arranged so the boundary can be inspected.

```text
examples/module-layout/
  textkit/   publishable Gom library module
  cli/       publishable CLI module using the library
  gom-app/   consumer application written in Gom
  go-app/    consumer application written in handwritten Go
```

The modules are nested on purpose. They are separate Go modules, and the root
`go test ./...` does not enter them automatically. `integration_test.go` in
this directory is the repository-local harness: it regenerates the committed
artifacts into temporary output, compares them, then runs both consumers.

The `example.com` module paths and local `replace` entries are part of that
repository-local harness. They are not a copy/paste publishing template, and
this example does not document rewriting them for a real publish. The direction
for real versioned module publishing is recorded in
[the module publish workflow decision](../../docs/decisions/2026-11-30-module-publish-workflow-boundary.md).

## Generated artifact policy

Generated `.go` files have different roles in this repository:

| Use | Policy | Example here |
| --- | --- | --- |
| Tutorial outputs | Ignored; the `.gom` inputs are the source of truth | not in this example |
| Publishable library artifacts | Committed so Go-only consumers do not need the compiler | `textkit/textkit.go` |
| Publishable CLI artifacts | Committed so `go install MODULE/cmd/NAME@VERSION` works without the compiler | `cli/cmd/slugger/main.go` |
| Consumer examples | Committed as teaching artifacts and checked for freshness | `gom-app/main.go` |
| Repository CLI examples | Built into temporary output; generated `.go` is not committed | not in this example |

`go-app/main.go` is handwritten Go, not generated output. Handwritten Go
backing such as `textkit/shim.go` is source and is committed independently of
this generated-artifact policy.

## `textkit`: the publishable library

`textkit` has three source roles:

- `textkit.gom` is the implementation.
- `textkit.gomi` is the public contract. `CaseStyle` is transparent, `Slug`
  is abstract, and the private `normalize` helper is claimed with
  `//gom:private` so regeneration does not accidentally export it.
- `textkit.go` is generated and committed. A consumer module can depend on
  the library without running the Gom compiler.

`shim.go` contains the small handwritten Go backing for the `@extern`
`normalize` function. This is intentionally representation-level code; the
example is not trying to be a complete Unicode slug library.

Regenerate the publish artifacts from the repository root:

```sh
gom info examples/module-layout/textkit
gom build examples/module-layout/textkit
```

Generated `//line` paths are module-root-relative and stable across the
compiler invocation directory, so freshness can be regenerated from either
the repository root or the module/package directory.

## `cli`: the publishable command artifact

`cli/cmd/slugger` is a `package main` written in Gom. Its generated
`main.go` is committed because that file is the publish artifact: once the
module is tagged at a real module path, a consumer installs it with the
ordinary Go command:

```sh
go install example.com/gom-cli/cmd/slugger@VERSION
```

Replace `example.com/gom-cli` and `VERSION` with the real module path and
tag. `go install ...@version` ignores the consumer's current module, uses
the Go module proxy/checksum database, and does not require the Gom compiler
because the generated `.go` files are already in the module artifact.

The repository-local `go.mod` uses `replace` entries only because the
example is unpublished and must point at this checkout. Before publishing a
real CLI module, replace those development entries with normal versioned
requirements, regenerate artifacts, run the repository/module freshness
check, and verify a clean `go install MODULE/cmd/NAME@VERSION` after the tag
reaches the module proxy. Do not commit temporary CLI outputs outside this
publish-artifact boundary.

Regenerate this example's CLI artifact from the CLI module directory:

```sh
cd examples/module-layout/cli
gom build cmd/slugger
```

## `gom-app`: consuming from Gom

`gom-app/main.gom` imports the library as a Gom module dependency. The import
uses an explicit `textkit` alias because the module path ends in
`gom-textkit`, which is not itself a valid Gom identifier:

```gom
import textkit "example.com/gom-textkit"
```

The generated `gom-app/main.go` is committed as part of the teaching example
and is checked for freshness. Run it from its module directory:

```sh
cd examples/module-layout/gom-app
gom run main.gom
```

## `go-app`: consuming from handwritten Go

`go-app` imports the generated Go package directly. Its test uses the
transparent `CaseStyle` constructors and the intended `MakeSlug` /
`SlugText` boundary. `Slug` is abstract for Gom consumers, but the
generated Go ABI exposes it as a defined string type; `.gomi` is not a
Go-side encapsulation mechanism.

Run it from its module directory:

```sh
cd examples/module-layout/go-app
go test ./...
go run .
```

## Repository check

From the repository root:

```sh
go test ./examples/module-layout
```

This validates library and CLI artifact freshness, the Gom consumer output,
the handwritten Go consumer test, local `go install` of the committed CLI
artifact, and compilation of the library module itself.
