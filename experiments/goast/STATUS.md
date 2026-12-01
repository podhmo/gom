# goast port status

Implemented in Gom and covered by smoke tests (plus Go-facing wrapper tests):

- all node data types (adapted: interface positions are `any`; `DeclStmt`/`ExprStmt` have a `gom_node` marker field)
- `Pos`/`End` methods and dynamic dispatch helpers
- `Walk`, `Inspect`, preorder collection helper
- `CommentGroup.Text`
- `Scope`/`Object` core operations
- `NewIdent`, `IsExported`, `Unparen`, `IsGenerated`
- exact `Node`/`Expr`/`Stmt`/`Decl`/`Spec`/`Visitor` interfaces through handwritten marker-method shims
- uppercase Go-facing wrappers for implemented core operations, including `Walk`, `Inspect`, `Preorder`, `PreorderStack`
- filtering/export APIs (`FilterDecl`, `FilterFile`, `FilterPackage`, `FileExports`, `PackageExports`)

Not yet ported:

- `CommentMap`
- directive parsing API (`ParseDirective`, `ParseArgs`)
- printing (`Print`, `Fprint`, `NotNilFilter`)
- import resolution / package merging (`NewPackage`, `MergePackageFiles`)
- `SortImports`

Known adaptation notes are in `../../../docs/sketch/2026-12-01-go-ast-port-findings.md`.
