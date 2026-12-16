# application precedence / negative literal の exact shapeに診断noteを付ける

- 状態: 採用（wave105 lane A実装、[検証](../sketch/2026-12-16-wave105-lane-a-parse-shape-diagnostic-hints-verify.md)）
- 日付: 2026-12-16
- 関連: [wave105 prompts](../sketch/2026-12-16-wave105-prompts.md)

## 文脈

`Err e.Error ()` と `assert_eq x -1` は、どちらも括弧1箇所で直る初回つまずきとしてwave104 lane Cで観測された。前者はzero-argument Go method値`e.Error`とunit call marker`()`が別々のapplication argumentになり、後者は負数リテラルではなくpartial application `assert_eq x`から`1`を引く二項演算になる。どちらも型システム上は正しく失敗するが、現行のE0407/E0401またはE0801/E0401は必要な括弧へ直接つながらない。

## 決定

構文規則や型規則は変えず、次の2つのexact parse/type shapeでだけ、既存のE0401へconditional noteを追加する。

1. zero-argument function valueのselector `x.M`がapplicationの第1引数で、直後のunit literal`()`がcalleeのparameterへ対応せずover-applicationになる形。例外的な編集意図が`f (x.M ())`であることを示す。
2. builtin `assert_eq`のpartial applicationを左辺、positive numeric literalを右辺とする減算で、左辺の型がfunctionに解決する形。負の引数`(-1)`を示す。

noteは修正を確定せず、「その意図なら」という条件付きの案内に留める。自動fixer、E0401 provenance全体の再設計、precedence規則の変更、他のselector/application shapeへの一般化は行わない。

## 実装方針

application+selector側はcheckerのover-application処理で、第1引数がselector、第2引数がunit literal、第1引数の型がzero-parameter function、unit引数がextra argumentという形状を確認する。実際にunit引数位置でE0401が出たときだけnoteを付ける。

negative literal側は型推論後のtyped treeを見る。operatorチェック時点ではpartial applicationの型が未解決metaのことがあるため、最終的な型がfunctionへ解決した`assert_eq` applicationを左辺に持つ減算だけを対象にし、同じspanのE0401へnoteを付ける。

## 却下した形

- **precedence規則を変える**: `f x.M ()`や`f x -1`の解釈を変えると、既存のapplicationと二項演算の意味を広く変える。観測された問題は診断の導線であり、構文の再設計ではない。
- **新しいerror codeを増やす**: 型失敗そのものは通常のE0401で、parse shapeは説明上のcontextにすぎない。
- **一般的な型エラーcontextへ広げる**: 任意のover-applicationやoperator mismatchにnoteを付けるとfalse positiveとnoiseが増える。今回は観測された2 shapeに限定する。
- **自動fixerを付ける**: どちらの形も別の意味を持つ可能性があり、safe fixとして確定できない。
