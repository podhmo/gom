# wave94 lane F 検証: `.gomi` private claim robustness

- 目的: contradictory private claim落下へwarningを出し、exact private claim driftの運用コストを下げる境界を決める
- 関連: [contradictory private claim warning](../decisions/2026-12-05-gomi-contradictory-private-claim-warning.md)、[repair boundary](../decisions/2026-12-05-gomi-private-claim-repair-boundary.md)、wave94 prompts lane F
- 検証日: 2026-12-05

## 結果

contradictory private claim落下時にW0006を出すようにした。prior `.gomi`が同じmemberの公開宣言と`//gom:private` claimを両方持ち、implementationに同名memberがあるとき、公開宣言優先の挙動は変えず、落ちるclaimをwarningへ出す。exact claimとdurable `//gom:private type T`の両方が対象。warningのstructured dataは`member` / `claim` / `declaration`を持ち、`declaration`はprior alias spellingではなくcanonical replacementである。

運用コストの調査では、W0005が既に`declaration` fieldへcanonical replacementを持つこと、`gom info -o -`が既にread-only inspectionとして使えることを確認した。専用dry-run/report modeやrepair toolingは追加せず、JSON diagnosticの`declaration`と`gom info -o -`をrepair境界とするdecisionを書いた。`fn` / `let` name-only durable claimは従来decisionどおり不採用を維持する。

## red/green

実装前に`TestInfoWarnsWhenPrivateClaimContradictsPublicDeclaration`を追加し、warnings 0でW0006が出ないredを確認した。実装後は同testがpassする。durable type claimの矛盾、alias spellingが公開面へcarryされる場合でもwarningの`declaration`がcanonical expanded formになることも固定した。

## 検証

- `go test ./cmd/gom -run 'TestInfo(WarnsWhenPrivateClaimContradictsPublicDeclaration|WarnsWhenDurablePrivateTypeClaimContradictsPublicDeclaration|ContradictoryPrivateClaimWarningUsesCanonicalDeclaration|DraftParenthesizesAppliedPositionalPayload|CarriesPrivateClaims|WarnsWhenExactPrivateTypeClaimIsStale)' -count=1`
- `go test ./internal/iface ./internal/diag ./internal/tool/decisionsdoc -count=1`
- `go generate ./internal/diag ./internal/tool/decisionsdoc`

## 残件

なし。open question「exact private claim driftの運用コストをどう下げるか」はrepair boundary decisionで決着し、archiveへ移した。repair toolingの自動化は現時点では不採用だが、具体的な繰り返し需要が出たら別decisionで再検討する。
