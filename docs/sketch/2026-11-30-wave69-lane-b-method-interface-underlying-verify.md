# wave69 lane B: interface underlying 1-field record の `@method` 拒否の検証

- 日付: 2026-11-30
- lane: B（interface underlying の 1-field record に `@method` を付けたとき check 段階で弾く）
- prompts: [2026-11-30-wave69-prompts.md](2026-11-30-wave69-prompts.md)
- 入力: [wave68 lane B verification](2026-11-30-wave68-lane-b-dmmf-guide-fixes-verify.md)

## 実施

- fixture を先に追加し、`type Failure = { cause: PlaceOrderError }`（sum interface を唯一の field に持つ 1-field record）への `@method` が現行では診断なしで通り、生成 Go が `invalid receiver type Failure (pointer or interface type)` で落ちることを確認した（red）
- `@method` 宣言の receiver 検査へ defined-type underlying 判定を追加し、1-field record が emit する Go defined type の underlying が interface の場合を E0420 で拒否するようにした
- 判定は `definedUnderlying` で 1-field record chain を剥がし、Gom sum type・`Option` などの interface emit される builtin sum・`GoError`・`Go.Any`・named Go interface を interface と見なす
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
  - struct emit の builtin `Result` を payload に持つ 1-field record の method は許可

## 検証

```sh
go test ./internal/build -run 'TestSpec/(E0420_method_interface_underlying|ok_method_interface_field|ok_gom_iface_method|E0307_match_typetest_impossible|ok_match_typetest_iface_subject|ok_match_typetest_iface_edges)$' -count=1
go test ./internal/check ./internal/gomimport ./internal/build -count=1
gofmt -l .
go vet ./...
go test ./...
sh scripts/check-sumtype.sh
```

すべて pass（`gofmt -l .` は空）。

## 残件

- 今回の lane は interface underlying の拒否だけ。pointer underlying など、Go が同じく receiver base type として拒否する他形状の前段検査は scope 外

## review 追加修正

- builtin `Result` は言語上 sum でも emitted Go は `result.Result[T, E]` struct なので、1-field wrapper 上の `@method` を許す。positive fixture に `ResultBox` を追加した
- `InterfaceKindSource` forwarding で `reflect.Type` のような unmappable メソッドを持つ named interface も type-test subject として認識されるようになったため、Go type switch と同じく concrete target が subject interface を implement 不可能な arm を E0307 で弾く検査を足した。interface target は動的型が両方を implement しうるので対象外。`E0307_match_typetest_impossible` / `ok_match_typetest_iface_subject` で確認した。review 追加分では named empty interface（`json.Token`）を全 concrete target が満たすこと、interface underlying の 1-field record target は interface target として扱うこと、declared Gom type（`Ptr` 経由を含む）の method-set 判定はこの検査では unproven 扱いにして false positive を避けること。ただし `Ptr (Ptr T)` や interface-underlying type への `Ptr` は method set が空なので unproven にせず E0307 とすることを `ok_match_typetest_iface_edges` で確認した

