# wave92 lane B 検証: CI test cache / race対象の計測

- 目的: `go test` result cacheとrace対象分割のどちらを安全に進めるべきか判断する材料を記録する。CI workflowやtest harnessは変更しない
- decision: [CI test cache導入を先に設計し race対象分割は保守的な機械判定まで保留する](../decisions/2026-12-05-ci-test-cache-race-boundary.md)
- 計測日: 2026-12-05

## 1. 現行CI

main run `47494859775`（wave91 closeout merge後）のjob開始・終了時刻:

| job | 所要 |
| --- | ---: |
| `go test -race (shard 0/2)` | 40s |
| `go test -race (shard 1/2)` | 42s |
| `gofmt + vet + sumtype + staticcheck` | 33s |
| `experiments modules` | 27s |
| fuzz各job（advisory、並列） | 37–43s |

2026-12-05午前の計測では、cache導入前の`go test -race ./...` step単体が148sだった。現行CIではrolling cache・job分割・`GORACE=atexit_sleep_ms=0`・2 shardにより、test shard job全体でも40s台まで下がっている。したがって、race対象分割で得られるのは主にrunner CPUの削減であり、wall timeの大幅な短縮余地はcache導入前ほど大きくない。

## 2. ローカル計測

環境: このDevin VM、温まったGOCACHE、`GORACE=atexit_sleep_ms=0`。コマンドはCIに合わせて`-vet=off`を付けた。

| 条件 | elapsed | user CPU |
| --- | ---: | ---: |
| `go test -race -count=1 -vet=off ./...` | 51.72s | 286.36s |
| `go test -count=1 -vet=off ./...` | 16.38s | 79.20s |

race計装の有無でwall約3.16倍、CPU約3.61倍。`internal/format`や`internal/fuzzutil`のようなインプロセスCPU主体のtestで差が大きいことは、[CI test bottleneck調査](ja/2026-12-05-ci-test-bottlenecks.md)のpackage別計測と一致する。

## 3. test result cacheの挙動

小さいpackageでcache命中を確認した。

```console
$ go test -vet=off ./internal/diag
ok  github.com/podhmo/gom/internal/diag  0.292s
$ go test -vet=off ./internal/diag
ok  github.com/podhmo/gom/internal/diag  (cached)
```

ただし、compiler testの重要な入力はtest processの外で読まれる。

- `gom`バイナリをchild processとしてbuild/runする
- 生成されたGo sourceを`go build` / `go test` / `go run`へ渡す
- 生成Goだけが使う`rt`や`stdlib`は、compile入力として直接読まないことがある
- child processが実行するnested moduleの`go.mod` / `go.sum` / sourceはGo test cacheから見えない

tutorialには、この漏れを埋める`trackGoInputs`がある。`go list -deps`でmodule inputを列挙し、親test processからfileとpackage directoryを読んでcache keyへ登録する。directoryを読むのは、既存packageへのsource追加を検出するためである。現状ではこの仕組みがtutorialに閉じており、他のE2E/child process testへ共通仕組みとして適用されていない。

## 4. race対象の機械判定メモ

文字列searchで並行性を見ると誤判定が多い。

実際に同期処理を持つ例:

| package | 観察 |
| --- | --- |
| `cmd/gom` | parallel compileのworker、`sync.Mutex`、signal relay goroutine |
| `internal/goimport` | loader/export cacheのmutex |
| `internal/fuzzutil` | sandbox process待機のchannel/goroutine、`SandboxPool` |
| `rt` | chan/task/panic handlingのgoroutineとmutex |
| `internal/build` | test-side worker、native diff pipeline、mode並列実行 |

誤判定になりやすい例:

- `internal/codegen`や`testdata/golden`中の`go func`は多くが生成Go sourceの表現であり、test binary自身の並行性ではない
- `internal/check`の`sync.Mutex`言及はopaque typeの説明で、実行時の並行性ではない
- testがchild processとして`go build`/`go run`するbinaryは、`go test -race`だけではrace計装されない

したがって、race対象分割をやるなら文字列ではなくGo ASTで`go` statement、channel send/receive、`sync` importを見て、test binary自身が並行実行するpackageを判定する必要がある。child binary側のrace coverageは、child binary自体を`-race`でbuildする設計を別途作らない限り存在しない。

## 5. 解釈

- 最大の安全な高速化余地はtest result cacheだが、child process input trackingなしに`-count=1`を外すのは危険
- race対象分割はCPU差が大きい一方、対象packageの機械判定が未整備で、現行CIは既に2 shardでwall timeを隠している
- そのためlane Bでは、race分割より先にinput tracking基盤を作ることを推薦する。CI変更は行わない
