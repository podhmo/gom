# wave95 lane E 検証: compile-only `go/types`追加対象の棚卸し

- 目的: wave94 lane Cのrestricted prototype後、child `go build`をin-process `go/types`へ移せるcompile-only testが残るか確認する
- 検証日: 2026-12-06
- 既存決定: [compile-only-go-types-boundary](../decisions/2026-12-05-compile-only-go-types-boundary.md)

## 方法

`internal/`・`cmd/`・`examples/`・`tutorial/`の`*_test.go`から、direct child `go build` / `testbin.Build` / runner build / `go build ./...`呼び出しを洗い、wave94 lane Cの条件（単一package、link/execution/Go compiler stderr/position-foldなし、compiled export dataでimport解決可能、module-local generated dependencyなし）へ照らした。

## 棚卸し結果

追加移行対象はなかった。

| 領域 | 代表test | child `go build`を残す理由 |
| --- | --- | --- |
| `internal/build/diff_test.go` / `diff_initorder_test.go` | eval-vs-compiled differential | binary実行とstdout/panic/timeout比較が本体 |
| `internal/build/runner_test.go` / `compare_test.go` | case runner、compiled execution | link済みrunner binaryの実行が本体 |
| `internal/build/native_cache_test.go` | native binary cache | Go driverのcompile/link/cache invalidation自体を検査 |
| `internal/build/goposmap_test.go` | `TestGoBuildDiagnosticsDriftE2E` | Go compiler stderrとposition foldingが本体 |
| `internal/build/e2e_gopos_test.go` | runtime/panic position E2E | linkと実行が本体 |
| `internal/codegen/compile_test.go` | compile smoke | `go build`だけでなく`go vet`と`go test`実行まで検査 |
| `cmd/gom/*` | `-go`、run、multifile、gocall、realworld | CLI contract、module compile、link、実行、diagnostic foldingが本体 |
| `examples/*` / `tutorial/*` | integration/tutorial | generated CLI/programのbuild+runが本体 |

`FuzzCompile`系とwave94 lane Cで移行した`TestCompileFilesTmpVarsDontCollide`は既にin-process `go/types`境界にある。`fuzz_package_context`も同じhelperを使う。

## 結論

compile-only条件を満たす未移行testは見つからず、移行benefitは現時点でほぼない。workflow変更なし、実装lane不要でcloseする。将来child `go build`を使う新規compile-only testを足すときは、既存decisionの条件へ従って最初から`go/types`を検討する。
