# wave97 lane B 検証: private reference suppression edge coverage

- 目的: private type参照のpublic draft抑止について、edge caseの挙動をCLI testで固定する
- 検証日: 2026-12-06

## 追加coverage

`TestInfoPrivateReferenceSuppressionEdgeCases`で次を固定した。

- type parameter payload: `Hidden a`を参照する`Exposed a`を抑止する
- import alias: exact private claimが参照する`tm.Duration`とimport aliasを失わず、参照するpublic draftは抑止する
- multi-file package: sibling fileの`Hidden`を参照する`Exposed`を抑止する
- exact stale claim: staleになった`Hidden`はpublicへ戻るためW0007の誤判定を出さない
- W0006 contradiction: public declarationが勝つ場合はW0007の誤判定を出さない
- cascade: private `Hidden`→`Middle`→`Outer`の依存で、`Middle`と`Outer`の両方をfixed-pointまで抑止する

## 結果

追加testは全pass。今回のcoverageではproduction codeの追加修正は不要だった。

## 完了前確認

実施: `gofmt -l .`空、`go vet ./...`、`go test ./...`、`sh scripts/check-sumtype.sh`、`sh scripts/check-staticcheck.sh`。
