# generated Go surface diff / compatibility gateを`gom surface diff`として提供する

- 状態: 採用（wave119 lane B prototype、[検証](../sketch/2027-01-01-wave119-lane-b-surface-diff-verify.md)）
- 日付: 2027-01-01

## 文脈

wave115 lane Aの`gom.surface.v1`はcompiler-owned inventoryをdeterministic JSONで出せるが、snapshot同士を比較するconsumer側の最小toolがなかった。wave118 lane Dでは、stdlib helper非公開化はphysical surfaceへ出る一方、`List.fold`などのGom parameter label変更はgenerated Go signatureへ出ないことが分かった。単純なJSON diffをそのままcompatibility gateにすると、Gom visibilityとgenerated Go physical surfaceの違いを読み取れない。

wave119 lane Bのscopeはsurface inventory diffと、labelを含むGom logical surfaceの最小表現に限る。意味的なpublic API compatibility判定、version採番の自動推薦、impact analysisは入れない。

## 決定

最小diff commandは`gom surface diff`とする。

```sh
gom surface diff [flags] BASELINE.json CURRENT.json
```

2つの入力は`gom surface`が出力した`gom.surface.v1` snapshot fileである。baselineのdiscoveryや自動更新はcompilerへ入れず、利用者またはCIがbaseline fileを明示的に管理する。現在packageからの直接比較は入れない。現在面は次のように作る。

```sh
gom surface [-check-generated] FILE|DIR > surface.current.json
gom surface diff surface.baseline.json surface.current.json
```

stdoutはdiff artifactだけを出すdeterministic JSONで、schemaは`gom.surface.diff.v1`とする。`status`は`same`または`changed`、`changes`は`added` / `removed` / `changed` row、changed rowではbase/current両方のrowと差分fieldを出す。exit codeは`same`なら0、`changed`なら1、入力不正やusage errorなら2とする。exit 1は「意味的にbreaking」ではなく「surface差分があった」というgate signalである。

rowのidentityは`kind`とsemantic owner/nameから作り、`file`はidentityにも比較対象にも入れない。直接package sibling間でdeclarationを移動してもsurface差分にしない。比較はrowの`file`以外のJSON fieldへ行い、`visibility`、`representation`、`go`、`gomi`、`logical`を別fieldとして残す。これによりgenerated Go名だけの変化、`.gomi` visibilityだけの変化、Gom logical signatureだけの変化を混同せずreviewできる。

`generated_internal` rowはcompiler implementation detailなのでdefaultでは比較しない。必要な場合だけ`-include-internal`を付ける。`origin=handwritten` rowはexported package-level symbolのpartial scanなのでdefaultでは比較せず、`-include-handwritten`を付けた場合だけ比較する。handwritten比較を使うbaselineとcurrentは両方とも`gom surface -check-generated`から作る。片方だけにhandwritten rowがあるsnapshotを比較するとadded/removed noiseになるため、compilerがbaselineを暗黙補正することはしない。

Gom logical surfaceの最小表現は`gom.surface.v1` rowのadditive field`logical`とする。

- `logical.type`: alias target、record field / variant payloadの型、package-level variableの型、function / method implementationのcanonical signature。function signatureはparameter labelを保持したGom surface syntaxでrenderし、method implementationではreceiverを含むpackage-level function signatureを使う
- `logical.type_params`: type declarationの型引数を宣言順で保持する

この表現は意味的な型互換を証明するものではない。textualに変わればsurface差分として出る。`List.fold`の`acc`へlabelを足した変更はgenerated Go signatureに出なくても`logical.type`差分として出る。

schema versioningは次の規則とする。`gom.surface.v1`では、既存fieldの意味や型を変えないadditive optional fieldは同じschema内で追加できる。consumerは未知fieldを無視しなければならない。既存fieldの削除・rename・型変更、row意味の非互換な変更は`gom.surface.v2`へ進める。`gom.surface.diff.v1`は独立なschemaで、同じadditiveルールを適用する。

## 理由

baselineを明示fileにすると、release tag、CI artifact、review対象branchなどどのsnapshotを正とするかをcompilerが推測しなくてよい。row identityからfileを外すと、public APIと関係ないファイル内配置の変更でgateが落ちない。一方、`visibility`と`go`と`logical`を分けて比較すれば、Gom consumer向け公開面とgenerated Go physical surfaceのずれを単純なpresence diffへ潰さずに済む。

logical signatureをcanonical type文字列で持つのは、label・parameter順・result型を1つのdeterministicなcomparison単位として扱える最小表現だからである。full semantic compatibility判断はscope外なので、textual差分をbreakingと呼ばず、reviewerへfactsとして返す。

## 却下案

- **単純なJSON text diffだけにする**: row順やfile移動に引っかかり、どのfieldが変わったかをCI gateから読みにくい
- **baseline pathのimplicit discoveryや`--update`を入れる**: どのsnapshotを正とするかはrelease/review運用の判断であり、compilerが暗黙に決めるべきではない
- **generated Go physical surfaceだけを比較する**: wave118 lane Dのlabel migrationのように、Gom consumerへbreakingな変更を検出できない
- **Gom logical surfaceをfull type structureで表現する**: 初回からJSON schemaが大きくなり、type equalityやnormalized formの意味論を決める必要がある。labelを含むcanonical renderで最小需要を満たす
- **diff結果をbreaking / compatibleへ分類する**: 意味的なpublic API compatibility判定はscope外。追加・削除・visibility変化・logical差分のfactsだけを出す
- **handwritten additiveを常時比較する**: handwritten scanはpartial coverageで、`-check-generated`付きsnapshotにだけ出る。default gateへ入れるとsnapshot作り方の違いがnoiseになる

## 影響

`gom surface`のinventory outputへ`logical` fieldがadditiveに増える。既存の`schema`、row kind、physical facet、`.gomi` visibility fieldの意味は変えない。`gom surface diff`はread-onlyで、generated Go file、`.gomi`、baseline fileを書かない。

## 検証観点

- 同一snapshotではexit 0、`status=same`
- added / removed / visibility変化がdeterministic JSONへ出る
- file移動だけでは差分にならない
- generated Go signatureが変わらないlabel追加が`logical.type`差分として出る
- `generated_internal` / handwritten additiveはdefaultで無視され、flagで比較できる
- schema mismatch、package mismatch、duplicate row keyを明示errorにする
