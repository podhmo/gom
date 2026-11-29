# Module layout example: publishable Gom library plus consumers

This directory is a project template for the module boundary that the CLI
examples do not show: one publishable Gom library consumed both from Gom and
from handwritten Go.

```text
examples/module-layout/
  textkit/   publishable Gom library module
  gom-app/   consumer application written in Gom
  go-app/    consumer application written in handwritten Go
```

The modules are nested on purpose. They are separate Go modules, and the root
`go test ./...` does not enter them automatically. `integration_test.go` in
this directory is the repository-local harness: it regenerates the committed
artifacts into temporary output, compares them, then runs both consumers.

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

Use these exact repository-root commands when checking freshness. Generated
`//line` paths mirror the input path spelling, so invoking the compiler with
a different absolute/relative spelling can produce a different generated
file for the same source.

The checked-in `go.mod` uses local `replace` entries so this repository is
self-contained. When publishing a real library, keep `require
github.com/podhmo/gom` for the runtime dependency but remove the local
`replace`; publish the `.gom`, `.gomi`, generated `.go`, and handwritten shim
together.

## `gom-app`: consuming from Gom

`gom-app/main.gom` imports the library as a Gom module dependency. The import
uses an explicit `textkit` alias because the module path ends in
`gom-textkit`, which is not itself a valid Gom identifier:

```gom
import textkit "example.com/gom-textkit"
```

Run it from its module directory:

```sh
cd examples/module-layout/gom-app
gom run main.gom
```

## `go-app`: consuming from handwritten Go

`go-app` imports the generated Go package directly. Its test uses the
transparent `CaseStyle` constructors but cannot construct a `Slug` record
directly because `Slug` is abstract in the `.gomi`; it goes through
`MakeSlug` and `SlugText`.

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

This validates artifact freshness, the Gom consumer output, the handwritten
Go consumer test, and compilation of the library module itself.
