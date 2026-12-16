# wave104 lane A1 verification — List to named collection chain conversion

- 日付: 2026-12-16
- lane: [wave104 prompts](2026-12-16-wave104-prompts.md) A1
- 対象: imported Go unnamed slice（`List`）からnamed Go slice typeへのchain conversion（LIST-NAMED-COLLECTION-CHAIN-1）

## red-first

実装前の `ok_go_named_collection_implicit` に `goiface.MakeRawFloats ()` を返す・注釈へ置く・Go call argumentへ渡す3件を足すと、意図どおり3件のE0401で失敗した。

```text
type mismatch: expected sort.Float64Slice, got List Float  (return)
type mismatch: expected sort.Float64Slice, got List Float  (annotated binding)
type mismatch: expected sort.Float64Slice, got List Float  (Go call argument)
```

実装後は同じfixtureがdiagnosticなしで通る。

## 決定した境界

[decision](../decisions/2026-12-16-list-named-collection-chain-conversion.md)のとおり。

- `List T`から、underlying全体が`[]T`に一致するnamed Go slice typeへの一方向だけをimplicit conversionにする
- conversionは`List`→`Go.Slice` boundary copyとraw→named conversionの合成。named collection側はcopyのbackingを所有し、元の`List`へmutationは届かない
- imported Go functionの`[]T` resultを直接chainすると、import boundaryのcopyとchainのcopyの両方が起きる。このcopy costはspec/guideへ明記し、ownershipを曖昧にするzero-copy shortcutは入れない
- in-place mutationを契約に持つUnit-result Go callではW0501を従来どおり出す。named slice parameterでもunderlying slice parameterとして警告する
- reverse chain、container covariance、数値幅変換、interface expected type chaining、named map chain、generic named collectionは入れない

## fixture / generated evidence

- `testdata/spec/ok_go_named_collection_implicit.gom`: `goiface.MakeRawFloats ()`のreturn・annotated binding・Gom function argument・Go call argument・record field、およびempty list literalからnamed collectionへの要素推論
- `testdata/spec/E0401_list_named_collection_element_invariant.gom`: `List Int`は`sort.Float64Slice`へ行かない。concrete mismatchはnested `expected Float, got Int`を先に出さず、外側のcollection pair `expected sort.Float64Slice, got List Int`を報告する
- `testdata/spec/E0401_named_collection_list_reverse_no_chain.gom`: named Go sliceから`List`へのreverse chainはimplicitにしない
- `testdata/spec/E0401_named_collection_interface_no_chain.gom`: raw `Go.Slice`だけでなく`List`も`sort.Interface`へ連鎖しない
- `testdata/spec/W0501_go_slice_copy.gom`: `List`をnamed slice parameter `goiface.MutateFloat64s`へ渡すUnit-result Go callでcopied-List warningが出る
- `testdata/golden/go_named_collection_implicit.golden.go`: `list.FromSlice`でimport boundaryを越えた値を`.ToSlice()`でcopyし、`sort.Float64Slice(tmp)`へconvertする形を固定
- `internal/build/namedcollection_test.go`: 生成Goをcompile/runし、direct chain、Go call boundary、mutation copy ownership（`MutateFloat64s`がcopyを書き換えても元の`List`は`[2.0, 1.0]`のまま）を確認

## 検証

```sh
go test ./internal/build -run 'TestSpec/ok_go_named_collection_implicit' -count=1
go test ./internal/build -run 'TestGolden/go_named_collection_implicit' -count=1 -update
go test ./internal/build -run 'TestSpec/(E0401_list_named_collection_element_invariant|E0401_named_collection_list_reverse_no_chain|E0401_named_collection_interface_no_chain|W0501_go_slice_copy)' -count=1 -update
go test ./internal/build -run 'TestNamedCollectionImplicitConversionRuns' -count=1
go test ./internal/check ./internal/lower ./internal/build ./skills -count=1
gofmt -l .
go vet ./...
sh scripts/check-sumtype.sh
go test ./... -count=1
```

一度目の`go test ./... -count=1`はdecision追加に伴う`docs/decisions/README.md`未同期だけで失敗した。`go generate ./internal/tool/decisionsdoc`で同期したあと、repo全体の`gofmt`（空）、`go vet`、`check-sumtype`、`go test ./... -count=1`はすべて通った。`check-sumtype`の`missing cases for Shape_Rect`は意図したcanaryで、直後のdetection confirmedが成功条件である。

## 同期した文書

- spec §8.3/§8.6: `List`→named slice chain、copy cost、mutation ownership、reverse非対応を明記。あわせてnamed collection empty constructorがraw専用というwave103時点の古い記述を修正
- design: nested `Ascribe`によるchecker/lower表現とW0501の扱いを明記
- guide `go-interop`: named collection conversion、`List` chain、empty constructor、W0501の利用者向け規則を同期。raw専用という古い記述を修正
- decision追加: `List`からnamed Go slice typeへのchain conversion

## 残件・scope外

- named Go slice typeからimmutable `List`へのreverse chainは実装しない。copyが意図的なら`Go.conv`を使う
- direct chainの2段copyを1段へ畳む最適化は入れない。意味上の所有権規則は現行の合成で単純だが、performance需要が観測されたらcore/ANFレベルのboundary fusionとして別途評価する
- collection mismatch diagnostic provenanceそのものの改善はwave104 lane B。lane A1では`List` chainのconcrete mismatchが外側collection pairを指すことだけfixture化した
