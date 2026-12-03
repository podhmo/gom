# context audit probe

wave81 lane A の probe。`context.Context` の主要な使い方を、現行の Go interop / concurrency surface のまま compile・run する。

対象:

- `Background` / `TODO` / `WithCancel` / `WithDeadline` / `WithTimeout`
- `WithCancelCause` / `WithDeadlineCause` / `WithTimeoutCause` / `Cause`
- `CancelFunc` / `CancelCauseFunc` (`Go.fn0` / `Go.fn1`)
- `Deadline` / `Err` / `Done` channel と `select`
- `WithoutCancel` / `WithValue` / `Go.try_as`
- `AfterFunc` と stop callback (`Go.func0` / `Go.fn0`)
- type-safe context key の `@extern` shim
- `errgroup.WithContext` / `Go` / `TryGo` / `SetLimit` / `Wait`
- HTTP handler (`@method(ServeHTTP)` / `http.HandlerFunc`)、`NewRequestWithContext`、client cancellation
- `http.Server` の `BaseContext` / `ConnContext` field、`Serve` / `Shutdown(ctx)` / `RegisterOnShutdown`

実行:

```sh
GOM_TOOLCHAIN_ROOT=/home/ubuntu/repos/gom /tmp/gom build .
go run .
```

2026-12-03 の実行出力（port 番号は実行ごとに変わる）:

```text
todo-err:nil
deadline:true
before-done:true
err-before:context deadline exceeded
after-done:true
err-after:context deadline exceeded
manual-cancel-done:true
with-deadline:context canceled
with-deadline-cause:deadline cause
with-timeout-cause:timeout cause
cause:stop requested
cause-err:context canceled
without-cancel-done:false
without-cancel-err:nil
value:r-1
afterfunc:fired=true,stopped=false
afterfunc-stop:stopped=true,fired=false
errgroup:boom,trygo=false
errgroup-ctx:context canceled
typed-key:user-1,true
http-status:200
http-cancel:Get "http://127.0.0.1:41569": context canceled
http-shutdown:ok,status=200,registered=true
http:ok
```

既知の警告: `go { ignore server.Serve listener }` は `Ptr net/http.Server` capture に W0702 が出る。`Serve` と `Shutdown` を別 goroutine から呼ぶ Go の canonical pattern ではあるが、`http.Server` は user-mutable field を持ち、spec の shared-Go-type 例外に入っていない。probe では警告を残したまま動作を確認する。
