# goast port status

Implemented in Gom and covered by smoke tests or Go-facing oracle tests:

- all node data types (adapted: interface positions are `any`; `CommentGroup`, `DeclStmt`, and `ExprStmt` have a `gom_node` marker field)
- `Pos`/`End` methods and dynamic dispatch helpers
- `Walk`, `Inspect`, preorder traversal, and `PreorderStack`
- `CommentGroup.Text`
- `Scope`/`Object` core operations
- `NewIdent`, `IsExported`, `Unparen`, `IsGenerated`
- filtering/export APIs (`FilterDecl`, `FilterFile`, `FilterPackage`, `FileExports`, `PackageExports`)
- directives (`ParseDirective`, `Directive.ParseArgs`)
- `MergePackageFiles`
- exact `Node`/`Expr`/`Stmt`/`Decl`/`Spec`/`Visitor` interfaces through handwritten marker-method shims

Implemented as explicit Go-boundary adaptations because they depend on reflection,
`token.FileSet` mutation/position tables, scanner error lists, or dense in-place mutation:

- `Print`, `Fprint`, `NotNilFilter`
- `CommentMap` / `NewCommentMap`
- `SortImports`
- `NewPackage`

Known differences and Gom feature gaps are recorded in
`../../../docs/sketch/2026-12-01-go-ast-port-findings.md`.
