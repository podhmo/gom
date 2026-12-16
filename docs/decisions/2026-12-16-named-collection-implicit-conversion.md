# unnamed compositeからnamed Go collection typeへのimplicit conversion

- 状態: 採用（wave103 lane C1実装、[検証](../sketch/2026-12-16-wave103-lane-c1-named-collection-conv-verify.md)）
- 日付: 2026-12-16
- 関連: [defined-func-implicit-conversion](2026-12-16-defined-func-implicit-conversion.md)、[gom#670](https://github.com/podhmo/gom/issues/670)

## 文脈

`Go.Slice.empty ()` と `Go.Map.make ()` は、expected typeがrawな `Go.Slice T` / `Go.Map K V` なら要素型を推論できる。しかしGoのAPIでは `type S []T` / `type M map[K]V` というnamed collection typeが多く、`sort.Float64Slice` や `net/http.Header` を返す・受け取る位置ではrawなcollectionを作ってから `Go.conv` する必要があった。defined func typeではwave102 lane D1で、Goのassignabilityが認める値位置のconversionをcompilerが挿入する方針を採った。collectionにも同じ問題があり、empty constructorはとくにcast noiseが大きい。

## 決定

unnamed `Go.Slice T` 値のexpected typeが、underlying全体が `[]T` に一致するnamed slice type `pkg.S`であるとき、implicit conversionを行う。unnamed `Go.Map K V` とnamed map type `pkg.M`についても同じとする。逆向き（named collection値をraw collection expected typeへ渡す方向）も行う。

対象は値の置かれる位置であり、少なくとも次を含む。

- Gom/Go関数の通常引数
- 型注釈付きbindingとtop-level `let`
- record field
- return
- `Go.Slice.empty ()` / `Go.Map.make ()`のdirect expected-type inference

生成Goではraw→named方向に `pkg.S(x)` / `pkg.M(x)` をemitし、named→raw方向ではraw spellingが明示的なcontractである位置に `[]T(x)` / `map[K]V(x)` をemitする。Go call argumentのnamed→raw directionはassignabilityだけで足りるため、余分なconversionは増やさない。

## 境界

1. conversionはcollection type全体のunderlyingが一致するときだけとする。要素やkey/valueはinvariantに比較し、container covarianceも数値幅変換も入れない。`Go.Slice Int`は`sort.Float64Slice`へ行かず、`[]int64`は`[]float64`へ行かない。
2. 型constructorの内側へは広げない。`Go.Slice (Go.Slice T)`と`Go.Slice pkg.S`は別型のままである。implicit conversionが起きるのは、expected typeとして値位置へnamed collectionそのものが降りてきたときである。
3. method-bearing named collectionも対象とする。`sort.Float64Slice`も`net/http.Header`もmethodを持つが、Goではこうしたnamed collection typeがデータ表現と操作の単位になっている。empty collectionの典型利用で毎回castを要求すると、このfeatureの主目的が失われる。defined func typeの「method surfaceを得る変換はexplicitにする」という境界はfunc型に限定し、collectionへはそのまま持ち込まない。
4. interface expected typeへの変換は連鎖しない。raw unnamed collectionは非空のmethod interfaceをimplementしない。`sort.Interface`などが必要なら、named collection型の値として束縛するか`Go.conv`してからinterfaceへ渡す。
5. generic named collection typeは対象外とする。v1ではgeneric Go type自体が公開面に限られており、type argumentを再構成できることが確かめられた形だけを今後扱う。
6. `Go.conv`は残る。型を明示したい場合、およびimplicit conversionの対象外となった形の表面である。

## 実装

goimport loaderは`*types.Go` handleのunderlyingがslice/mapのnamed typeについて、raw `Go.Slice`/`Go.Map` spellingを返すoracleを提供する。checkerはraw unnamed collectionとnamed collectionの両方向の適合をnon-conversion `Ascribe`として残し、lowerはそのペアを`core.ConvNamed`へ落とす。Go call argumentではconformance wrappingを通らない経路があり得るため、`goConvKindOf`もraw→named directionを`ConvNamed`と判定する。

container covarianceを入れない結果、不一致時のE0401はcollection名ではなく不一致になった要素型を報告しうる（例: `expected Float, got Int`）。これは型がinvariantである原因を直接指す診断として許容する。expected type declaration labelは従来どおり付く。

## 却下した形

- **explicit `Go.conv`方針を維持する（C2）**: 型 identityは明確だが、`Go.Slice.empty ()` / `Go.Map.make ()`の典型利用でcast noiseが残る。#670で要求されたnon-nil empty collectionの利用面と噛み合わない。
- **method-bearing named collectionを外す**: wave102 lane D1のfunc型と同じ境界にはできるが、`sort.Float64Slice`/`http.Header`という主たる利用例を外す。collectionではmethod-bearingでもimplicit conversionを認める例外を明示した。
- **collection要素へcovarianceや数値変換を入れる**: Goのassignabilityを超え、`[]int64`を`[]float64`へ写すようなelement-wise copyが必要になる。implicitに入れる変換ではない。
