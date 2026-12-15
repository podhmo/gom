# raw `Go.FuncN` から method-less defined func type への implicit conversion

- 状態: 採用（wave102 lane D1実装、[検証](../sketch/2026-12-16-wave102-lane-d1-defined-func-conv-verify.md)）
- 日付: 2026-12-16
- 関連: [named-func-types](2026-11-21-named-func-types.md)、[gom#668](https://github.com/podhmo/gom/issues/668)

## 文脈

method-less な Go defined func type（`type F func(...)`）は、assignable なシグネチャ位置では underlying の `Go.FuncN` として読む。一方、container 要素や variadic parameter の要素では `[]F` と `[]func(...)` が別の Go 型なので、名前的な型 `pkg.F` を保持する。このため `func(*Client)` を返す factory の結果を `NewClient(opts ...ClientOptionsFunc)` へ渡すと、checker は handle/FuncN equivalence で受理するが、lowering は conversion を作れず、wave101 lane Dでは E0516 で拒否していた。

## 決定

raw `Go.FuncN` 値の expected typeが、その underlying signatureを持つ method-less defined func type `pkg.F` であるとき、implicit conversionを行う。対象は値の置かれる位置であり、少なくとも次を含む。

- variadic parameterの個別要素
- Gom/Go関数の通常引数（generic instantiationで要素型が`pkg.F`に確定した位置を含む）
- 型注釈付きbindingとtop-level `let`
- record field
- return
- `|>` で通常引数へ入る値
- extern signatureが宣言するresult view（raw factory resultをdefined func typeとして公開する場合）

生成Goでは `pkg.F(x)` をemitし、値の静的型を期待されたdefined func typeへそろえる。`named-func-types` decisionの「利用者がcastを書かなくてよい」という関係は変えない。ここで追加するのはcompilerが必要な位置へ挿入する変換であり、新しいsource syntaxではない。

逆向き（method-less defined func typeの値をraw `Go.FuncN` expected typeへ渡す方向）も利用者のcastは不要である。Goのassignabilityだけで値は通るが、raw spellingがexplicitなreturn typeや型注釈のcontractである位置では、compilerが `(func(...))(x)` 形のconversionをemitしてCoreの静的型を合わせる。Go call argumentのようにassignabilityだけで十分な境界では余分なconversionを増やさない。

## 境界

1. 型constructorの内側へは広げない。`Go.Slice (Go.Func1 A R)` と `Go.Slice pkg.F` は別型であり、slice/map/pointer/channel要素やfunc typeの内側の型そのものはinvariantに比較する。implicit conversionが起きるのは、container要素型がexpected typeとして値位置へ降りてきたときである。
2. methodを持つdefined func typeは対象外とする。Goのassignability自体はmethodの有無を見ないが、Gomはmethod-bearing named func typeをmethod surfaceを持つ nominal typeとして公開している。raw func値にmethod setを与える操作は、従来どおり explicitな `Go.conv f : pkg.F` に限定する。
3. interface expected typeへの変換は連鎖しない。raw func値は非空のmethod interfaceをimplementしないのでそのままでは渡せない。method-bearing defined func typeが必要なら先に `Go.conv` し、その値をinterfaceへ渡す。
4. `Go.conv` は残る。method-bearing defined func typeへの変換、およびimplicit conversionに頼らず型を明示したい場合の表面である。

## 実装

checkerはraw `Go.FuncN`とmethod-less named handleの両方向の適合をnon-conversion `Ascribe`として残し、lowerはそのペアを `core.ConvNamed` へ落とす。raw→namedでは `pkg.F(x)`、named→rawでは `(func(...))(x)` をemitする。Go call argumentではconformance wrappingを通らない経路があり得るため、`goConvKindOf`もraw→named directionを `ConvNamed` と判定する。named→raw directionはGo call境界ではassignabilityで足りるためpass-throughのままである。

これによりwave101 lane DのE0516はproduction emitterを失い、retired codeとする。番号は再利用しない。

## 却下した形

- **variadic parameterだけ通す**: #668の再現は解けるが、同じchecker/lowering不整合がannotation、return、generic argumentに残る。
- **型レベルで`Go.FuncN`と`pkg.F`を同一視する**: `[]F`と`[]func()`の型同一性まで崩れ、Go genericsやslice passingが不正になる。
- **method-bearing defined func typeまでimplicitにする**: method surfaceを得る変換が目立たなくなり、`pkg.F`をnominalに保つ既存designと矛盾する。
