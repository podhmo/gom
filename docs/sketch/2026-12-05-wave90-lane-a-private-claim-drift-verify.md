# wave90 lane A: `.gomi` private claim drift 再評価の検証

- 日付: 2026-12-05
- 対象: [stale exact private claim は `gom info` が W0005 で報告する](../decisions/2026-12-05-gomi-stale-private-claim-warning.md)

## 採否

warningを採用した。`fn` / `let` の name-only durable private claimは引き続き不採用、abstract private type claimの新設は不要（既存の`//gom:private type T`が該当）、draftへの理由comment埋め込みは不採用とした。

## 実装内容

`gom info`の再生成で、implementationに同名memberがあるのにexact `//gom:private <declaration>`がcanonical declarationと一致しなかった場合、W0005を出す。warningはprior `.gomi`のclaim行に位置付き、`member` / `claim` / `declaration`をstructured dataに持つ。draftのfail-open規則は変えず、memberは公開面へ戻り、stale claimは落とす。

durable `//gom:private type T`は従来どおりimplementation typeを本体形状や型パラメータ数の変化をまたいで隠す。member削除やexplicit public declarationによる矛盾claim解消ではwarningしない。

## red-first

`TestInfoCarriesPrivateClaims`へsignature drift時のW0005期待を先に足したところ、warning未実装で`"warnings":0`のまま失敗することを確認した。実装後は同testがpassする。

## 検証

- `go test ./cmd/gom -run 'TestInfoCarriesPrivateClaims|TestInfoDurablePrivateTypeClaimSurvivesShapeChange' -count=1`: PASS
- `go test ./cmd/gom -run 'TestInfoWarnsWhenExactPrivateTypeClaimIsStale|TestInfoDurablePrivateTypeClaimSurvivesShapeChange' -count=1`: PASS
  - exact type claimのrepresentation driftでW0005が出てpublic draftへ戻ることをstage3 reproの形で固定
- `go test ./internal/iface ./internal/diag -count=1`: PASS（実装時点。diagは後述のcoverage修正後に個別再確認）
- `go test ./cmd/gom -count=1`: PASS

## 境界

W0005は`gom info`のregeneration findingであり、`gom check`や`gom build`の成功条件を変えない。`fn` / `let` name-only syntaxは今回のtype drift証拠だけでは採用しない。value helperを隠し続けるには更新後のexact declarationを書く。
