# wave59 lane A: goroutine panic reporting policy 実装検証

- 日付: 2026-11-28

## 実装した面

- `rt.PanicReport` / `rt.InstallPanicPolicy` / `rt.PanicPolicyInstalled`: process-wide observer hook。observer は報告後に必ず rethrow する。
- `Panic.install`: Gom から install する rt-backed builtin。callback は report tuple `(payload, message, payload_type, stack, goroutine, spawn)` 1 つを取る。
- `rt.PanicReportJSONL`: raw payload を serialize せず、`message` / `payload_type` / `stack` / `goroutine` / `spawn` を 1 行 JSON として writer へ書く encoder 例。
- `go { ... }` codegen: policy 未設定時は observer defer を実行しない conditional root wrapper を生成し、spawn の `.gom` 位置を `<file>:<line>:<col>` で渡す。
- `Task.spawn`: capture 時に 1 回 report し、policy 有効時だけ internal な `propagatedPanic` marker を `Task.await` 側へ送る。await 先の `go {}` / outer `Task` で二重報告しない。
- `message`: root の `error` / `fmt.Stringer` は panic isolate 付きで使い、複合値は reflection の depth 6 / 各容器 4 要素 / 各 string 128 rune までに制限する。改行・制御文字を escape し、512 rune で切る。

## 検証

- `go test ./rt -count=1`
  - observer report が 1 回だけ出て同じ panic が rethrow される
  - `Task.spawn` → `Task.await`、nested `Task` の両方で二重報告しない
  - `Task.spawn` report が caller の source position を best-effort で持つ
  - cyclic `[]any` と長大文字列で message が terminate して bounded な 1 行になる
  - policy panic は stderr fallback へ隔離され、元 panic が優先される
  - `Panic.install` 相当の tuple callback が schema 順の値を受け取る
  - JSON Lines encoder が raw payload を出さず 1 object/line を書く
- `go test ./internal/build -run 'TestSpec/ok_panic_install|TestGolden/panic_install' -count=1`
  - `Panic.install` が resolve/check/codegen を通り、generated Go で `rt.InstallPanicPolicyGom` に進む
- `testdata/golden/go_spawn.golden.go`
  - `go { ... }` に conditional observer defer が出る
  - `//line go_spawn.gom:<line>` と `ObservePanic("go_spawn.gom:<line>:<col>")` が対応する
- `testdata/golden/panic_install.golden.go`
  - callback の Go 型が `func(rt.Tuple6[any, string, string, string, string, string]) struct{}` になり、tuple destructure が `V1` など schema 順の field へ対応する

### end-to-end probe

`/tmp/panic_run_probe.gom` を `gom build` し、生成された `/tmp/panic_run_probe.go` を `go run` した。同じ観測は `TestEndToEnd_PanicPolicyReportsBeforeCrash` として自動化した。`Panic.install` callback が `message` = `runtime error: integer divide by zero` と `spawn` = `/tmp/panic_run_probe.gom:12` を crash 前に出力し、その後の panic stack は `//line` により `main.main()` を `/tmp/panic_run_probe.gom:13` へ解決した。出力は `panic: runtime error: integer divide by zero` で、internal marker type 名は露出しなかった。

## 境界と残る契約

- import した Go library が内部で直接作る goroutine には wrapper を挿入できない。fatal runtime error も panic ではないので対象外。
- policy の deadlock は in-process では防げない。spec どおり契約違反。callback の `runtime.Goexit` は child goroutine へ隔離し、元 panic は保存 / rethrow される。
- root の `error.Error` / `fmt.Stringer.String` 自体が infinite recursion / deadlock する場合は formatting layer では防げない。composite value の traversal 自体は reflection の depth/item limit で止める。
- `Task.await` rethrow payload は policy 有効時だけ internal marker type に包まれる。`Error()` は元 payload の表示へ委譲するが、Go interop から exact payload identity を観測する API は提供しない — これは decision が許容した marking の範囲。

## 関連

- 調査: [wave58 lane B verification](2026-11-28-wave58-lane-b-panic-reporting-verify.md)
- decision: [goroutine panic reporting policy](../decisions/2026-11-28-goroutine-panic-reporting-policy.md)
