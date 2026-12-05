# contradictory private claim は `gom info` が W0006 で報告する

- 状態: 採用
- 日付: 2026-12-05
- Supersedes: [gomi-stale-private-claim-warning](2026-12-05-gomi-stale-private-claim-warning.md) のうち「explicit public declaration が矛盾する claim を落とす従来経路では warning しない」という除外
- 関連: [gomi-durable-private-type-claim](2026-12-04-gomi-durable-private-type-claim.md)、[gomi-stale-private-claim-warning](2026-12-05-gomi-stale-private-claim-warning.md)

## Problem

prior `.gomi` が同じ member に公開宣言と `//gom:private` claimの両方を持つとき、従来の regeneration は公開宣言を優先し、private claimを黙って落とした。fail-open自体は安全側だが、authorがaccidental public declarationを足した場合、private intentが消えたことに気づかず、downstreamでは実装memberを参照したコードが`undefined type`やconformance errorへ連鎖しうる。gom-usecasesのstruct-field modernizationではこの落下が実害として観測された。

## Decision

`gom info` の再生成で、implementationに同名memberがあり、prior `.gomi`がそのmemberの公開宣言とprivate claimを両方持つとき、W0006 warningを出す。warningはprior `.gomi`のclaim行を指し、`member` / `claim` / `declaration`をstructured dataに持つ。`declaration`は再生成した公開面の宣言文言である。

draft生成規則は変えない。公開宣言を優先し、矛盾するprivate claimは落とす。exact claimとdurable `//gom:private type T`のどちらでも同じwarningにする。implementation側のmemberが消えた場合は従来どおりwarningしない。

## 採らなかった形

- **contradictory claimを残す**: 不採用。公開宣言とprivate claimの両方を保持すると次回以降も矛盾が残り、どちらがauthor intentか分からない。
- **errorにする / regenerationを止める**: 不採用。公開化はfail-openの安全側であり、warningだけでは`gom info`を失敗させない従来のW0005と同じ境界にする。
- **W0005へ混ぜる**: 不採用。W0005はimplementation declaration driftによるstale exact claim、W0006はprior interface内部のpublic/private矛盾であり、修復操作が違う。

## 影響

`gom check` / `gom build` の成功条件は変わらない。`gom info`で矛盾したprivate claimが落ちるとwarningsが増えるが、warningだけではexit codeは失敗しない。memberをprivateへ戻す場合は公開宣言を消し、exact claimまたはdurable type claimを残す。publicにする意図が正しければwarningは一回だけ出て、claimが落ちた次回以降は出ない。

## Verification

wave94 lane Fとして実装。`TestInfoWarnsWhenPrivateClaimContradictsPublicDeclaration`と`TestInfoWarnsWhenDurablePrivateTypeClaimContradictsPublicDeclaration`がwarningと公開宣言優先を固定する。詳細は[検証レポート](../sketch/2026-12-05-wave94-lane-f-private-claim-verify.md)。
