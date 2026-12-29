# type parameterを含むunion constraintの限定評価

- 状態: 採用（wave108 lane A prototype、[検証](../sketch/2026-12-29-wave108-lane-a-typeparam-union-verify.md)）
- 日付: 2026-12-29

## 文脈

mygo `ui.For`は次の形を持つ。

```go
type ListValue[T any] interface {
    []T | func() []T | *Signal[[]T] | *Memo[[]T] | *Async[[]T]
}
func For[T any, K comparable, V ListValue[T]](items V, key func(T) K, row func(item T))
```

`V`のconstraint内unionへ別のtype parameter `T`が混ざるため、従来のgomは`ui.For`自体をE0506で非公開にしていた。利用者はGo側で`T`や`V`をconcrete instantiateしたbridgeを書く必要があった。

一方でGoのtype set評価全般をcompilerへ入れると、method set、交叉、近似項、interface埋め込み、constraint inferenceの境界を部分的に再実装し始め、受理/拒否がgo/typesとずれやすい。必要なのは`ui.For`に代表されるslice/callback/reactive holder形であり、general union evaluatorではない。

## 決定

type parameterを含むunion constraintは、次の両方を満たす場合だけ公開する。

- type parameterを含むtermがすべてexact termである
- type parameterの出現位置が、slice、pointer、non-variadicかつnon-genericなfunc signature、instantiated named type、generic aliasのtype argumentの組み合わせに収まる

代表的には`[]T`、`func() []T`、`*pkg.Signal[[]T]`を受理する。近似項（`~[]T`）、map/chan/array/struct/interface内のtype parameter、variadic/generic func、自己参照、交叉、method setは従来どおりE0506で非公開にする。type set評価全般は実装しない。

constraint検査はcall-site inferenceでtype argumentが確定した後に行う。constraint内のtype parameterへ呼び出し側のargumentをdeclared-order indexで代入し、termごとのmembershipを検査する。go/typesで再構成できる引数は、出力Go型identityで判定する。type argumentはidentity positionなので、Gom `List`はunderlyingのsliceではなくnamed `list.List`として扱い、匿名`[]T` termへ適合させない。

Gom宣言型を含む引数は、loaderが生成package内のGo型名をgo/types identityとして再構成できない。この場合に限り、constraint termを同じtype argumentでGom型空間へ写し、同一Gom型のときだけ適合とみなす。同一Gom型は同じ生成Go型へ出力されるためsoundである。逆に、表現が等しいだけの別spelling（`Ptr`/`Ref`、幅 spelling、alias/targetの別経路など）は、このfallbackでは適合しない。go/typesで再構成できる場合は従来どおり出力Go型基準で判定する。

generic aliasを含むtermはwave107 lane Mと同じくpublic alias spellingを保持する。`ui.Signal[T] = internal/reactive.Signal[T]`のような形では、generated consumerがimportできないinternal targetではなくpublic alias名を出力する。

## 理由

`ui.For`では`T`がkey/row callbackから確定し、`V`はitems引数から確定する。つまりconstraintそのものからtype inferenceを行わなくても、call-site inference後のvalidationだけで典型的な使用を検査できる。確定後のtype argumentをtermへ代入するだけなら、Goのconstraint type inferenceやtype set演算全般を実装せずに済む。

exact termへ限定するのは、approx term（`~[]T`）を認めるとnamed sliceのunderlying一致が生まれ、`List`のbackingをGo calleeへ共有するかどうかというownership問題を再び開くためである。map/chan/struct/interfaceを外したのも同じで、必要なconsumer shapeへ実装を閉じ、部分実装の受理境界を説明可能にするためである。

Gom宣言型を含む場合のGom identity fallbackはfalse negativeになり得るが、同一Gom型は同じ生成Go型なのでfalse positiveにはならない。consumerの典型形（同じpackage内で作ったitem型をslice/callback/signal経由で渡す形）を通しつつ、曖昧な表現等価を勝手に広げない。

bridgeを正としなかったのは、`ui.For`のような高頻度APIごとにconcrete bridgeを書くと、item型やkey型ごとにboilerplateが増え、wave107 lane Mで開いたreactive state use sideの価値が途中で止まるためである。限定評価は小さいfixtureと実際のmygo `ui.For`で検証できた。

## 適用範囲

このdecisionは`import go`したgeneric関数/methodのconstraint validationにだけ適用する。Gom側のgeneric宣言、Go type inference一般、type set演算、constraint付きgeneric type constructorの直接適用、boundary mutation contractには適用しない。

既知の制限は次のとおりである。

- 近似項へtype parameterを含むunion、map/chan/array/struct/interface内のtype parameter、variadic/generic func、自己参照、交叉はE0506のまま
- Gom宣言型を含む引数のfallbackはGom型identity一致だけを認める。表現が等しい別spellingは、go/typesで再構成できる場合を除いて不適合になり得る
- constraint内type parameterがcall-site inferenceで解けない場合は、既存どおりE0407を優先し、constraint判定は行わない
- `List`はtype argument位置でnamed `list.List`なので、匿名`[]T` exact termへ適合しない。`Go.Slice`またはcallback/signal形を使う
