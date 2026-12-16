# `List` から named Go slice type への chain conversion

- 状態: 採用（wave104 lane A1実装、[検証](../sketch/2026-12-16-wave104-lane-a1-list-named-chain-verify.md)）
- 日付: 2026-12-16
- 関連: [named-collection-implicit-conversion](2026-12-16-named-collection-implicit-conversion.md)、[goconv-list-slice-copies](2026-11-04-goconv-list-slice-copies.md)

## 文脈

Go APIが`[]T`を返すと、Gomのimport viewではtop-level resultが`List T`になる。wave103 lane C1はraw unnamed `Go.Slice T` / `Go.Map K V`とnamed Go collection typeのimplicit conversionを入れたが、`List T`はraw `Go.Slice T`ではないため、`goiface.MakeRawFloats ()`の結果を`sort.Float64Slice`が必要な位置へ直接置けない。利用者は一度`Go.conv xs : Go.Slice Float`してからnamed typeへ変換する必要があり、imported Go APIの典型結果でcast noiseが残る。

## 決定

`List T`値のexpected typeが、underlying全体が`[]T`に一致するnamed Go slice type `pkg.S`であるとき、implicit conversionを行う。conversionは概念上2段で、`List T`をspec 8.5の境界規則どおりcopyして`Go.Slice T`へmaterializeし、そのraw sliceを`pkg.S`へconvertする。対象は値の置かれる位置であり、少なくともGom/Go関数の通常引数、型注釈付きbindingとtop-level `let`、record field、returnを含む。

生成Goでは`pkg.S(xs.ToSlice())`形をemitする。`pkg.S`側はこのcopyのbackingを所有し、mutateしても元の`List`へ届かない。in-place mutationを契約に持つUnit-result Go callでは、従来の`List`→`Go.Slice` copyと同じくW0501がcopyの見通しを警告する。copy costは隠さない。imported Go functionの`[]T` resultを直接chainすると、通常のimport boundaryで`[]T`→`List` copyが起きたうえで、chainの`List`→`Go.Slice` copyも起きる。中間の`List`を読めない直接形で2段copyを1段へ畳む最適化はこのdecisionの意味規則に含めない。ただしcopyを完全に消してGo側が返したbackingへの参照をnamed collectionへ共有する形は取らない — copyによる隔离がownership規則を単純に保つ。

## 境界

1. 対象は`List`からnamed Go slice typeへの一方向とする。named Go slice typeから`List`へのreverse chainはこのdecisionに含めない。raw unnamed collectionとnamed collectionの双方向conversionはwave103 lane C1の範囲であり、named collection値をimmutable `List`として扱う需要は別途観測する。
2. conversionはcollection type全体のunderlyingが一致するときだけとする。要素はinvariantに比較し、container covarianceも数値幅変換も入れない。`List Int`は`sort.Float64Slice`へ行かない。
3. 型constructorの内側へは広げない。`List (List T)`や`Go.Slice (List T)`とnamed collectionの入れ子は別型のままである。
4. interface expected typeへの変換は連鎖しない。`List Float`は`sort.Interface`へ直接行かない。`sort.Float64Slice`型の値として束縛するか`Go.conv`してからinterfaceへ渡す。
5. named map typeへのchainはない。Goの`map[K]V` resultはimport viewでも`Go.Map K V`であり、wave103 lane C1のraw collection conversionが直接効く。
6. generic named collection typeは対象外とする。`Go.conv`の明示経路は残る。

## 実装方針

checkerは`List T`とnamed Go slice typeの適合を、raw `Go.Slice T`を中間型に持つnested `Ascribe`として残す。内側は既存の`Conv+Slice` nodeで`List`→`Go.Slice` copyを表し、外側はwave103 lane C1と同じnon-conversion `Ascribe`でraw→named conversionをlowerへ伝える。lowerは内側を`core.ConvSliceToGo`、外側を`core.ConvNamed`へ落とし、`pkg.S(xs.ToSlice())`をemitする。

## 却下した形

- **explicit `Go.conv`方針を維持する（wave104 A2）**: copyとownershipは明確になるが、imported Go APIが返す`[]T`をnamed collectionへ渡す典型導線で2段のcast noiseが残る。wave104では不採択。
- **copyを禁止しreferenceを共有する**: Go側のmutationがimmutable `List`へ届き、spec 8.5のboundary copy disciplineを崩す。
- **reverse chainも同時に入れる**: copyで安全に実装できる可能性はあるが、wave104 lane A1の観測需要は`List`→named collection方向に限定されている。対象を広げるとnamed collectionのownershipとdocumentation surfaceが同時に増えるため、今回は入れない。
- **container covarianceや数値変換を入れる**: element-wise copyとwidth conversionがimplicit conversionへ混入し、Go assignabilityを超える。named collection conversionの既存境界と同じく認めない。
