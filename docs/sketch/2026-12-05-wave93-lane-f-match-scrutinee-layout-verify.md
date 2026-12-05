# wave93 lane F 検証: complex `match` scrutinee formatter layout

- 目的: goast feedbackを新証拠に、complexな`match` scrutineeを`let`で名付ける現行style ruleが十分か再評価する
- decision: [complexな`match` scrutineeは`let`で名付けるstyle ruleにする](../decisions/2026-12-05-complex-match-scrutinee-style.md)
- 検証日: 2026-12-05

## 結論

現行方針を維持する。formatter implementationは変更しない。direct complex scrutineeは`let`で名付けるstyle ruleで十分であり、formatterへ専用layoutを入れる根拠は現時点では弱い。

## 新証拠

goast feedback [#609](https://github.com/podhmo/gom/pull/609)のrecheck reportは、stage3の`let`回避が公式styleと一致すると記録している。direct scrutineeが再発してformatter不足へ戻った事例ではなく、wave90のstyle ruleが実 workloadへ適用できたことを示す。

このlaneでは`testdata/fmt/match_complex_scrutinee.in.gom` / `.out.gom`を追加し、同じ2形をfixtureへ固定した。

- directな`match (parse_start parser_state)`は、長い関数head内では`(parse_start\n  parser_state)`へcanonicalizeされる
- `let start = parse_start parser_state`へ名付けると、`match start`のheadが短く保たれる

後者は`skills/idiomatic-gom/SKILL.md`の既存ruleどおりである。fixture追加は現行behaviorのpinなのでred-first implementation testではない。

## formatter変更案の評価

scratch inputで次の2形が構文上は通ることを確認したが、現行formatterは両方を同じcanonical outputへ戻した。

```gom
fn parse_simple_statement_mode_for_repro (...) -> Int =
  match (parse_start parser_state) {
    ...
  }

fn parse_simple_statement_mode_for_repro2 (...) -> Int = match
  (parse_start parser_state) {
    ...
  }
```

### scrutinee全体を`match`の次行へ置く

不採用。`match`だけheadの括弧・brace位置の例外を作る。applicationがwidthへ収まらないときの一般規則`(f\n  x)`と併存させると、入れ子式でどちらが効くかの説明が難しい。

### headが収まらないときだけ`=`の後でcontrol body全体を落とす

見た目は最有力だが、現行doc abstractionでは安定的に実装しにくい。`match`/`if`はarm/blockにより必ずhard lineを持つため、通常のgroupでは「bodyが複数行」と「headだけがwidth overflow」を区別できない。head幅をparentの`=`側へ渡すlookahead/metadataが必要になる。それを避けてcontrol bodyを常に`=`の次行へ置くと、短い`match`/`if`にも広いcanonical churnが出る。

このcostはformatter bugではなくlayout abstractionの制約なので、implementation gapには登録しない。再検討条件はdecisionへ記録した。

## 検証

- `/tmp/gom-wave93 fmt /tmp/matchlayout.gom` — 上記2形が現行canonical outputへ戻ることを確認
- `go test ./internal/format -run 'TestGolden/match_complex_scrutinee' -count=1 -v`
- `go test ./... -count=1`
- `gofmt -l .`（空）
- `go vet ./...`

## 残件

- direct complex scrutineeが繰り返し残る観測が増えた場合、またはcontrol head幅を扱えるformatter abstractionができた場合に再検討する
