# goast experiment status

## Stage 1: faithful port

The base layer contains a faithful first-pass port of the `go/ast` API surface.
Exact Go-facing interfaces and reflection/FileSet/mutation-heavy adapters live
in that layer's handwritten compatibility files.

## Stage 2: idiomatic core

The current layer prioritizes an idiomatic Gom core:

- expression, statement, spec, declaration, object-reference, and node alternatives are closed sum types
- nullable syntax positions use `Option` where the core representation can express them
- position dispatch and traversal are exhaustive matches over those sums
- filtering and package merging operate on typed alternatives rather than `Go.Any` type switches
- Go compatibility is separated into `experiments/goast/adapter`; it converts syntax trees between the Gom core and `go/ast` with reflection at the boundary

The exact drop-in `go/ast` interface shims from stage 1 are intentionally not
part of this layer. They are recoverable from the base branch and will be
replaced by conversion-oriented adapters rather than in-place type erasure.

## Stage 3: tree-shaped modernization

Traversal is organized around `children_list` as the single direct-child tree
description. `children_list` is now a pure per-node constructor rather than a
mutation-driven reuse of traversal; `walk` consumes that tree generically, and
`preorder` is derived with pure recursion. This is the broad structural
refactor required before smaller modernizations. The `.gomi` surface has also
been narrowed so implementation helpers and test-only traversal helpers no
longer become exported Go API.

Currently verified:

- Gom smoke tests for comments, positions, traversal control flow, scope, unparen, and generated-file detection (13/13 passing, zero warnings)
- Go-oracle tests for expression positions, preorder traversal, and `Unparen`
- parser-backed oracle tests covering preorder child order across the broad fixture's interior node shapes, including adapter round-trip conversion
- real-Go-file corpus oracle tests using non-test files up to 100KiB from GOROOT's `go/ast`, `go/parser`, `go/scanner`, and `go/token` packages, comparing both preorder order and adapter round-trip conversion
- adapter-level `Fprint`, `NewCommentMap`, and duplicate-removing `SortImports` behavior against Go oracle results
- pure rebuild filtering for files and declarations against `FilterFile`/`FileExports` Go oracles, including input immutability
- deterministic `NodePackage` traversal in filename order
- package merging through typed `MergeOptions` against all eight Go `MergeMode` combinations
- final structural oracle audit comparing preorder order, `Pos`/`End`, and all exported syntax fields after adapter round-trip, excluding only the intentionally unsupported object-resolution fields

Known temporary regressions in this layer:

- `NewPackage` and exact drop-in interface adapters are intentionally rejected in this layer; `Print`/`Fprint`, `CommentMap`, and `SortImports` exist as conversion-oriented adapter APIs. Adapter `SortImports` copies the sorted syntax tree back into the input file and does not preserve interior node identity
- broad object `Data`/`Type` remain `Go.Any` because `go/ast` defines them as open-ended extension points

## Main Go-interop update

The layer has been updated against the current `origin/main` Go interop
surface. `Go.Slice.append`, `Go.Map.entries`, and declared-element
`List`/`Go.Slice` conversion removed three handwritten generic extern shims;
the remaining empty-list-to-nil-slice normalization is still explicit in the
`.gom` boundary helper. `walk` now uses the typed one-field function record
`type Visitor = { visit: Option Node -> Option Visitor }`, so visitor control
no longer passes through `Go.Any`. The reverse adapter derives Go struct to
Gom variant mappings and `Option` constructors from compiler-generated ADT
metadata rather than duplicating those shapes in handwritten tables. The
Go-domain mapping in `structTargets` remains handwritten because it is not ADT
shape information.

The 2026-12-04 main refresh additionally regenerates the experiment with the
wave80-83 toolchain. `basic_test.gom` now uses the native `_test.gom`
test-only file semantics; generated artifacts and interfaces were refreshed,
and the stale `basic_test_test.go` artifact was removed. Current `gom inspect`
can jump through the goast codebase from type expressions, qualified record
literals, constructors, unique record field names, and builtin `Option` /
`Result` constructors. ADT constructor metadata overlays are unit-aggregated
and multi-line formatted, so the earlier duplicate registration and huge-line
readability issues are no longer present. Detailed fit notes are in
`docs/sketch/ja/2026-12-04-goast-main-update-recheck.md`.

