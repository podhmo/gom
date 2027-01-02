# wave127 lane C impact mutation / batch simulation audit

- 日付: 2027-01-02
- lane: wave127 lane C
- 入力: [wave127 prompts](2027-01-02-wave127-prompts.md)、[wave124 lane C audit](2027-01-02-wave124-lane-c-impact-analysis-audit.md)、[wave125 lane C検証](2027-01-02-wave125-lane-c-impact-analysis-verify.md)、[wave127 lane B検証](2027-01-02-wave127-lane-b-impact-scan-root-verify.md)
- 状態: audit完了。implementationはしない

## 結論

**mutation操作とbatch modeはprototypeへ進める価値がある。** ただし初版は「baseline `.gomi` ASTを正とした最小rewrite」「1 run = 1 hypothetical」「batchは1候補ずつbaselineへ戻してsimulation」に限定するべきである。手編集hypothetical入力は残し、mutation flagはそれを置き換えるのではなくbaselineからhypothetical bytesを生成する薄い層にする。

推奨する分割は次である。

1. `--hide` / `--abstract`のsingle / combined mutation prototype
2. 同じmutation engineを使うbatch mode prototype

1だけでも価値がある。2は1のrewrite正しさに依存するが、baseline compileを1回へ揃える程度のrefactorで入れられる。逆に、候補の自動選択・同時mutation最適化・surface diffによる判定まで入れるとscopeが膨らむので入れない。

## 現状の足場

wave125 lane Cで、hypothetical `.gomi` overlay、interface validity分離、baseline / mutated consumer compile、diagnostic multiset差分、direct / constructor / representation分類がある。wave127 lane Bで、single module scan root、direct target consumer filtering、target推論が入った。したがって残る操作面の隙間は、利用者がhypothetical `.gomi`を手でcopy/editしなければならない点と、公開候補を1件ずつ試す繰り返しである。

batch modeはcompilerやresolverへ新しい型推論を要求しない。中心は`.gomi`のdecl span rewrite、宣言依存のscan、batch集約reportである。

## mutation DSLの最小grammar decision候補

論理形は次でよい。

```text
mutation      = operation target "." member
operation     = "hide" | "abstract"
target        = canonical Gom import path
member        = identifier
```

CLI decision候補は次である。

```text
impactaudit -target example.com/m/lib -scan-root . \
  -hide example.com/m/lib.normalize

impactaudit -target example.com/m/lib -scan-root . \
  -abstract example.com/m/lib.Slug

impactaudit -target example.com/m/lib -scan-root . -batch
```

- `-hide` / `-abstract`はrepeatable flagにする。同一runで複数指定した場合は、同じhypotheticalへ全て適用した**同時mutation**である
- mutation flagを使うrunでは`-hypothetical`を同時指定できない。初版は常にbaseline `.gomi`から生成し、手編集hypotheticalとの合成はしない
- target prefixは`target + "."`の完全一致で剥がす。import path自身にdotが含まれても、単に最後のdotでsplitしない
- batch modeではtoolが同じspellingのcandidate idを生成する

この形ならDSL parserはほぼvalidationだけで済む。`hide normalize`のようなunqualified shorthandは初版に入れなくてよい。targetがreport上も明確で、batch出力との対応が取りやすい。

## rewrite semantics decision候補

### hide

`hide`はpositive-only `.gomi`の宣言削除である。

- `fn` / `let`: そのdeclarationを削除する
- `type`: そのtype declaration全体を削除する。signature依存を自動で連鎖削除しない
- constructor / record field: positive-only `.gomi`では独立declarationではないのでrejectする。constructorやfieldを消したいimpactはowner typeの`abstract`またはowner typeの`hide`で見る
- 複数nameをbindする`let` declarationから1nameだけ消す操作はrejectする。`gom info`生成物は通常1nameずつだが、handwritten interfaceを曖昧にrewriteしない
- `@method` declarationを消すと、package-level function visibilityとreceiver method contractの両方が消える。package-level functionだけを隠してmethod contractを残すには`//gom:role-method` directiveの追加が必要で、これは`hide`ではない別操作なので初版に入れない

実装上はdeclaration spanだけでなく、attached `@method` attribute、`//gom:role-method`、doc commentをどこまで削除対象に含めるかが主要な慎重点である。自由コメントを消しすぎないことよりも、dangling directiveを残さないことを優先し、canonical generated `.gomi`形状をfirst-class fixtureにする。

### abstract

`abstract`はtransparent sum / recordのbodyを落とし、type名とtype parameterを残すrewriteである。

```gom
type Slug = { value: String }
```

を、概念的には次へ変える。

```gom
type Slug
```

generic typeなら`type Queue a = ...`を`type Queue a`へ変える。signature中の`Slug` / `Queue a`自体は残る。これは重要な境界で、abstract化でinterfaceがinvalidになることを意図しない。consumer側のrecord construction、field access、constructor use、match representationだけをimpactとして観測する。

