# wave68 lane F: panic capture boundary adapter / `Go.funcN` thunk 適応の調査

- 日付: 2026-11-30
- lane: F（panic capture boundary adapter / `Go.funcN` thunk 適応を調査する。実装しない）
- decision: [panic capture boundary adapter は project-local `@extern` を正とし、`Go.funcN` は広げない](../decisions/2026-11-30-panic-capture-boundary-adapter.md)
- prompts: [2026-11-30-wave68-prompts.md](2026-11-30-wave68-prompts.md)

## 入力

- DMMF-1 experiment: 3/3 アームが panic capture で `Go.funcN` / generic helper の直接経路に失敗し、`@extern` + `func(struct{})` backing または record boxing に退避した
- lane B で guide へ記載済みの現行制限: `Go.funcN` は `Result _ GoError` 系だけを Go `(T, error)` / `error` に remap し、`Unit` パラメータは Go の `struct{}` パラメータへ emit される
- `docs/decisions/2026-11-17-func-interop.md`: `Go.funcN` は Gom 関数値を明示的に raw Go func view へ変換する adapter であり、暗黙の arbitrary thunk adaptation ではない

## probe

shape を `Go.func0` の既存 remap に合わせた generic helper を `/tmp/protectprobe` に置いて確認した。

```go
func ProtectResult[T any](fn func() (T, error)) (out T, err error)
```

```gom
fn cb () -> Result Int GoError = Ok 1
let _ = adapter.ProtectResult (Go.func0 cb)
```

現行 toolchain は次で失敗する。

```text
error[E0407]: type annotation required: the type argument for `T` could not be determined
error[E0401]: type mismatch: `Go.func0` produces `Go.Func0 Int GoError`, expected `Go.Func0 ?1 GoError`
```

これは arbitrary `Result` を通す設計問題とは別に、shape が完全一致する場合でも expected `Go.FuncN` 内の type argument meta を produced type と結べていないことを示す。`Go.funcN` 呼び出し側は raw-view 互換判定を行うが、そこで expected 側の meta を bind しないため、後段の finalize が E0407 を出す構図である。

## 判断

- `Result X DomainError` を single result として raw signature に通す拡張は、Gom の sum type representation を Go API boundary の公開契約にする。panic capture で必要な domain error 変換を compiler が一意に決められるわけでもないため採用しない
- 汎用 adapter を rt/stdlib/toolchain generator に置く案も採用しない。panic value の文言化、error wrapping、domain error への畳み込みは project 固有で、実験の backing は薄く、signature drift は `go build` / generated witness が捕捉する
- 現行の正は project-local の薄い `@extern` adapter。これは idiomatic-gom の「framework lifecycle / infrastructure は Go、domain judgment は Gom」という境界とも一致する
- shape-matched adapter を阻む generic inference だけは設計制限ではなく compiler bug と判断し、実装 TODO に分離した

## 残件

- generic `Go.FuncN` parameter inference の修正自体は lane F scope 外。TODO に登録し、次 wave 以降の小さい lane にする
- 修正後も `Result X DomainError` を raw Go func signature に直接通す道は開かない。domain error の写像は project-local adapter に残る
