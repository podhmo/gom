# imported generic ADTのtype-only useも `.gomi` owner shapeからconstructor overlayへ載せる

- 状態: 採用（prototype検証済み、検証: [sketch](../sketch/2026-12-03-wave82-lane-b-imported-adt-overlay-verify.md)）
- 日付: 2026-12-03
- 関連: [adt-constructor-metadata-overlay](2026-12-03-adt-constructor-metadata-overlay.md)、[adt-metadata-unit-emission](2026-12-03-adt-metadata-unit-emission.md)

## Problem

wave81 lane Fでconcrete-use overlayをunit集約したあとも、imported Gom packageのgeneric ADTがtype declaration fieldにだけ現れ、constructor application/referenceを持たないinstantiationではconstructable metadataをemitできなかった。schema registrationはdefining packageから見えるが、exact instantiationのtyped constructor closureがない。

## Decision

metadataのowner shapeは `.gomi` / type oracle経由でcompilerが受け取り、Core IRのunit scopeに載せる。`core.UnitScope.ForeignSums` が imported packageのexported sum declarationを import path + type nameで保持し、concrete-use overlay scanはlocal sibling sumと同じ substitutionルールでtype-only useの全variant closureをemitする。

runtime側にschema fallbackを増やさない。`.gomi` がrepresentationを公開しないabstract type、またはrepresentationがcompiler-ownedで宣言shapeを持たないbuiltin ADTは対象外とする。

## 採らなかった案

### runtime schema fallbackだけで補う

generic ownerの `[any]` schemaからはexact instantiationのGo representation typeとtyped constructor closureを作れない。Go reflectionはruntime時点でgeneric instantiationを新しくconstructできないため、fallbackでは根本原因を解消できない。

### `.gomi`へmetadata専用schemaを追加する

exported sum declaration自体がowner type parameters、variant constructor、payload field shapeを既に持つ。同じ情報をmetadata専用formで複製するとinterface surfaceとgenerated metadataのdrift源になる。compiler internalのtype oracleからCore IRへ渡す方が小さい。

### constructor useだけを対象にし続ける

constructor application/referenceがある場合はoverlayが出るが、type-only useではmetadata利用側がschemaを見つけてもconstructできない。adapter/reverse adapterのように型だけを受け取る利用側では再現性のある欠損になる。

## 影響

- imported exported generic ADTのtype-only concrete useでも、compileするunitの最初のproduction memberへ `RegisterADTConstructors` をunit集約でemitする
- `.gomi` がrepresentationを公開しないADTのmetadataは従来どおりconstructableではない
- constructor useがある場合の従来挙動は変えない。type-only owner shapeとconstructor use shapeは同じinstantiation keyへmergeされる

## Verification

red test `TestBuildImportedGenericADTTypeOnlyMetadata` は修正前、generated `main.go`に `RegisterADTConstructors` がないことを確認した。修正後は `dep.Box Int` のtype-only record fieldだけで `Boxed` / `Nada`両variantのtyped constructor closureがemitされる。詳細は [検証レポート](../sketch/2026-12-03-wave82-lane-b-imported-adt-overlay-verify.md)。
