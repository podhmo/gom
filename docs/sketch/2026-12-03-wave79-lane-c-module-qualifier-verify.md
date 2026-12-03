# wave79 lane C inspect module qualifier hover `?a` 検証

- 日付: 2026-12-03
- lane: wave79 C

## 分類

仕様上の不備ではあるが退行ではない観測。module qualifierはtyped expressionとして意味のあるtypeを持たないのに、typed AST nodeの `Type()` がdanglingなtype variableを返していたため `?a` と表示されていた。**修正可能なので修正する** 側に分類。

## 修正

symbol kindが `KindModule` のhitでは `type` fieldを省略し、symbol（import宣言へのdefinition付き）だけを返す。spec §12に明記。

## 検証

- `examples/module-layout` の `textkit` qualifier位置で再現確認後、修正により `type` が消えsymbolだけ残ることを確認
- `import go "fmt"` の `fmt.Println` qualifier（`fmt`）でも同じ挙動を確認
- test `TestInspectHoverModuleQualifierOmitsType` でpin。qualifier末尾boundaryのcolは外側のmember expression側にhitする既存のexact-position意味論は据え置き
