# build cache hit時の信任modelとmodule file mutation方針

- 状態: 採用（wave118 lane A decision、[検証](../sketch/2027-01-01-wave118-lane-a-cache-trust-verify.md)）
- 日付: 2027-01-01

## Context

`gom build`のincremental cacheは、入力・依存interface・module contextが同じならcompileをskipする。しかしskip後に再利用するgenerated `.go`をどこまで信用するかは決まっていなかった。manifestはoutputの存在だけを見ていたため、生成済みfileが手動編集や破損で変わっていてもhitし、staleなartifactをそのまま返しえた。

またcache hitはcompileを実行しないためwarning diagnosticsも出なかった。これをbugとしてwarningをserialize/replayするか、cache hitの意味として許容するかは未決だった。

さらにcompile時のGo package resolutionは`GOFLAGS=-mod=mod`をそのまま`go list -export`へ渡していた。Go toolはこのmodeで不足するrequirementをgo.modへ追記しうるため、`gom build`や`gom check`が読み取り専用に見える操作でmodule fileを変更しえた。一方、`-mod=mod`はvendor modeを無効化する用途でも使われており、単純に無視するとvendor依存のproject解決が変わる。

## Decision

build cache hitを「compileの再実行」ではなく「以前のcompile provenanceに一致するartifactの再利用」と定義し、信任範囲を次のように決める。

1. cache hit時はgenerated outputの存在だけを信用しない。manifestに記録した各output fileのbyte hashと現在の内容を比較し、全て一致する場合だけcompileをskipする。1つでも欠ける・内容が違う場合はplain missとしてcompileし直す
2. byte一致はprovenance検証であって、generated outputの意味的内容検証ではない。Go compileやvet相当の検査は引き続き`-go` / `-vet`に委ね、これらの指定時はcacheを使わない
3. compile時に一度成功したwarning diagnosticsはcache hitでreplayしない。diagnostic streamはそのrunで実際に行ったcompile・検査の報告とする。warningをCI gateや監査対象にするときは`gom check --strict`または`gom build --strict`を使う。`gom test`はcache対象ではなく常にcompileし、`--strict`指定のbuildは従来どおりcacheを使わない
4. compile-time Go package resolutionでは、effective `GOFLAGS`の最終`-mod`値が`mod`の場合、gomはそれを「vendorではなくmodule graphから解決する指定」と解釈し、`go list`へ`-mod=readonly`を渡す。go.mod / go.sumをcompileやcache probeが更新することは許さない。effective `GOFLAGS`はGo commandと同じ意味で、process envの`GOFLAGS`が空文字ならGOENV fileの設定を使う。dependency解決そのものを変える他の`-mod`値やGo defaultのvendor判定は変えない
5. compile中の外部変更への防御として、module file・`.gomi`・Go dependency dirのcompile-time observationとcommit-time revalidationは維持する。これは並行変更の検出であって、gom自身によるmutationを許す理由にはしない

## 理由

generated `.go`はcompiler-owned artifactである。source treeへ置かれ、公開artifactとしてcommitされることもあるが、生成fileのmarkerが示すとおり利用者の編集面ではない。cache hitが存在だけを信用すると、破損したartifactがcompile成功済みの最新成果物のように扱われる。一方、output byteをmanifestへ保存する必要はなく、hash比較だけでstale artifactの再利用を防げる。hash不一致時は再生成するため、hand editが残り続けることもない。

warning replayは技術的には可能だが、diagnosticのbyte offset span・structured data・interface pass由来のwarningをrun単位のdedup規則まで保ってserializeする必要がある。cache hitはcompileを行わないので、replayしない方が「何を検査したか」の意味が素直である。warningを見たい利用者向けには、cacheを最初から使わない`gom check`と`--strict`が既にある。診断再現性のために全buildへserialize負荷と重複制御を入れる必要はない。

`-mod=mod`と`-mod=readonly`はどちらもexplicitなnon-vendor resolution modeなので、readonlyへ寄せてもvendorを無効化する用途は保たれる。違いはgo.mod / go.sumの更新可否である。compilerがmodule fileを黙って書き換えるのは、compileという操作の観測可能な副作用として強すぎる。不足するrequirementは`go list`のreadonly errorとして表面化し、利用者が`go get`や`go mod tidy`で明示的に直す方がownershipが明確である。

## Consequences

- cache hit前にgenerated outputを編集・破損すると、次のbuildはcache missして生成内容を復元する。編集を残したい場合はgenerated fileではなくhandwritten Go fileへ移す必要がある
- 同じ入力を繰り返しbuildすると、最初のcompileで出たwarningはcache hit後は表示されない。warningの有無を確認するコマンドは`gom check`である
- `GOFLAGS=-mod=mod`を付けていても、requirementが不足しているmoduleはgomのcompile中に自動修正されず、missing requirement errorになる
- `GOFLAGS=-mod=mod`をvendor回避のために付けているprojectは、従来どおりvendor copyではなくmodule graph側を解決する
- output hashはbyte identityだけを見る。generated outputの構文的・意味的妥当性まで検証するものではない

## 却下した案

- **outputの存在だけを信用する現行維持**: staleまたは破損したartifactをcompilerが承認した最新出力と区別できない
- **warning diagnosticsをmanifestへserializeしてreplayする**: diagnostic span・structured data・interface pass warningの関連付けとdedupをcache formatへ持ち込む必要がある。`gom check` / `--strict`という診断用経路が既にあるため、通常buildのcache formatを複雑化する利益が薄い
- **`GOFLAGS=-mod=mod`をそのまま尊重してmutationを許す**: Go toolの意味としては自然だが、gomのcompileが利用者のmodule fileへ書き込む副作用を持つ。commit-time revalidationでcache汚染は防げても、file mutationそのものは残る
- **常に`-mod=readonly`を付ける**: explicit vendor modeやGo defaultのvendor解決まで変えてしまう。対象は`-mod=mod`が明示されたときだけに限定する
