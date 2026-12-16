# extern signature viewでのnamed Go collection equivalence

- 状態: 採用（wave106 lane A実装、[検証](../sketch/2026-12-16-wave106-lane-a-extern-named-collection-verify.md)）
- 日付: 2026-12-16
- 関連: [named-collection-implicit-conversion](2026-12-16-named-collection-implicit-conversion.md)、[defined-func-implicit-conversion](2026-12-16-defined-func-implicit-conversion.md)、[gom#703](https://github.com/podhmo/gom/issues/703)

## 文脈

raw `Go.Slice` / `Go.Map` と underlying 全体が一致する named Go collection type は、wave103 lane C1以降、値位置ではimplicit conversionされる。一方 `extern go` のsignature照合はdefined func typeについてだけnamed/raw equivalenceを持ち、collectionについてはraw spellingとの完全一致を要求していた。このため `func MakeRawFloats() []float64` を `Float64s` resultとして公開するexternや、`func TakeFloat64s(Float64s)` のparameterをraw `Go.Slice Float`へ広げるexternがE0509になり、値位置のconversion規則とextern signature viewの規則がずれていた（gom#703）。

externはraw Go contractの正確な写像であると同時に、Gom側から使うcontractを調整する層でもある。defined func typeでは既に「raw funcをmethod-less defined func typeとして公開する」conversionを認めている。collectionも同じくGoの型変換で表現でき、コピーを伴わない。

## 決定

`extern go` のparameter/result照合でも、raw unnamed `Go.Slice T` / `Go.Map K V` と、underlying全体が一致するnamed Go collection type `pkg.S` / `pkg.M` をcompatibleとする。両方向を認める。

- raw Go signatureが`[]T` / `map[K]V`で、extern declarationがnamed collectionを綴る形
- raw Go signatureがnamed collectionで、extern declarationがraw `Go.Slice` / `Go.Map`を綴る形

生成Goではnamed contractへ入る方向に`pkg.S(x)` / `pkg.M(x)`をemitする。named collection値をraw Go parameterへ渡す方向はGoのassignabilityで足りる。どちらもcollectionのコピーではなくGoの型変換なので、backingは共有される。extern signature viewが所有権やcopy境界を新しく作ることはない。

method-bearing named collectionも対象とする。ordinary value positionのnamed collection conversionと同じく、`sort.Float64Slice`や`net/http.Header`のようなmethod-bearing collectionが主たる利用例であり、externだけmethod-lessへ限定すると今回のgapの主用途を残すためである。

## 境界

1. 要素・key・valueはinvariantに照合する。container covariance、数値幅変換、`Int`/`Int64`のようなtop-level boundary spellingの緩和をcollection要素へ持ち込まない。
2. 型constructorの内側へは広げない。`Go.Slice (Go.Slice T)`と`Go.Slice pkg.S`は別型である。
3. generic named collection typeは対象外とする。ordinary value positionのconversionと同じ境界である。
4. `List`とのcopy conversionをchainしない。raw `[]T`を`List T`として宣言する既存のextern規則は残るが、named collection raw signatureに対して`List`を綴ったり、named collection declarationを`List` raw signatureへ適合させたりはしない。named/raw collection equivalenceは`Go.Slice`/`Go.Map` spellingとの間だけである。
5. interface型やdefined func typeの規則は変えない。method-bearing defined func typeをimplicitに認めない境界、method-less defined func typeの`Go.FuncN` equivalenceは従来どおりである。

## 実装

`internal/goimport.Loader.viewsCompatible`はnamed func equivalenceに加えて、`CollectionOfNamed` oracleが返すraw spellingとの完全一致をextern declarationとraw Go signatureの両方向へ試す。lowering側の`goConvKindOf`は既にnamed/raw collection pairを`core.ConvNamed`へ落とすため、extern bindingがacceptしたあとのparameter/result conversionは既存経路を使う。

fixtureではmethod-less named slice、method-bearing named sliceのparameter/resultを固定し、generated Goの`pkg.S(x)` conversionと、raw slice backingをextern parameterへ渡したときの共有を実行検証する。要素invariant違反は従来どおりE0509である。

## 却下した形

- **externはexact/raw spelling限定と明記する**: externをraw Go contractの写像に留められるが、値位置では通る conversionをsignature viewだけが拒否する状態が残り、gom#703のconsumer ergonomicsを解決しない。
- **method-less collectionだけを対象にする**: defined func typeと同じ境界に見えるが、collectionではmethod-bearing typeがデータ表現と操作の単位であり、`sort.Float64Slice`/`http.Header`という主用途を外す。
- **`List`までchainする**: named/raw conversionはbacking共有のGo型変換だが、`List`↔`Go.Slice`はcopy conversionである。extern照合で両者をchainすると、declarationだけでcopy/ownership意味が変わり、boundaryの説明が複雑になる。
