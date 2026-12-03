# wave83 lane A: qualified record literal type hitのimplementation jump修正

- 日付: 2026-12-04
- lane: wave83 A
- 対象gap: [qualified record literalのtype名がinspect definitionへ進めない](../implementation-gaps.md)

## 再現

最小fixtureは `dep` packageがrecord type `Config` をexportし、`app` packageがtype-prefixed literalを別のapplicationの引数へnestする形:

```gom
fn main () -> Unit =
  ignore (dep.wrap (dep.Config { scan_comments = true }))
```

修正前、`dep.Config` の `Config` 位置は `found:true` だがouter application（`dep.wrap (...)` 全体）のspanと型だけを返し、symbol/definitionがなく `peek-def` はexit 1だった。wave82 lane Aのgoast dogfoodで観測された `ast.BadExpr { ... }` と同じ構造 — type-prefixed literalが式の最外ではなく何かの引数・要素へnestされている場合に出る。literalがletの右辺全体など最外にある場合はtype hit fallbackが効いており、再現しない。

## 原因

surface syntaxではtype-prefixed record literalはapplication `T { ... }` で、resolveはhead identを `Uses` tableへtype symbolとして記録する。しかしcheckerはtype prefixをconsumeしてplainな `check.RecordLit`（spanは `{ ... }` 部分だけ）へ落とすため、head ident位置にはtyped expression nodeが存在しない。inspectはまずtyped ASTから「位置を含む最小のnode」を選ぶが、nestされたliteralではhead ident位置をouter applicationなどのenclosing nodeが偶然包含するため hit != nil となり、`Uses` tableを見るtype hit fallback（`findInspectTypeHit`）に到達しなかった。

## 実装

`cmd/gom/inspect.go` のhit選択を変更: type hit（`Uses` tableのtype/typevar identifier）を常に計算し、それが存在してexpression hitよりstrictに小さいspanを持つ場合はtype hitを優先する。type名occurrence自体はtyped expression nodeを持たないので、それを包含するexpression nodeは必ずincidentalなenclosing nodeであり、より小さいtype hitを選ぶのは「位置を含む最小のnode」原則の自然な延長。spec §12のhit model記述もこの解釈を明示するよう更新した。

## 検証

1. red: `go test ./cmd/gom -run TestInspectHoverNestedTypePrefixedRecordLit -count=1` を先に追加し、修正前にfail（symbol nil、spanがouter application全体）を確認した
2. green: 同testは修正後PASS。hit spanはtype prefix `Config` だけ、symbolはkind type、definitionはdependencyの `.gom` implementation declarationへjumpする。`peek-def` もexit 0
3. 手動確認: 2 package fixture（/tmp/repro83）でも `wrap (defs.Config { ... })` の `Config` 位置からimplementation `.gom` へjumpすることを確認
4. 回帰: `go test ./cmd/gom -run TestInspect -count=1` は既存case含めすべてPASS

## 残件

- record literal field名（`scan_comments` など）のhitは現行hit model外のまま。wave83 lane Cで調査する
- builtin `Option` constructorのdefinition不在は lane Bで調査する

## 結論

specのtype-hit modelどおり、type名occurrenceはnestedなtype-prefixed record literalでもimplementation declarationへjumpできるようになった。実装はhit選択の優先規則の修正だけで、checkerやresolveの表現変更は不要だった。
