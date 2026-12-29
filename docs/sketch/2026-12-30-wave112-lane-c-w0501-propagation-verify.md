# wave112 lane C検証 — W0501 contract伝播

- 日付: 2026-12-30
- lane: [wave112 prompts](2026-12-30-wave112-prompts.md) C
- decision: [W0501 contract伝播をdirect implementation scopeに固定する](../decisions/2026-12-30-w0501-contract-propagation-boundary.md)

## 調査対象

wave112 lane Cでは次を決める必要があった。

- `.gomi`へ`//gom:slice-nonmutating`相当を置くか
- Go interface method宣言のcontractをW0501 suppressionへ使うか
- 使う場合のcanonical form、`gom info` regeneration carry、interface/implementation precedence

## probe

`testdata/goiface/fixture.go`へ、interface method宣言にだけcontractを持つprobeを追加した。

```go
type SliceStorer interface {
	//gom:slice-nonmutating items
	Store(items []int64)
}
```

Gom側からinterface値経由で呼ぶfixtureを先に書いた。

```gom
fn through (s: goiface.SliceStorer) -> Unit = s.Store [1, 2]
```

interface contractを読む実装がない現状では、次のW0501が出た。

```text
`goiface.Store` returns Unit and receives its `List Int` argument as a copied []T — a callee that mutates the slice in place has no effect on the Gom value
```

これはimplementation gapではなく、lane Cで判断すべきboundary probeとして扱った。dynamic dispatch先のimplementationをcompilerは知らないため、interface宣言の要件だけでこのwarningを消すと、contractを持たないimplementationまで黙らせる。decisionではこの挙動を意図的な境界として固定し、`W0501_interface_method_contract.gom`のexpected diagnosticをwarningありにした。

## `.gomi`側の評価

現行W0501はdirect Go calleeにだけ適用される。普通のGom memberや`@extern fn` backed memberはwarning対象ではないため、`.gomi`へnon-mutating directiveを置いても抑制すべきwarningがなく、dead metadataになる。意味を持たせるにはW0501 coverageをGom ABIや`@extern fn` backed memberへ広げる必要があるが、それはimported `.gomi`から見えないimplementation本体のmutation/escape解析か、大きなfalse positiveを伴うcoverage再設計である。lane Cのscope「W0501 precision」に収まらないので導入しない。

したがってcanonical formや`gom info` carryも今回は設計しない。Go source上のimplementation doc commentだけがcanonical formである。

## verification

実施:

```text
go test ./internal/build -run '^TestSpec/(W0501_interface_method_contract|ok_w0501_slice_nonmutating)$' -count=1
go test ./internal/diag ./internal/goimport -count=1
go test ./skills -count=1
git diff --check
gofmt -l .
go vet ./...
go test ./skills
go test ./... -count=1
```

結果: pass。`gofmt -l .`は空、`git diff --check`と`go vet`もclean。

固定した内容:

- interface method宣言の`//gom:slice-nonmutating`はsuppressionへ使われず、interface経由呼び出しではW0501が残る
- concrete Go関数・method implementationのcontractは従来どおりW0501 precisionへ効く（既存`ok_w0501_slice_nonmutating`）
