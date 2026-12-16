# wave103 lane D audit — `gom init` の test dependency 取得方針

- 日付: 2026-12-16
- lane: [wave103 prompts](2026-12-16-wave103-prompts.md) D
- 対象: clean moduleで最初に `gom test` するときの `rt/testutil` / go-cmp dependency 取得導線
- 結論: dependency resolutionは変えない。diagnostic-firstの現行を維持し、`gom init` の事前取得も `gom test` の自動module mutationも採用しない（[decision](../decisions/2026-12-16-gom-init-test-dependency-resolution.md)）

## 現行UX sequenceの観測

開発checkout由来binary（local replace）で clean directoryへ `gom init` した。

1. `gom init` は `go.mod` / `main.gom` を作り成功する。local replaceでは `go.sum` はまだできない
2. testを追加しない `gom test` は成功する
3. `assert_eq` を持つtestを追加すると、generated testが `rt/testutil` をimportし、初回 `gom test` は次のE0001で失敗する

```text
missing go.sum entry for github.com/google/go-cmp/cmp; run `go get github.com/podhmo/gom/rt/testutil@v0.0.0`
```

4. 表示どおりに `go get github.com/podhmo/gom/rt/testutil@v0.0.0` を実行すると、`require github.com/google/go-cmp v0.7.0 // indirect` とgo.sum entryが追加される
5. 再実行した `gom test` はpassする

つまり現行の失敗は1回だけだが、message/dataに必要なcommandが入っており、recoveryは deterministic である。release installでは `@v0.0.0` ではなくinitが書いたtoolchain versionに対応した `@vX.Y.Z` がGo出力に入る。

checksumだけの事前取得では足りないことも確認した。`go mod download github.com/google/go-cmp` はgo.sumへentryを足すが、go.modへindirect requireを足さないため、`gom test` は次のgeneric failureになる。

```text
go: updates to go.mod needed; to update it:
	go mod tidy
```

したがって「事前取得」はdownloadだけではなく、`go get rt/testutil`相当のgo.mod mutationまで必要である。

## 比較

| 方針 | UX | module mutationの驚き | offline/proxy失敗 | 評価 |
| --- | --- | --- | --- | --- |
| diagnostic-first（現行） | 初回testだけ失敗し、exact command実行後pass | ユーザーが表示commandを自分で実行するので明示的 | offlineではcommandが失敗するが、init自体はlocal replaceで成功する | 採用。失敗は1回でrecoveryが明確 |
| `gom init`が事前に`go get rt/testutil` | 初回testがそのままpassしやすい | testを書かないprojectにもgo-cmp indirect requireが残る。initがdependency編集をさらに広げる | local replace+offlineで現在成功するinitをnetwork dependency解決へ依存させる。proxy障害をinit失敗へ前移する | 不採用 |
| `gom test`が自動でmodule mutation | 失敗が見えずtestまで進む可能性 | test実行コマンドがgo.mod/go.sumを黙って書き換える。`go mod tidy`なら無関係な依存まで動く | readonly CI、proxy制限、offline環境で生成file作成後にdependency失敗し、原因が追いにくい | 不採用 |
| docs導線 | 事前に知っていれば失敗を避けられる | なし | offlineであることを理解したうえで依存を用意できる | 補助として有効。migration guideには既存、embedded guideへも最小同期する |

## offline/proxy観測

clean `GOMODCACHE` + `GOPROXY=off` では、local replaceを使う現行 `gom init` は成功した。これは `gom init` がvalidateする `rt` / `stdlib/result` がreplace先checkoutで完結するためである。一方、test追加後の `go get github.com/podhmo/gom/rt/testutil@v0.0.0` はgo-cmpを取得できず `module lookup disabled by GOPROXY=off` で失敗した。

この差が重要である。`gom init`に事前取得を入れると、現在offlineで作れるproject skeletonまでgo-cmp取得へ依存させる。best-effort fallbackにするとprojectごとの初期状態が揺れ、rollback/validationの意味を弱める。proxy経由release installではinit自体がすでにnetworkを使うが、testを使わないprojectへ不要なindirect dependencyを書く問題は残る。

## docs導線との比較

- `docs/ja/go-to-gom-migration.md` は、初回test前に `go get github.com/podhmo/gom/rt/testutil@...` を実行する順序をすでに案内している
- wave101 lane B後のE0001 text/json diagnosticは、migration docsを読んでいない利用者にもexact commandを返す
- embedded `gom-agent-guide` のtesting説明は断言の意味論と `gom test` の動作を説明しているが、初回dependencyだけはdiagnostics referenceへ行かないと分からない。今回はtesting sectionに1回限りのcommandであることを明示する
- `gom init`の成功出力へ毎回test dependencyを書くより、testを書く利用者が読むtesting docsと、実際に必要になった時点のdiagnosticへ置くほうがnoiseが少ない

## 次の実装scope

dependency resolutionの実装は **なし** とする。今回入れるのはdecision・spec/guideの現行契約明文化だけである。

将来さらにfrictionが観測された場合でも、次に設計するのは自動mutationではなく、ユーザーが明示的に実行するsetup面（例: `gom deps test` または `gom test --setup`）までに限る。`gom test`の既定動作がgo.mod/go.sumを書き換える方向には進まない。なおその需要が出た場合でも、`go mod tidy`ではなく`rt/testutil`を対象にしたnarrow commandが必要である — tidyは生成前のGom依存を落とし、無関係なmodule diffを作りうる。

## 残件

- release install binaryでの実proxy smokeはrelease runbookのpodhmo gate。今回のprobeはlocal replace開発binary中心
- offlineでtest依存を事前に用意したい場合のvendoring/dev container手順は、プロジェクト側のGo dependency管理として扱う。Gom固有の仕組みは追加しない
- `go mod download`だけ済んだpartial stateではgenericな `go mod tidy` messageに落ちる。ただし典型導線（何も取得せず初回test）ではexact commandが出るため、今回は対象外とした

## lane verification

implementation変更がないためred-first fixtureは追加しない。挙動probeは上記のclean module / checksum-only / offline sequenceで行い、現行diagnostic-firstと事前取得案のcostを実際の出力で比較した。

```sh
go generate ./internal/tool/decisionsdoc
go test ./skills ./internal/tool/decisionsdoc -count=1
```

repo-wide verificationは `gofmt -l .`（空）、`go vet ./...`、`sh scripts/check-sumtype.sh`、`go test ./... -count=1` がすべてpass。`check-sumtype.sh` はintentional canaryのmissing-variant出力を出したうえで検出確認になった。
