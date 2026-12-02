# wave75 lane A2: container内 nested result shape判断

## scope

`([]T, error)` のような container内へ generic Go calleeの type parameterが露出する result shapeへ、post-instantiation nilable payload validationを拡張するか決める。採用ならfixtureと実装、非採用ならdecisionとしてcloseする。tuningや nested import mapping自体の再設計はscope外。

## 現状確認

対象probeとして generic helperを追加した:

```go
func ProtectSlice[T any](fn func() ([]T, error)) ([]T, error) { return fn() }
```

これに `Go.func0` conversion経由で次のcallbackを流すと、validation以前に E0510 になる:

```gom
fn cb () -> Result (List (Option GoError)) GoError = Ok [Some (errors.New "x")]
fn use () -> Result (List GoError) GoError =
  goiface.ProtectSlice (Go.func0 cb)
```

診断:

```text
`Go.func0` cannot convert the result type Result (List (Option GoError)) GoError: the type has no Go representation
```

理由は `Go.funcN` adapterが container要素の深い変換を emitしないことにある。`Option` は payloadの direct位置だけが nil boundaryとして扱われ、`List` 要素の中へ入った `Option` は Go representationを持たない。したがって generic type argument inferenceがcontainer内で `Option` provenanceを落とす実行可能な経路は観測できなかった。

対照的に intentionalなbare elementは従来どおり通る:

```gom
fn cb () -> Result (List GoError) GoError = Ok [errors.New "x"]
fn use () -> Result (List GoError) GoError =
  goiface.ProtectSlice (Go.func0 cb)
```

nested import mappingも nested位置の method-bearing interfaceを `Option` で包まないため、この形には落とすべき provenanceが最初からない。

## 判断

container内露出へ provenance validationを拡張しない。direct payload shape限定の現行scopeを維持する。nested位置の method-bearing interfaceを `Option` として表すかは generic validationとは別の import mapping / boundary representation設計であり、この laneでは開かない。

decision: [2026-12-02-go-func-container-nilable-payload-validation](../decisions/2026-12-02-go-func-container-nilable-payload-validation.md)

## 固定したfixture

- `testdata/spec/E0510_go_func_generic_slice_option_payload.gom`: nested `Option` containerが no Go representationで拒否されること
- `testdata/spec/ok_go_func_generic_slice_bare_payload.gom`: intentionalなbare `GoError` elementが従来どおり通ること

## 検証

- `go test ./internal/build -run 'TestSpec/(E0510_go_func_generic_slice_option_payload|ok_go_func_generic_slice_bare_payload)' -update -count=1` pass
- `gofmt -l .` 出力なし
- `go vet ./...` pass
- `go test ./...` pass
- `sh scripts/check-sumtype.sh` pass
- `sh scripts/check-staticcheck.sh` pass
