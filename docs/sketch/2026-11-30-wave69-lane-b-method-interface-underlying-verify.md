# wave69 lane B: interface underlying 1-field record の `@method` 拒否の検証

- 日付: 2026-11-30
- lane: B（interface underlying の 1-field record に `@method` を付けたとき check 段階で弾く）
- prompts: [2026-11-30-wave69-prompts.md](2026-11-30-wave69-prompts.md)
- 入力: [wave68 lane B verification](2026-11-30-wave68-lane-b-dmmf-guide-fixes-verify.md)

## 実施

- fixture を先に追加し、`type Failure = { cause: PlaceOrderError }`（sum interface を唯一の field に持つ 1-field record）への `@method` が現行では診断なしで通り、生成 Go が `invalid receiver type Failure (pointer or interface type)` で落ちることを確認した（red）
- `@method` 宣言の receiver 検査へ defined-type underlying 判定を追加し、1-field record が emit する Go defined type の underlying が interface の場合を E0420 で拒否するようにした
- 判定は `definedUnderlying` で 1-field record chain を剥がし、Gom sum type・`Option`/`Result` などの builtin sum・`GoError`・`Go.Any`・named Go interface を interface と見なす
- `gomimport.Loader` が `check.InterfaceKindSource` を Go loader へ forwarding していなかったため、named Go interface（例: `fmt.Stringer`）を拾えなかった。forwarding を追加した
- spec §8.9 に制約を明記し、`gom-agent-guide` / `idiomatic-gom` の「check は通るが go build で落ちる」という古い警告を check 段階の拒否に更新した

## fixture

- negative `E0420_method_interface_underlying`:
  - sum type を直接包む 1-field record
  - 1-field record chain
  - `GoError`
  - `Go.Any`
  - named Go interface（`fmt.Stringer`）
  - builtin sum（`Option Int`）
- positive `ok_method_interface_field`:
  - sum interface を field に持つ multi-field record（Go struct emit）の method は許可
  - interface でない payload（`String`）の 1-field record の method は従来どおり許可

## 検証

```sh
go test ./internal/build -run 'TestSpec/(E0420_method_interface_underlying|ok_method_interface_field|ok_gom_iface_method)$' -count=1
go test ./internal/check ./internal/gomimport ./internal/build -count=1
gofmt -l .
go vet ./...
go test ./...
sh scripts/check-sumtype.sh
```

すべて pass（`gofmt -l .` は空）。

## 残件

- 今回の lane は interface underlying の拒否だけ。pointer underlying など、Go が同じく receiver base type として拒否する他形状の前段検査は scope 外
