# wave82 lane A: inspect dogfood / reference index再評価

- 日付: 2026-12-03
- lane: wave82 A
- decision: [gom-inspect-reference-index-boundary](../decisions/2026-12-03-gom-inspect-reference-index-boundary.md)

## 目的

wave81 lane B/C/Dで修正した `gom inspect` を実際のcross-package codebaseでdogfoodし、forward navigationの残り弱点とreverse navigation需要を分類する。対象は open PR stack上のgoast experiment（`experiments/goast`、commit `bdcf0359`）で、compilerはwave81 closeout後の `origin/main` からbuildした `/tmp/gom-wave82`。

## 事前確認

`cd /tmp/goast-wave82/experiments/goast && /tmp/gom-wave82 check ./ast ./scanner ./parser` は `ok:true`、18 filesがcompileできた。

## forward navigation結果

| 位置 | 結果 |
| --- | --- |
| `ast.ExprBad` constructor application（parser.gom:82） | hover/peek-defとも `ast/types.gom:16` のconstructor declarationへjump |
| `scanner.scan` / `scanner.errors` / `scanner.error_count` | それぞれ `scanner/scanner.gom` のimplementation declarationへjump |
| `List.drop` / `str.length` | stdlib implementationへjump。`List.drop` はembedded logical source `stdlib/list/list.gom`、`str.length` はcompiler-builtin moduleではなくreplaceされたgom module内のordinary dependency source `stdlib/str/str.gom` |
| return/field type annotationの `scanner.ScanOptions` / `scanner.ScannerState` / `Ptr ast.ImportSpec` | type hitで implementation `.gom` declarationへjump |
| local generalized `let` の `max_nest_lev` | 同file declarationへjump |
| constructor patternの `ExprBad`（walk.gom:94） | constructor declarationへjump |
| module qualifier `ast` / `scanner` | typeを持たずmodule symbolとimport宣言definitionを返す（specどおり） |
| Go type `token.Pos` | canonical typeは返るがunit外Go source definitionは返さない（現行scopeどおり） |

wave81の修正範囲は実用コードで有効だった。特にcross-package constructor/function implementation jump、type annotation hit、constructor pattern hit、generalized `let` がそのまま使えた。

## 残り弱点

1. **qualified record literalのtype名**: `ast.BadExpr { ... }` の `BadExpr` 位置は `found:true` だが、outer expressionの型 `Ptr ...BadExpr` を返すだけでsymbol/definitionがない。`peek-def` はexit 1。specのtype-hit modelから期待されるforward jumpになっていない。
2. **record literal field名**: `{ scan_comments = true, ... }` の `scan_comments` 位置もouter record型だけを返し、field symbol/definitionへ進めない。現行hit modelがfield occurrenceを対象にしていないため、reference index以前のforward navigation gapである。
3. **builtin `Option` constructor**: `Some` expression/patternは型とconstructor symbolkindは返るがdefinitionがない。`Option` はcompiler-registered builtin representationで、`.gomi` に通常のsum declarationがないため `.gom` / `.gomi` implementation jumpの対象 declarationを持たない。
4. **reverse navigation**: `ExprBad` は `.gom` sourceに20件、`Some` は153件出る。`scanner.scan` のようなqualified function callは1件に絞れる。`walk` は `.gom` では7件だが generated `.go` まで含めるとnoiseが大きいため、text searchは `rg -g '*.gom'` に限定する必要がある。

## reference index需要の評価

goastのADT constructorは `ExprBad` / `StmtIf` のようにowner prefixを持ち、cross-package function呼び出しは `scanner.scan` のようにqualifiedである。この命名/参照スタイルでは、source fileに限定したtext searchがreverse lookupの粗い代替としてかなり効く。compiler-owned reference indexはshadowingやsame-name local functionを正確に扱える一方で、dependency cache・incremental更新・test-only halfの扱いまで設計が必要になる。今回のdogfoodでは、そのcostを正当化するほどreverse navigationを頻繁に必要とするworkflowは観測できなかった。

renameはreference index前提でさらにwrite操作の安全性が要る。workspace fuzzy searchはripgrep/editor searchへの優位が見えず、registry doc searchは基盤がない。したがってwave82時点では現行forward navigation scopeを維持し、先にforward hit modelのgapを潰す。

## 台帳登録

- qualified record literal type名のhit不足をimplementation gapへ登録
- builtin `Option` constructor definition不在をimplementation gapへ登録
- record literal field名は現行specのhit model外として検証レポートに記録。reference index再評価時の入力とする

## 結論

reference index / rename / workspace fuzzy search / registry doc searchには進まず、`gom inspect` の現行scopeを維持する。詳細は [decision](../decisions/2026-12-03-gom-inspect-reference-index-boundary.md)。
