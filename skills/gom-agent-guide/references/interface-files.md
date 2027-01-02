# `.gomi` interface files

Condensed from the language spec, chapter 7. The `.gomi` is Gom's
`.mli`: a package's public API, written separately from its `.gom`
implementation. Dependents compile against the `.gomi` alone.

**Status:** `.gomi` files parse, check, and are enforced: `gom
check` on a directory containing `x.gom` + `x.gomi` verifies
implementation↔interface agreement (E0601–E0603) and the interface's
listed names emit as exported Go identifiers (spec section 5). The
canonical example is the standard library itself —
`stdlib/{list,option,result}/*.gomi` is the public surface the
compiler resolves `List.map`/`Option.get`/`Result.map` from.
`import "mod/path"` (no `go` keyword) resolves a Gom package
through its `.gomi` — spelled as a full module path
(`import "example.com/m/shapes"`), then members spell
`shapes.Shape`, `shapes.Circle`, `shapes.area`. Resolution is
not limited to the main module: any package a module in the
build list provides works (`go list -m` resolution, vendored
builds honored). `import alias "mod/path"` renames the
file-local binding; without an alias the bound name is the
path's last segment.

The compiler's own stdlib also spells short: `import "ascii"`,
`import "cmp"`, `import "list"`, `import "option"`, `import "result"`,
and `import "str"` unfold to `github.com/podhmo/gom/stdlib/<name>` —
handy in external modules where the full path is noise.

## Syntax

A `.gomi` contains **only** `package`, `import` declarations, type
declarations, `fn`/`let` signatures, and `///` doc comments — no
expressions, no bodies (E0602). Imports in a `.gomi` use the same
forms as `.gom` (`import "path"`, `import go "path"`, aliased) and
scope the interface's own signatures only — a signature can name
`io.Reader` or another Gom package's `shapes.Shape`, and consumers
never see the interface's local import names.

```gomi
package shapes

/// A shape. Constructors are exposed, so users may match.
type Shape =
  | Circle (radius: Float)
  | Rect (w: Float) (h: Float)
  | Empty

/// Abstract type: name only, representation hidden.
type Canvas

fn area (s: Shape) -> Float
fn new_canvas (~width: Int) (~height: Int) -> Canvas
fn draw (c: Canvas) (s: Shape) -> Canvas
let unit_circle: Shape
```

Rules:

- One `.gomi` per package: `<pkgname>.gomi` — a file whose name
  doesn't match its package (or a second `.gomi`) is stray (E0604).
- `fn` signatures use the same parameter syntax as `.gom` —
  argument count, names, and labels are interface surface.
- A sum type with full constructors is **transparent** (Gom callers may
  construct and `match`); a bare `type Canvas` is **abstract**
  (opaque to Gom callers).
- Implementation types must agree with the interface — v1 allows
  only type-variable renaming (E0603). A `let` signature MAY
  quantify type variables: `let empty : List a` publishes the
  generalized value the impl's `let empty : List a = []`
  generalizes into. A non-function polymorphic member crosses
  the `.gomi` as a thunk — the member reads as a plain value
  (`m.empty : List a` at use sites) but emits `m.Empty[T]()`;
  a function-typed one (`let ident : (a) -> a`) stays a real
  `fn` member and is called normally (spec §7).
- `package main` needs no `.gomi` (binaries export nothing);
  every other package requires one (E0601). Sibling `.gom` files
  must all declare the same `package` name (E0605).
- Public names on the Go side are the capitalized form
  (`.gomi` `fn area` → Go `func Area`); unlisted definitions stay
  lowercase-private. Go keyword collisions mangle with a `_` suffix.
- Exported members whose emitted Go names collide — e.g.
  `type Foo` plus `let foo` (the value would dedup to `Foo1`,
  which importers cannot spell) — are an error on the declaring
  package (E0607); rename so the emitted names differ.
- A package that fails conformance (E0601/E0603) emits **no**
  output — partial `.go` files are withheld rather than left
  broken.
