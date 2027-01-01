# wave118 lane A verification — build cache trust model

## 結論

cache hit時の信任modelを「provenanceに一致するartifactの再利用」と決めた。generated outputは存在ではなくbyte hash一致を検査し、warning diagnosticsはreplayせず、compile-time Go resolutionでは`-mod=mod`を`-mod=readonly`へ寄せてmodule file mutationを禁止した。

## decision

[docs/decisions/2027-01-01-build-cache-trust-model.md](../decisions/2027-01-01-build-cache-trust-model.md)

採用内容:

- manifestはgenerated outputごとのSHA-256を保持し、hit時に現在byteと比較する
- cache hitはcompileではないのでwarningをreplayしない。warning観測は`gom check` / `--strict`へ委ねる
- effective `GOFLAGS`の最終`-mod`値が`mod`なら、compile loaderとcache ABI probeの`go list`へ`-mod=readonly`を付ける
- `-mod=readonly`もnon-vendor resolutionなので、`-mod=mod`をvendor回避へ使うprojectの解釈は維持する

## red-first

実装前に追加・更新した検証:

- `TestGoExportModFlagDoesNotMutateGoMod`: replaced but unrequired moduleを`GOFLAGS=-mod=mod`で読むと、現行はgo.modへrequirementを追記して成功し、期待どおりfailした
- `TestBuildCache_OutputTamperRegenerates`: generated outputをsentinelへ書き換えると、現行cache hitはそれを信用してfailした

`TestBuildCache_SkipsOnIdenticalAndImplOnlyChange`はsentinelをhit判定へ使えなくなったため、cache hitでwarningがreplayされない仕様をoracleに使う形へ更新した。

## 実装後の検証

```sh
go test ./internal/goimport -run TestGoExportModFlag -count=1
go test ./internal/goimport -count=1
go test ./cmd/gom -run TestBuildCache -count=1
go test ./cmd/gom -run 'TestBuildCache|TestListExternal' -count=1
gofmt -l .
go vet ./...
go test ./...
```

結果はすべてpass（`gofmt -l .`は出力なし）。

## 検証した振る舞い

- `TestBuildCache_OutputTamperRegenerates`: byteを変えたgenerated outputはhitせず再生成される
- `TestBuildCache_SkipsOnIdenticalAndImplOnlyChange`: 同一入力とimplementation-only依存編集ではconsumerをcompileせず、cache hitではW0003がreplayされない
- `TestBuildCache_HitDoesNotReplayWarnings`: warningを出す入力の2回目buildでW0003が出ないことを直接固定
- `TestBuildCache_NestedWorkspaceModuleFilesHit`: module file fingerprintつきmanifestがoutput hash込みでround-tripする
- `TestGoExportModFlagDoesNotMutateGoMod`: `-mod=mod`下でもreplaced but unrequired moduleはreadonly errorになりgo.modが変わらない
- `TestGoExportModFlagStillUsesModuleGraph`: requirement済みなら`-mod=mod`環境でもmodule graph側のreplacementを解決できる

## review修正: empty process GOFLAGSとGOENV file

レビューで、GOENV fileへ`GOFLAGS=-mod=mod`がある状態でprocess envの`GOFLAGS`を空文字へ設定すると、Go commandはGOENV file側をeffective値として使う一方、implementationは空文字を優先してreadonly化をskipすることが分かった。`TestGoExportModFlagDoesNotMutateGoMod/empty_process_GOFLAGS_falls_back_to_GOENV`を先に追加し、修正前はreplaced but unrequired moduleのresolutionが成功してfailすることを確認した。

修正後はprocess envの`GOFLAGS`が空文字の場合だけ`go env GOFLAGS`相当のtoolchain envへfallbackし、同testでreadonly errorとなりgo.modが変わらないことを確認した。whitespaceだけの`GOFLAGS`はGo commandでも空扱いではないためfallbackしない。

実施したtargeted検証:

```sh
go test ./internal/goimport -run 'TestGoExportModFlagDoesNotMutateGoMod' -count=1 -v
go test ./internal/goimport -count=1
```

## 残存制限

- cache hitでwarningが見えないのは仕様である。warning gateが必要なCIは`gom check --strict`または`gom build --strict`を使う
- output hashはbyte identityだけを見る。generated outputの意味的検証、cache shard内並行干渉、CI cache populationはlane Aのscope外のまま
- persisted `go env -w`の変更を同一長時間プロセス内で即時には拾わない（toolchain envはprocess memo）。CLI invocation単位では新しく読まれる
- `-mod=mod`にmodule file更新まで期待していた利用者は、`go get` / `go mod tidy`を明示実行する必要がある
