# wave81 lane D inspect hit model 検証

- 日付: 2026-12-03
- lane: wave81 D（type annotation / constructor pattern位置のinspect hit model）
- decision: [inspect-type-and-pattern-hit-model](../decisions/2026-12-03-inspect-type-and-pattern-hit-model.md)

## 方法

`TestInspectHoverTypeAnnotationAndCtorPatternHits` を先に追加し、`dep.Shape` のtype annotation位置と `dep.Circle` のconstructor pattern位置がimplementation `.gom` へjumpすることを期待した。実装前はtype annotationが `found:false` でredになった。

調査の結果、constructor patternはtyped patternが written constructor expressionとresolved constructor symbolを保持しており小さく実装できた。type annotationはtyped ASTがsurface TypeExpr occurrenceを保持しないため、typed ASTへ大きな表現追加をせず、resolve済み `Uses` tableへのsingle-position overlayとした。reference index化はscope外。

## 検証

- red確認: type annotation位置が `found:false`
- green確認: `go test ./cmd/gom -run TestInspectHoverTypeAnnotationAndCtorPatternHits -count=1` pass
- manual dogfood: `testdata/multifile` で `shapes.Shape` annotationが `shapes.gom:4:6`、`shapes.Circle` patternが `shapes.gom:5:5`、`shapes.Rect` patternが `shapes.gom:6:5` へjumpすることを確認

## 残件・scope外

- type hitのspanは型名identifierで、`List Int` 全体やqualified selector全体ではない
- constructor patternの `type` 欄はmatch対象の型で、constructor関数型の再構成ではない
- reference index / rename / workspace searchは別問題
- checks: `gofmt -l .`（空）、`go vet ./...`、`go test ./...`、`sh scripts/check-sumtype.sh`、`sh scripts/check-staticcheck.sh` をlane PR作成前に実施
