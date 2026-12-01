# goast port status

Implemented in Gom and covered by smoke tests:

- all node data types (adapted: interface positions are `any`; `DeclStmt`/`ExprStmt` have a `gom_node` marker field)
- `Pos`/`End` methods and dynamic dispatch helpers
- `Walk`, `Inspect`, preorder collection helper
- `CommentGroup.Text`
- `Scope`/`Object` core operations
- `NewIdent`, `IsExported`, `Unparen`, `IsGenerated`

Not yet ported:

- public Go-compatible wrapper surface (`Node` interfaces and uppercase functions)
- `Preorder` / `PreorderStack` exact iterator APIs
- filtering/export APIs (`Filter*`, `FileExports`, `PackageExports`)
- `CommentMap`
- directive parsing API (`ParseDirective`, `ParseArgs`)
- printing (`Print`, `Fprint`, `NotNilFilter`)
- import resolution / package merging (`NewPackage`, `MergePackageFiles`)
- `SortImports`

Known adaptation notes are in `../../../docs/sketch/2026-12-01-go-ast-port-findings.md`.
