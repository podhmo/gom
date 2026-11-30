# wave70 lane C: declared Gom type の type-test implementability oracle 検証

- 日付: 2026-12-01
- lane: C（declared Gom concrete type の `@method` conformance を boundary spelling まで exact に評価する）
- decision: [type-test method-set oracle](../decisions/2026-12-01-type-test-gom-methodset-oracle.md)

## 実施

- red fixture `E0307_match_typetest_declared_no_methods` を先に追加し、methodを持たない record `Plain` が `WidthPutSlice` の type-test targetに書けてしまう（診断なし）ことを確認した
- `gomMethodSetOf` に method-set 表現を集約した。user recordの `@method`、builtin `Result` / `List` の hand-written method、`Option` / user sumの interface性、pointerの method-set ruleをここで扱う
- `@method` conformance は Gom viewではなく boundaryの raw spellingで比較するようにした。root `List T`→`[]T`、root `Int`/`Uint`→`int`/`uint`、nested int/uint系→`int64`/`uint64` を区別し、file-local typeが builtin名を shadowしている場合は builtin leafと混同しない
- type-test implementabilityは declared Gom concrete targetでもこの oracleを使い、implementできなければ E0307にする
- positive fixtureでは `Go.Slice` spellingの method、宣言が後ろにあっても使える method表、pointer target、Option/user sum target、builtin Resultの `IsOk`/`Unwrap` を確認する

## 検証

```sh
go test ./internal/build -run 'TestSpec/(E0307_match_typetest_declared_no_methods|ok_match_typetest_iface_edges|ok_match_typetest_declared_method_order|E0401_method_iface_shadow_int|ok_method_iface_shadow_int)$' -count=1
go test ./internal/build -count=1
go test ./cmd/gom -run TestEndToEnd_GoCallsGom -count=1
gofmt -l .
go vet ./...
go test ./...
sh scripts/check-sumtype.sh
sh scripts/check-staticcheck.sh
```

いずれも pass（`gofmt -l .` は空）。end-to-end fixtureでは tuple payload要素の `Option net.Conn` が raw `(net.Conn, *bufio.ReadWriter, error)` に戻ることも確認した。

## review follow-up

- PR reviewで指摘された4件を修正した: builtin `List` の method-set 判定、variadic methodの不一致、rune/int32・Array/slice・unary functionの emitted Go type identity、abstract export型の unknown representation。positive/negative fixtureを `ok_match_typetest_iface_edges`、`E0307_match_typetest_variadic_method`、`ok_match_typetest_abstract_sum` に追加した
- 続くreviewでは flat/curried function の境界を修正した。`@method` 表と `.gomi` 読み戻しで declared parameter/result split を保持し、複数矢印の parameter だけ flat・result は curried のまま比較する。`E0307_match_typetest_curried_fn_param` / `E0307_match_typetest_flat_fn_result` と positive fixtureで固定した
- emitted Go identity の follow-up として `Ref`/`Ptr` の method-set、`Ref`/`Array` の boundary reconstruction、defined func typeの exact な区別も fixture化した（`E0307_match_typetest_named_fn_param`）

## 残件

- instantiated named Go typeの method set再構成は従来どおり unproven。lane Cの対象は declared Gom concrete type
- generic recordは `@method` を持てない既存規則のまま
