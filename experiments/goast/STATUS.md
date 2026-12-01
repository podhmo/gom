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
- visitor return remains `Go.Any` because Gom currently rejects the cyclic function type required for a fully typed visitor

## Progress toward the full experiment

| Area | State | Notes |
| --- | --- | --- |
| Stage 1: faithful `go/ast` port | Done | Stacked PR #459 |
| Stage 2: idiomatic core | Done | Stacked PR #460; core sums, `Option` boundaries, positions/filter/merge/walk, and the first conversion adapter are in place |
| Stage 3: tree-shaped modernization | Done | Stacked PR #462; traversal is tree-shaped and deterministic for packages, filtering is pure, and merge uses typed options |
| Stage 4: final oracle audit | Done for the supported AST surface | Real-file corpus now checks preorder order, `Pos`/`End`, and exported syntax fields after round-trip; filtering, merging, comments, printing, and import sorting also have Go oracle coverage |
| Parser rewrite | Not started | Conditional on the AST boundary stabilizing |

## TODO before calling the experiment complete

The supported AST surface has passed its final Go-oracle audit. Remaining work is the optional parser rewrite below; object-resolution compatibility remains intentionally outside the syntax-tree adapter.

Parser rewrite milestones, if the AST experiment proceeds that far:

1. Inventory which parts of `go/scanner`, `go/parser`, and `go/token` are required rather than assuming a full port.
2. Port scanner/token primitives needed by the parser, with Go oracle tests for positions and literals.
3. Port parser grammar coverage incrementally: declarations, expressions, statements, comments, then error recovery.
4. Compare parser output against `go/parser` through the reverse adapter using preorder position sequences and selected structural fields.
5. Keep mutation-heavy or FileSet-heavy behavior in adapters unless the core representation can express it idiomatically.

Resolved design decisions:

- `NodePackage` uses deterministic filename ordering as an intentional modernization rather than Go's unstable map traversal order
- filtering is a pure rebuild API in the idiomatic core
- object-resolution fields remain outside the syntax-tree adapter; exact deprecated object-resolution compatibility is not part of this layer
