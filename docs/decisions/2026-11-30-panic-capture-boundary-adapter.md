# panic capture boundary adapter は project-local `@extern` を正とし、`Go.funcN` は広げない

- 状態: 採用
- 日付: 2026-11-30
- 問い: [open-questions](../open-questions.md)「panic capture の boundary adapter を用意するか」

## 文脈

Gom は言語機能として `recover` を提供しない。外部サービス呼び出しの panic を `Result` に写す必要はあるが、DMMF-1 実験では 3/3 アームが同じ壁に当たった。

- `Go.func0` は `Result _ GoError` だけを Go の `(T, error)` / `error` に remap する。`Unit -> Result X DomainError` は domain error を持つ普通の Gom 値であり、generic `Protect[T](func() T) (T, error)` の thunk に適応できない
- `ProtectResult[T](func() (T, error)) (T, error)` のように shape を合わせても、type parameter が `Go.FuncN` parameter の中だけに現れると推論されない。2026-11-30 の probe では `adapter.ProtectResult (Go.func0 cb)` が `Go.func0 produces Go.Func0 Int GoError, expected Go.Func0 ?1 GoError` と E0407/E0401 になった
- 実験では `@extern fn protect (f: Unit -> b) -> Result b GoError` と、`func(struct{})` を `func()` へ包む薄い Go backing で完走した。gom-agent-guide にはこの現行 workaround と `Unit` → `struct{}` emission が既に書かれている

## 選択肢

### A. `Go.funcN` を arbitrary thunk adaptation へ広げる

`Result X DomainError` を single result として raw signature に載せ、generic Go helper に直接渡せるようにする案。

却下する。`Result` / `Option` / tuple / curried function は `Go.funcN` が raw Go view へ写さないと既に決めた Gom 側の型であり、single result として通すには generated representation を Go API boundary の公開契約に格上げする必要がある。さらに panic capture で本当に必要なのは `T` の移送ではなく、panic と domain error をどう畳むかという adapter 固有の規約である。compiler が `Result X DomainError` を単に opaque payload として通しても、利用者が欲しい `Result X DomainError` への変換は増えない。

### B. toolchain / stdlib が panic capture adapter や backing stub を提供する

`rt` や stdlib に generic helper を置く、`@extern` backing stub を生成する、専用 directive を足す案。

却下する。panic capture は process 全体ではなく外部依存との境界に置く infrastructure concern で、adapter の error 文言・panic value の写し方・domain error への畳み込みは project 固有である。backing は experiment で 10 行程度であり、`go build` / generated witness が signature drift を既に検査する。generator は file ownership・上書き・型 rendering の責務を新たに持つ割に利得が小さい。

### C. shape-matched adapter + generic inference 修正だけを toolchain 側へ残す（採用）

言語機能は増やさず、次の 2 層に分ける。

1. **今使う正の形**: domain error を跨ぐ panic capture は project-local の薄い `@extern` adapter に置く。Gom 側は `Unit -> b` / `Result b GoError` などの小さい signature を宣言し、Go backing が `func(struct{})` calling convention と `recover` を担当して error を畳む。これを idiomatic な boundary pattern とする
2. **compiler bug として直すもの**: `ProtectResult[T](func() (T, error)) (T, error)` のように、既存の `Go.func0` remap と同じ shape を持つ adapter は言語拡張ではなく既存契约の範囲内である。それでも `Go.Func0 ?1 GoError` と `Go.Func0 Int GoError` が unify しないのは generic inference の穴なので、view-tolerant comparison を保ったまま expected `Go.FuncN` 内の type argument meta を bind できるようにする TODO を残す

この修正が入れば、`GoError` までの boundary adapter（外部依存が `error` を返し、panic も `error` に畳む層）は shape-matched generic helper を書ける。ただし domain error 型を持つ `Result` そのものを raw Go signature に通す必要はなく、domain error への写像は引き続き project-local adapter の責務である。

## 決定

- 言語に `recover` / panic capture primitive は追加しない
- `Go.funcN` の Result-remap 対象を arbitrary `Result` へ広げない。`Result Unit GoError`、`Result T GoError`、`Result (Tuple ...) GoError` の現行境界を維持する
- stdlib / rt / toolchain 生成物として汎用 panic capture adapter や `@extern` backing stub を提供しない
- panic capture は Go が ownership を持つ boundary infrastructure とし、Gom 側は薄い `@extern` adapter 経由にする。adapter は external dependency の直近に置き、domain core 全体を無条件に包む出入り口にはしない
- `Go.FuncN` parameter 内の generic type argument が推論されない件は設計上の許容制限ではなく compiler bug とみなし、小さい実装 TODO として追跡する

## 影響

- open question「panic capture の boundary adapter」はこの方針で決着とする
- implementation-gaps の generic `Go.FuncN` inference 項目は bug TODO へ接続する。`Go.funcN` Result-remap 制限の項目は intended boundary として残り、guide の workaround 記述が現行契約になる
- 新しい compiler 実装はこの lane に含めない。次の実装対象は shape-matched adapter を阻む inference bug だけであり、 arbitrary thunk adaptation ではない

調査記録: [wave68 lane F verification](../sketch/2026-11-30-wave68-lane-f-panic-adapter-verify.md)