- Recompilation of dependents triggers only on interface changes
  (comments/formatting excluded) — implementation-only edits don't
  cascade. `gom build` keys its incremental cache on this interface
  hash plus a semantic token hash and line-layout fingerprint
  of each source (test decls excluded), and hits only while the recorded
  generated outputs still match byte-for-byte; `GOM_BUILD_NOCACHE=1` disables
  it and `GOM_BUILD_CACHE_DIR` relocates it.
- `//gom:` directive lines carry annotations across the package
  boundary. `//gom:noescape` / `//gom:result-notaint` are re-inferred
  from ordinary bodies on regeneration; for an extern `fn` or
  function-typed extern `let` there is no inspectable body, so the
  prior lines carry within the same package directory while the canonical
  signature is unchanged. A rewritten extern signature drops them rather
  than moving a positional guarantee onto a different parameter.
  `//gom:mutable` is an author-written claim and also carries within the
  same package directory. `//gom:abstract Name` attached to a bare
  `type Name` keeps the implementation body hidden on regeneration.
  File-level `//gom:private <declaration>` is legacy compatibility input:
  it omits the unchanged member, and when the implementation declaration
  drifts regeneration keeps the member hidden, carries the stale claim
  for review, and warns W0005. Regeneration never writes new private
  claims. `//gom:private type T` is a durable name-only legacy claim for
  an implementation type: it keeps hiding the same-named type even when
  its body shape or type parameter count changes. If the same member is
  publicly declared and privately claimed, regeneration warns W0006 and
  keeps the public declaration; remove one side explicitly. Member directives count only in the contiguous comment run directly
  above their declaration (or its attribute line); blank lines detach
  them. An `@method` line before an
  `fn` keeps the record→Go-interface method set. Its receiver may be a
  bare abstract type: this publishes the method contract without exposing
  the representation. A positive `@method` declaration also publishes the
  ordinary package-level function, so consumers call it as
  `pkg.name receiver args...`; receiver-method call syntax is not part of
  the Gom surface. Put
  `//gom:role-method <name> [note]` in the contiguous comment run directly
  above that `@method` when the method contract is needed for interface
  satisfaction but the package-level function should not be visible to
  Gom importers. `<name>` is the Gom function-name staleness guard. The
  optional note is human documentation — conventionally `as
  fmt.Stringer or a similar role` — and is not resolved or enforced.
  This does not hide the generated Go function or method; it only splits
  the importer-visible method contract from package-level call visibility.
  In the main module or explicit input, a missing guard, a non-`@method`
  target, or a guard mismatch warns W0011 rather than silently dropping
  the visibility claim. Misplaced known directives warn W0009 and
  malformed payloads or other guard mismatches warn W0010; external
  dependency `.gomi` files suppress these metadata warnings so newer
  toolchains do not break old consumers. When positive-only regeneration
  sees such malformed interface metadata, it preserves the original line
  verbatim with the same positional rule as unknown directives: attached
  lines stay before their member and detached lines collect at the top.
  The malformed line has no importer semantics and is not also carried as a
  canonical directive, so regeneration does not duplicate it. Fix or delete
  the line explicitly; once fixed, normal regeneration canonicalizes it
  again. Wrong-file-kind directives (for example
  `//gom:allow` in `.gomi`) are not preserved, and legacy private claims
  keep their separate migration rules.