The 2026-12-05 wave84-91 refresh regenerates artifacts with module-root-stable
`//line` paths and simplifies parser interface management with durable
`//gom:private type T` claims. `Mode` alias spelling now survives `gom info`
regeneration, and owner-aware field inspection reaches the correct implementation
declaration in the goast AST. Detailed fit notes are in
`docs/sketch/ja/2026-12-05-goast-main91-recheck.md`.

The type-switch guard modernization represents switch guards as a
parser-internal tree before lowering them to Go-shaped `SwitchStmt` /
`TypeSwitchStmt` boundaries. Bare and assigned type-switch guards no longer
need fake statement decoding in the switch control flow. Detailed fit notes are
in `docs/sketch/ja/2026-12-05-goast-type-switch-modernization.md`.

## Progress toward the full experiment

| Area | State | Notes |
| --- | --- | --- |
| Stage 1: faithful `go/ast` port | Done | Stacked PR #459 |
| Stage 2: idiomatic core | Done | Stacked PR #460; core sums, `Option` boundaries, positions/filter/merge/walk, and the first conversion adapter are in place |
| Stage 3: tree-shaped modernization | Done | Stacked PR #462; traversal is tree-shaped and deterministic for packages, filtering is pure, and merge uses typed options |
| Stage 4: final oracle audit | Done for the supported AST surface | Real-file corpus now checks preorder order, `Pos`/`End`, and exported syntax fields after round-trip; filtering, merging, comments, printing, and import sorting also have Go oracle coverage |
| Parser rewrite | Scanner core oracle passed; initial declaration grammar oracle passed | Conditional on the AST boundary stabilizing; parser work continues above stacked PR #462 and scanner PR #463 |

## Parser dependency inventory

Initial scope is `ParseFile` / `ParseExprFrom`-equivalent behavior with object
resolution always skipped. `ParseDir`, `parser.ParseExpr` convenience wrappers,
`Trace`, exact `scanner.ErrorList` API compatibility, and `resolver.go` are outside
the first parser layer. `resolver.go` is unnecessary for this scope because the
supported AST surface already excludes object-resolution fields and Go only calls
it when `SkipObjectResolution` is unset.

| Dependency | Needed by | Initial boundary |
| --- | --- | --- |
| `token.Token` constants, `String`, precedence, literal/operator/keyword predicates, `Lookup` | scanner and parser grammar | use `import go "go/token"` initially rather than porting the enum |
| `token.Pos` arithmetic and `token.NoPos` | all syntax nodes | already used by the AST core through Go interop |
| `token.File` line table | scanner positions, newline registration, line directives, error positions | keep as a narrow Go interop object using `Name`/`Size`/`Pos`/`Offset`/`Position`/`AddLine`/`AddLineColumnInfo` |
| `token.FileSet` | public `ParseFile`/`ParseExprFrom` entrypoints only | adapter boundary; not part of the Gom parser core |
| `token` red-black tree and serialization | `FileSet` internals and persistence | out of scope |
| scanner input loop (`next`, `peek`, offsets, UTF-8/BOM validation) | all scanning | port to Gom scanner state |
| comments, CR stripping, `//line`/`//go:line` directives | scanning and parser comments | port, with line-table mutation confined to `token.File` |
| number/rune/string literal scanning, identifier Unicode rules, semicolon insertion | scanning | port and oracle as `(pos, tok, lit)` sequences |
| scanner error accumulation/sorting | parser diagnostics | represent errors as Gom values first; exact `scanner.ErrorList` compatibility is adapter work |
| parser token/comment lookahead, expectations, synchronization, nest limit | all parsing | port after scanner; bailout panic becomes explicit parser state or a controlled boundary behavior |
| declaration/expression/statement/type-parameter grammar | `ParseFile` and `ParseExprFrom` | port incrementally in that order, then comments and error recovery |
| `go/build/constraint` | only extracting `File.GoVersion` from `//go:build` comments | defer; not needed for initial grammar oracle |
| resolver/object resolution | deprecated `Obj`/`Scope`/`Unresolved` fields | out of scope by design |

The first oracle for the scanner compares `(pos, tok, lit)` sequences and error
positions/messages with Go's scanner over the same `token.File` line-table
implementation. The initial `experiments/goast/scanner` port now passes that
oracle for handwritten operator/literal/comment cases, malformed-input cases,
CR stripping, line directives, invalid UTF-8/UTF-16 BOM input, `ScanComments`
disabled scanning, and 25 non-test files up to 100KiB from GOROOT's `go/ast`,
`go/parser`, `go/scanner`, and `go/token` packages. The exact mutable
`scanner.Scanner`/`scanner.ErrorList` API is still an adapter concern rather
than this value-oriented core. Parser output should reuse the existing adapter
oracle: `go/parser` output converted with `FromGoNode` and compared by preorder
order, `Pos`/`End`, and exported syntax fields.