対象外は次である。

- すでにabstractなtype: batch candidateへ出さず、明示指定ならno-opではなくerrorにする
- transparent alias `type alias X = T`: `type X`へ変えるとrepresentation hidingではなくnominal type identityの導入になる。初版の`abstract`ではrejectする
- type parameter自体、imported type、constructor、field: rewrite対象ではない

## positive-only `.gomi`で失敗しやすいdecl依存

typeだけがdeclaration間依存を作る。fn / let同士は型シグネチャへ値名が現れないので、hideしてもinterface自体は壊れない。

| mutation | interface validity | 主なconsumer impact | 注意 |
| --- | --- | --- | --- |
| `hide fn` | 通常valid | direct member useがE0201 | `@method`ならmethod contractも消える |
| `hide let` | 通常valid | direct member useがE0201 | multi-binding letはrewrite不可 |
| `hide type` | 依存がなければvalid、あればinvalid | type直接参照、constructor / field / representation use | public fn / let / type bodyがそのtypeを参照するとinterface自体がE0201 |
| `abstract sum type` | 通常valid | constructor use、exhaustive representation依存、payload操作 | constructorは独立hideできない |
| `abstract record type` | 通常valid | record literal、field access、update / pattern | signature type名は残る |
| `abstract alias` | 対象外 | — | alias削除とnominal abstract化は意味が違う |

例えば次の形では、`hide Slug`単体は`make_slug` / `slug_text`が`Slug`を参照するためinvalid interfaceになる。

```gom
type CaseStyle =
  | Lower
  | Upper

type Slug = { value: String }

fn make_slug (style: CaseStyle) (text: String) -> Slug
fn slug_text (slug: Slug) -> String
fn normalize (style: CaseStyle) (text: String) -> String
```

依存関係は次である。

- `Slug` ← `make_slug` / `slug_text`
- `CaseStyle` ← `make_slug` / `normalize`
- `make_slug` / `slug_text` / `normalize`をhideしても、他のinterface declarationは壊れない

dependency scanはbaseline `.gomi`をparseし、type expression中のunqualified type nameが同fileのtype declaration集合に含まれる場合だけ辺にする。type parameter、builtin `List` / `Option`、qualified imported typeを誤って辺へ入れない。自己依存は「他のpublic declarationが壊れるか」の説明には使わない。

このinvalid interfaceは失敗入力ではなく有用な結果である。`hide type`だけが通らなくても、依存するfnを同時にhideすればvalidになることがある。batch reportではinterface diagnosticsに加えて、type candidateがどのpublic declarationを壊したかを`interface_dependents`として出すとよい。

## 同時mutationと個別mutation

意味が違うので混ぜてはいけない。

- **個別mutation**: 常にbaselineへ戻り、候補1件だけを適用する。どの候補が単独でconsumerを壊すかを見る。batch modeはこちら
- **同時mutation**: 1つのhypotheticalへ複数候補を適用する。最終的に採用したい公開面セットを検査する。repeatable `-hide` / `-abstract`はこちら

個別simulationが全て`unchanged`でも、同時適用が`unchanged`とは限らない。逆に、個別では`hide type`がsignature dependencyでinvalidでも、依存fnを同時にhideすればvalidになる。したがってbatch結果は候補選択のEvidenceであって、最終公開面のproofではない。採用候補を決めた後、combined mutationでもう一度simulationする運用をreport / docsへ書くべきである。

## batch候補列挙と`gom surface` inventoryの評価

batch候補の正は`gom surface`ではなく、**baseline `.gomi` AST**にするべきである。理由は、mutation対象そのものが`.gomi` declarationであり、positive-only interfaceにだけある情報を正確に辿れるためである。

候補はsource orderで次を生成する。

- `fn` / `let` declarationごとに`hide`
- type declarationごとに`hide`
- transparent sum / record typeごとに`abstract`
- transparent aliasと既abstract typeでは`abstract`を生成しない
- constructor / record fieldは独立candidateにしない

`gom surface` inventoryは候補列挙のprimary sourceにしない。`examples/module-layout/textkit`のinventoryでは、hiddenな`normalize`もrowに出る。abstractな`Slug`の下にもphysical generated Goの`record_field` rowが出る。さらに`variant` / `record_field` / `generated_internal`は独立mutation候補ではなく、`@method`はpackage function visibilityとmethod contract visibilityを分けて持つ。これらをfilterし直すくらいなら、最初から`.gomi` declarationを見た方が directである。

`gom surface`の利用価値は次に留める。

- batch reportへgenerated Go名やlogical typeをmetadataとして添える
- `.gomi` candidate列挙とimplementation inventoryの食い違いをdebugging evidenceとして見る
- before / after physical surface差分を人間向け補助へ出す

`gom surface diff`をimpact oracleにはしない。consumerのどの式が型errorになるかは、引き続きhypothetical overlay再型検査だけが判定する。

