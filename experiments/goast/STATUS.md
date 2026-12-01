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

- Gom smoke tests for comments, positions, traversal control flow, scope, unparen, and generated-file detection (12/12 passing, zero warnings)
- Go-oracle tests for expression positions, preorder traversal, and `Unparen`
- parser-backed oracle tests covering preorder child order across the broad fixture's interior node shapes, including adapter round-trip conversion

Known temporary regressions in this layer:

- `Print`/`Fprint`, `CommentMap`, `SortImports`, `NewPackage`, and exact interface adapters are absent; syntax-tree conversion is present, but these behaviors still need adapter-level reconstruction
- broad object `Data`/`Type` remain `Go.Any` because `go/ast` defines them as open-ended extension points
- visitor return remains `Go.Any` because Gom currently rejects the cyclic function type required for a fully typed visitor
