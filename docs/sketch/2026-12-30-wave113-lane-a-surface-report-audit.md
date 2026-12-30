# wave113 lane A audit — Go API inventory / surface report

- 日付: 2026-12-30
- lane: [wave113 prompts](2026-12-30-wave113-prompts.md) A
- 対象: `go doc -all`相当の generated Go 公開面を、compiler の emit inventory 拡張から出すか、generated Go の再解析で出すか。receiver type、package-level function、`.gomi` method set、generated Go method の matrix を review 可能にする最小形を決める
- 形態: audit-only。implementation/spec/guideは変更しない

## 結論

一次情報は **compiler 側の structured emit inventory** に置くのがよい。generated Go の再解析だけでは、今回必要な `.gomi` visibility と method oracle を再構成できない。逆に現行の `gom dump -phase=emit` も、そのまま拡張して済む状態ではない。これは package-scope 名の衝突検出 ledger であり、surface inventory としては粒度も分類も足りない。

最小形は `go doc` の模倣ではなく、次の正規化された matrix である。

1. type row: Gom 名、`.gomi` visibility（public transparent / abstract / alias / hidden）、generated Go 型名と exportedness、representation（record / sum / alias / one-field defined type）
2. record/variant row: field または positional payload の Go 露出。multi-field record の field は exported、1-field record は defined type conversion、variant payloadは `V<N>` として別 semantics を持つ
3. package-level member row: Gom 名、`.gomi` visibility、generated Go package-level function/var/type名と exportedness、origin（compiler-generated / extern backing / handwritten additive）
4. method row: receiver type の visibility、`@method` implementation の Gom 名、`.gomi` package-function visibility、method oracle state（absent / positive / role-method）、generated Go package-level function、generated Go receiver method、receiver/value-pointer shape
5. generated-internal row: sum sealing method、show registration helper、equality helperなど。public API ではないが physical surface には出るため、noise として捨てず `role=internal` で分類する

canonical output は deterministic JSON とし、review用の table renderingはその投影にする。`go doc -all`は exported-only、`go doc -all -u`は unexported を含む一方で generated-internal noise も出る。text output だけを正にすると diff review と機械処理の両方が弱い。

## 現行 inventory の観測

`gom dump -phase=emit` を current main の compiler で確認した。対象は gom-usecases/goparser の `ast` package である。

```text
cd gom-usecases/goparser/ast
gom dump -phase=emit positions.gom
```

結果の row 数は次のとおりだった。parse probeはpackage APIに入らない`*_test.go`を除外し、production `.go`だけを見た。

| 分類 | emit ledger | generated Go parse probe |
| --- | ---: | ---: |
| type declaration | 72 type + 68 variant = 140 | 140 |
| `@method` implementationに対応するreceiver method | 0 | 123（全てexported） |
| sum sealing method | 6 marker row | 68（全てunexported） |
| package-level function | 286 func | 354（generated 348 + handwritten 6） |
| record/variant field | 0 | 293 field slots |

この差は、単に「method/fieldを列へ足せばよい」ではないことを示している。

- `@method` implementationはpackage-level function rowだけが出る。forwarding Go method自体は ledger にない
- sum sealing methodはpackage-scope identifierではないのに `marker` として flat row に混ざる。しかも物理的にはvariant structごとのmethodなので、6 rowと68 methodが対応しない
- `gomShowInit_<Type>` のような generated-internal functionは generated Go には71個あるが ledger にない。これらはpublic contractではないが、surface noiseとして分類できなければ `go doc -u` と同じ問題を抱える
- fieldは完全にない。multi-field recordでは常にexported fieldになり、これはgenerated Go surfaceの主要な差分である

したがって、既存 `EmitNames` は collision diagnostic の入力としては生かしつつ、surface report用には別の structured inventoryを設けるべきである。`kind` の文字列へ `method` / `field` を足すだけでは、receiver typeや`.gomi` oracleとの対応が表せない。

## 実例matrixの観測

### selfish/internal

selfishは小さく、1画面で読める実アプリケーション入力としてよい。generated Go parse probeでは次を確認した。

- 9 type declarations（5 exported）、27 field slots
- 40 package-level functions（9 exported）
- 4 generated methods（すべてexported）

