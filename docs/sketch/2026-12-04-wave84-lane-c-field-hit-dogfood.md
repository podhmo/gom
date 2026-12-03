# wave84 lane C: inspect field hitのgoast dogfood

- 日付: 2026-12-04
- lane: wave84 C
- 対象: [inspect-field-hit-model](../decisions/2026-12-04-inspect-field-hit-model.md) の実用確認

## 方法

compiler repoの `origin/devin/1796280715-goast-main-update` にある `experiments/goast` を `/tmp/goast-dogfood` へ展開し、`replace github.com/podhmo/gom` だけをwave84作業treeへ向けた。wave84 lane A込みの `gom` binaryで `gom check ./parser` がpassすることを確認し、`parser/parser.gom` の実コード上で `gom inspect hover` / `peek-def` を実行した。

probe位置:

| 位置 | 種別 | field |
| --- | --- | --- |
| `parser.gom:53` | cross-package record literal (`scanner.ScanOptions`) | `scan_comments` |
| `parser.gom:77` | local `with` update (`ParserState`) | `nest_lev` |
| `parser.gom:82` | ctor application payload内のcross-package record literal (`ast.BadExpr`) | `from` |
| `parser.gom:192` | cross-package record literal (`ast.Comment`) | `slash` |
| `parser.gom:502` | ctor application payload内のcross-package record literal (`ast.BinaryExpr`) | `x` |
| `parser.gom:519` | cross-package `with` update (`ast.ChanType`) | `begin` |
| `parser.gom:524` | cross-package `with` update (`ast.ChanType`) | `value` |
| `parser.gom:589` | cross-package record literal (`ast.CompositeLit`) | `type_` |
| `parser.gom:608` | ctor application payload内のcross-package record literal (`ast.KeyValueExpr`) | `value` |

goast本体のsum constructor payloadは `ExprBinary (Ptr BinaryExpr)` のような1 positional pointerなので、自然な named constructor payload fieldは現れない。そこで `/tmp` 側だけに `ProbeKV (key: ast.Expr) (value: ast.Expr)` と `ProbeKV { value = v }` を持つcompile-only probeを足し、named constructor payload fieldのhitも確認した。このprobeはrepoには持ち込まない。

## 観測

| probe | hit | definition jump |
| --- | --- | --- |
| `scan_comments` | kind `field`, type `Bool` | `scanner/scanner.gomi:8` |
| `nest_lev` | kind `field`, type `Int` | `parser/parser.gom:40` |
| `from` | kind `field`, type `go/token.Pos` | `ast/ast.gomi:408` |
| `slash` | kind `field`, type `go/token.Pos` | `ast/ast.gomi:394` |
| `x` | kind `field`, type `ast.Expr` | `ast/ast.gomi:458` |
| `begin` | kind `field`, type `go/token.Pos` | `ast/types.gom:259` |
| `value` (`with`) | kind `field`, type `ast.Expr` | `ast/ast.gomi:477` |
| `type_` | kind `field`, type `Option ast.Expr` | `ast/ast.gomi:419` |
| `value` (`KeyValueExpr`) | kind `field`, type `ast.Expr` | `ast/ast.gomi:460` |
| ctor payload `value`（temporary probe） | kind `field`, type `ast.Expr` | probe内のpayload宣言 `probe_field_hit.gom:6` |

`peek-def` も同じdefinitionを返し、全probeで `found: true` だった。hit自体は `with` 更新・ctor application payload内record literal・named constructor payloadのいずれでも成立した。

## 一意性fallbackの実害

実害あり。cross-packageの8件中、`begin`だけがimplementation `.gom` へjumpし、他7件は `.gomi` fallbackだった。これはgoastのdomainでは自然な重複である。

- `scan_comments`: `ScanOptions` と `ScannerState`
- `from`: `BadExpr` と `BadStmt`
- `slash`: `Comment` と `Directive`
- `x`: `BinaryExpr` / `ParenExpr` / `StarExpr` / `SelectorExpr` など多数
- `type_`: `Field` と `CompositeLit`
- `value`: `ChanDir` / `ObjKind` / `KeyValueExpr` / `MapType` / `ChanType` など

fallbackはwrong targetではないが、go/ast mirrorでは同じfield名をsibling node typeが持つのが普通なので、implementation jumpがほぼ効かない。実際の編集では `.gomi` から対応する `.gom` declarationを探し直す必要があり、wave83 lane Cが目指したforward navigationの価値が大きく削れる。

## 判定

owner wiringが必要。wave84 lane Eに進む。

owner typeがあれば、少なくとも `ast.BinaryExpr { x = ... }` の `x` は `BinaryExpr` のdeclarationへ、`{ base with value = ... }`（base: `ast.ChanType`）の `value` は `ChanType` のdeclarationへ直接jumpできるはずである。scopeはcross-package implementation jumpのowner配線に限定し、reverse navigationや `.gomi` surfaceの変更は対象外。
