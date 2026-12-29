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

The compiler's own stdlib also spells short: `import "list"`,
`import "option"`, `import "result"`, `import "cmp"`, and
`import "str"` unfold to `github.com/podhmo/gom/stdlib/<name>` —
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
  of each source (test decls excluded); `GOM_BUILD_NOCACHE=1` disables it and
  `GOM_BUILD_CACHE_DIR` relocates it.
- `//gom:` directive lines carry annotations across the package
  boundary. `//gom:noescape` / `//gom:result-notaint` are re-inferred
  from ordinary bodies on regeneration; for an extern `fn` or
  function-typed extern `let` there is no inspectable body, so the
  prior lines carry within the same package directory while the canonical
  signature is unchanged. A rewritten extern signature drops them rather
  than moving a positional guarantee onto a different parameter.
  `//gom:mutable` is an author-written claim and also carries within the
  same package directory. `//gom:abstract Name` attached to a bare
  `type Name` keeps the implementation body hidden on regeneration;
  file-level `//gom:private <declaration>` omits the unchanged member;
  when the implementation declaration drifts, ordinary regeneration drops
  the stale claim, returns the member to the public draft, and warns
  W0005. `gom info --positive-only` instead keeps the member hidden,
  carries the stale claim for review, and still warns W0005.
  `//gom:private type T` is a durable name-only claim for an
  implementation type: it keeps hiding the same-named type even when
  its body shape or type parameter count changes. If the same member is
  publicly declared and privately claimed, regeneration warns W0006 and
  keeps the public declaration; remove one side explicitly. Member directives count only in the contiguous comment run directly
  above their declaration (or its attribute line); blank lines detach
  them. An `@method` line before an
  `fn` keeps the record→Go-interface method set.
- Drafting command: `gom info FILE|DIR...` (`moon info`-style)
  writes or updates the `.gomi` draft in the same canonical formatting as `gom fmt`; `-o -` prints it. When the prior
  interface uses a same-package transparent alias — including a
  parameterized alias — in a public declaration and the expanded meaning
  is unchanged, regeneration carries that alias spelling forward as
  documentation; it is not part of conformance. A `@method` declaration
  keeps its attribute line. Imported aliases are outside this carry.
  A stdlib
  short name (for example `gom info list`) prints the existing
  interface read-only when no same-named file/dir exists. `gom
  gomi` is a rename stub — it prints the pointer and exits 2.
  `gom info --positive-only FILE|DIR...` is the opt-in regeneration
  mode for an existing interface: it preserves the public member set,
  type abstraction, and method contracts; updates existing signatures
  from the implementation; and omits new members instead of publishing
  them or writing new private claims. A first draft with no prior `.gomi`
  remains maximal. If an existing public member or method contract
  disappears, a positive `@method` Go name changes, or an abstract
  type's parameter shape changes, E0610 stops the update instead of
  silently narrowing the contract. An existing `.gomi` that does not
  compile as an interface, or whose package clause does not match the
  implementation package, is not treated as an empty public surface:
  E0610 stops the update until the interface is repaired.
  `gom info --drop-private-claims FILE|DIR...` is the explicit migration
  from claim-based hiding to positive-only absence. It requires an
  existing `.gomi`, removes private claims, and verifies that the
  compiled before/after public API is identical — member set,
  signatures, arity, method contracts, type parameter shape, type
  abstraction, and the `//gom:noescape` / `//gom:result-notaint`
  contracts read by importers. If implementation drift would also change
  the public signature or those metadata contracts, E0611 stops the
  migration; first regenerate with `--positive-only` and review that API
  change, then run the migration. Positive-only contract violations such
  as a missing public member stop earlier as E0610.

Importers spell members `pkg.Name`; variant constructors spell
`pkg.Ctor` or the explicit `pkg.Type.Ctor`.

## Private claim operations

Use `//gom:private` claims when ordinary regeneration would otherwise
publish implementation details. They live in the `.gomi` even though the
member they hide does not. For packages regenerated with
`gom info --positive-only`, absence is enough for new implementation
details: the mode does not publish them and does not write new claims,
while existing claims remain readable for compatibility. Once a package
has migrated with `--drop-private-claims`, do not add new claims: absence
is the hiding mechanism. There are two legacy forms:

