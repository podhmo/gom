# wave112 lane A検証 — `Go.funcN` callback inference

- 日付: 2026-12-30
- lane: [wave112 prompts](2026-12-30-wave112-prompts.md) A
- decision: [exact type-parameter union constraintからの限定的なforward inference](../decisions/2026-12-30-go-union-forward-inference.md)
- 入力: [gom#767](https://github.com/podhmo/gom/issues/767)、[gom-usecases#59](https://github.com/podhmo/gom-usecases/pull/59)

## red-first reproduction

`model.ForEach[T, K, V ListValue[T]]`へ`Ptr (model.Signal (Go.Slice String))`を渡し、key/row callbackを注釈なしinline lambdaで書くfixtureを先に追加した。

```gom
fn each_signal_inline (sig: Ptr (model.Signal (Go.Slice String))) -> Unit =
  model.ForEach sig (Go.func1 (fn item -> item)) (Go.func1 (fn item -> ignore item))
```

implementation前の結果:

```text
E0510: `Go.func1` cannot convert the parameter type ?1: its type is not determined yet — add an annotation
E0407: type annotation required: the type argument for `T` could not be determined
```

`V`はitems引数から`*Signal[[]String]`へ確定するが、constraint term `*Signal[[]T]`から`T`へ情報が戻らず、`Go.func1`がraw Go viewを作る時点でparameter typeが開いたままだった。issue #767と同じ境界なので、意図的な制限として残さず最小のforward propagationを実装した。

closeout準備中にgom-usecases実例へ追試したところ、forward inferenceだけでは`Ptr bridge.Item`のkey callback annotationを外せず、診断が次のresult側E0510へ移ることを確認した。

```text
E0510: `Go.func1` cannot convert the result type ?1: its type is not determined yet — add an annotation
```

repo内では`Ptr goiface.GItem`の`item.Name`を読むfixtureで同じredを再現した。parameter自体はforward inferenceで確定するが、通常lambdaのparameterはbody内useが先にbindする規則なので、`Ptr`経由のGo struct field参照がfinalizeまで遅延し、`Go.func1`のconversion validationだけが先に走っていた。これはcallback result propagationの一般拡張ではなく、`Go.funcN` seedの到着時点の問題なので、boundary専用のparameter seedもlane Aの修正へ含めた。

## 採用した修正

exact type-parameter union constraintの限定的なinverse matchを採った。

- `import go`のgeneric calleeについて、引数をcheckするたびにunion constraintを見る
- constraint対象のtype argument（`ui.For`なら`V`）が未解決metaを含まない形まで確定したら、そのconstraintのtermを現在のtype argumentでGom型空間へ写す
- すべてのtermがcallee type parameterを含むexact termで、実際のtype argumentへ一意にstructural matchしたときだけ、term中の未解決type argumentをbindする
- `*Signal[[]T]` vs `*Signal[[]Item]`なら`T = Item`になり、後続の`Go.func1` seedへ伝わる
- concrete term、approximate term、unmapped term、ambiguous match、開いたactual typeでは推論しない
- finalなconstraint membershipは従来どおり`GoSatisfies`でvalidateする。forward inferenceはsibling parameterの期待型を早く作るだけである

実装上はloaderが`GoConstraintTermType`でtermをGom型空間へ写し、checkerが`matchGoUnionTerm`でexact structural matchとbindingを行う。`gomimport` wrapperと`check.Chain`経由でも同じprotocolがforwardされる。

さらに`Go.funcN`では、期待`Go.FuncN`から作ったconversion targetのparameterがconcreteなら、inline lambdaの注釈なしparameterをそのGom viewでseedしてbodyをconversion validation前に型付けする。このseedは`Go.funcN`境界専用であり、通常のexpected function typeではbody内useがparameterを先にbindする規則を維持する。`E0401_go_any_lambda_use`がその境界を固定する。

## fixture

`TestModuleInteropGenerics`へ次を追加した。

- signal itemが`String`で、key/rowともに注釈なしinline lambda
- `Item` recordのslice形で、key lambdaが`item.name`を読む
- `Item` recordのsignal形で、key lambdaが`item.name`を読む

`TestModuleInteropGenericAliasReexport`へ、public alias `ui.Signal`をconstraint termへ使うsignal形のinline lambdaを追加した。aliasはcanonical target identityでmatchしつつ、generated Goのspellingはpublic aliasのままである。

`TestModuleInteropUnionForwardInferenceThroughChain`は、`check.Chain`でsourceがwrapされていても推論が効くことを固定する。real buildと同じ`gomimport` / stdlib wiringは`testdata/spec/ok_go_typeparam_union_forward_inference.gom`が固定する。generated instantiationは`model.ForEach[item, string, *model.Signal[[]item]](`のassertで固定する。spec fixtureには`Ptr goiface.GItem`のsignal形でkey lambdaが`item.Name`を読むcaseも入れ、issue #767のGo struct pointer形状を固定する。

実施:

```text
go test ./internal/goimport -run '^TestModuleInteropGenerics$' -count=1
go test ./internal/goimport -run '^TestModuleInteropGenericAliasReexport$' -count=1
go test ./internal/goimport -run '^TestModuleInteropUnionForwardInferenceThroughChain$' -count=1
go test ./internal/build -run 'TestSpec/ok_go_typeparam_union_forward_inference' -count=1
```

結果: pass。

## consumer validation

gom-usecasesの`mygo` workspaceにあるissue #767の実例へ、local buildした`gom`で追試した。`todo/main.gom`のkey callbackから`(it: Ptr bridge.Item)` annotationを外した状態で次を実行し、annotationなしでcheckが通ることを確認した。

```text
GOTOOLCHAIN=go1.27.3 /tmp/gom-wave112 check -format text todo
```

結果: `success`。

## race / regression verification

race detector付きで関連testを実行した。

```text
go test -race ./internal/goimport -run 'TestModuleInteropGenerics|TestModuleInteropGenericAliasReexport|TestModuleInteropUnionForwardInferenceThroughChain' -count=1
go test -race ./internal/check -count=1
```

結果: pass。

回帰確認:

```text
go test ./internal/check ./internal/goimport -count=1
```

結果: pass。

## 既存negative fixtureへの影響

`E0508_go_typeparam_union`は、`Go.Slice Int`のitemsと`String` callbackを組み合わせて最後のconstraint validationでE0508を見るfixtureだった。forward inference導入後はitemsから`T = Int`が先に確定し、callback適合段階のE0401になる。どちらの判定でもprogramは不適格だが、診断の出る位置は前へ移る。このfixtureは`E0401_go_typeparam_union_forward_conflict`へ改名して新しい期待へ更新し、constraint validation自体のfixtureは既存の`E0508_go_typeparam_union_list`が担う。

## 残る制限・scope外

- forward propagationである。items引数より前に`Go.funcN` callbackを書く並びや、後ろの引数から前のconversionへ戻る推論は対象外で、従来どおりannotationが必要になり得る
- receiver expressionやcallee resultの型確定がmember selection自体へ依存し、deferred member application replayへ回るmethod callでは、引数がmember確定前に暫定checkされる。forward inferenceと`Go.funcN` seedはその暫定checkへ間に合わないので、直接解決できるreceiverへ書き直すかannotationを残す必要がある
- concrete termを1つでも含むunionでは推論しない。type-parameter termとのoverlapを避けるためである
- 近似項、交叉、method set、general constraint type inference、callback result propagationの拡張はscope外
- final validationは残るため、推論できない場合は従来のE0407/E0510、constraint不適合はE0508になる
