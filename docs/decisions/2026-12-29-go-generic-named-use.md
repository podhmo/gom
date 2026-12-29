# instantiated generic named Go typeとgeneric methodのuse side

- 状態: 採用（wave107 lane M prototype、[検証](../sketch/2026-12-29-wave107-lane-m-generic-named-use-verify.md)）
- 日付: 2026-12-29
- Supersedes: [instantiated-go-methodset-oracle](2026-12-01-instantiated-go-methodset-oracle.md) のうち「ジェネリック Go 型自体の公開許容範囲は不変」という前提（oracle の判定規則自体は維持する）

## 文脈

mygoの`ui.NewSignal` / `ui.NewMemo`は`*Signal[T]` / `*Memo[T]`を返し、`Element.Label` / `Element.Placeholder` / `Element.Disabled`は`StringValue` / `BoolValue` constraintを持つgeneric methodである。constraint内にも`*Signal[string]`のようなinstantiated generic named typeが現れる。従来のgomはgeneric named type自体をE0501で隠していたため、reactive stateを受け取るconstructor結果、field、callback、methodのどれもGom側へ書けず、利用者はGo bridgeを挟む必要があった。

一方、instantiated typeを単にopaque化するだけでは、method callやinterface conformanceが使えず、E0501より原因が分かりにくい「methodがない」二次診断へ移るだけである。use sideを広げるなら、型引数をidentityへ含め、method setとconstraint判定をinstantiation単位で扱う必要がある。

## 決定

instantiated generic named Go typeは、型引数をidentityの一部に持つopaque nominal typeとしてimportする。sourceでは`pkg.Name A`のようにexact arityで綴り、`pkg.Name String`と`pkg.Name Int`は別型である。診断・inspectの型表示もGomのtype application syntaxに合わせ、生成Goだけが`pkg.Name[A]` syntaxを使う。型引数の省略や余分な適用はE0401であり、型構文でのimplicit inferenceは行わない。

generic named typeそのものをtype constructorとして直接適用できるのは、全type parameterのconstraintが`any`の場合だけとする。`comparable`やunion constraintを持つconstructorは、型適用位置にconstraint検査の経路がないためE0501で隠す。ただし、compiled Go signatureやmethod setの中に既に現れるinstantiationは、生成元のGo compilerが検査済みなのでorigin constraintに関係なくimportする。

method / field lookupはinstantiated receiverを`go/types`で再構成し、そのmethod setとfield typeを使う。method symbolはinstantiationごとにinternし、constructor result、explicit annotation、field、callback、method parameterをまたぐidentityを保つ。type argumentをGo boundary型として再構成できないreceiverでは、methodが存在しないかのようなE0401へ落とさず、`method set is unavailable`を理由とするE0501を返す。interface conformanceとgeneric constraint判定も同じboundary oracleを使う。

method自身がtype parameterを持つgeneric methodは、generic functionと同じ規則でuse sideを扱う。type argumentはdeclared orderで推論し、constraint適合をE0508で検査し、生成Goのmethod callでも明示instantiationする。Goのtype inferenceはresult-only type parameterを戻り値の代入先から推論しないためである。constraint内のunion termにinstantiated generic named typeがあっても、exact type identityで比較する。methodのreceiverを剥がしてsignatureを再構築するとgo/typesがtype parameterを二重bindしてpanicするため、method selection型はreceiver-freeなparameter/resultをそのまま使う。

generic alias re-exportはpublic alias spellingを保持する。`ui.Signal[T] = internal/reactive.Signal[T]`のようなaliasでは、生成Goがimportできないinternal targetではなく、最初に見たpublic aliasのpackage/nameを出力する。alias identity自体はGoの透過的alias規則に従い、target occurrenceも同じtypeとして扱う。複数のpublic aliasがある場合の正規spellingは最初に見たものとする。

## 理由

型引数をidentityから消すと、`Signal String`と`Signal Int`の混在を検査できない。逆に全type constructorを公開すると、constraint検査のない型適用からinvalid instantiationを作れる。compiled Go artifact内のinstantiationだけを認め、直接constructorは`any` constraintに限れば、mygoのconstructor経由の典型的use sideを通しつつ、type syntaxだけではconstraint違反を作れない。

method setは手でtype parameter置換するとGoのmethod規則やembedded/promoted memberからずれやすい。`types.Instantiate`と`types.NewMethodSet`へ寄せれば、receiver/result substitution、pointer method、generic methodのtype parameterをgo/typesの意味論で再利用できる。method setを再構成できない場合にE0501へ倒すのは、half-supported型を「methodがない」誤診断で隠さないためである。

generic aliasはGoではtargetと同一typeだが、生成コードはinternal packageをimportできない。aliasの公開spellingを保つことで、alias transparencyを壊さずにconsumerがcompileできるGoを出力する。

## 適用範囲

このdecisionはimported Go typeのuse sideだけに適用する。Gom側のgeneric宣言一般、generic type inference再設計、generic typeのconstruction/emissionは対象外である。instantiated generic typeのunderlying struct/collection操作は公開せず、member accessと既存のGo boundary変換だけを使う。

既知の制限は次のとおりである。

- constrained generic type constructorをGom型構文で直接適用することはできない。constructor関数やcompiled signature経由のinstantiationを使う
- Gom宣言型や未解決のrigid type variableだけをtype argumentに持つreceiverでは、go/types boundary再構成ができずmethod lookupはE0501になる
- 複数public generic aliasの正規spellingはimport session内で最初に見たものであり、alias宣言順の一般解やper-use spelling preservationは行わない。target packageをalias packageより先に直接importして既にtarget spellingの値を作った場合の遡及正規化もしない。mygoのinternal target re-export形は対象だが、public targetとpublic aliasの混在一般は残件である
- generic typeのcomposite literalやfield write constructionは対象外

## 却下した形

- **型引数を消して完全opaqueにする**: constructor identityは残っても、`Signal String` / `Signal Int`の混入やconstraint判定を区別できない
- **型構文で省略された型引数を推論する**: Goのinstantiation規則と違い、annotationがsilentに文脈依存になる。exact arityの方が誤りを早期に示せる
- **constrained constructorもすべて公開する**: 型適用位置にconstraint validation channelがなく、invalid Go generationへつながる
- **aliasを常にtarget spellingへ正規化する**: go/types identityとしては正しいが、`internal/reactive`のようなimport不可能なpackageを生成コードへ出す
- **method signatureをreceiverなしsignatureへ再構築する**: generic methodのtype parameter objectを再bindしてgo/typesがpanicする。selection signatureは既にreceiver-freeなのでそのまま使う
