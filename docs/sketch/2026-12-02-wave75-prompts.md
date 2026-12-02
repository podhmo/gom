# wave75 prompts

- 日付: 2026-12-02
- 状態: lane I/G2/A2/E2/R 採択済み（2026-12-02、実行順 I → G2 → A2 → E2 → R）
- 入力: [wave74 round](2026-12-02-wave74-round.md)、[open-questions](../open-questions.md)、[TODO](../../TODO.md)

## I. `gom ide` unit外 `.gomi` definition vertical slice（小〜中）

wave74 lane Fの最有力候補。imported Gom package memberの `hover` / `peek-def` で dependency `.gomi` の definition spanを返す。`compileInputs` の invocation-scoped `.gomi` cacheまたはdisk fallbackを使い、読めない場合は現行どおりdefinition省略で gracefulに返す。implementation `.gom` jump、references、rename、workspace searchは含めない。

## G2. goast/parser gotchas分類後の導線修整とW0501 precision観測（小〜中）

wave74 lane Gの発見経路整理を反映する。selector resultを関数引数へ渡す括弧、list rest wildcard `.._`、文字列連結の入口、error nil boundaryをguide gap/合成recipeとして小さく足す。`.gomi` regenerate後diff確認の置き場も整理する。`token.Pos`どうし比較はgotchaではないためconversion recipeは追加しない。`Ref` + `List` + `Ref.set` のW0501はwave74で確認した最小再現をfixture化し、precision bugか意図的なcopied-list警告かをdecisionする。experiment branchや過去memoのauditは引き続き行わない。

## A2. post-instantiation validationのcontainer内 nested result shapeを決める（中・調査/実装）

`([]T, error)` のcontainer内露出に同じ provenance規則を広げるかを決める。nested import mappingが nested位置の method-bearing interfaceを `Option` wrapしない現行契約との衝突を整理し、採用するなら positive/negative fixtureつきで実装、採用しないなら decisionとopen question archiveへ閉じる。

## E2. generated-code benchmark methodologyを安定化する（小〜中・計測基盤のみ）

wave74 lane Eではmatch tuningへ進まない判断だったが、cellごとの1.2〜3.0ns/op差は測定ノイズと分離できていない。constructor/payload matrixを広げるのではなく、noise floor確定、input case固定効果、direct/opaque inline境界分離、allocation-sensitive workload追加の4方向だけ整える。安定した構造的退行が見えた場合だけshape限定tuningを次wave以降で検討する。CI閾値・大規模suite恒久化・memory profile整備は引き続き入れない。

## R. v0.1.0 release readinessの残確認（小）

wave74 lane D後のREADME/module-layout/docs導線を consumer pathで再確認し、tag前に残る brokennessだけを潰す。post-tag proxy smokeは podhmoの release gateなので代理実行しない。external dependency example、multi-package/workspace、実publish versioningはv0.1.0では扱わない。

## 実行上の注意

wave74と同じく単一セッション直列。1 lane = 1 branch = 1 PR。前 lane未mergeなら chainして積み、GitHub stacked PRsの規範に従う。mergeはpodhmo。
