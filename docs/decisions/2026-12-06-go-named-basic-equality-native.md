# Go named basic typeのequalityをnative comparisonへ下ろす

- 状態: 採用（wave99 lane E調査・実装。[検証](../sketch/2026-12-06-wave99-lane-e-named-primitive-equality-verify.md)）
- 日付: 2026-12-06

## Problem

`time.Duration`、`token.Token`、`token.Pos`のようなimported Go named scalarは、`*types.Go` handleではopaque扱いになり、`==`が`rt.Equal`/`reflect.DeepEqual`経由へ落ちていた。gom-usecasesのgoparserではhot pathに347箇所の`rt.Equal`が生成され、real parser benchmarkで無視できないcostになっていた。

## Investigation

underlyingがGoのbasic typeなら、生成表現はinterfaceでもslice/map/funcでもないconcreteなnamed scalar/pointerである。Goのnative `==`は常にcompileでき、意味は`reflect.DeepEqual`と一致する。NaNは両方とも自分自身と不等、nilはbasic underlyingではそもそも表れず（unsafe pointerだけはnilを持つがnative `==`もDeepEqualも同じnil/pointer identity）、static typeが同じnamed typeなのでdynamic typeの問題もない。

一方、named structなど`go/types.Comparable`なだけの型へ広げると、interface fieldのdynamic value次第でnative `==`がpanicし、DeepEqualと分かれる。したがってbasic underlyingへ限定する必要がある。

goparserの`go/parser`実file benchmarkでは、prototype compilerで生成した`rt.Equal` 347箇所がnative comparisonへ置き換わり、`real-go-parser/gom-core`のmedianが12.95ms/opから9.94ms/opへ下がった（約1.30倍、allocation数は変わらず）。

## Decision

loweringのequality recipeでは、`*types.Go` handleについて`GoUnderlyingKind` oracleがbasic kindを返した場合だけ`EqNative`を選ぶ。oracleを持たないbuild、instantiated generic handle、non-basic underlyingのnamed Go typeは従来どおり`EqRuntime`へ落とす。per-type comparatorは生成しない — basic underlyingではnative `==`自体が最小のcomparatorである。

`genVersion`をbumpし、同じsourceでも旧compilerのcached generated artifactを再利用しない。

## Alternatives

- **何もしない**: 不採用。semantic差なしでreal parser benchmarkが改善する。
- **per-type comparatorを生成する**: 不採用。basic underlyingでは結局`x == y`へ到達するだけで、生成関数・呼び出し・登録のcostだけが増える。
- **Go comparableなnamed type全般へ広げる**: 不採用。interface fieldを持つstructではdynamic valueがnon-comparableなときnative `==`がpanicし、`reflect.DeepEqual`のreadingと一致しない。
- **arithmetic/comparison operator loweringも同じlaneで行う**: 不採用。explicit conversion noiseは別のopen questionとして残し、equalityのsemantics/performanceだけを閉じる。

## Consequences

- `token.Token`/`token.Pos`/`time.Duration`のequalityはgenerated Goで直接`x == y`になる
- non-basic/unknown named Go type、`Task`、`Go.Any`は従来どおり`rt.Equal`である
- 言語のequality semanticsは変わらない。evaluator oracleとの一致は`true:false:false`を返すcomparison testで固定する
- imported Go named scalarのoperator/conversion ergonomics（大小比較や算術の`Go.conv` noise）は未決のまま残る
