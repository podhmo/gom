# wave110 lane E: abstract typeのGo consumer surface docs検証

- 日付: 2026-12-29
- lane: wave110 lane E（abstract typeのGo consumer surface説明をspec/guideへ揃える）

## 採用案

implementationは変えず、docsの責務を3層へ揃えた。

1. **Gom import visibility**: `.gomi`のpositive declaration。書かれていないmemberはGomからimportできない
2. **type/method oracle**: `.gomi`の透明/抽象選択、signature、`@method` contract。bare `type T`はGom consumerからconstructor/field/match representationを隠す
3. **generated Go physical surface**: codegenとpackage layout。`.gomi`は型・variant宣言名のexported/privateを決めるが、公開recordのfield、1-field recordのdefined type conversion、公開`let`のwritable `var`を隠さない

このためabstract typeはGom consumer向けrepresentation hidingであって、handwritten Go consumerへの完全なencapsulationではない。Go側にも強い隠蔽が必要な場合はgenerated packageを`internal/`側へ置き、必要に応じてfacade/adapter packageを公開面にする。facadeだけではgenerated packageへの直接importをcompile-timeに防げない。

## 実装事実の確認

- `tutorial/26-packages-tooling/fraction/fraction.go`では、`.gomi`が`//gom:abstract Fraction` / bare `type Fraction`でも generated Go は `type Fraction struct` + exported `Num` / `Den`
- `examples/module-layout/textkit/textkit.go`では、abstract `Slug`が`type Slug string`のdefined typeであり、handwritten Goはconversionで表現へ到達できる
- `testdata/golden/type_visibility/a.golden.go`では、abstract sum `Abstract`のvariant structが`abstract_C` / `abstract_D`のpackage-private名になっている

したがって、abstract sum variantはphysicallyに隠れる一方、abstract record / 1-field record / public `let`はGo ABI上のrepresentationまたはmutabilityを露出する。docsはこの非対称を隠さない形にした。

## red-first

このlaneはspec/guide/package exampleの説明を揃えるdocs laneで、spec fixtureや診断fixtureの足場がない。したがってred-first testは追加していない。redに相当するずれはimplementation-gapsに登録済みで、`skills/idiomatic-gom`がabstract typeを「bypassできない」invariant境界のように案内し、`go-boundary.md`がtype visibility implementationを未実装と記述していたことである。

## 変更箇所

- spec §7: `.gomi`が決めるGo側可視性は型・variant宣言名のexportであり、record field / defined type conversionの抽象化ではないことを明記
- spec §8.7: abstract typeとGo consumerの関係、`internal/` / facade / adapterを明記
- `skills/idiomatic-gom`: invariant境界をGom consumer向けと明示し、Go-side encapsulationにはlayout/facadeが必要なことを明記
- `skills/idiomatic-gom/references/go-boundary.md`: type visibility implementation済みの現状へ更新
- `skills/gom-agent-guide/references/interface-files.md`: abstractはGom caller/importer向けのopaqueであることを明記
- `tutorial/26-packages-tooling`と`examples/module-layout/README.md`: 「clients/Go callersがconstructできない」と読める説明を修正

## 検証

```console
go test ./skills -count=1
go test ./tutorial -count=1
go test ./examples/module-layout/... -count=1
gofmt -l .
go vet ./...
go test ./...
```

結果: `gofmt`出力なし、各testとvetはpass。