代表matrix:

| implementation | receiver type | `.gomi` fn visibility | `.gomi` method oracle | generated package fn | generated Go method |
| --- | --- | --- | --- | --- | --- |
| `ClientType.marshal_text` | public transparent | positive | positive | `MarshalText` exported | `ClientType.MarshalText` exported |
| `ClientType.unmarshal_text` | public transparent | positive | positive | `UnmarshalText` exported | `(*ClientType).UnmarshalText` exported |
| `ClientType.validate` | public transparent | positive | positive | `Validate` exported | `ClientType.Validate` exported |
| `FakeTransport.round_trip` | hidden | legacy private claim / hidden | absent | `roundTrip` unexported | `(*fakeTransport).RoundTrip` exported |

`fakeTransport.RoundTrip`は重要である。receiver typeはunexportedでも、`http.RoundTripper`のようなexported interfaceへ適合させるため exported methodが必要な例である。したがって「hidden receiver + exported method」を blanket error/warningにはできない。matrixで意図をreviewする必要がある。

`go doc -all ./internal`はexported packageだけを見せ、`fakeTransport.RoundTrip`を落とす。`go doc -all -u ./internal`はこれを見せるが、`gomShowInit_*`やblank var initializerまで並ぶ。どちらもそのままではreview artifactにならない。

### gom-usecases/goparser/ast

goparserは大規模なstress入力としてよい。123個の`@method` implementationがあり、generated Goでは123個すべてがexported method wrapperとして出る。一方`.gomi`では121個がlegacy private claim、2個だけがpositive declarationだった。

| implementation群 | receiver type | `.gomi` fn visibility | `.gomi` method oracle | generated package fn | generated Go method |
| --- | --- | --- | --- | --- | --- |
| `Ident.ident_pos`など121個 | public transparentが中心 | legacy private claim / hidden | absent | lowercase unexportedが中心 | `Pos` / `End`などexported |
| `AstScope.scope_lookup` / `scope_insert` | public transparent | positive | positive | `ScopeLookup` / `ScopeInsert` exported | `Lookup` / `Insert` exported |

これは Go API compatibility を意図した surface の例である。`Pos` / `End` はgo/ast-likeなexported methodとして物理公開する必要があるが、Gom package-level functionまでは公開したくない。role-methodはこのうち method oracleだけを残す表現を可能にしたが、generated Go physical methodは変えない。したがってgoparserは「exported methodだから事故」とは言えない、大きな反例入力になる。

### repo内fixture

既存fixtureだけではmatrix全体を覆えない。

- `testdata/golden/type_visibility`: type/variant visibility、abstract sum、hidden sumは読める。methodがない
- `examples/module-layout/textkit`: abstract record、extern backing、handwritten `normalize`のorigin分離に使える。methodがない
- `testdata/spec/rolemethodpkg`: role-methodのoracle semanticsはあるが、`.gomi`だけのhelper packageで、generated implementationを持たない。physical surfaceの主入力にはできない

したがって regression fixtureは新しい小さい合成matrixが必要である。1 packageに少なくとも次を入れる。

1. public transparent receiver + positive `@method`
2. public transparent receiver + role-method
3. hidden receiver + positive/hidden `@method`
4. exported typeのhelper method候補（現行はexported emitになること）
5. transparent/abstract/hidden sumとvariant payload
6. multi-field recordと1-field record
7. `@extern` backing

実アプリケーション validation は selfish/internal を「人が読める差分」、goparser/ast を「noiseとscale」に使うのがよい。repo fixtureは意味の固定、selfishはreview UX、goparserはmatrix分類の負荷試験という役割分担である。

## emit inventory拡張とgenerated Go再解析の比較

| 観点 | compiler inventory拡張 | generated Go再解析 |
| --- | --- | --- |
| `.gomi` visibility / role-method oracle | compile pipelineにある情報へ接続できる | generated Goには残らないので単独では不可能 |
| method/fieldの物理surface | codegenが作る直前のowner情報へ接続できる | 正確に取れる |
| Gom declarationとの対応 | symbol/Core/type情報があり確実 | `//line`と命名規則からの推測が要る |
| handwritten shim/facade | compiler-ownedではないので extra rowとしては見えない | 検出できる |
| generated-internal noise | compilerがroleを知っている | naming heuristicが要る |
| Go compiler後の実surface検証 | emission意図のreportに留まる | integration oracleとして強い |
| 実装cost | structured modelの設計が要る。中 | parserだけなら小さいが、semantic joinを足すと結局compiler情報が要る |

