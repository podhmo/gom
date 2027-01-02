# impact batch simulationはbaselineへ戻る独立candidate検査として実装する

- 状態: 採用（wave128 lane B prototype、[検証](../sketch/2027-01-02-wave128-lane-b-impact-batch-verify.md)）
- 日付: 2027-01-02
- Supersedes: なし

## 文脈

wave128 lane Aで、baseline `.gomi` ASTから1件または同時mutationのhypothetical bytesを生成できるようになった。次の操作面の隙間は、公開面の候補を1件ずつ試す繰り返しである。wave127 lane Cのauditでは、batch modeを「常にbaselineへ戻り、候補1件だけを適用する独立simulation」に限定し、最終公開面の自動選択や同時mutation最適化を入れないことが整理された。このdecisionは[impact mutation DSL](2027-01-02-impact-mutation-dsl.md)のcandidate列挙とreport集約を決める。

## 決定

`impactaudit -batch`はexperimental schema `gom.impact.batch.v1`を返す。`-batch`は`-hypothetical`、`-hide`、`-abstract`と併用できない。batch結果は同時mutationではなく、各candidateを常にbaseline `.gomi`へ戻して1件だけ適用した独立simulationである。

candidate列挙の正は`gom surface`ではなくbaseline `.gomi` ASTとする。source orderで次を列挙する。

- `fn` /単一binding `let` / `type` declarationごとに`hide`
- transparent sum / record typeごとに`abstract`
- transparent aliasとalready abstract typeでは`abstract`を生成しない
- constructor / record fieldは独立candidateにしない

type declarationでは同じsource位置から`hide`、次に`abstract`を並べる。candidate idは`hide:example.com/m/lib.Slug`のような`operation:package.name`とする。

batch reportはself-containedとし、各resultへnested `gom.impact.v1` reportを持つ。report directoryやartifact reference管理は入れない。resultはcandidate id、mutation metadata、type candidateの`interface_dependents`、status、consumer summary、nested impact reportを持つ。top-level summaryの`affected` / `unchanged`などはconsumer数ではなくcandidate数である。consumer数はnested `impact.summary`を見る。

candidate statusは次とする。

| status | 意味 |
| --- | --- |
| `invalid-interface` | mutation後interface自体がinvalidで、consumer impactへ進めない |
| `affected` | valid interfaceで、少なくとも1 consumerに新規診断がある |
| `unchanged` | valid interfaceで、少なくとも1 consumerをtypecheckし、新規診断がない |
| `unobserved` | direct consumerが0件、またはbaseline failureだけでtypecheck evidenceがない |
| `error` | mutation generationやtool内部error。可能なら他candidateへ進める |

baseline consumer compileはbatch全体で1回だけ行い、mutated compileだけをcandidateごとに行う。並列化はしない。

batch reportのlimitationsには、結果が独立candidateのEvidenceであり、combined mutationのcompatibility proofではないことを明記する。最終的に採用したい公開面セットは、wave128 lane Aのrepeatable `-hide` / `-abstract`による同時mutationで別途simulationする必要がある。

## 却下案

- **`gom surface` inventoryをcandidate列挙の正にする**: mutation対象はpositive-only `.gomi` declarationであり、surface rowにはvariant / record field / generated internalや`@method`のdual visibilityが混ざる。filterし直すよりASTを見る方が directである
- **`gom surface diff`をimpact oracleにする**: consumerのどの式が型errorになるかはhypothetical overlay再型検査だけが判定する
- **candidateごとにbaseline compileをやり直す**: 同一baselineで結果が変わらず、consumer数×candidate数のcostを増やすだけである
- **並列化する**: prototypeでは実装を小さく保ち、consumer数が増えたときの性能論点として残す
- **report directory / artifact referenceを管理する**: 初版はself-contained schemaで観察し、大規模化してから分ける
- **最終公開面を自動選択する**: 個別simulationは組み合わせの証明にならない。選択基準はvisibility設計と運用判断を含むためtoolが決めない

## 影響

- experimentalな`gom.impact.batch.v1`が追加される。`gom.impact.v1`自体のschemaは変えない
- nested impact reportにはcandidateごとの`hypothetical.mutations`、必要ならtop-level map形の`interface_dependents`も残る。batch result側の`interface_dependents`は単一candidate向けのarray形である
- batchの`unchanged`も観測scope内の「new type errorなし」であり、compatibility proofではない

## 後段の論点

- batch結果のartifact化と大規模workspaceでのreport size制御
- scan並列化 / cache
- interface satisfaction lossの高確度分類（wave128 lane C）
- `@method` dual visibility metadataを使ったcandidate表現
- 採用候補セットからcombined mutation commandを生成するUX
