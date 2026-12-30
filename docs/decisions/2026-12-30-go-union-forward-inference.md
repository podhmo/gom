# exact type-parameter union constraintからの限定的なforward inference

- 状態: 採用（wave112 lane A prototype、[検証](../sketch/2026-12-30-wave112-lane-a-callback-inference-verify.md)）
- 日付: 2026-12-30
- Supersedes: [go-typeparam-union-constraint](2026-12-29-go-typeparam-union-constraint.md) のうち「constraintそのものからtype inferenceを行わない」という前提

## 文脈

wave108 lane Aでは、type parameterを含むunion constraintをexact slice/callback/named shapeへ限定して公開し、constraint validationはcall-site inference後に行うと決めた。その前提では`ui.For`の`T`はkey/row callbackから確定するはずだった。

しかしissue #767のmygo direct generic APIでは、`ui.For`へdirectな`*ui.Signal[[]*bridge.Item]`を渡しつつkey callbackを`Go.func1 (fn it -> it.ID)`と書くとE0510になる。`V`はitems引数から確定するものの、そのconstraint `ListValue[T]`の`*Signal[[]T]` termから`T`へ情報が戻らないため、callback側は未確定の`T`をraw Go viewへ変換できない。consumerから見える情報なので、key callbackだけparameter annotationを要求するのはnoiseである。

## 決定

type parameterを含むexact union constraintについて、次の条件をすべて満たすときだけ、constraint対象のtype argumentから参照先type argumentへのforward inferenceを行う。

- unionのすべてのtermがcalleeのtype parameterを含むexact termである
- constraint対象のtype argumentが、未解決metaを含まない形まで確定している
- termを現在のtype argumentでGom型空間へ写したとき、実際のtype argumentとstructuralに一意にmatchする
- 繰り返し現れるtype parameterの解が矛盾しない

matchしたterm中の未解決type argumentだけをbindする。concrete termを含むunion、approximate term、複数termがmatchする場合、termを写せない場合、実際のtype argumentがまだ開いている場合は推論しない。finalなconstraint membership判定は従来どおり`GoSatisfies`によるvalidationとし、このforward inferenceはsibling parameterの期待型を早く作るだけの推論補助とする。

推論はcall引数をcheckする順に行うforward propagationであり、後ろの引数から前の`Go.funcN` conversionへ戻るgeneral constraint type inferenceやbacktrackingは実装しない。`ui.For`のようにitems引数がcallbackより前にあるAPI形状を対象とする。

forward inferenceが`Go.funcN`の期待型をconcreteにしたとき、そのinline lambdaの注釈なしparameterはconversion targetのGom viewでseedする。これは`Go.funcN`境界専用の規則であり、通常のexpected function typeへは広げない。通常のlambdaではbody内のuseがparameterを先にbindする既存規則を維持する。境界側でseedしないと、`Ptr`経由のGo struct field参照がfinalizeまで遅延し、lambda本体は結果型を持てるのにconversion validationだけが先に走ってE0510になる。

## 理由

`ui.For`の`V ListValue[T]`では、`V`が`*Signal[[]Item]`に確定した時点でexact term `*Signal[[]T]`との一意な対応から`T = Item`が分かる。この推論がないと、`T`を必要とするkey callback自身が先に`T`を確定しなければならず、今回の circularity が生じる。

一方、generalなconstraint type inferenceを実装すると、Goのtype inferenceの順序、overlap、core type、constraint要素の解釈を部分的に再実装し始める。exact termだけを対象にし、全term parameterized・一意match・concrete actualという条件へ閉じれば、issue #767のconsumer noiseを小さい推論規則で除去できる。最終的なmembership validationを残すので、推論補助が保守的に外れた場合は従来どおりE0407/E0510へ戻る。

## 適用範囲

このdecisionは`import go`したgeneric関数、およびmember selectionが呼び出し前に解決するgeneric methodの呼び出し推論にだけ適用する。Go type inference全般、type set演算、approximate term、交叉、method set、後ろの引数から前の引数への逆方向propagation、callback result propagationの拡張には適用しない。

既知の制限は次のとおりである。

- items引数より前に`Go.funcN` callbackを書くなど、forward propagationが間に合わない並びでは従来どおりannotationが必要になり得る
- receiver expressionやcallee resultの型確定がmember selection自体へ依存し、deferred member application replayへ回るmethod callでは、引数がmember確定前に暫定checkされる。このforward inferenceと`Go.funcN` seedはその暫定checkへ間に合わないので、直接解決できるreceiverへ書き直すかannotationを残す必要がある
- concrete termを1つでも含むunionでは推論しない。type-parameter termとのoverlapを避けるためである
- Gom型空間のexact identityでmatchする。validation同様、表現が等しいだけの別spellingは推論根拠にしない