結論として、canonical matrixはcompiler inventory拡張から出す。generated Go再解析は一次情報ではなく、次の2用途に限定するのがよい。

1. inventoryが物理outputと一致するかのintegration oracle
2. handwritten additive symbol（shim/facade）を `origin=handwritten` として検出する補助

最初の実装でも handwritten additive を完全な型情報へjoinする必要はない。canonical matrixはcompiler-owned surfaceに絞り、handwritten fileの有無とexported additive名だけ別sectionで警告的に出せばよい。`@extern` backingはGom declarationが契約を持つためcompiler-owned rowとして扱う。

## 最小schemaの形

詳細なschema確定はimplementation laneに送るが、少なくとも次の情報を失わない形が必要である。

```json
{
  "kind": "method_impl",
  "gom": "round_trip",
  "receiver": {
    "gom": "FakeTransport",
    "go": "fakeTransport",
    "exported": false,
    "gomi": "hidden"
  },
  "gomi": {
    "function": "hidden",
    "method_contract": "absent"
  },
  "go": {
    "package_function": { "name": "roundTrip", "exported": false },
    "method": { "name": "RoundTrip", "exported": true, "receiver": "*fakeTransport" }
  }
}
```

重要なのは、`@method` implementationを1行で見つつ、package-level functionとreceiver methodの2 facetを別exportednessで持つことである。role-methodでは `gomi.function=hidden`、`gomi.method_contract=role-method`になる。positive methodでは `function=positive` かつ `method_contract=positive`である。lowercase emitが将来入った場合は `go.method.exported=false`が現れる。

type側も同名のtype rowへmethodをぶら下げるだけでは足りない。methodはreceiver typeとは別に、同名package-level functionのvisibilityを持つためである。

## lane Bへの入力

lowercase / unexported method emitのdecisionへは次のevidenceを渡す。

1. `@method`のlowercase禁止は、cross-package interface実装の不足というより、Goのpackage identityを反映した制約である。外部packageのunexported methodはGoでも実装できない
2. same-package handwritten Go interfaceへの適合需要は存在しうるが、generated Gom implementationとhandwritten interfaceを同じGo packageへ混ぜる場合に限定される
3. `fakeTransport.RoundTrip`のように、hidden receiverでもexported methodが必要な public interface実装がある。hidden receiverだからlowercaseにする規則は誤りである
4. goparserの`Pos`/`End`のように、`.gomi`のpackage-level function visibilityを隠しつつ、generated Go methodはexportedのままにしたい需要がある。lowercase emitはこの需要の解ではない
5. exported typeのhelper methodをGo APIから外す需要は独立にある。ただし現行でも処理本体をprivate package-level functionへ置けば隠蔽自体はできる。feature化の価値は隠蔽ではなく、private手続きをmethod構文/receiverベースの読み味で書けるかに収斂する
6. decisionに必要なのは「lowercase verbatim emitを許すか」と「external interfaceのunexported methodを同名local methodと誤照合しないpackage identity処理」を分けることである

## scope外・後送り

このlaneでは次を扱わない。

- implementation、CLI追加、schema確定
- visibilityやmethod oracleの規範変更
- reverse-reference / impact analysis
- API diff gate
- generated Go physical surfaceの強い隠蔽
- lowercase/unexported method emitそのもののdecision（wave113 lane B）
- method call syntaxやcross-package Gom call surface

## 残件の登録提案

closeoutでは、lane Aの結果を次の実作業候補として登録できる。

- compiler-owned structured surface inventoryのprototype。canonical JSON、type/member/method/internal row分類、 synthetic matrix fixture
- generated Go reparseによるinventory integration oracle。handwritten additiveの検出は最小形に含めるか implementation laneで決める

これらはwave113 lane Aでは実装しない。lane Bは上記matrix evidenceを前提に、lowercase verbatim emitの要否だけをdecisionする。
