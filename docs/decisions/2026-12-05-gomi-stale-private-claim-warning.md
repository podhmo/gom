# stale exact private claim は `gom info` が W0005 で報告する

- 状態: 採用
- 日付: 2026-12-05
- 関連: [gomi-durable-private-type-claim](2026-12-04-gomi-durable-private-type-claim.md)、[gomi-value-durable-private-claim-deferred](2026-12-04-gomi-value-durable-private-claim-deferred.md)

## Problem

`.gomi` の exact `//gom:private <declaration>` は、implementation の canonical declaration が変わると意図どおり fail-open になり、member を draft public surface へ戻す。しかし stage3 の repro では、internal type の representation だけを変えて古い claim を残したままでも `gom check` は成功し、`gom info` も黙って internal type を公開 draft へ出した。fail-open は安全側だが、理由が見えないと public API review をすり抜ける。

## Decision

`gom info` の再生成で、implementation に同名 member が存在するのに exact private claim の canonical declaration と一致しなかったとき、W0005 warning を出す。warning は prior `.gomi` の claim 行を指し、member 名・旧 claim・再生成された declaration を structured data に持つ。draft 自体は従来どおり fail-open で member を公開面へ出し、stale claimは落とす。

warning は次の場合に限る。

- implementation に同名 member が残っている
- 同名の public declaration が prior `.gomi` にない（explicit public declaration が矛盾する claim を落とす従来経路では出さない）
- exact claimが canonical declarationと一致しない

member削除では warning しない。`//gom:private type T` の durable type claim は従来どおり本体形状や型パラメータ数の変化で隠し続けるので、このwarningの対象外である。

## 採らなかった形

- **`fn` / `let` の name-only durable private claim を追加する**: 引き続き不採用。stage3 で driftした再現は type representation であり、wave87の再検討条件に挙げた value helper の繰り返しdrift証拠ではない。`//gom:private fn helper` が malformed exact claimと区別できない問題も残る。
- **abstract private type claimを新設する**: 不要。`//gom:private type T` がすでに durable name-only type claimとしてある。stage3の型隠蔽にはこの形を使う。
- **draft内に理由commentを書く**: 不採用。`.gomi`はauthorが編集しcompilerも読むartifactであり、再生成のたびに残る説明commentはclaim本体と混ざる。理由はdraftへ書かず、structured diagnosticへ出す。
- **errorにする / public化を止める**: 不採用。exact claimのfail-openは新しい公開surfaceをauthor reviewへ戻す安全側の規則であり、signature変更自体は正しい開発操作である。

## 影響

`gom check` / `gom build` の成功条件は変わらない。`gom info` で stale exact claim が再生成されると warnings が増えるが、exit codeはwarningだけでは失敗しない。internal typeを継続して隠したい場合は `//gom:private type T`、value helperを隠したい場合は更新後のexact declarationを書く。

## Verification

wave90 lane Aとして実装。`TestInfoCarriesPrivateClaims` は signature drift後のdraft public化を従来どおり確認しつつ、W0005が出ることを固定する。詳細は[検証レポート](../sketch/2026-12-05-wave90-lane-a-private-claim-drift-verify.md)。
