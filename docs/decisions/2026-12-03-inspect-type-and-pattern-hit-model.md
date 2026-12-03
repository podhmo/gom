# `gom inspect` のtype/pattern hit modelはtyped expression優先・resolved syntax overlay併用とする

- 状態: 採用（prototype 検証済み、検証: [sketch](../sketch/2026-12-03-wave81-lane-d-inspect-hit-model-verify.md)）
- 日付: 2026-12-03

## Problem

wave80 lane Bのdogfoodでは、value位置のconstructor使用ではimplementation jumpできる一方、`(s: shapes.Shape)` のようなtype annotation位置は `found:false`、`match` 腕の `shapes.Circle` 位置はconstructorではなく外側のmatch expressionへhitした。`gom inspect` がexact-position inspectionを名乗る以上、少なくともtype annotationとconstructor patternではdefinition navigationが必要だが、typed ASTはtype expressionの全surface occurrenceを保持しない。

## Decision

hit解決を2層にする。

1. まず従来どおりtyped expression/binderから最小spanを選ぶ。constructor patternではtyped patternが保持する written constructor expressionとresolved constructor symbolを使い、pattern全体や外側matchではなくconstructor名をhitとする
2. typed hitがないときだけ、resolve済みsurface syntaxの `Uses` tableを走査し、その位置を含む最小のtype/typevar identifierをtype hitとする

type hitの `type` 欄は型推論結果ではなく、canonicalな `import.path.Name`（local/builtinでは裸の型名）を返す。surface spellingの再現、type expression全体の構造hover、reference index化は行わない。

## Alternatives

- **typed ASTへ全TypeExpr occurrenceを保持する**: 型注釈ごとのsemantic typeを返せるが、check ASTの構造変更が大きく、inspectだけのために全 compiler phaseの表現を広げる。
- **type hitを持たずconstructor patternだけ直す**: 実装は小さいが、wave80で観測した主gapの半分が残る。
- **reference index基盤を先に作る**: forward navigationの局所問題に対して大きすぎる。wave81ではreference index化と分ける。

## Consequences

- `shapes.Shape` のtype annotation位置でtype symbolとimplementation定義へjumpできる
- match腕の `shapes.Circle` / `shapes.Rect` 位置でconstructor symbolとimplementation定義へjumpできる
- type hitのspanは型名identifierであり、`List Int` 全体やqualified selector全体ではない
- constructor patternの `type` 欄は現状match対象の型であり、constructor関数型の再構成ではない
