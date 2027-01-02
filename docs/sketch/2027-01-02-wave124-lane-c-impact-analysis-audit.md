# wave124 lane C 非公開化・抽象化のimpact analysis audit

- 日付: 2027-01-02
- lane: wave124 lane C
- 入力: [wave124 prompts](2027-01-02-wave124-prompts.md)、[gom#734](https://github.com/podhmo/gom/issues/734)、[absence private調査](ja/2026-12-17-absence-private-sufficiency.md)、[selfish#52](https://github.com/podhmo/selfish/pull/52)
- 状態: audit完了。implementationはしない

## 結論

**workspace限定prototypeは採用価値がある。** ただし初版は「仮の`.gomi`を明示入力し、指定consumerを再型検査する」read-onlyな比較器に絞るべきである。公開候補の自動推薦、全workspace逆依存探索、Go consumer / runtime behaviorまで含む完全な影響保証はscope外にする。

`gom surface diff`や`logical` surfaceはimpact oracleにはならない。公開面に何の差分が出るかは教えてくれるが、consumerのどの式が壊れるかは型検査しないと分からない。特にrecord construction / field access / constructor use / interface satisfactionは、surface rowのpresenceだけでは使用形を判定できない。surface inventoryはmutation候補の列挙やreport metadataには使えるが、再型検査の代替ではない。

技術的には、Gom compilerは独立した`.gomi` importerとin-memory compile入力を既に持つ。一方、`gomimport.Loader`はdependency `.gomi`をdiskから直接読み、overlay hookがない。必要な中核変更はloaderへ「このimport pathではdisk bytesではなくhypothetical bytesを使う」hookを入れることで、whole compiler rewriteではない。`gom check`はpersistent build cacheを使わないので、simulationがcacheを汚染しにくい点も有利である。

## 需要evidence

### selfish#52の手作業

selfish#52「公開APIを必要最小限へ整理する」では、`gom check` / `gom test`はvisibility変更後の整合を検査できたが、次はtoolだけでは判断できなかったと記録されている。

- 公開memberの逆参照がなく、どの`.gom` / testがpackage外から使っているかをgrepと読解で追った
- 「使えるが公開意図がないもの」と「旧Go APIとして意図的に公開していたもの」の区別はtool出力にない
- `MarshalText` / `UnmarshalText`をprivate側へ移すと、generated Go methodは残ってもGom importerのinterface satisfactionが失われ、consumerがE0401になった

impact simulationが直接効くのは1件目と3件目である。2件目の公開意図そのものは機械判定できないが、「壊れるconsumerが観測範囲にない」factを出せれば、人間の判断材料になる。

### positive-only後のsilentさ

positive-only `.gomi`では、hideは宣言を消す操作であり、negative claimが残らない。これはinterfaceを読みやすくする一方、実装詳細を隠したつもりの変更がどこへ効くかをdiffだけでは判断しにくい。`abstract`もbare `type T`へ変わるだけで、consumerのrecord literal / field access / constructor useが壊れるかは別問題である。

### first-party workspace規模

概数として、selfishは`.gom` 19件 / `.gomi` 4件 / package directory 5件、gom-usecasesは`.gom` 17件 / `.gomi` 3件 / package directory 5件である。module-layout exampleも数package規模である。この規模なら、初版はreverse dependency pruningなしにconsumer全体を再型検査しても現実的である。大規模workspaceへは後段で逆依存graphや並列化を足せばよい。

## controlled probe

`examples/module-layout`を`/tmp/impact-probe`へcopyし、textkitのhypothetical `.gomi`を変えてgom-app consumerを`gom check`した。baselineでは`normalize`をpublic、`Slug`をtransparentにし、consumerは両方を直接使う形にした。

### memberをhideした場合

`.gomi`から`fn normalize`を消すと、consumerは次のdirect use errorで失敗した。

```text
error[E0201]: `textkit` has no member `normalize`
  --> main.gom:7:28
```

structured diagnosticには`data.in=textkit`、`data.name=normalize`、`namespace=member`が出る。したがってhideによるdirect missing memberは高確度に分類できる。ただし`data.in`はcanonical import pathではなくconsumer側のimport binding名である。`import tk "example.com/gom-textkit"`へ変えたprobeではmessage / `data.in`とも`tk`になった。report側でfileごとのimport bindingからimport pathを解決しない限り、package名との直接比較でhigh confidenceにしてはいけない。

### record typeをabstractにした場合

`type Slug = { value: String }`を`type Slug`へ変えると、consumerは次で失敗した。

```json
{"code":"E0401","message":"type mismatch: expected a record type, got example.com/gom-textkit.Slug","data":{"actual":"example.com/gom-textkit.Slug","expected":"a record type"}}
{"code":"E0401","message":"example.com/gom-textkit.Slug has no field or method `value`","data":{"member":"value","type":"example.com/gom-textkit.Slug"}}
```

E0401は汎用だが、structured dataのqualified typeがmutation対象と一致する。したがって「target typeのrepresentationへ触れた」factはかなり分類できる。ただしそれがconstructionなのかfield accessなのかは、message / syntax位置を併用する必要がある。

### sum typeをabstractにした場合

`type CaseStyle = | Lower | Upper`をbare `type CaseStyle`へ変えると、constructor useは次の形で失敗した。

```text
error[E0201]: `textkit` has no member `Lower`
```

constructorは独立したpublic declarationではなく、type本体の透明性へ付随する。このためsurface diff上はtype rowのrepresentation / visibility差分でも、consumerではmissing memberとして出る。reportは「constructor use requires transparent sum」としてまとめる必要がある。

### public signatureが残るtypeをhideした場合

`type Slug`宣言を消しつつ`make_slug` / `slug_text`を残すと、consumerへ行く前にhypothetical interface自体が壊れた。

```text
error[E0201]: undefined type `Slug`
  --> textkit.gomi:9:51
error[E0201]: undefined type `Slug`
   --> textkit.gomi:11:21
```

consumer側ではimport failureとしてしか見えないため、impact toolはまずmutated interface単体をcompileし、invalidならconsumer影響と分けて報告しなければならない。これは「typeを完全にhideするなら公開関数のsignature dependencyも一緒にhide / 変更する必要があり、typeを残すならabstract化の影響評価は別のmutationである」という有用な結果であり、失敗入力として潰してはいけない。

## 実現可能性

### 既存の足場

- `.gomi`はimplementationから独立してcompileされ、importerはそのmember tableだけを見る
- `build.Input`はin-memory bytesを受け取る
- consumer packageは`compileInputs`がdirectoryごとにpackage unitとしてcompileできる
- `gom check`はpersistent build cacheを使わない
- diagnosticはJSON Linesでstructured dataを持ち、E0201 / E0401の主要caseは機械分類に使える

### 欠けているもの

- `gomimport.Loader`はdependency `.gomi`を`dirOf`で解決したdisk fileから読む。hypothetical interfaceへ差し替えるoverlay hookがない
- reverse dependency graph / workspace内consumer列挙はない。`gom list -external`はimportable package列挙で、main packageや`.gomi`を持たないconsumerを逆参照できない
- baseline diagnosticとmutation後diagnosticを比較するreport layerがない
- E0401から「なぜabstract化で壊れたか」を人間向けに分類するには、構造化dataだけでは足りないcaseがある。interface satisfaction lossやhigher-order経由ではtarget type名が直接出ない可能性がある

## 推奨する入力surface

初版はmutation DSLを作らず、次の明示入力にするのがよい。

```text
target package: import pathまたはdirectory
hypothetical interface: 編集済みの仮`.gomi` file
consumers: FILE / DIRの明示列、またはprototype後半でscan root
```

仮`.gomi` fileを入力にすると、`--hide pkg.name` / `--abstract pkg.Type`のような`.gomi` rewriteを初版で実装しなくてよい。利用者またはfuture toolingが`gom info`出力をcopyして編集する。positive-only後の宣言は少ないので、小さなlibraryではこれで十分使える。

後段の入力拡張としては次がある。

- `--hide <pkg>.<member>` / `--abstract <pkg>.<Type>`のmutation操作
- `gom surface`のpublic type/member inventoryから全候補を列挙し、1件ずつsimulateするbatch mode
- workspace scanによるconsumer discovery。ただし「調査したscope」を必ずreportへ書く

`gom surface diff` / `logical` surfaceの位置付けは次に留める。

- 使える: mutation候補の列挙、before/afterのpublic surface fact、report metadata
- 使えない: consumer内のどの式が壊れるかの判定。interface satisfactionやrecord constructionの使用形はtypecheckerが必要

## 推奨するreport shape

人間向けtextより先に、deterministic JSONを正にするのがよい。例えば`gom.impact.v1`とする。

```json
{
  "schema": "gom.impact.v1",
  "target": {"package": "example.com/gom-textkit", "interface": "textkit.gomi"},
  "hypothetical": {"path": "/tmp/hypothetical.gomi", "status": "valid"},
  "scope": {"kind": "explicit", "packages": ["example.com/gom-textkit-gom-app"], "external_consumers": "unknown"},
  "summary": {"consumers": 1, "baseline_failed": 0, "affected": 1, "unchanged": 0, "unchecked": 0},
  "findings": [
    {
      "package": "example.com/gom-textkit-gom-app",
      "file": "main.gom",
      "line": 7,
      "col": 28,
      "code": "E0201",
      "classification": "direct-member-use",
      "confidence": "high",
      "message": "`textkit` has no member `normalize`"
    }
  ]
}
```

必要な分類は次である。

| classification | 判定材料 | confidence |
|---|---|---|
| `direct-member-use` | E0201の`data.name`が対象memberで、`data.in`をconsumer fileのimport binding表からtarget import pathへ解決できる | high。alias解決がない実装ではunclassifiedへ落とす |
| `constructor-use` | E0201のmissing nameがabstract化したsumのconstructorで、`data.in`をconsumer fileのimport binding表からtarget import pathへ解決できる | high。target `.gomi`からconstructor集合を引き、alias解決も必要 |
| `representation-use` | E0401の`data.type` / `data.actual`がtarget type | medium。field access / construction / matchの細分はsyntaxを見る |
| `interface-satisfaction-loss` | E0401などでinterface適合失敗。target method / typeのstructured dataが出る場合だけ | medium〜low。初版はunclassifiedへ落としていい |
| `public-signature-dependency` | mutated interface自体のE0201 / E060x。consumer failureではない | high |
| `unclassified-new-diagnostic` | baselineになくmutation後に出た診断 | unknown。影響なしとはみなさない |

重要なのは、baseline compileとmutation compileを両方行い、**新規または悪化したdiagnosticだけ**をfindingにすることである。もともと壊れているconsumerは`baseline_failed`として分ける。mutation後interfaceがinvalidならconsumer compile結果をimpact数へ混ぜない。

`survived`は「safe」ではなく`no new type errors in observed scope`と書く。外部consumer、unscanned build configuration、runtime behaviorを含まないことを常に出す。

## 限界とfalse boundary

- module proxy経由の外部consumerは原理的に未知。workspace内で壊れなくてもbreaking changeでない証明にはならない
- handwritten Go consumerはGom型検査に乗らない。generated Go API、Go interface assertion、reflection、serialization、test-only利用、挙動互換は別tooling / testが必要
- consumer scanをimport clauseの静的解析で行う場合、scan root外とvendor/module cache外はunknown。Gom importは静的だが、どのmodule contextのconsumerを調べたかはreportへ必須
- abstract化のE0401は汎用診断なので、target type名を持たないhigher-order / alias / interface経由では`unclassified`になる。unclassifiedを0扱いしてはいけない
- 個別mutationが通っても、複数mutationを同時に適用すると通るとは限らない。最終candidate集合でもう一度simulationが必要
- build tag付きconsumerやtest-only consumerをどのscan対象に含めるかは入力contractが必要。初版はproduction `.gom`のexplicit consumerだけに絞るのが安全である

## prototype概算

### 第一段（採用推奨、中）

read-onlyな`impact simulate` prototype。

- `gomimport.Config`へ`.gomi` overlay hookを追加する
- target interfaceをhypothetical bytesでcompileし、valid / invalidを分ける
- 明示されたconsumer FILE / DIRをbaselineとhypotheticalの2回、fresh loaderで`gom check`相当にcompileする
- structured diagnostic差分から`gom.impact.v1`を出す。E0201分類ではconsumer fileのimport binding表を使って`data.in`をtarget import pathへ解決する
- module-layoutのcontrolled probeをfixture化する。alias importを含める

costの中心はoverlay hookそのものより、consumer grouping、diagnostic比較、report schema、test fixtureである。`.gomi` rewrite DSLや逆依存graphを入れなければ中規模laneに収まる見込みである。

### 第二段（別lane、中）

- scan rootから`.gom`を集め、target import pathへの直接importと逆依存closureを作る
- mutation操作`hide` / `abstract`を追加する
- `gom surface` inventoryから候補列挙を作る

### 採用しない / かなり後段

- module proxy外部consumerの保証
- handwritten Go / reflection / serialization / runtime behaviorまで含む完全impact report
- `gom surface diff`だけによるimpact推定
- 自動で公開を削るrewrite。reportは候補と根拠に留める

## 残る論点

- command surfaceを`gom api simulate`にするか、より狭いexperimental commandにするか
- hypothetical `.gomi`のdiagnostic pathを実ファイル名と仮ファイル名のどちらで出すか。consumer reportと混同しない必要がある
- reverse dependency scanをgo module graph基準にするか、VCS workspace root基準にするか。multi-module / replace / go.workをどう扱うか
- interface satisfaction lossを高確度分類するために、E0401へstructured dataを足す必要があるか
