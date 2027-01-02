# impact analysis prototypeはsingle module scan rootと保守的なtarget推論を持つ

- 状態: 採用（wave127 lane B prototype、[検証](../sketch/2027-01-02-wave127-lane-b-impact-scan-root-verify.md)）
- 日付: 2027-01-02
- Supersedes: [impact analysis readonly prototype](2027-01-02-impact-analysis-readonly-prototype.md)が入力を完全明示へ固定した部分（read-only overlay / diff / classification自体は維持）

## 文脈

wave125 lane Cの`internal/tool/impactaudit`は、target import path、target dir、hypothetical `.gomi`、consumer FILE / DIRをすべて明示する。小さなfixtureでは明示できるが、consumerがmodule内へ散らばるとimpact prototypeを試す前にconsumer列挙自体が障害になる。wave127 lane Bでは、scan root inputから`.gom` consumerを集め、target import pathへの直接importを持つpackageだけへ絞る。module proxy外部consumer、reverse dependencyの全module graph、vendor / go.work横断、test-only consumerの自動分類、並列化はscope外である。

## 決定

`impactaudit`へ`-scan-root DIR`を追加する。`-scan-root`とconsumer FILE / DIR positional inputは同時に指定できない。scan modeでも既存のread-only overlay、baseline / hypothetical compile、multiset diagnostic diff、classification規則は変えない。

scan rootはsingle Go module内のdirectoryとする。scan rootがmodule rootでなくてもよいが、その配下だけを見る。walkはdirect `.gom` fileを持つdirectoryをconsumer package候補として集め、target package自身を除き、non-Go importがtarget import pathへ直接解決できるpackageだけを観測consumerへ入れる。aliasの有無やbinding名は問わない。`import go`はtarget Gom packageのdirect importではないので対象にしない。

vendor、`.`始まり、`_`始まりのdirectoryはwalkしない。nested moduleを見つけた場合は部分結果を出さずerrorにする。初版はsingle module scan rootのcontractを曖昧なまま広げないためである。go.work siblingやmodule proxy外部consumerは見えず、reportの`external_consumers`は引き続き`unknown`である。

scope reportはscan modeで次を持つ。

- `kind: "scan-root"`
- `scan_root`: canonicalな絶対path
- `packages`: 実際にcompileしたdirect target consumer package
- `skipped_packages`: scanしたが観測対象へ入れなかったpackage。初版のreasonは`no-direct-target-import`

target package自身はconsumerではないので`packages`にも`skipped_packages`にも入れない。consumer fileの後半に構文errorがあっても、先頭のimport declarationがpartial parseから読める場合はdirect target consumerとして観測し、baseline failureとしてreportする。

target推論は保守的に行い、一意に決まらない場合は推論しない。

1. `-target-dir`だけが明示された場合は、nearest `go.mod`からtarget import pathを推論する。
2. `-scan-root`と`-target`がある場合は、target import pathがscan rootのmodule path内ならmodule-relative directoryを`-target-dir`へ推論する。
3. `-scan-root`があり`-target` / `-target-dir`がない場合は、hypothetical `.gomi`のbasenameと同じ名前のbaseline `.gomi`をscan root内から探す。target baselineが一意で、かつhypothetical自身と同じfileでない場合だけ、そのparent directoryを`-target-dir`へ推論し、nearest `go.mod`からtarget import pathも推論する。
4. 上記で決まらない場合はerrorにし、`-target` / `-target-dir`の明示入力を要求する。

hypothetical fileがtarget directory内のbaseline `.gomi`そのものである場合は推論しない。baselineとhypotheticalが同じbytesになり、impact simulationが常にno-opになるためである。複数の同名baselineがある場合も推論しない。

## 却下案

- **scan rootを再帰DIR指定の構文糖衣にする**: 既存DIR inputはdirect `.gom`集合だけを意味する。意味を変えるとexplicit scopeとworkspace scanの区別が消えるため、別flagにする
- **nested moduleをskipして部分scanする**: skipされたconsumerがtargetを使っていてもreportだけでは気付きにくい。single module初版ではerrorにする
- **reverse dependency graphやgo.work横断を入れる**: module graph解決、workspace境界、外部module targetのcontractが未決。初版はone Go moduleのfile walkに限定する
- **target package自身をskipped packageへ出す**: targetはconsumer候補ではないので、skip理由がdirect importの有無を示すreportへ混ぜない
- **hypothetical pathのparent directoryを無条件にtarget dirへする**: baselineと同じfileを指しやすく、no-op simulationを黙って返す。basenameがscan root内の一意なbaselineへ対応する場合だけ推論する
- **scan結果からtest-only consumerを自動分類する**: `_test.gom`はpackage compileへ含めるが、test-onlyかどうかのreport分類は入れない

## 影響

- explicit consumer inputは従来どおり使える
- scan modeでも`unchanged`は観測scope内の「new type errorなし」であり、compatibility proofではない
- report schemaはexperimentalな`gom.impact.v1`のまま拡張される。`scan_root`と`skipped_packages`はscan modeだけに出る
- 並列化は入れない。consumer数が増えた場合の性能は後段の論点である

## 後段の論点

- nested module / go.work / vendor横断の明示contract
- module外部targetのresolution UX
- scan package数が多い場合の並列化とcache
- test-only consumerの分類
- mutation DSL / batch simulationとscan modeの組み合わせ