The first `experiments/goast/parser` increment now covers the package clause,
single and parenthesized import declarations, const/var declarations, simple
non-generic type declarations and aliases, qualified and instantiated type
names, array/pointer/map/channel/parenthesized types, struct types with named
and embedded fields, function types with named/unnamed/grouped/variadic
parameters and results, interface types with methods and basic embedded type
terms, identifier/basic-literal/parenthesized/unary/binary expressions,
selector/type assertion/index/slice/index-list/call suffixes, variadic call
ellipses, pointer dereference expressions, composite literals including nested
and key-value elements, function declarations and methods, function literals,
blocks, return/branch statements, local const/var/type declarations, expression
and assignment statements, send/inc-dec statements, empty statements, labeled
statements, `if` statements, classic and condition-only `for` statements, range
statements, expression/type switches, select statements, receive expressions,
`go`/`defer` statements, type parameter declarations on type and function
declarations, type-set constraints with approximation/union terms, comment
collection plus lead/line comment association for files, declarations, specs,
and struct/interface fields, public `ParseExpr`-equivalent parsing, and
semicolon consumption. Control-flow headers
use an `expr_lev`-style parser state so composite literal braces are not
confused with statement blocks, while expression nesting increments that level
inside parentheses, call arguments, composite literal elements, and function
literal bodies. Its oracle test converts the Gom AST through `ToGoNode` and
compares the complete `go/ast.File` with stdlib `go/parser` under
`SkipObjectResolution|ParseComments` for 139 valid-input cases; `ParseExpr` has
eight additional oracle cases. Initial error recovery is in place: operand,
statement, and declaration error paths synchronize through an
`advance`-equivalent with `stmtStart`/`declStart` token sets and Go's
`syncPos`/`syncCnt` progress protection, and invalid-input cases compare
the complete recovered partial `go/ast.File` by deep equality. The real-Go
corpus oracle parses 24 valid non-test files up to 100KiB from GOROOT's
`go/ast`, `go/parser`, `go/scanner`, and `go/token` packages (including valid
`testdata` fixtures, with one intentionally invalid fixture skipped) and
compares complete `go/ast.File` deep equality including `File.GoVersion`
extracted from `//go:build` constraints. Go's `nestLev` limit is also in
place: the parser tracks the same entry points and iterative primary/binary
nesting counts with explicit state rather than panic/recover, emits
`exceeded max nesting depth` at the Go position, stops advancing after the
bailout, returns the empty recovery `File` shape for `ParseFile`, and uses
`Option` for the `ParseExpr` result because the Go API returns a nil
expression after bailout. Nesting oracle cases cover the below-limit
boundary, deep parentheses, flat binary and selector chains, nested composite
literals, and the empty-file bailout result. Type/parameter/spec error recovery is also in place for the main invalid
shapes: missing types in type specs and embedded struct/interface terms,
invalid parameter tokens, missing parameter names/types, distributed blank
names and `BadExpr` repair, invalid ellipses in parameter/result lists, and
missing type-parameter constraints. These cases preserve Go's recovered AST
shape while emitting the corresponding parser error. Parser diagnostics now
use Go's `errorExpected` formatting for the implemented error paths, including
literal/newline/token rendering, missing-comma diagnostics, and exact
line/column positions in the invalid-input oracle. Default-mode duplicate
suppression on a line and bailout-style error capping are also in place: the
oracle reproduces Go's 11 recorded errors for a 20-error declaration stream.
Exact `parser.Mode` support is now in place for the implemented parser surface.
The public parser API takes an explicit `Mode` argument represented as
`type alias Mode = Int` plus exported bit constants, combined with `|||` and
tested with `&&&`. This mirrors Go's bit-flag mode exactly and avoids a closed
ADT or options record encoding every combination of independent flags. A later
idiomatic layer can wrap the flags in a narrower Gom-facing API if the
experiment shows that bit manipulation is too easy to misuse. Implemented mode
behavior covers `PackageClauseOnly`, `ImportsOnly`, `ParseComments`,
`DeclarationErrors` for the invalid `_` package name, and `AllErrors` control
of same-line suppression/error capping. Comments are skipped in the scanner
lookahead when `ParseComments` is unset, while `//go:build` version extraction
still runs. Scanner and parser errors are merged in event order for suppression
and capping, then sorted with Go's `scanner.ErrorList` ordering. Mode oracle
coverage compares complete ASTs and exact error positions/messages for comment
retention, package/import truncation, declaration errors, all-errors behavior,
and scanner/parser error interleaving in `ParseExpr`. `Trace` and
object-resolution modes remain outside this layer; `SkipObjectResolution` is
effectively always true because object resolution is outside the supported AST
surface.

