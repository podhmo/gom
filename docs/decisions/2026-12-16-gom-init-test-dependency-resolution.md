# `gom init` は test dependency を事前取得せず、`gom test` は module を自動変更しない

- 状態: 採用（wave103 lane D audit、[監査](../sketch/2026-12-16-wave103-lane-d-init-testdep-audit-verify.md)）
- 日付: 2026-12-16
- 関連: [module-external-run-init](2026-11-27-module-external-run-init.md)、[init-standalone-checksum](2026-11-27-init-standalone-checksum.md)、[wave101 lane B検証](../sketch/2026-12-16-wave101-lane-b-test-checksum-diagnostic-verify.md)

## 文脈

`assert_eq` / `snapshot` を持つtestのgenerated Goは `github.com/podhmo/gom/rt/testutil` をimportし、その実装は `github.com/google/go-cmp/cmp` を使う。`gom init` はtoolchain依存を初期化するが、初回testを書くまではtestutil依存が必要ないため、clean moduleでは最初の `gom test` がmissing go.sum entryで失敗することがあった。wave101 lane Bで、このE0001に実行すべき `go get github.com/podhmo/gom/rt/testutil@<version>` をmessage/dataへ出すようになった。

## 決定

1. `gom init` は `rt/testutil` やgo-cmpを事前取得しない。initが保証するdependencyはproduction generated codeに必要なtoolchain packageまでとする。
2. `gom test` はmissing dependencyを検出してもgo.mod/go.sumを自動変更しない。testのdependency追加は、diagnosticが示すexact commandをユーザーがmodule rootで実行する。
3. 初回testだけに必要なdependencyであることをspecとembedded guideへ明記する。migration guideの既存手順と同じ語彙を使う。
4. 将来さらにfrictionが観測されても、既定の `gom test` による自動module mutationには進まない。追加するなら `gom deps test` や `gom test --setup` のような明示的なsetup面を別decisionで設計する。

## 理由

`gom init`による事前取得は初回testをpassさせやすい一方、testを書かないprojectへgo-cmp indirect requireを残す。checksumだけのdownloadではgo.modのindirect requireが足りず意味がないため、事前取得は`go get`相当のmodule mutationまで必要である。またlocal replaceを使う開発binaryでは、現在offlineでもproject skeletonを作れる。事前取得はこのinitをgo-cmpのnetwork/proxy解決へ依存させ、offline利用を後退させる。

`gom test`による自動取得は、test実行コマンドがgo.mod/go.sumを黙って変更する。`go mod tidy`なら無関係なdependency diffを作り、`go get rt/testutil`でもreadonly CIやproxy制限環境での失敗を分かりにくくする。Go toolchain自身がmodule mutationを要求する場合に明示commandへ倒すのと同じく、Gomもdiagnostic-firstを維持する。

現行diagnosticはmissing packageとexact commandを1行で返し、実行後のretryでpassする。失敗はprojectごとに1回で、recoveryはdeterministicなので、追加の自動化を入れるほどのcostではない。

## 却下した形

- **`gom init`が`go get github.com/podhmo/gom/rt/testutil@<version>`まで行う**: testを使わないprojectのgo.modを汚し、offline local initを壊す。`go mod tidy`をtest作成前に実行するとindirect requireが消え、benefitも不安定である。
- **`gom test`が非対話でmodule mutationする**: 生成fileのwriteとは別種のdependency manifest mutationを隠す。`go mod tidy`の広いdiffが特に危険である。
- **checksumだけ事前取得する**: go.modのindirect requireが足りず、`go test`はgenericな `go mod tidy` failureに落ちる。解決にならない。