- Drafting command: `gom info FILE|DIR...` (`moon info`-style)
  writes or updates the `.gomi` draft in the same canonical formatting as
  `gom fmt`; `-o -` prints it. A first draft with no prior `.gomi` is
  maximal. Regenerating an existing interface is positive-only by
  default: it preserves the public member set, type abstraction, and
  method contracts; updates existing signatures from the implementation;
  and omits new members instead of publishing them or writing new private
  claims. `--positive-only` remains accepted for script compatibility and
  is the same as the default. When the prior interface uses a
  same-package transparent alias — including a parameterized alias — in a
  public declaration and the expanded meaning is unchanged, regeneration
  carries that alias spelling forward as documentation; it is not part of
  conformance. A `@method` declaration keeps its attribute line. Imported
  aliases are outside this carry. A stdlib short name (for example
  `gom info list`) prints the existing interface read-only when no
  same-named file/dir exists. `gom gomi` is a rename stub — it prints the
  pointer and exits 2. If an existing public member or method contract
  disappears, a positive `@method` Go name changes, or an abstract type's
  parameter shape changes, E0610 stops the update instead of silently
  narrowing the contract. An existing canonical `.gomi` that does not
  compile as an interface, or whose package clause does not match the
  implementation package, is not treated as an empty public surface:
  E0610 stops the update until the interface is repaired. Canonical
  means the actual interface file, including unclean path spellings,
  not merely the exact raw path string.
  `gom info --drop-private-claims FILE|DIR...` is the explicit migration
  from legacy claim-based hiding to positive-only absence. It requires an
  existing `.gomi`, removes private claims, and verifies that the
  compiled before/after public API is identical — member set,
  signatures, arity, method contracts, type parameter shape, type
  abstraction, and the `//gom:noescape` / `//gom:result-notaint` /
  `//gom:role-method` presence contracts read by importers (their notes are
  documentation, not migration semantics). If implementation drift would
  also change the public signature or those metadata contracts, E0611 stops the
  migration; first regenerate with bare `gom info` and review that API
  change, then run the migration. Positive-only contract violations such
  as a missing public member stop earlier as E0610.

Importers spell members `pkg.Name`; variant constructors spell
`pkg.Ctor` or the explicit `pkg.Type.Ctor`.

## Legacy private claim operations

`//gom:private` is legacy compatibility input. Positive-only absence is
the current hiding mechanism: a member absent from the `.gomi` stays
unpublished, and regeneration does not write replacement claims. Do not
add new claims. Migrate existing claims with:

```sh
gom info --drop-private-claims <pkg>
```

The migration verifies that the compiled public API is unchanged before
writing. Until migration, there are two legacy forms:

- `//gom:private type T` is the durable name-only claim for an
  implementation type. Record fields, variants, and type parameter
  counts may change without making the claim stale.
- `//gom:private <full canonical declaration>` is exact. It is the only
  legacy private form for `fn` and `let` helpers; there is no durable
  name-only value claim. An implementation `let` binding multiple names
  expands to one interface `let` per member, so exact claims also apply
  per member and may hide only part of that implementation binding.

To hide a member in a migrated package, remove its public declaration
from the `.gomi` (or do not add it when trimming the first maximal
draft). The next positive-only regeneration keeps it absent.

### Repairing W0005

W0005 means a legacy exact claim no longer matches the canonical
implementation declaration. Positive-only regeneration keeps the member
hidden and carries the stale claim for author review. First decide
intent:

1. **Keep private:** migrate the package with
   `gom info --drop-private-claims <pkg>` when possible. If the package
   must keep legacy claims temporarily, run `gom info --repair-private
   <pkg>` to rewrite the stale exact claim to the current canonical
   declaration without publishing the member. The repair is still
   reported as W0005, so review the diff.
2. **Make public:** write the public declaration explicitly and remove
   the stale claim.

Never edit only the `.gom` implementation to match the old exact claim
merely to silence W0005; the claim describes the current canonical
declaration, not a frozen implementation contract.

### W0007 is retired

W0007 was emitted when ordinary regeneration drafted a new public type
that referenced a private same-package type. Positive-only regeneration
does not draft new public types for an existing interface, so current
toolchains do not emit W0007. If an existing public member drifts into
such a reference, E0006 is the repair point.

### Repairing E0006

E0006 means a member that was explicitly public in the prior `.gomi`
now references a hidden same-package type in its typed public surface.
This applies to type declarations, type aliases, `fn`/`let` signatures,
and `@method` signatures. Regeneration neither suppresses the existing
API member nor writes the invalid declaration: it fails and leaves the
`.gomi` unchanged (and `-o -` prints no draft). Choose explicitly:

1. expose the referenced type as a public or abstract interface member,
   or
2. remove the referencing member's public declaration from the `.gomi`
   so positive-only absence hides it, then rerun `gom info`.

Do not add durable `//gom:private type T` for the referencing `fn` or
`let`: the name-only durable legacy form exists only for implementation
types, and new private claims are not the migration direction.

### Repairing W0006

