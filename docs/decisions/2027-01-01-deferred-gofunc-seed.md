# deferred member applicationの`Go.funcN` conversionをreplay時に検査する

- 状態: 採用（wave117 lane A prototype、[検証](../sketch/2027-01-01-wave117-lane-a-deferred-seed-verify.md)）
- 日付: 2027-01-01
- Supersedes: [go-union-forward-inference](2026-12-30-go-union-forward-inference.md) のうち「deferred member application replayでは`Go.funcN` seedが間に合わない」という制限

## Context

deferred member applicationでは、`x.Do (Go.func1 (fn n -> ...))`のreceiver `x`の型が未確定の間、compilerはcalling conventionを決められず引数をprovisionalにcheckする。直接の`Go.funcN` conversionはこの時点で検査されていたため、method signatureが後から確定する形では期待`Go.FuncN`がinline lambdaへ届かず、E0510/E0407になっていた。

同じ式を直接呼び出しへ書き換えると通るため、利用者からは式の組み立て方だけで推論結果が変わって見える。wave112のunion forward inferenceでも、この境界はknown limitationとして残っていた。

## Decision

pending applicationの直接引数、またはGo calling conventionへ展開されるsurface argument tupleの要素にある、exactly one unlabeled inline lambdaを取る直接の`Go.funcN` conversionは、provisional passでは検査しない。typed treeには規約未確定のplaceholderを置き、memberがresolveしてparameter typeが分かったreplay時に、元のsurface conversionをそのparameter typeを期待型としてcheckし直す。

replay時のcheckは通常の`checkExpr`と同じくwant conformanceまで行う。これにより、settled Go method parameterが`func(int64)`ならinline lambdaのparameterは`Int`へseedされ、conversion自体のproduced-vs-expected検査、named func typeとのrepresentation調整、error diagnosticもdirect callと同じ規則へ従う。provisional placeholderはquiet metaだけを持ち、 replayで置き換えられなかった dead branch の診断へ余計なE0407を足さない。

scopeはinline lambda seedの到着時点だけに限る。`Go.funcN`の逆方向propagation、callback result propagation、general constraint inference、tuple内要素のさらに深いnested conversionへのseedは行わない。通常のlambda inference規則（body内useがparameterを先にbindする）は変えない。

## 理由

conversion検査をreplayまで遅らせると、lambda本体を一度だけ、direct callと同じ情報量でcheckできる。provisionalにcheckしたtyped lambdaへ後からparameter typeをunifyする方法では、body内のmember selectionやresult inferenceがすでに弱い情報で進んでおり、wave112で必要だった「conversion validation前にbodyを型付ける」効果を再現できない。

一方でpending application全体の再checkは、`_` / `..e` / label / arity / over-applicationのconvention判定を二重化する。対象を`Go.funcN` conversionだけに絞れば、既存の二相構造を保ちながら利用者に見えるdirect/deferred差だけを除去できる。

## Consequences

- deferred member applicationでも、直接の`Go.funcN` inline lambdaはsettled signatureからparameter typeをseedできる
- conversion mismatchはprovisional passでは出ず、member resolution後のreplayでdirect callと同じdiagnosticとして出る
- member自体がresolveしない場合はmemberのE0401/E0407を正とし、placeholder由来のannotation errorは出さない
- conversionをtuple要素として持つGo callでも、surface argument tupleの展開前要素であれば同じseedを受ける
