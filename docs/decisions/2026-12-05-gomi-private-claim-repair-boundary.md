# exact private claim repairはstructured diagnosticと`gom info -o -`の境界に置く

- 状態: 採用
- 日付: 2026-12-05
- 関連: [gomi-stale-private-claim-warning](2026-12-05-gomi-stale-private-claim-warning.md)、[gomi-contradictory-private-claim-warning](2026-12-05-gomi-contradictory-private-claim-warning.md)、[gomi-value-durable-private-claim-deferred](2026-12-04-gomi-value-durable-private-claim-deferred.md)

## Problem

exact `//gom:private <declaration>`はcanonical declarationが変わると公開面へ戻る。gom-usecasesのgoparserではtype assertion、struct field、type parameter、parameter ellipsisのinternal refactorごとにdriftが観測され、手動でcanonical replacementへ更新するコストが高い。一方、`fn` / `let`のname-only durable private claimはwave87/90で不採用であり、このdecisionを崩さずに運用コストを下げる必要がある。

候補は次の3つだった。

1. W0005 structured dataへcanonical replacementを同梱する
2. `gom info`にdry-run/report modeを足す
3. `.gomi`を自動修復するrepair toolingを足す

## Decision

repairの境界は「warningのstructured dataがcanonical replacementを持ち、`-o -`がread-only inspectionとして使える」現行形に置く。新しいdry-run/report modeやrepair toolingは追加しない。

W0005は既に`declaration` fieldへ再生成したcanonical declarationを持つ。W0006も同じfieldを持つ。exact claimを継続する場合は、この`declaration`を`//gom:private <declaration>`へ写す。warningを機械処理するときは既定のJSON reportを使う。

`gom info -o - <pkg>`は既にdraftをstdoutへ出し、`<pkg>/<pkg>.gomi`へ書かない。dry-run/report modeを別に足さず、このread-only inspectionを確認用の入口とする。

`fn` / `let`のname-only durable private claimは導入しない。value helperを隠し続けるには更新後のexact declarationを書く。typeを隠す場合は従来どおり`//gom:private type T`を使える。

## 採らなかった形

- **専用dry-run/report mode**: 不採用。`-o -`が単一packageのread-only draft出力であり、diagnosticはstderrのreportへ既に分かれている。flagやoutput contractを増やす利益がない。
- **自動repair tooling**: 現時点では不採用。`declaration`をそのまま写せばよい一方、privateにするかpublicにするかはauthor intentの判断であり、compilerが公開宣言やclaimを自動削除するとreview責任が曖昧になる。具体的な繰り返し需要が出たら別decisionで再検討する。
- **`fn` / `let` name-only durable claim**: 不採用を維持する。malformed exact claimとの区別問題と、公開APIの意図を曖昧にする問題はgoparser証拠でも変わらない。

## 影響

新しいCLI surfaceは増えない。W0005/W0006のJSON diagnosticを読むtoolingは`data.declaration`をcanonical replacementとして使える。`-o -`のread-only性はCLI testで固定する。

## Verification

wave94 lane Fとして確認。`TestInfoDraftParenthesizesAppliedPositionalPayload`は`gom info -o -`が`.gomi`を書かないことを固定し、W0005/W0006のemissionは`declaration`をstructured dataへ入れる。詳細は[検証レポート](../sketch/2026-12-05-wave94-lane-f-private-claim-verify.md)。