The first less-common error-path audit is also in place. Exact recovered AST
and diagnostic position/message oracle cases now cover `1 expression`, `1 or 2
expressions`, `at most 2 expressions`, empty/missing-comma type argument lists,
assignment expressions in if/for/switch guards, `=` in a type-switch guard,
missing if conditions, newline-before-block if headers, and select send/receive
expression-count recovery. The remaining known diagnostic gaps are array-length
trailing commas, empty type-parameter lists, type parameters on function types
or interface methods, missing middle/final indices in 3-index slices,
parenthesized types in composite literals, parenthesized/non-call expressions
in `go`/`defer`, non-string literal import paths, and unexpected semicolon or
newline before a function body. A complete audit of those and any other
less-common error paths remains unimplemented.

## Parser idiomatic refactor (stage 2)

The parser now has a separate idiomatic-refactor layer. The first type-level
increments replace primitive encodings with domain alternatives: simple
statement parsing modes/results are sum types rather than integer modes plus a
boolean, parser comment slots use `Option` internally rather than nil comment
sentinels, and for headers distinguish classic three-part headers from range
headers as a sum type. The continuation structures switch headers as explicit
initializer/guard values with a closed expression-vs-type-switch guard
classification, and splits raw parameter-declaration alternatives from the
narrowed named-parameter form used after type distribution. Follow-up
increments distinguish parser bailout causes as a sum type, keep if-header
semicolon position/spelling as an optional record, remove nil-as-absence from
qualified-ident parsing, and keep type-spec type parameters/assignment positions
as `Option` until the Go-shaped AST boundary. Later increments close type-name
extraction alternatives, use `Option` for call ellipses and parameter error
positions, and replace ellipsis/parameter-list mode booleans with small sum
types. Each increment is oracle-checked at 259 tests passing / 1 skipped.

## Parser modernization (stage 3)

The first broad control-flow rewrite removes the unary-`range` assignment
encoding. Range clauses are now parser-internal syntax: `RangeClause` carries a
closed `RangeBinding`, the range position, and the target expression directly;
`RangeAssignment` separates assign from define; key/value/excess LHS shapes are
closed alternatives; and the bare-range `token.NoPos` / `token.ILLEGAL` pair is
created only at the Go-shaped `ast.RangeStmt` boundary. Simple statement parsing
now exposes the shared consumed prefix as `SimpleStmtStart`, so ordinary simple
statements and range-or-simple parsing no longer duplicate the assignment-start
branch. `ExprList1` also makes the parser's nonempty expression-list invariant
available where range LHS arity is classified.

Behavior and diagnostics are intended to be unchanged. The oracle remains 259
run / 0 failed / 1 skipped, including the invalid `for a, b, c := range xs`
recovery case. Follow-up cleanup split temporary simple-statement result
variables and made complex `match` scrutinees read as named locals in separate
appearance-only commits.

## TODO before calling the experiment complete

The supported AST surface has passed its final Go-oracle audit. Remaining work is the optional parser rewrite below; object-resolution compatibility remains intentionally outside the syntax-tree adapter.

Parser rewrite milestones, if the AST experiment proceeds that far:

1. Done: inventory which parts of `go/scanner`, `go/parser`, and `go/token` are required rather than assuming a full port.
2. Done: port scanner primitives needed by the parser, with Go oracle tests for positions, literals, comments, errors, semicolon insertion, and real Go corpus files; `token.Token`/`token.Pos`/`token.File` initially remain narrow Go interop dependencies.
3. Port parser grammar coverage incrementally: declarations, expressions, statements, comments, then error recovery.
4. Compare parser output against `go/parser` through the reverse adapter using preorder position sequences and selected structural fields.
5. Keep mutation-heavy or FileSet-heavy behavior in adapters unless the core representation can express it idiomatically.

Resolved design decisions:

- `NodePackage` uses deterministic filename ordering as an intentional modernization rather than Go's unstable map traversal order
- filtering is a pure rebuild API in the idiomatic core
- object-resolution fields remain outside the syntax-tree adapter; exact deprecated object-resolution compatibility is not part of this layer
