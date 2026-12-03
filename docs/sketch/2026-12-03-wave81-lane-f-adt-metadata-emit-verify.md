# wave81 lane F: ADT metadata emit検証レポート

- 日付: 2026-12-03
- lane: F (`ADT-METADATA-EMIT`)
- decision: [ADT constructor metadata overlayはunit集約し、metadata literalは複数行でemitする](../decisions/2026-12-03-adt-metadata-unit-emission.md)

## 目的

goast適用で観測された concrete generic ADT constructor metadata overlayの重複emitと、最大約4.7k文字の1行registrationを改善できるか prototype し、採否をdecision化する。

## 実施内容

1. `internal/build/files_test.go` に red test `TestCompileFilesADTMetadataInstantiationEmittedOncePerUnit` を追加し、同一unitの2 fileが `Box Int` を使うケースで従来 `[0 1 1]` / total 2 emissionになることを確認した。
2. `CompileFiles` の codegenを全memberのloweringとunit checkのあとへ移し、`codegen.ScanUnitADTOverlay` で production file群のconcrete-use overlayをmergeするようにした。unitの最初のproduction memberだけがoverlayをemitする。
3. schema registration (`rt.RegisterADT`)、concrete-use overlay (`rt.RegisterADTConstructors`)、payload付きconstructor closureを、gofmt-stableな複数行composite literal/callへ変更した。
4. golden fixtureを更新し、generated Go compileを通した。

## 検証結果

- unit dedup: `go test ./internal/build -run 'TestCompileFilesADTMetadata' -count=1` は PASS。`Box Int` registrationは `[1 0 0]` / total 1になった。
- sibling owner shape: `TestCompileFilesADTMetadataSiblingSumInstantiation` は PASS。ADT宣言fileとuse fileが分かれていても、owner-shaped metadataはunit owner fileへ生成される。
- runtime: `go test ./internal/build -run TestADTMetadataRuntime -count=1` は PASS。imported builtin `Option[shape]` overlayは引き続きconstruct可能。
- golden compile: `go test ./internal/build -count=1` は PASS。初回CIで `examples/module-layout/textkit/textkit.go` のstale artifactが見つかったため regenerate し、`go test -count=1 ./examples/module-layout` がPASS。
- readability: `internal/codegen/testdata/fixture.golden.go` の最長行は371文字から74文字、`testdata/golden/poly_adts.golden.go` は469文字から87文字になった。`testdata/golden/recursive_fn_record.golden.go` でもADT registration由来の400文字超の行は消えた（全体最長は非ADTの111文字行）。
- cost: 同じconcrete instantiationのproduction overlayはunit内1回だけemitされる。複数行化で行数は増えるが、これは重複分ではなくreadabilityのための整形である。

## 残り制限

- test-only file間のoverlay dedupと、production/test half間で同じinstantiationが出る場合の重複は残る。production outputをtestなしでも成立させるため、wave81ではproduction unit overlayにscopeを絞った。
- imported Gom packageのgeneric ADTがtype-only useだけに現れる場合のoverlay不足は従来どおり未解決。goastでは未観測で、lane Fの対象外。

## 結論

production overlayのunit集約/重複排除と複数行formatを採用する。generated-code costは重複emitの削減で改善し、readabilityは長大な1行の解消で改善する。採用理由と残り制限はdecisionへ記録した。
