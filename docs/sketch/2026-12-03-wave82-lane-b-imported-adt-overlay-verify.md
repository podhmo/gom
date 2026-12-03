# wave82 lane B: imported type-only generic ADT overlay

- 日付: 2026-12-03
- lane: wave82 B
- decision: [imported-adt-type-only-overlay](../decisions/2026-12-03-imported-adt-type-only-overlay.md)

## 再現

最小fixtureは `dep` packageが `type Box a = | Boxed (v: a) | Nada` をexportし、`app` packageがconstructorを一度も使わず `type Node = { box: dep.Box Int }` だけでconcrete instantiationを作る形。

修正前のgenerated `app/main.go`には `dep.Box[int64]` の型とrecord metadataだけがあり、`RegisterADTConstructors` がなかった。一方、同じappへ `fn use () -> dep.Box Int = dep.Boxed 1` を足すとconstructor use overlayが出たが、使った `Boxed` だけで `Nada` のconstructable overlayは出なかった。つまりtype-only useの欠損と、constructor-use-only overlayのpartialさが再現した。

## 原因

`build.CompileFiles` はimported ADTのrequalified type declarationを既に `unitDecls` へ混ぜていた。しかし `lower.unitScope` はlocal sibling sumだけを `core.UnitScope.Sums` へ入れ、imported sumは `Sym.Package != ""` のため落としていた。codegenのoverlay scanはtype expression中のconcrete instantiationを見つけても、foreign ownerのvariant payload shapeを知らずemitできなかった。

## 実装

- `core.UnitScope.ForeignSums` を追加し、keyを `import path + "\x00" + type name` にした。同名typeを持つ複数import packageを衝突させない
- `lower.unitScope` はimported exported sum declarationのvariant constructor symbol、owner type parameters、payload field shapeを `ForeignSums` へ運ぶ
- codegenのADT overlay scanは `ForeignSums` をowner tableへmergeし、local sibling sumと同じtype substitutionで全variantのconstructor closureをemitする

## 検証

1. red: `go test ./cmd/gom -run TestBuildImportedGenericADTTypeOnlyMetadata -count=1` は修正前にfailし、generated sourceに `RegisterADTConstructors` がないことを確認した
2. green: 同testは修正後PASS。generated `main.go`は `TypeOf[dep.Box[int64]]()` をownerに `Boxed` / `Nada`両方をemitし、`Boxed` closureはpayloadを `int64`へcastする
3. 回帰: `go test ./internal/build ./internal/lower ./internal/codegen ./cmd/gom -count=1` はPASS

## 結論

type-only imported generic ADTのowner shapeは `.gomi` / type oracleに既にある。runtime fallbackや `.gomi` metadata schema複製を増やさず、compiler内部でCore IR unit scopeへ渡す小さい実装を採用した。abstract typeやcompiler-owned representationで宣言shapeを持たないADTは対象外のまま。
