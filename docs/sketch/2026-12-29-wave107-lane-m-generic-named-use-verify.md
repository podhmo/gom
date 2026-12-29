# wave107 lane M verification — instantiated generic named Go type / generic method use side

- 日付: 2026-12-29
- lane: [wave107 prompts](2026-12-16-wave107-prompts.md) M
- 対象: instantiated generic named Go typeとgeneric methodのuse sideをdecision/prototypeする

## red-first

実装前、`TestModuleInteropGenericNamedTypes`のconstructor fixtureは`model.Signal`を含むsignatureがE0501で隠れて失敗した。代表messageは`generic named type Signal is not supported yet`であり、constructor resultだけでなくfield/callback/constraint内の`*Signal[string]`も同じ境界で落ちた。

generic alias fixtureでは、実装前は`ui.Signal` alias自体がgeneric typeとしてhiddenだった。aliasを通した後も、target側methodが`*internal/reactive.Signal[T]`を返す`OwnedWrite`はpublic alias typeとのidentity mismatchで失敗した。

result-only type parameterを持つ`Default[V]` fixtureは、method callへtype argumentを出力する実装前は生成Goが`e.Default()`のままで失敗した。Goはresult-only type parameterを代入先から推論しない。

unmappable type argumentの診断fixtureは、改善前はmethodが存在しないかのような二次診断で失敗した。

```text
want E0501 containing method set; got E0401:
Ptr example.test/dependency/model.Signal[X] has no field or method `Get`
```

## fixture

`internal/goimport/session_test.go`のmodule fixtureに、mygoの`Signal[T]` / `Element.Label[V StringValue]`を小さく写した形を追加した。

- `Signal[T]` / `NewSignal[T comparable]` / `Get` / `Set`
- 別instantiation（`String`と`Int`）のidentity確認
- `Holder[T]` fieldと`CallWithSignal` callbackをまたぐ同一instantiation
- `StringValue` constraint内の`*Signal[string]`を持つgeneric method `Element.Label`
- constrained constructor rejection用の`OrderedSignal[T comparable]`
- declared-order substitution確認用の2 parameter `GPair[A, B]`（`testdata/goiface`側）
- `ui.Signal[T] = internal/reactive.Signal[T]`のgeneric alias re-exportと、target spellingを返す`OwnedWrite`

`testdata/goiface/genericnamed.go`にはspec/golden共有用として同じ形を`GSignal`名で追加した。既存fixtureの`Signal`関数との衝突を避けるための命名である。

## 採択した lane 内 decision

[instantiated generic named Go typeとgeneric methodのuse side](../decisions/2026-12-29-go-generic-named-use.md)を採用した。

- instantiated generic named typeはtype argument込みのopaque nominal identityを持つ
- 型構文はexact arityで、省略・過剰はE0401
- direct type constructorは全type parameterが`any` constraintのものだけ公開し、constrained constructorはE0501
- compiled Go signatureやmethod set内のinstantiationはproducer側で検査済みなのでorigin constraintに関係なくimportする
- method/field lookupは`types.Instantiate` + `types.NewMethodSet`でinstantiation後のmember typeを使う
- generic methodはgeneric functionと同じdeclared-order inferenceとE0508 constraint validationを受ける
- type argumentをGo boundaryへ再構成できないreceiverのmethod lookupは、E0401 `has no field or method`ではなく`method set is unavailable`のE0501
- generic alias re-exportはpublic alias spellingを生成へ使う

## fixture / test evidence

- `internal/goimport/session_test.go` `TestModuleInteropGenericNamedTypes`: constructor、explicit annotation、field、callback、generic methodをまたぐidentityを固定し、生成Goを実際に`go test`する
- 同 `TestModuleInteropGenericAliasReexport`: `internal/reactive.Signal`へのgeneric aliasを`ui.Signal` spellingで生成し、constructor/annotation/method result/constraint methodのidentityを固定する
- 同 `TestModuleInteropGenericDiagnostics`: union constraint違反E0508、missing/extra type argument E0401、constrained constructor E0501、unmappable type argument method E0501を固定する
- `internal/goimport/boundary_test.go` `TestInstantiatedNamedTypeInterfaceAssignability`: instantiated generic named typeのinterface assignabilityをgo/types oracleで判定し、unmappable type argumentはundecidedに留めることを固定する
- `testdata/spec/ok_go_generic_named_types.gom`: 公開規則のpositive fixture
- `testdata/spec/E0508_go_generic_method_union.gom`: generic methodのunion constraint違反
- `testdata/spec/E0401_go_generic_type_arity.gom`: type constructorのarity不足/過剰
- `testdata/spec/E0401_go_generic_type_identity.gom`: `GSignal Int`と`GSignal String`のnominal identity区別
- `testdata/spec/E0501_go_generic_type_use.gom`: constrained constructorとunmappable type argument methodの非公開診断
- `testdata/golden/go_generics.*`: generated Goが`goiface.NewGSignal[string]`、`*goiface.GSignal[string]`、明示instantiation付きgeneric method callを出力することを固定する

## 検証

```sh
go test ./internal/goimport -run 'TestModuleInteropGeneric(NamedTypes|AliasReexport|Diagnostics)' -count=1
go test ./internal/goimport -run TestInstantiatedNamedTypeInterfaceAssignability -count=1
go test ./internal/build -run 'TestSpec/(ok_go_generic_named_types|E0508_go_generic_method_union|E0401_go_generic_type_arity|E0401_go_generic_type_identity|E0501_go_generic_type_use)' -count=1
go test ./internal/build -run 'TestGolden/go_generics' -count=1
go generate ./internal/diag
go generate ./internal/tool/decisionsdoc
gofmt -l .
go vet ./...
go test ./...
```

いずれも通った。

## 同期した文書

- spec §8.1: generic methodとconstraint term内instantiated generic named typeを追加
- spec §8.3: instantiated generic named typeのopaque nominal写像、exact arity、constructor公開条件、method lookup制限、alias spellingを追加
- spec §8.5: generic methodとinstantiated type identityのconstraint検査を追加
- E0501/E0506/E0508 explanationとgenerated `docs/error-codes.md`を同期
- [decision](../decisions/2026-12-29-go-generic-named-use.md)を追加
- open questionの該当項目をarchiveへ移す

## 残件・scope外

- constrained generic type constructorをGom型構文で直接適用する場合のconstraint validation channelはない。現行はE0501で隠す
- Gom宣言型やrigid type variableだけをtype argumentに持つreceiverでは、go/types boundary再構成ができずmethod lookupはE0501になる
- 複数public generic aliasの正規spellingは最初に見たalias。per-use spelling preservation、alias宣言順の一般解、target package先import後の遡及正規化は入れない
- Gom側のgeneric宣言一般、generic type inference再設計、generic typeのconstruction/emissionは対象外
- underlying struct/collection操作やcomposite literalによるconstructionは対象外
- distributed guide / agent guideの利用者向け反映はwave107 closeoutのguide同期で扱う
