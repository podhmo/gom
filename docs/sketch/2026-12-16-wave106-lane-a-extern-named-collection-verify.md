# wave106 lane A verification — extern named collection views

- 日付: 2026-12-16
- lane: [wave106 prompts](2026-12-16-wave106-prompts.md) A
- 対象: named collection conversionをextern signature view照合へ繋ぐ（EXTERN-NAMED-COLLECTION-VIEW-1、gom#703）

## red-first

実装前、`testdata/spec/ok_extern_named_collection_views.gom` は期待0件に対して6件の診断で失敗した。主な4件は次のE0509である。

- `extern fn MakeRawFloats declares result goiface.Float64s, but ... returns []float64`
- `extern fn TakeFloat64s declares parameter 0 as Go.Slice Float, but ... takes goiface.Float64s`
- `extern fn MakeRawBearingFloats declares result goiface.BearingFloats, but ... returns []float64`
- `extern fn TakeBearingFloats declares parameter 0 as Go.Slice Float, but ... takes goiface.BearingFloats`

残り2件はextern binding失敗に伴うzero-arg callの二次E0401だった。

## 採択した lane 内 decision

[extern signature viewでのnamed Go collection equivalence](../decisions/2026-12-16-extern-named-collection-views.md)を採用した。

- extern parameter/result照合でも、raw `Go.Slice T` / `Go.Map K V` とunderlying全体が一致するnamed Go collection typeをcompatibleとする
- 両方向を認め、method-bearing named collectionも対象とする
- named contractへ入る方向は`pkg.S(x)` / `pkg.M(x)`をemitする。copyではなくbacking共有のGo型変換である
- 要素・key・valueはinvariant。container covariance、数値幅変換、top-level numeric boundary spellingの緩和をcollection要素へ持ち込まない
- `List`↔`Go.Slice`のcopy conversionはこのequivalenceへchainしない

## fixture / generated evidence

- `testdata/spec/ok_extern_named_collection_views.gom`: method-less named sliceのresult/parameter、method-bearing named sliceのresult/parameterを通す
- `testdata/spec/E0509_extern_named_collection_invariant.gom`: `StringMap`のraw underlying `map[string][]string`に対する`Go.Map String String`宣言をE0509で拒否し、要素invariantを固定
- `testdata/golden/extern_named_collection_views.golden.go`: result側`goiface.Float64s(tmp)` / `goiface.BearingFloats(tmp)`、parameter側`goiface.Float64s(xs)` / `goiface.BearingFloats(xs)`のconversionを固定
- `internal/build/externcollection_test.go`: generated Goをcompile/runし、extern宣言経由のresult/parameter conversionと、raw slice backingをmutating calleeへ渡したときの共有（copyではないこと）を確認

## 検証

```sh
go test ./internal/build -run 'TestSpec/(ok_extern_named_collection_views|E0509_extern_named_collection_invariant)' -count=1
go test ./internal/build -run 'TestGolden/extern_named_collection_views' -count=1
go test ./internal/build -run 'TestExternNamedCollectionViewsRun' -count=1
go test ./internal/goimport ./internal/lower ./skills -count=1
go generate ./internal/diag
go generate ./internal/tool/decisionsdoc
```

いずれも通った。repo全体のfmt/vet/sumtype/testはwave106 stack末尾で実行する。

## 同期した文書

- spec §8.4: extern parameter/resultでのnamed/raw collection equivalence、invariance、`List` non-chain、backing-sharing conversionを明記
- design §2.5: extern signature照合がnamed func/collection oracleを使い、loweringが既存`core.ConvNamed`経路を使うことを明記
- guide `references/go-interop.md`: extern signature overrideの利用者向け規則を同期
- E0509説明とgenerated `docs/error-codes.md`を同期
- implementation gap gom#703を解消済みに更新

## 残件・scope外

- generic named collection typeは対象外（ordinary value positionのconversionと同じ境界）
- `List`とnamed collectionの間をextern signatureでchainする規則は追加しない。copy/ownershipが変わるため、raw `Go.Slice`/`Go.Map` spellingとの間だけに限定した
- interface expected typeへの変換連鎖やmethod-bearing defined func typeのimplicit conversionはこのlaneの対象外