- `//gom:private type T` is the durable name-only claim for an
  implementation type. Prefer it for internal types: record fields,
  variants, and type parameter counts may change without republishing
  `T`.
- `//gom:private <full canonical declaration>` is exact. It is the
  only private form for `fn` and `let` helpers; there is no durable
  name-only value claim. An implementation `let` binding multiple names
  expands to one interface `let` per member, so exact claims also apply
  per member and may hide only part of that implementation binding.
  Regeneration auto-writes this form for a new lowercase `fn` or
  single-name `let` absent from the prior public surface and private
  claims.

When adding an internal type, write the durable claim before the next
`gom info` regeneration:

```text
//gom:private type ExprRootWitness
```

Then run `gom info -o - <pkg>` to inspect the draft without writing
it, and `gom info <pkg>` once the draft is right. If regeneration has
already produced a public type block, remove that whole public block
and leave the durable claim; do not keep both.

### Repairing W0005

W0005 means an exact claim no longer matches the canonical
implementation declaration. Ordinary regeneration drops the stale claim
and returns the member to the public draft; `--positive-only` keeps it
hidden and carries the stale claim for author review. First decide
intent:

1. **Keep private:** run `gom info --repair-private <pkg>` to rewrite
   the stale exact claim to the current canonical declaration without
   publishing the member. The repair is still reported as W0005, so
   review the diff. Manual repair remains valid when the exact claim
   needs editing: copy `data.declaration` from the JSON warning into
   the replacement `//gom:private <declaration>` line, remove the
   generated public declaration block, and rerun `gom info`. For an
   implementation type, consider replacing the exact claim with
   durable `//gom:private type T` instead.
2. **Make public:** with ordinary regeneration, keep the generated
   public declaration and let the stale claim disappear. With
   `--positive-only`, write the public declaration explicitly and remove
   the stale claim.

Never edit only the `.gom` implementation to match the old exact
claim merely to silence W0005; the claim describes the current
canonical declaration, not a frozen implementation contract.


### Repairing W0007

W0007 means regeneration omitted a new public type declaration because
it references a same-package type hidden by a private claim; writing it
would make the `.gomi` itself fail typechecking. This is not automatic
privacy inference. Choose the visibility explicitly:

1. expose the referenced type as a public or abstract interface member,
   or
2. hide the referencing type with durable `//gom:private type T` (or an
   exact claim) and rerun `gom info`.

Do not remove the referenced type's private claim merely to silence the
warning unless broadening API is intended.

### Repairing E0006

E0006 means a member that was explicitly public in the prior `.gomi`
now references a hidden same-package type in its typed public surface.
This applies to type declarations, type aliases, `fn`/`let` signatures,
and `@method` signatures. Regeneration neither suppresses the existing
API member nor writes the invalid declaration: it fails and leaves the
`.gomi` unchanged (and `-o -` prints no draft). Choose explicitly:

1. expose the referenced type as a public or abstract interface member,
   or
2. replace the referencing member's public declaration with an exact
   `//gom:private <full canonical declaration>` claim and rerun
   `gom info`.

Do not use durable `//gom:private type T` for the referencing `fn` or
`let`: the name-only durable form exists only for implementation types.

### Repairing W0006

W0006 means the prior `.gomi` contained both a public declaration and
a private claim for the same member. Regeneration keeps the public
declaration and drops the contradictory claim. If public API growth
was intended, no repair is needed after reviewing the warning. If the
member should stay private, remove the public declaration block and
keep or restore the intended claim, then rerun `gom info`. Do not
assume the private claim won: the public declaration always wins the
contradiction.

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
deliberately before rerunning `gom info --positive-only`. Do not bypass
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
implementation drift, first run `gom info --positive-only` and review
the public `.gomi` update, then rerun the migration. The migrated file
is not written on E0611.

After a successful migration, W0008 is the toolchain-floor reminder:
v0.1.1 is not sufficient. Regenerate the package only with the first
release containing positive-only regeneration, or — before that release
is tagged — a source build whose `gom info -h` lists both
`--positive-only` and `--drop-private-claims`.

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
