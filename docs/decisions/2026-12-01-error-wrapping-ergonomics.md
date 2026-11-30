# 汎用 error wrapping ergonomics

- 状態: 採用
- 日付: 2026-12-01

## 決定

汎用 error wrapping helperは stdlib/runtimeへ追加しない。Go compositionと既存の `|?>` frame、extern signature re-viewの併用を公式の境界とする。

- `%w` wrapは `fmt.Errorf`を直接使う。Go-typed errorは `any` parameterへunboxedで渡るため、go vetのprintf解析も機能する
- unwrap / joinは `errors.Unwrap` / `errors.Join`、判定は `errors.Is` / `errors.As` をそのまま使う
- `|?>` の自動 frameは構造化済み `rt.StepError`であり、文言だけ変えたい場合は `rt.StepErr`またはproject独自constructorを extern re-viewする
- project独自 frameの field名・文言・stack方針を一般化した第一級helperは持たない

## 理由

wrapping semanticsはGo error interfaceのもので、Gom側に抽象化を増やしても最終的には `fmt.Errorf` / `errors` / project frameのGo contractをそのまま露出する必要がある。`fmt.Errorf` と標準bindingは既に使え、`rt.StepError`は構造化データを持つ。project独自 frameは文言やmetadataがproject固有なので、thin extern recipeの方が正確で保守負担が小さい。

## 却下した案

- stdlibに `Result.wrap` / `errors.wrap` 相当を追加する案: `%w` verb、multi-wrap、custom `Unwrap() []error`、stack frameを1つのAPIで表せず、Goの既存表現より弱い
- project frame用の generic record helperを compiler/runtimeへ入れる案: fieldと文言がproject固有で、汎用helperにすると結局format/adapter関数が必要になる

## 検証

[wave72 lane G検証](../sketch/2026-12-01-wave72-lane-g-error-wrapping-verify.md)