W0006 means the prior `.gomi` contained both a public declaration and
a private claim for the same member. Regeneration keeps the public
declaration and drops the contradictory claim. If public API growth
was intended, no repair is needed after reviewing the warning. If the
member should stay private, remove the public declaration block. In an
unmigrated package keep the existing intended claim; after migration
absence is enough. Then rerun `gom info`. Do not assume the private
claim won: the public declaration always wins the contradiction.

### Repairing E0610

E0610 is positive-only regeneration refusing to narrow an existing
public contract. `data.reason` says which contract broke:
`missing_public_member` means the implementation no longer provides a
prior public member, `method_contract_lost` means a positive `@method`
declaration lost its old Go method contract (including a rename through
`@method(GoName)`), `abstract_shape_changed` means a bare abstract
type's implementation type-parameter count changed, and
`invalid_prior_interface` means the existing `.gomi` could not be
verified as this package's interface. Restore the implementation
contract or repair the existing interface, or edit the `.gomi`
deliberately before rerunning `gom info`. Do not bypass
this by removing the prior public member silently; the diagnostic is
the review point.

### Repairing E0611

E0611 means `gom info --drop-private-claims` could not prove that the
migration only removed private claims. `data.reason` names the failed
check: `missing_prior_interface` means there was no `.gomi` to migrate;
`prior_interface_unverified` or `migrated_interface_unverified` means
one side did not compile for comparison (the underlying compile
diagnostic is emitted too); `missing_member`, `added_member`,
`signature_changed`, `arity_changed`, `method_contract_changed`,
`type_shape_changed`, and `abstraction_changed` mean the compiled public
API would differ; `noescape_contract_changed` and
`result_notaint_contract_changed` mean the importer-visible escape or
result-taint metadata would differ. A missing prior public member,
lost/renamed method contract, or abstract shape change stops earlier as
E0610 rather than reaching E0611. When the difference is intended
implementation drift, first run bare `gom info` and review
the public `.gomi` update, then rerun the migration. The migrated file
is not written on E0611.

After a successful migration, W0008 is the toolchain-floor reminder:
v0.1.1 is not sufficient. Regenerate the package only with v0.2.0 or
newer, or with a source build whose `gom info -h` lists the
`positive-only` and `drop-private-claims` flags.

## Visibility

A `.gomi`-listed member exports as its capitalized Go name. An
unlisted top-level `fn` or value stays a lowercase-private Go
identifier. An unlisted type is package-private in generated Go too:
its emitted name lowers the first letter of the exported spelling
(`Protected` → `protected`), with the ordinary deterministic numeric
suffix when package-scope generated names collide. Variants of a
transparent public sum stay exported (`Shape_Circle`); variants of an
abstract or unlisted sum are package-private (`shape_Circle`). A bare
abstract type is representation hiding for Gom importers, not complete
physical hiding from handwritten Go callers: public records still expose
fields or defined-type conversions in generated Go.
Visibility is not inferred from the case of the
Gom name: lowercase public functions and values are normal when listed
in the `.gomi`. The file is more than a visibility list — it also
owns the transparent/abstract type choice, signatures, `//gom:`
metadata, the implementation-conformance boundary, and the
interface hash used for incremental rebuilds. `import "mod/path"`
resolves a Gom package through its `.gomi` — including packages
from other modules in the build list and the stdlib short names
(`import "list"` …).
`.gom`-side import cycles are detected as E0606 (only the actual
cycle members are blamed); a cycle that exists only between
`.gomi` files surfaces as an ordinary E0203 import-load failure
instead.

When a plain `import "path"` fails, read the E0203 `class` before
editing source: `missing_gomi` means the package has no interface (for
a main-module package with `.gom` sources the diagnostic usually carries
`fix_command` such as `gom info lib`); `unreadable_gomi` means the file
exists but cannot be read; `not_in_module_graph` means the owning module
is missing from `require`/`replace`/workspace `use`;
`module_graph_unavailable` means `go list -m` itself failed; and
`no_go_module` means the project needs `gom init` at the intended module
root. The raw loader or toolchain error remains in `reason` /
`underlying_error`; do not treat the classification as a dependency
resolution change.