## batch report schema decision候補

新しいexperimental schema `gom.impact.batch.v1`を推奨する。self-containedなprototypeなので、per-candidateの`gom.impact.v1`を埋め込む。大規模化したらartifact referenceへ分けるが、初版でreport dir管理を入れない。

```json
{
  "schema": "gom.impact.batch.v1",
  "target": {"package": "example.com/m/lib", "dir": "/repo/lib", "interface": "/repo/lib/lib.gomi"},
  "scope": {"kind": "scan-root", "scan_root": "/repo", "packages": ["example.com/m/app"], "external_consumers": "unknown"},
  "summary": {
    "candidates": 4,
    "simulated": 4,
    "invalid_interface": 1,
    "affected": 2,
    "unchanged": 1,
    "unobserved": 0,
    "errors": 0
  },
  "results": [
    {
      "id": "hide:example.com/m/lib.Slug",
      "mutation": {"op": "hide", "package": "example.com/m/lib", "name": "Slug", "kind": "type"},
      "interface_dependents": ["make_slug", "slug_text"],
      "status": "invalid-interface",
      "summary": {"consumers": 1, "baseline_failed": 0, "affected": 0, "unchanged": 0, "unchecked": 1},
      "impact": {"schema": "gom.impact.v1"}
    }
  ],
  "limitations": []
}
```

candidate statusは次にする。

| status | 意味 |
| --- | --- |
| `invalid-interface` | mutation後interface自体がinvalidで、consumer impactへ進めない |
| `affected` | valid interfaceで、少なくとも1 consumerに新規/悪化診断がある |
| `unchanged` | valid interfaceで、少なくとも1 consumerをtypecheckし、新規/悪化診断がない |
| `unobserved` | direct consumerが0件、またはbaseline failure / uncheckedだけでtypecheck evidenceがない |
| `error` | mutation generationやtool内部エラー。可能なら他candidateへ進める |

`summary.affected`などはconsumer数ではなくcandidate数の集計であることをschemaコメント / docsで明確にする。詳細なconsumer数はnested `impact.summary`を見る。

batchではbaseline consumer compileをcandidateごとにやり直さず、一度だけ行う。mutated compileだけをcandidateごとに行う。並列化は初版に入れない。

## prototype patch概算

### patch A: mutation DSLのみ（小〜中）

- `internal/tool/impactaudit/mutation.go`を新設し、mutation parsing、`.gomi` declaration scan、dependency scan、hide / abstract byte rewriteを入れる
- `main.go`へrepeatable flag、`-hypothetical`との排他、生成bytesをoverlayへ渡す経路を入れる
- `mutation_test.go`で次をred-firstにする
  - hide fnでdirect member useになる
  - hide typeでsignature dependentがあるとinvalid interfaceになる
  - 同時hide type + dependent fnでvalid interfaceになる
  - abstract record / sumでsignature typeは残りrepresentation useが出る
  - constructor hide、alias abstract、multi-binding let hideをrejectする
  - `@method` attribute / directive / doc comment付きdeclarationのrewrite

概算はimplementation 250〜350行、test 250〜350行。危険点は型検査ではなくspan / comment / attributeのbyte rewriteである。

### patch B: batch mode（中、patch A依存）

- `batch.go`を新設し、baseline `.gomi` ASTからcandidate列挙、status分類、`gom.impact.batch.v1` aggregationを入れる
- `analyze`を「scope discovery + baseline compile準備」と「1 hypothetical評価」へ分け、baseline compileを1回へ揃える
- batch testでhide fn、hide type invalid、abstract type、unobserved consumer、candidate ordering、nested full reportを固定する

概算はimplementation 250〜350行、test 250〜350行、既存`main.go` refactor 100行前後。patch Aと合わせて1つのmedium laneに入る見込みだが、comment span対応が大きい場合はA/Bで分ける。

## 入れないもの

- constructor / record field個別のhide DSL
- `//gom:role-method`を追加してpackage-level functionだけを隠す操作
- transparent aliasのabstract化
- 個別batch結果から最終公開面を自動選択するoptimizer
- dependency closureの自動連鎖hide。invalid interfaceと`interface_dependents`を出し、人間がcombined mutationへ選ぶ
- baseline以外のhand-edited hypotheticalへのmutation合成
- consumer compileの並列化、persistent cache、逆依存graphの再利用
- `gom surface diff`によるimpact判定

## 残る論点

- batch出力が大きくなった場合、nested full reportを常に埋め込むか、artifact path referenceへ切り替えるか
- `@method`のdual visibilityをbatch candidate metadataでどう表示するか
- interface dependencyをsignatureだけでなくtransparent alias spelling carryや`//gom:` directiveまでどれだけ精密に説明するか
- mutation operationを`impactaudit` flagのまま育てるか、将来の公開command surfaceでは`gom impact simulate --mutation ...`のような形へ移すか
