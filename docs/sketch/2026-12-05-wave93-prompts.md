# wave93 prompts

- 状態: 草案（2026-12-05 closeout 一次 pass。採否未決）
- 入力: [wave92 round](2026-12-05-wave92-round.md)、[concept discovery基準](../decisions/2026-12-05-concept-discovery-evidence-criteria.md)、[CI cache/race境界](../decisions/2026-12-05-ci-test-cache-race-boundary.md)、[gom install v1 scope](../decisions/2026-12-05-gom-install-v1-scope.md)、open questions

実行順の草案: A → B → C → D。採否は closeout PR より手前の lane PR merge後に podhmo と対話して決める。採択されない lane は単に実行しない。

## A. concept catalogへnewline/block区切りentryを追加しsearch keywordを補う（小〜中）

wave92 lane Aのdecisionに従い、`newline-and-block-separation` conceptをcatalogへ追加する。E0101で観測された代表的な改行/block/match arm区切りerrorへ辿れるようにし、`copied slice`のような観測済みsearch missは既存entryのkeywords/aliasesで補う。20件上限を超える場合は`record-spread-arguments`との入替を比較するが、需要実証なしの自動削除はしない。specのcategory語彙が足りるか、E0101 explanationからのcross-referenceが要るかも確認する。検証は`gom explain --search newline/block/copied slice`、catalog meta-test、generated docs syncで行う。

## B. child process input trackingを共通化しtest result cache採用可否を再評価する（中）

wave92 lane Bのdecisionに従い、tutorialの`trackGoInputs`相当を共有helperへ抽出し、`gom`/`go` child processを起動するE2Eへ適用する。directな`exec.Command`や個別runnerを許可リスト付きで検査するmeta-testを足し、generated Goが使う`rt`/`stdlib`、compiler source、`.gom` fixture、go.mod/go.sum、package directoryがcache inputへ入るようにする。まずCIは変えず、localで`(cached)`再生と入力変更時の再実行を確認する。最後にPR CIで`-count=1`を外せるかどうかをdecisionへ追記する。race対象分割やworkflow変更はこのlaneでは行わない。

## C. publishable CLI artifactのdocs/exampleを整える（小〜中）

wave92 lane Cでv1では`gom install`を公開しない判断をしたため、generated `.go`をcommitしたGom CLIが通常の`go install module/cmd/name@version`で配布できることをdocs/exampleで明示する。現行のmodule-layoutはpublishable library中心なので、CLI artifactのcommit/ignore境界、go.modのtoolchain require、release前freshness確認、consumer install手順をproject-layout guide/READMEまたはexamplesへ追加する。実publish taggingやrelease automationは行わない。`gom install`実装も行わない。

## D. fuzz advisoryをPRごとに回すかを決める（小・調査）

open questionの残件。現行は1 target 1 runnerでwall timeは短いが、PRごとにrunner 5台分のCPUを使う。main pushだけ・定期実行だけ・現行維持のコスト/発見価値を、直近のfuzz-finding issueとCI時間から比較する。issue起票がmain pushだけならPR advisoryの意味が薄いかを確認し、workflow変更は行わずdecisionへまとめる。

## 見送り候補

- race対象分割の実装: wave92 lane BでASTベースの機械判定が先と決定。今回はtest cache input trackingを優先する
- compile-only検査の`go/types`化: open questionとして残るが、test cache input trackingのほうがCI効果とcorrectness境界の両方で先
- `gom install`実装: wave92 lane Cでv1公開しない判断。source-only installの需要が具体化してから再検討する
