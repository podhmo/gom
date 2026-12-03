# ADT constructor metadata overlayはunit集約し、metadata literalは複数行でemitする

- 状態: 採用（prototype 検証済み、検証: [sketch](../sketch/2026-12-03-wave81-lane-f-adt-metadata-emit-verify.md)）
- 日付: 2026-12-03

## Problem

[adt-constructor-metadata-overlay](2026-12-03-adt-constructor-metadata-overlay.md) の concrete-use overlay は file ごとに scan/emit していた。同じ concrete instantiationを複数fileが使うと同じ `rt.RegisterADTConstructors` registrationが重複して生成され、runtime registrationはidempotentでも generated code量とinitialization costが増えた。また schema/overlay registrationは1つの巨大な1行expressionで、goast適用では最大約4.7k文字の行が観測された。

## Decision

concrete-use overlayを package-unit metadataとして扱う。`CompileFiles` は全implementation memberを lowering して unit checkを行ったあと、production file群の ADT constructor useを mergeし、unitの最初のproduction memberにだけemitする。test-only declarationの走査対象外ルールは変えない。test-only file自身のtest-half overlayは従来どおりfile-localとし、production binaryへ混入させない境界を優先する。

schema registrationとconcrete-use overlay registrationは、gofmtが stable に整形できる複数行composite literal/callとしてemitする。constructor closureもpayload fieldごとに改行する。generated codeの semantic contentは変えず、改行とtrailing commaだけを増やす。

## 採らなかった案

### fileごとのemitを残しruntime dedupに任せる

runtime registrationはidempotentなので正しさは保てるが、goastで実害になった生成コード量とinitialization costを減らせない。compilerがunitを既に持っているため、生成時に重複を出さない方が単純である。

### reference tableやglobal metadata fileを新設する

registrationを別fileへ集約するとfile ownershipとincremental emitの境界が複雑になる。既存の最初のproduction memberへanchorするだけで、package unit内の重複排除には足りる。

## 影響

- 同じpackage unit内で同じconcrete instantiationを複数fileが使っても、production overlayは1回だけemitされる
- overlayのanchorはunitの最初のproduction fileになり、useだけを持つsibling fileには出ない。runtime lookupはpackage単位のregistrationなので動作へ影響しない
- registration行は読める複数行になる一方、generated fileの行数は増える。readabilityを優先する
- test-only file間の重複と、production/test half間の重複は残る。production outputを単体で成立させる境界を崩さないため、wave81ではこのscopeに留める

## Verification

wave81 lane Fとして実装し、`internal/build` のunit dedup test、sibling owner-shape test、ADT runtime end-to-end test、generated golden差分で確認した。詳細は [検証レポート](../sketch/2026-12-03-wave81-lane-f-adt-metadata-emit-verify.md)。
