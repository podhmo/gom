# wave90 lane D: complexな`match` scrutinee layout調査

- 日付: 2026-12-05
- 対象: [complexな`match` scrutineeは`let`で名付けるstyle ruleにする](../decisions/2026-12-05-complex-match-scrutinee-style.md)

## 結論

formatter layoutは変えず、complexなscrutineeを`let`で名付けるstyle ruleを採用した。`fn` / applicationの改行規則は式全般のcanonical layoutであり、`match`専用の例外を1件のreproから導入しない。

## 調査

stage3のreproを現行toolchainで再実行した。`match parse_start parser_state`を持つ長い関数シグネチャは、現行仕様どおり次へcanonicalizeされる。

```gom
fn parse_simple_statement_mode_for_repro (parser_state: Int) (simple_statement_mode: Int) -> Int = match (parse_start
  parser_state) {
  A n -> n
  B n -> n
}
```

formatter実装では、applicationがwidthに収まらない場合は`match`に限らず`(f\n  x)`のparenthesized applicationへ落ちる。`match`でだけscrutinee全体を別行へ出すには、application layoutの一般規則かhead専用の括弧規則を変える必要がある。後者は入れ子式での一貫性を下げ、formatterが`let`を自動導入するのは意味を持つbinding名を機械生成するため不適切と判断した。

## 反映

`skills/idiomatic-gom/SKILL.md`へ、複数引数・副作用のあるapplication scrutineeは`let`で名付け、小さい名前/field/tuple/短いconversionはdirectのままよいというruleを追加した。

## 検証

- repro fileを`go run ./cmd/gom fmt -w`でformatし、stage3と同じcanonical outputが出ることを確認
- implementation変更がないためred-first testは追加しない
- `go test ./skills -count=1`: lane branchの最終検証で確認

## 境界

formatterのlayoutを変えないため、既存の長いdirect scrutineeは自動では改善しない。style ruleは新規・修正時のreview基準であり、compiler warningではない。
