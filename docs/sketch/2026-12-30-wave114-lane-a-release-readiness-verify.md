# wave114 lane A検証 — v0.2.0 release readiness sweep

- 日付: 2026-12-30
- lane: [wave114 prompts](2026-12-30-wave114-prompts.md) A
- 採番: `v0.2.0`（podhmo確認）
- 対象外: tag作成、tag push、module proxy smoke、post-tag `gom init` smoke、外部project migration

## lane問いと範囲

lane Aの問いは、positive-only regenerationと`gom info --drop-private-claims`を含む最初のreleaseを`v0.2.0`として切る前に、toolchain floor文書とrelease前確認をずれなく揃えることである。

このlaneではrelease運用そのものを実行しない。tag、proxy反映、release-installed binaryによるconsumer smokeはmaintainerのpost-tag gateとして残す。

## toolchain floorの更新

次を`v0.2.0`へ揃えた。

- READMEのinstall version、`gom version`例、`gom init` dependency version、project template version
- READMEへpositive-only interface formのtoolchain floorを追加
- spec §7のmigration後toolchain下限を`v0.2.0`へ更新
- `gom-agent-guide`と`references/interface-files.md`のmigration floorを`v0.2.0`へ更新
- W0008 explanationを`v0.2.0 or newer`へ更新し、generated `docs/error-codes.md`へ反映
- `docs/ja/go-to-gom-migration.md`のcompiler / `rt/testutil` exampleを`v0.2.0`へ更新

確認中に、W0008 / spec / guideがsource build判定を「`gom info -h`が`--drop-private-claims`をlistする」と書いていた一方、Go flag packageのhelp表示は`-drop-private-claims`の単一hyphen形であることを見つけた。文書側を「`drop-private-claims` / `positive-only`のflag名が表示される」形へ合わせ、[implementation-gaps](../implementation-gaps.md)へ解消済み項目として記録した。smokeのgrep入力もleading dashに依存しない形へ揃えた。

## release前確認

main CIは`d9a817ed`で9件すべてpassだった。ただしこれはwave114 lane PR群のmerge前のmainであり、最終release commit候補ではない。runbookどおり、lane PR merge後のrelease commitで再度main CI successを確認する必要がある。

artifact freshnessとbootstrap関連のtargeted testはlane branch上でpassした。

```text
go test ./internal/stdlib -run TestStdlibGeneratedFilesAreFresh -count=1
go test ./examples/module-layout -run TestModuleLayout -count=1
go test ./cmd/gom -run 'TestModuleProxyToolchainBuildIdentity|TestDownloadToolchainStandaloneReleaseModuleWritesSum|TestDownloadToolchainStandaloneDoesNotUpgradePinnedRelease|TestInitNewModuleValidationFailureRollsBackCreatedFiles' -count=1
```

source buildの`gom info -h`には`positive-only`と`drop-private-claims`のflagが表示されることを確認した。help表示はGo flag packageのため単一hyphen形である。

## post-tag smoke入力

maintainerのpost-tag gateでは、runbookの`vX.Y.Z`をすべて`v0.2.0`へ置き換える。wave114 round / release noteへ残す確認入力は次のとおり。

```sh
go list -m github.com/podhmo/gom@v0.2.0
go install github.com/podhmo/gom/cmd/gom@v0.2.0
"$GOBIN/gom" version
"$GOBIN/gom" info -h 2>&1 | grep -F 'positive-only'
"$GOBIN/gom" info -h 2>&1 | grep -F 'drop-private-claims'
```

期待:

- `gom version`が`gom version v0.2.0`を表示する
- `gom info -h`がpositive-only / private-claim migration flagを表示する
- module外`gom run` smokeが`proxy-ok`を表示し、scratch `go.mod`を残さない
- clean `gom init` projectが`github.com/podhmo/gom v0.2.0`をrequireし、`replace`を持たず、`go.sum`にchecksumを持って`gom run`できる

tag push後にsmokeが失敗した場合はrunbookどおり同じ`v0.2.0`をforce update / delete+recreateせず、影響に応じてpatch releaseまたはretract手順へ進む。

## release note入力

`v0.1.1`からの主なuser-visible差分は次のとおり。release noteではpositive-only migrationを先頭に置くのがよい。

- **`.gomi` positive-only regenerationとmigration**: 既存interfaceの再生成はpositive-onlyがdefaultになり、legacy `//gom:private`を検証付きで外す`gom info --drop-private-claims`が入った。migration後packageのtoolchain floorは`v0.2.0`
- **Go interopの拡張**: instantiated generic named Go type、type parameterを含むunion constraintの限定評価、`Go.Int`、Go alias public spellingの保持とdeterministic解決、`Go.funcN`へのunion forward inference、`//gom:role-method`、lowercase implementation-only method emit
- **数値・所有権まわり**: `Float32`、`Ref.as_ptr`、W0501へcallee側`//gom:slice-nonmutating` contractを追加
- **tooling**: `gom guide -o --update`、export data version mismatchのE0203診断、`gom info Go` / `Go.FuncN` / `Go.funcN` / `Go.fnN` inspection
- **correctness**: string literal patternをescape decode後の意味値で正規化し、escape spelling違いの重複armをE0302として検出する

migration noteとして明記すべき点:

- bare `gom info`は既存`.gomi`へ新規公開候補を自動draftしない。公開する宣言は`.gomi`へ明示する
- `--positive-only`はscript互換のために残るが、既存interfaceのdefaultと同じ意味
- `//gom:private`はlegacy互換入力であり、新規にはemitしない
- `--drop-private-claims`でmigrationしたpackageをv0.1.1以下で再生成しない

## 判断

現時点でlane Aの範囲に観測されたrelease blockerはない。残るrelease gateは次の3つだけである。

1. wave114 lane PR群をmergeし、release commit候補のmain CI successを確認する
2. `v0.2.0` tagをpushし、proxy / clean consumer smokeをrunbookどおり実行する
3. smoke結果と既知制限をrelease note / issue / wave roundへ残し、その後にselfishとgom-usecasesのmigration rolloutを開始する

## repo verification

結果: `git diff --check`はpass、`gofmt -l .`の出力は空、`go vet ./...`はpass、`go test ./... -count=1`は全package pass。`go generate ./internal/diag`もpassし、W0008のgenerated `docs/error-codes.md`差分だけを残した。
