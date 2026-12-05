# complexな`match` scrutineeは`let`で名付けるstyle ruleにする

- 状態: 採用
- 日付: 2026-12-05

## Problem

長い関数適用をdirectな`match` scrutineeに置くと、現行formatterはapplicationの一般規則で次の形を出す。

```gom
fn parse_simple_statement_mode_for_repro (parser_state: Int) (simple_statement_mode: Int) -> Int = match (parse_start
  parser_state) {
  A n -> n
  B n -> n
}
```

これは正しいcanonical outputだが、`match`の対象がapplication内の改行をまたぎ、reviewで読みにくい。goast parser stage3では`let start = parse_start parser_state`へ手動で回避した。

## Decision

formatterは変更しない。complexなscrutinee、特に複数引数・副作用を持つparser helper・入れ子のconversionをdirectに`match`へ置かず、`let`で名前を付けてからmatchするstyle ruleをidiomatic guideへ採用する。小さいscrutinee（名前、field access、tuple、短いconversion）はdirectのままよい。

## 採らなかった形

### formatterがscrutinee全体を次行へ置く

不採用。現行の`(f\n  x)`はapplication全般のcanonical layoutであり、`match`だけ別の括弧・改行規則を入れると式の入れ子で一貫性を失う。`match` headの幅は関数名や引数名にも依存するため、今回の1例から専用layoutを安定させる根拠が弱い。

### formatterが`let`へ自動分解する

不採用。formatterはASTの意味を変えず、triviaを保って再印刷する。新しいbinding名の導入は衝突回避・命名・副作用順の説明が必要で、formatの責務ではない。

### lintで禁止する

不採用。direct application自体は正しく、短いcaseでは読みやすい。読みやすさの閾値は構造だけでなく名前の長さと局所文脈に依存するため、警告よりstyle ruleが合う。

## 影響

spec、formatter、generated codeは変わらない。review/agent向けの判断として、`match`対象が一行で追えない複雑なapplicationなら、まず意味のあるlocal名を付ける。

## Verification

wave90 lane Dとして、stage3 reproを現行toolchainで再確認し、guideへstyle ruleを追加した。詳細は[検証レポート](../sketch/2026-12-05-wave90-lane-d-match-scrutinee-layout-verify.md)。
