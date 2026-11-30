# wave70 lane B: generic `(T, error)` interface payload inference の検証

- 日付: 2026-12-01
- lane: B（generic `(T, error)` の interface payload で `Option` 情報が落ちる問題を直す）
- prompts: [2026-11-30-wave70-prompts.md](2026-11-30-wave70-prompts.md)
- decision: [generic `Go.FuncN` inference は interface payload の `Option` 落ちを拒否する](../decisions/2026-12-01-go-func-generic-nilable-payload.md)

## 実施

- fixture を先に追加し、`ProtectResult[T](func() (T, error)) (T, error)` へ `Result (Option GoError) GoError` thunk を渡す positive 期待が現行では `type mismatch: expected Option GoError, got GoError` の E0401 になることを確認した（red）。raw view では `T=GoError` に bind され、呼び出し結果の `Option` が落ちていた
- decision では instantiate 後の結果写像を再適用する案を退け、raw 化で `Option` 情報が落ちる generic inference を E0510 で拒否する方針を採った
- `Go.funcN` の produced/expected raw-view 比較へ guarded rejection を追加した。expected `Go.FuncN` の `(T, error)` payload位置が未解決の generic Go type argument で、produced payloadが method-bearing interface の場合は bind せず E0510 にする
- negative fixture `E0510_go_func_generic_nilable_payload` は builtin `error` に加え、named method-bearing interface（`goiface.NetError`）でも同じ診断を確認する。positive fixture `ok_go_func_generic_callback_passthrough` は generic Gom 関数を通るだけで generic Go callee の instantiated result を介さない callback 受け渡しを従来どおり許すことを確認する
- spec §8.8、E0510 の explain/error-codes、go-interop guide を同期した

## 検証

```sh
go test ./internal/build -run 'TestSpec/(E0510_go_func_generic_nilable_payload|ok_go_func_generic_inference|ok_go_fn_adapter)$' -count=1
go test ./internal/check ./internal/diag ./internal/tool/decisionsdoc ./skills -count=1
gofmt -l .
go vet ./...
go test ./...
sh scripts/check-sumtype.sh
sh scripts/check-staticcheck.sh
```

すべて pass（`gofmt -l .` は空）。

`ok_go_func_generic_callback_passthrough` は Gom 内の pass-through が拒否されないこと、`ok_go_func_generic_inference` は non-interface payload（`Int`）の generic inference が従来どおり通ること、`ok_go_fn_adapter` は concrete な `(error, error)` boundary で `Result (Option GoError) GoError` の round-trip が従来どおり通ることを確認する。

## 残件

- reject は conservative に generic inference 全体ではなく method-bearing-interface payloadへの bindだけを対象にする。`Ptr` や slice など method-bearing interface でない nil-able 型は現行の boundary 規則どおり
- N-ary `(T, U, ..., error)` payloadの各要素について同種の inference 精緻化は今回の scope 外。prompts の対象は `(T, error)` interface payload
