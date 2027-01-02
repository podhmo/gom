# wave128 lane C interface satisfaction lossのimpact分類audit

- 日付: 2027-01-02
- lane: wave128 lane C
- 入力: [wave128 prompts](2027-01-02-wave128-prompts.md)、[wave125 lane C検証](2027-01-02-wave125-lane-c-impact-analysis-verify.md)、[selfish#52](https://github.com/podhmo/selfish/pull/52)、selfish `docs/ja/gom-migration.md`
- 状態: audit完了。implementationはしない

## 結論

**現行E0401 structured dataだけでは、interface satisfaction lossを高確度分類できない。** さらに現行classifierは、value receiverの`MarshalText`型のdirect caseを`representation-use / medium`へ誤分類する。pointer receiverの`UnmarshalText`型は`Ptr example.com/m/lib.ClientType`になるため`unclassified`へ残る。

高確度化の最小案は、**E0401へGo interface境界であること、canonicalなinterface / implementation identity、visible method contract上の失敗methodをstructured dataとして足す**ことである。E0501やE0307へdataを足しても今回の主症例は分類できない。runtime behaviorやhidden physical methodの有無まで保証する話ではなく、consumer typecheckerが見る`.gomi` visible contractの破壊分類である。

推奨する実装順は次である。

1. E0401へinterface conformance失敗のstructured dataを足すcompiler lane
2. impactauditで`interface-satisfaction-loss / high`を`representation-use`より先に判定するlane

2だけを表示文字列の再解析で先行実装するのは避ける。`expected` / `actual`は人間向けtype displayであり、constraint文字列、alias emission spelling、nested type、meta表示を含むためである。

## selfish#52型の再現

selfish側の記録では、`UnmarshalText` / `MarshalText`をprivate claim側へ移すと、generated Go methodは残ってもimporter側の型検査でinterface satisfactionを失い、`flags.gom`がE0401になったとある。これは`.gomi`がGo生成物のvisibility listではなくpackage境界の型情報だからである。

controlled fixtureとして、target `.gomi`を次の形にした。

```gom
package lib

type ClientType = { client_type: String }

let client_type_github: ClientType

@method(UnmarshalText)
fn (v: Ptr ClientType) unmarshal_text (data: List Byte) -> Result Unit GoError

@method(MarshalText)
fn (value: ClientType) marshal_text () -> Result (List Byte) GoError
```

consumerはselfish `flags.gom`と同じく`pflag.TextVar`境界を使う。

```gom
package main

import go flag "github.com/spf13/pflag"
import tk "example.com/m/lib"

fn main () -> Unit = {
  let client_type: Ptr tk.ClientType = Ptr.make tk.client_type_github
  let fs = flag.NewFlagSet ("x", flag.ExitOnError)
  fs.TextVar (client_type, "client", tk.client_type_github, "help")
  ()
}
```

baselineはtypecheck passes。両method declarationを除いたhypotheticalでは、次の2件だけが新規findingになった。

```json
{
  "code": "E0401",
  "message": "type mismatch: expected encoding.TextUnmarshaler, got Ptr example.com/m/lib.ClientType",
  "data": {
    "actual": "Ptr example.com/m/lib.ClientType",
    "expected": "encoding.TextUnmarshaler"
  },
  "classification": "unclassified",
  "confidence": "unknown"
}
```

```json
{
  "code": "E0401",
  "message": "type mismatch: expected encoding.TextMarshaler, got example.com/m/lib.ClientType",
  "data": {
    "actual": "example.com/m/lib.ClientType",
    "expected": "encoding.TextMarshaler"
  },
  "classification": "representation-use",
  "confidence": "medium"
}
```

`pflag.TextVar`のようなhigher-order / library API経由でも、interface conversionは引数ごとに行われるため、E0401のdata shapeはdirect ascriptionと同じだった。変わるのはspanだけで、分類に必要な情報は増えない。

wave128 lane Bのbatch modeでも同じ結果を確認した。

| candidate | status | 現在のfinding分類 |
| --- | --- | --- |
| `hide:example.com/m/lib.unmarshal_text` | affected | E0401 `unclassified / unknown` |
| `hide:example.com/m/lib.marshal_text` | affected | E0401 `representation-use / medium`（誤分類） |
| `abstract:example.com/m/lib.ClientType` | unchanged | method contractが残るためimpactなし |

`hide:example.com/m/lib.client_type_github`は別途E0201 `direct-member-use / high`になる。これは正しいが、interface satisfaction lossの証拠ではない。`@method` declarationを隠すとpackage-level function visibilityとmethod contract visibilityの両方が消えるため、同じcandidateから独立したfindingが出うる。

## 現行診断とcompiler oracle

| 診断 | 現行structured data | interface satisfaction lossへの使いやすさ |
| --- | --- | --- |
| E0401 type mismatch | `expected` / `actual`のdisplay string。collection contextやmigration metadataを持つ場合がある | interface境界かどうか、canonical identity、method failureが分からない。direct `MarshalText`はrepresentation-useと区別できず、`Ptr`付き`UnmarshalText`はtarget exact matchにもならない |
| E0501 hidden Go member | `package` / `symbol` / `reason` | Go symbolがGom表現へ載らない診断であり、Gom `@method`を`.gomi`から隠した話ではない。interface method oracleが弱い間接証拠にはなりうるが、positive evidenceにはならない |
| E0307 impossible type-test | structured dataなし。messageにsubject / target displayが入る | imported Gom typeはprivate physical methodがありうるのでtype-test exact oracleではunproven扱いになる。今回の`.gomi` visibility hideでは通常発生しない |

compiler内部の`implementsIface`は、必要なGo interface methodsとGom側method setを既に持っている。失敗理由として少なくとも次を区別できる実装情報がある。

- interface method oracle自体が取れない
- Gom側method setがconcrete / visible contractとして取れない
- required methodがvisible contractにない
- methodはあるがsignatureが合わない
- required methodがunexportedでcross-package conformanceを満たせない
- receiverがvalue / pointerどちらで、Go method set規則上visible methodを使えるか

ただし`implementsIface`はboolだけを返し、E0401にはこの情報を載せていない。したがってcompilerは知っているが、diagnostic consumerへ出ていない状態である。

type-testだけを行うcontrolled consumerでも確認した。`fmt.Stringer` subjectへ`tk.ClientType` armを置き、visibleな`String` methodをhypotheticalから除いても、baseline / mutatedともE0307は出ずimpact summaryは`unchanged`だった。これはimported Gom typeのphysical method setを`.gomi`だけからはexactに証明できないというwave122 lane Dの保守側仕様と一致する。

### alias / generic / higher-orderの扱い

transparent alias経由のconsumerでも、今回のfixtureでは`actual`はcanonicalな`example.com/m/lib.ClientType`へ展開された。alias経由だから必ずtarget type名が出ないわけではない。問題はcanonical identityがstructuredではなくdisplay stringに埋まっていることである。

generic / collection / function typeの内部にtarget type名が出るE0401は、interface satisfaction lossとは限らない。interface conformanceはその値自身がinterfaceへ代入される境界で起きるので、`List target`やfunction typeの入出力にtargetが現れただけでは高確度化しない。

higher-order API経由でも、実際のconversionが引数単位なら今回の`pflag.TextVar`と同じfirst-order boundary dataが出る。function値そのものやcollection conversionのnested mismatchにだけ現れるcaseは残す。

## 高確度化できるcase

E0401へ最小data追加を入れた場合、次は`interface-satisfaction-loss / high`へ分類できる。

| case | 条件 |
| --- | --- |
| value receiver methodの喪失 | `MarshalText`型。actualがtarget typeそのもので、required methodがvisible contractから落ちた |
| pointer receiver methodの喪失 | `UnmarshalText`型。actualが`Ptr target` / `Ref target`で、required methodがvisible contractから落ちた |
| Go library / higher-order API経由 | `pflag.TextVar`型。conversionが引数単位ならdirect caseと同じdataになる |
| transparent alias経由 | compilerがcanonicalなtarget constructor identityを出す限り、alias spellingではなく展開後identityで分類できる |
| 複数method interfaceの一部喪失 | missing visible method名が出れば、どのrequirementが壊れたかをreportできる |
| hand-edited hypotheticalによるsignature変更 | mutation DSLの生成物ではないが、visible methodが残ってsignatureだけ変わった場合はmismatch method dataで分類できる |

いずれも「generated Goにphysical methodが残るか」ではなく、consumerが見る`.gomi` visible contractでinterfaceを満たせるかの分類である。

## unclassifiedへ残すべきcase

次は現行どおり`unclassified`、またはfindingなしとして残す。

- `List target`、`Result target`、function type、record fieldなどcomposite / nested type mismatch。target typeがdisplayへ出てもinterface satisfactionとは限らない
- expected typeがinterfaceでない ordinary mismatch、record abstractionのrepresentation mismatch。`expected=a record type`側の従来分類へ残す
- interface method oracleがunmappable signatureなどで取れないcase。E0501が近くに出てもpositive evidenceにしない
- required unexported methodを持つinterface。cross-package conformanceはそもそも成立しにくく、baseline failureでdiffに出ないことが多い
- `Go.Any`やempty interface相当のbox経路。interface satisfaction failureではない
- double pointerやmethod setがconcreteに取れないactual type。baselineで通らないか、compilerが証明できない
- type-test match。imported Gom typeはprivate physical methodがありうるためexactではなく、`.gomi` visibility hideだけではE0307を出さない。runtime behaviorの推定にも進まない
- implementation側でmethod自体を消すが`.gomi`のvisible contractが変わらない変更。impact prototypeはgenerated Go / runtime behaviorを見ない

## 最小diagnostic data追加案

新しいerror codeは要らない。E0401はgeneric mismatchのまま維持し、Go interface / Gom type conformance failureとcompilerが確定できる場合だけdataを追加する。msgやspecの大きな変更なしに、機械consumerが必要な事実を得られる。

例として`UnmarshalText`喪失のdataは次の形を推奨する。

```json
{
  "expected": "encoding.TextUnmarshaler",
  "actual": "Ptr example.com/m/lib.ClientType",
  "cause": "interface-satisfaction",
  "interface_type": "encoding.TextUnmarshaler",
  "implementation_type": "example.com/m/lib.ClientType",
  "implementation_wrapper": "ptr",
  "interface_failure": "missing-visible-methods",
  "missing_visible_methods": ["UnmarshalText"]
}
```

`MarshalText`喪失では`implementation_wrapper`を省略し、`missing_visible_methods`は`["MarshalText"]`になる。signature mismatchを区別できる場合は次へする。

```json
{
  "cause": "interface-satisfaction",
  "interface_failure": "mismatched-visible-methods",
  "mismatched_visible_methods": ["MarshalText"]
}
```

fieldの意味は次である。

| field | 意味 |
| --- | --- |
| `cause` | `interface-satisfaction`のときだけinterface conformance境界のmismatchであることを示す。他のE0401へは付けない |
| `interface_type` | Go interfaceのcanonical identity。named Go interfaceは`<import path>.<Name>`、universe errorは`error`でよい |
| `implementation_type` | actual側のGom type constructorのcanonical identity。consumerのimport aliasやtransparent alias spellingではなく`<Gom import path>.<Name>` |
| `implementation_wrapper` | `ptr` / `ref`の1段だけを明示する。wrapperなしでは省略する |
| `interface_failure` | `missing-visible-methods` / `mismatched-visible-methods` / `unexported-required-methods`などの失敗種別 |
| `missing_visible_methods` | interfaceが要求するがvisible `.gomi` method contractにないexported method名 |
| `mismatched_visible_methods` | visible contractにはあるがsignatureが合わないmethod名 |

署名detail（required / actual raw signature）はuser-facing診断として有用だが、impact分類の最小構成には要らない。後段で`method_signature_mismatches`のようなnested dataを足せばよい。

### 付けない条件

次では上記dataを付けず、ordinary E0401のままにする。

- `InterfaceMethods` oracleがinterface method setを返せない
- actualがGom constructorまたは`Ptr` / `Ref` 1段のGom constructorとして確定しない
- `Go.Any`やGo-to-Go assignabilityで処理できる
- missing / mismatched visible methodを列挙できない

この条件なら、`cause=interface-satisfaction`の存在自体がcompilerによる確定証拠になる。impact classifierはdisplay stringを再解析せず、次を`representation-use`より先に評価できる。

```text
E0401
  && data.cause == "interface-satisfaction"
  && data.implementation_type == target package + "." + target type
  => interface-satisfaction-loss / high
```

`implementation_wrapper`が`ptr` / `ref`でも同じtarget typeとして扱う。double pointerやnested compositeには`implementation_type`を出さず、unclassifiedへ残す。

## E0501 / E0307への追加は不要か

今回の最小案では追加しない。

E0501は「Go symbolをGom表現へ載せられない」診断であり、visible Gom method contractの喪失ではない。interface method oracle failureをexplicit dataへ落とす価値はあるが、それはimpact分類用のpositive evidenceではなく、unclassified理由の説明で十分である。

E0307はtype-test impossibilityであり、assignment / argument conversionのinterface conformanceとは別 semanticsである。しかもimported Gom typeのmethod setはprivate physical methodがありうるのでexactではなく、`.gomi` visibility hideのimpactを追う道具にならない。将来type-test専用の分析をするなら`subject_interface` / `target_type` / `method_set_confidence`が必要だが、今回のselfish#52型分類には効かない。

## 残る論点

- `interface_type`のgeneric instantiated Go interfaceを、display文字列のまま持つか、path / name / type argsへ分けるか
- signature mismatchのraw Go signatureをuser-facing dataへどこまで出すか。`int` / `Int64`のgom view差はmethod conformance専用表現が必要
- `missing_visible_methods`の命名。physical methodがgenerated Goへ残りうるため、単なる`missing_methods`だとruntime factのように読める
- impact reportで`interface-satisfaction-loss`を`representation-use`より先に判定するmigration順序とschema versionの扱い
- `.gomi` method contractを隠す操作と、implementationからgenerated Go method自体を消す操作を分ける将来mutation model
