# `context.Context` は専用言語機能を足さず Go interop / concurrency surface でサポートする

- 状態: 採用（prototype 検証済み、検証: [sketch](../sketch/2026-12-03-wave81-lane-a-context-audit-verify.md)）
- 日付: 2026-12-03

## Problem

Go の request-scoped API は `context.Context` を第一級の境界として使う。Gom が Go プログラムへ自然に接続するには、deadline/cancellation、`Done` channel、cause、cancellation callback、`errgroup`、HTTP handler/server の文脈伝播を書ける必要がある。一方、専用の effect/runtime 構文を足すと、Gom の評価順・error model・goroutine/channel の既存仕様と二重のモデルになる。

## Decision

v0.1 では `context.Context` 専用の構文・runtime・stdlib module を追加しない。`context.Context` は通常の Go interface value として扱い、次の既存 surface を正式な利用経路とする。

- `import go "context"` による `Background` / `TODO` / `WithCancel` / `WithDeadline` / `WithTimeout` / cause 付き variants / `WithoutCancel` / `WithValue`
- method-less named func type の規則による `CancelFunc` / `CancelCauseFunc`（`Go.fn0` / `Go.fn1`）
- `<-chan struct{}` → `RecvChan Unit` の mapping と `select` による `ctx.Done ()` の待機
- `Go.funcN` / `Go.fnN` による `AfterFunc`、HTTP server の function field、`RegisterOnShutdown`、`errgroup.Group.Go` の callback adapter
- `@method(ServeHTTP)` または `http.HandlerFunc` への `Go.conv` による HTTP handler 実装
- collision-resistant な typed context key が必要な場合だけ、unexported key type と type-safe accessor を持つ project-local な `@extern` Go shim

`net/http.Server` を shared-Go-type lint の例外テーブルへは今回追加しない。`Serve` と `Shutdown` を別 goroutineから呼ぶ canonical pattern で W0702 が出ることは確認したが、`http.Server` は user-mutable field を持ち、spec が要求する「ドキュメントが並行安全を保証する型」の例外条件をそのまま適用できない。警告を消す目的で例外を広げるより、まず guide に観測と利用手順を残す。

## Alternatives

- **専用の `Context` stdlib wrapper を作る**: function names を Gom 風にそろえられるが、`import go` の生 signature と adapter 規則を学ぶ必要は残り、wrapper 側でも `Go.funcN` / channel / `Result` の境界を隠せない。
- **言語構文へ cancellation を組み込む**: `go` / `select` / channel と役割が重複し、Go API へそのまま渡せる値の表現を複雑にする。
- **`http.Server` を lint exception に追加する**: canonical pattern の警告は消えるが、user-mutable field を持つ型の共有を広く黙認し、W0702 の意味を薄める。

## Consequences

- wave81 lane A の probe は compiler/runtime変更なしで全対象 category を compile/runできた
- guide は context recipe を持つ。typed key だけは `@extern` shim を使う
- `http.Server` の W0702 は既知の friction として残る。実害が warning ではなく correctness/coverageに現れた場合は、lint exception基準とは別に再評価する
- external test packageやGo composite literal全般の設計とは独立であり、この decision はそれらを解決しない
