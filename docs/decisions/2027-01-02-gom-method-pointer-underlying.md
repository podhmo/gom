# `@method` receiverのpointer underlyingはE0420で前段診断する

- 状態: 採用（wave123 lane B。検証: [lane B検証](../sketch/2027-01-02-wave123-lane-b-pointer-underlying-verify.md)）
- 日付: 2027-01-02

## 文脈

1フィールドrecord `type P = { x: Ptr Int }` はGoでは `type p *int64` のdefined typeとしてemitされる。Goはreceiver base typeがpointerまたはinterfaceのdefined typeへのmethod宣言を拒否するため、ここへ`@method`を付けるとGom compileは通ってもgenerated Goが`invalid receiver type`で失敗していた。interface-underlying 1フィールドrecordについてはwave122 lane Eで同じrepresentation契約としてE0420へ寄せ済みである。

## 決定

1. 1フィールドrecordの`@method` receiverについて、emitted underlyingがpointerの場合もE0420でrejectする。新しい診断コードは作らず、invalid `@method` declarationの既存分類を使う。structured dataには`receiver` / `underlying` / `underlying_kind=pointer` / `workaround` / `workaround_detail`を載せる。
2. builtin `Ptr` / `Ref`の直接underlyingだけでなく、`definedUnderlying`が剥がす1フィールドrecord chainとtransparent aliasを通った先も対象とする。
3. named Go typeはgo/types oracleがpointer underlyingと証明した場合だけrejectする。instantiated generic named typeはgeneric originで判定する。Goではtype parameterをdefined type declarationのRHSへ置けないため、instantiationはpointer underlyingかどうかを変えない。unknown shapeをpointerと推測せず、validなnamed typeを拒否しない。file-local declarationでshadowされた`Ptr` / `Ref`はbuiltin pointerとして扱わない。
4. canonical workaroundはinterface-underlying caseと同じmulti-field record wrapperとする。representation、generic receiver、cross-package call surfaceは変えない。

## 根拠

receiver base typeのpointer/interface禁止はGoの言語規則で、Gom側で意味を変えられる問題ではない。generated Go compileまで持ち越すと、利用者はGomの宣言位置ではなく生成物のdefined typeで失敗を見る。E0420はすでに`@method` declaration shapeの診断なので、同じreceiver representation契約の1種としてunderlying kindをstructured dataで分ける方がcode cardinalityを増やさず一貫する。

## 却下した案

- 独立コードを発行する → 利用者のrepair actionはinterface-underlying caseと同じで、分類上も同じinvalid `@method` declarationである
- named Go typeをconservativeに全部rejectする → `type NamedInt int`のようなvalid underlyingまで拒否する
- pointer underlyingを表す別record表現へ変える → wave122 lane Eで現行1フィールドrecordのrepresentation契約を維持する決定済み
