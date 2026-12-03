# ADT constructor metadata は schema registration と concrete-use overlay に分ける

- 状態: 採用（wave78 lane M1で実装）
- 日付: 2026-12-03

## Problem

[adt-adapter-metadata-layer](2026-12-03-adt-adapter-metadata-layer.md) を実装するには、全ADTの構造情報と、generic ADTの concrete instantiationに限った constructor factoryを両立させる必要がある。generic typeを `[any]` で登録するだけでは construction できず、全 concrete instantiationを無条件生成すると initialization と binary size の cost が跳ね上がる。

## Decision

runtime metadata を 2 層に分ける。

1. **schema registration**: 各 sum type declaration が owner type、type parameter数、variant representation type、payload/field shapeを `rt.RegisterADT` へ登録する。monomorphic typeではconstructor closureもここへ直接載せる。generic typeは `[any]` instantiationを schema-only で登録し、Construct は持たせない。
2. **concrete-use overlay**: compilation unit内で compiler が確定できる concrete instantiationだけを走査し、`rt.RegisterADTConstructors` が exact owner instantiationごとの typed constructor closureを登録する。lookupは exact instantiationの constructor metadataを generic schemaへ重ねて返す。

走査対象は production outputだけとする。type declaration bodyに現れる型と、実際の constructor application/referenceを見る。binderや式全体の inferred typeまで走査すると、内部 loweringが生んだ一時的な instantiationまで production binaryへ入るため対象外とする。test declarationとtest-only declarationは走査しない。

builtin `Option` は hand-written representationなので、`stdlib/option/types.go` が schema registrationを手書きで持つ。concrete `Option T` の Some/None constructor closureは各 compilation unitが `T` を知っている位置で生成する。builtin `Result` は flat representationと関数constructorを持ち、このvariant-struct metadata modelに合わないので今回の対象外とする。

sibling file間では、Core IRの `Unit.Sums` が constructor symbolだけでなく owner type parametersとpayload field shapeを運ぶ。これにより、ADT宣言ファイルと concrete instantiation useファイルが分かれていても同じpackage unit内ではconstructor metadataを生成できる。

## 採らなかった案

### schemaだけをgeneric `[any]` constructor closure付きで登録する

`any` payloadを受け取る closureは作れても、concrete instantiationのpayload型とreflect typeを表せない。adapterが必要とするのは `Option T` や `Pair Int String` のようなexact constructionであり、schema closureをそのまま使うとunsafe castの意味が曖昧になる。

### 全type出現からinstantiationを拾う

binder typeや中間式のinferred typeまで対象にすると、lowering/eval boundaryが内部で作った `Option struct{}` のようなartifactまで登録される。metadataはadapterが使う公開表現であって、型推論の観測結果全件ではない。

## 影響

- monomorphic ADTはdeclaration registrationだけでconstruct可能
- generic ADTはschemaは常に見えるが、constructできるのはcompilerが生成したconcrete instantiationだけ
- `Option T` はrecord/ADT fieldやconstructor useからcompilation unitが知る範囲でconstruct可能。goast側のmanual `Option Expr` / `Option Stmt` instantiationを消す土台になる
- 同じconcrete instantiationが複数fileで使われると、現状はfileごとに同じregistrationを出しうる。runtime registrationはidempotentだが、生成コード量とbinary costの重複は残る
- imported Gom packageのgeneric ADTについて、type declaration fieldにだけ現れconstructor useがないinstantiationは、現状そのpackage unit内でconstructor shapeを再構成できない。schemaはdefining packageから見えるが、constructable overlayは出ない。必要になったら `.gomi` / type oracle経由でowner shapeを渡す拡張が要る

## Verification

wave78 lane M1で実装し、runtime registry unit test、generated-code golden、package-unit sibling test、compiled program end-to-end testで確認した。詳細は [検証レポート](../sketch/2026-12-03-wave78-lane-m1-adt-metadata-verify.md)。
