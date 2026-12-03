# wave81 lane A `context.Context` 全ユースケース監査

- 日付: 2026-12-03
- lane: wave81 A（Go `context.Context` 対応の全ユースケース監査）
- 対象: 現行 Go interop / concurrency surface で、`context.Context` を使う主要な Go API shape をどこまで書けるか。compiler/runtime/stdlib 拡張が要る領域と guide / `@extern` recipe で足りる領域を分類する
- probe: [experiments/context-audit](../../experiments/context-audit/README.md)
- decision: [context-support-boundary](../decisions/2026-12-03-context-support-boundary.md)

## 方法

`experiments/context-audit` に nested Go module を作り、次を 1 つの `package main` から compile/run した。

- `Background` / `TODO` / `WithCancel` / `WithDeadline` / `WithTimeout` / cause 付き variants / `Cause` / `WithoutCancel` / `WithValue`
- `CancelFunc` / `CancelCauseFunc` / `AfterFunc` の callback と stop callback
- `Deadline` / `Err` / `Done` channel + `select`
- type-safe context keyの `@extern` shim
- `errgroup.WithContext` / `Go` / `TryGo` / `SetLimit` / `Wait`
- HTTP handler、client cancellation、`http.Server` の context hookと graceful shutdown

検証コマンド:

```sh
GOM_TOOLCHAIN_ROOT=/home/ubuntu/repos/gom /tmp/gom check .
GOM_TOOLCHAIN_ROOT=/home/ubuntu/repos/gom /tmp/gom build .
go run .
```

`check` / `build` は error 0。`Ptr net/http.Server` captureに W0702 が 1 件出る状態で run は最後まで成功した。出力は experiment README に記録した。

## 観測 matrix

| use case | 結果 | 必要な経路 |
| --- | --- | --- |
| `Background` / `TODO` | 動く | 通常の `import go`。`TODO` の `Err` は nil で `Ok _` |
| `WithCancel` / `CancelFunc` | 動く | `(Go.fn0 cancel) ()`。named func typeの既存規則で足りる |
| `WithDeadline` / `WithTimeout` | 動く | duration calculation、`ctx.Deadline ()` の `(time.Time, Bool)`、`Done` closeを確認 |
| deadline/cancellation の通知 | 動く | `ctx.Done ()` は `RecvChan Unit` として `select` 腕に直載せできる |
| `Err` / `Cause` | 動く | lone `error` returnなので `Result Unit GoError`。`Err e` が cancellation済み、`Ok _` が未 cancellation。`With*Cause` のcustom causeを確認 |
| `WithCancelCause` / `CancelCauseFunc` | 動く | `(Go.fn1 cancel) cause`。cause付き deadline/timeoutも期限到達後の `Cause` で custom errorを確認 |
| `WithoutCancel` | 動く | parent cancellationを受けない。`Done` が nil 相当で待たないことは `select` + timeoutで確認。Goのnil channel semanticsをそのまま引き継ぐ |
| `WithValue` / `Value` | 動く | `any` boundaryを通り、`Go.try_as` で取り出せる。衝突回避のtyped keyは次行 |
| typed context key | `@extern` recipeで足りる | unexported key typeとaccessorを `shim.go` に書き、`with_user` / `user_from` を `@extern` で公開。compiler拡張は不要 |
| `AfterFunc` | 動く | callbackは `Go.func0`、返り値の stop funcは `Go.fn0`。cancel後発火と事前stopの両方を確認 |
| `errgroup.WithContext` / `Group` | 動く | `group.Go (Go.func0 ...)`。`SetLimit` 到達時の `TryGo=false`、最初のerrorでgroup contextがcancelされることを確認 |
| HTTP handler | 動く | record `@method(ServeHTTP)` と `Go.conv (Go.func2 ...) : http.HandlerFunc` の両方がcompile。handler内で `r.Context ()` を読める |
| HTTP client cancellation | 動く | `http.NewRequestWithContext` + canceled contextで `client.Do` が `context canceled` を返す |
| HTTP server context hooks | 動く | `BaseContext` / `ConnContext` fieldへ `Go.func1` / `Go.func2` adapterを代入できる |
| graceful shutdown | 動く | `net.Listen` + `server.Serve` + `server.Shutdown ctx` + `RegisterOnShutdown` でstatus 200 response、shutdown成功、registered callback発火を確認 |

## 分類

### compiler/runtime/stdlib 拡張なしで足りる領域

今回挙げた主要 category はすべて現行 surface で compile/run できた。特に、method-less named func type (`CancelFunc`)、`<-chan struct{}` → `RecvChan Unit`、`Go.funcN` adapter、`@method` による interface 実装、function field write が組み合わさり、context専用の compiler/runtime/stdlib 拡張は不要だった。

### guide / `@extern` recipeで足りる領域

- cancel/cause/callback adapterの呼び方は一見非自明だが、既存の `Go.fnN` / `Go.funcN` 規則で説明できる。`skills/gom-agent-guide/references/concurrency.md` に context recipe を追加した
- typed context keyは Gom 側で unexported Go key typeを作れないが、Go推奨形も project-local `@extern` shimで足りる。probeの `shim.go` は keyとaccessorだけの小さい例
- `Err` / `Cause` が `Result Unit GoError` に見えるのは lone `error` returnの一般規則。nilが通常状態なので違和感はあるが、`Ok _`=未終了 / `Err e`=終了理由と読めば十分で、専用viewを足す必要性は確認できなかった

### 残る friction / 今回採用しないもの

- `go { ignore server.Serve listener }` で `Ptr net/http.Server` に W0702 が出る。Goでは `Serve` をblockingで走らせ、別 goroutineから `Shutdown(ctx)` を呼ぶ形がcanonicalだが、`http.Server` は user-mutable fieldを持ち、specの shared-Go-type例外基準（ドキュメントが並行安全を保証する型）へそのまま入るかは明確でない。warning suppression目的で例外を広げず、guideへ既知のfrictionとして残す
- `net.Listen` は method-bearing interface payloadなので `try` の結果が `Option net.Listener` になる。今回は `Option.get` で足りた。これはcontextではなく nilable interface boundaryの既存仕様
- Go composite literalがない制約は `http.Server` では `Ptr.new` + field writeで足りた。`http.Client` も既存例どおり同じ形で足りる

## decision

[context-support-boundary](../decisions/2026-12-03-context-support-boundary.md) を採用済みとして記録した。要点は、v0.1では専用構文/runtime/stdlib wrapperを追加せず、Go interop + concurrency surface + guide/`@extern` recipeを正式経路とする。`net/http.Server` の lint exception追加は今回採用しない。

## 副次的な修正

監査中に、wave80の `_test.gom` 最終仕様と `gom-agent-guide` の filename rule がずれているのを見つけた。guideをspecへ合わせ、`docs/implementation-gaps.md` の該当項目を解消済みにした。

## 残件・scope外

- Go external test package対応は open questionのまま。本laneの範囲外
- `http.Server` の W0702を消すかどうかは lint exception基準の問題として残る。台帳登録はcloseoutで判断する
- `context` を使う標準的なGom stdlib wrapperは作らない。需要が adapter記述の頻度として現れたら再評価する
- checks: `go test ./skills`、repo完了前確認はlane PR作成前に実施
