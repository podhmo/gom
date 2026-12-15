# wave100 lane B v0.1.0 release readiness検証

- 日付: 2026-12-15
- lane: wave100 B（中・検証+修正）
- prompts: [wave100 prompts](2026-12-06-wave100-prompts.md)
- runbook: [release runbook](../ja/release-runbook.md)

## 結論

lane A適用後のrelease candidate範囲で、pre-tagに確認できるconsumer pathと導線にrelease blockingなbrokennessを見つけなかった。このlaneでは追加のコード修正なし。tag/publish/post-tag proxy smokeはrunbookのrelease gateなので実行していない。

source checkout buildで確認できる範囲は完了。exact version require / no replace / checksum / module proxy反映はtag後にだけ確認できるため、release実行時の必須残件として残る。

## 検証対象

- 検証HEAD: lane A先端 `cb7c473a`（lane Bはwave processどおりlane Aへchain）
- 現行main: `ec50454a`、GitHub Actions CI success（run `49544371966`）
- local/remoteともに `v*` tagなし、GitHub Releaseなし

## 検証

| 項目 | 結果 |
| --- | --- |
| `make check` | pass（fmt-check / vet / race test / sumtype / staticcheck / race targets / experiments） |
| stdlib generated freshness | `go test ./internal/stdlib -run TestStdlibGeneratedFilesAreFresh -count=1` pass |
| module-layout generated freshness / local install smoke | `go test ./examples/module-layout -run TestModuleLayout -count=1` pass |
| scratch/init release path tests | `go test ./cmd/gom -run 'Test(InitCreatesTemplates\|InitDoesNotOverwrite\|InitExistingGoModuleAddsToolchain\|InitExistingGoModuleWithReplaceOnly\|InitReleaseProjectBuildsOutsideWorkspaceReadonly\|InitTemplateRuns\|LocalDevelopmentBinaryRunAndInitOffline\|RunOutsideModuleSynthesizesScratch\|ScratchModulePinsAndRemovesFiles)$' -count=1` pass |
| `gom -h` / `gom inspect -h` | exit 0。command一覧とinspect usageが出る |
| `gom explain E0006` / `gom list` / `gom guide` / `gom schema` | いずれも応答。schemaはJSONとしてparseできる |
| README / release runbook / wave process / guide / project-layout / tutorialのrelative link | broken linkなし |
| public docs entrypoint | `https://podhmo.github.io/gom/` と `https://podhmo.github.io/gom/tutorial/` がHTTP 200 |
| working tree | 検証でgenerated artifact差分は出ない |

## consumer smoke（source checkout build）

`go build -o /tmp/gom-wave100 ./cmd/gom`したbinaryで確認した。

### module外 `gom run`

repository外のclean directoryに`main.gom`だけを置き、`/tmp/gom-wave100 run main.gom`を実行した。

- stdout: `release-smoke-ok`
- exit status: 0
- 実行後にworking directoryへ`go.mod`は残らない

### `gom init`

`/tmp/gom-wave100 init -dir <tmp>/init-project example.com/release-smoke`を実行し、生成projectで`gom run main.gom`がexit 0・stdout `hello`だった。

source checkout buildなので、生成`go.mod`は設計どおり次の形だった。

```go
require github.com/podhmo/gom v0.0.0

replace github.com/podhmo/gom => /home/ubuntu/repos/gom
```

このため`go.sum`は残らない。これはrelease binaryの失敗ではなく、local development binaryの期待動作。exact version / checksumについては、file proxyを使う`TestInitReleaseProjectBuildsOutsideWorkspaceReadonly`が`github.com/podhmo/gom v0.0.1`のrequireとchecksum、workspace外readonly runを固定している。実際の`v0.1.0`での確認はtag後smokeが必要。

## wave75-99 README反映 audit

first-read READMEへ入れるべきユーザー可視変更と、詳細文書へ留める変更を分けた。

READMEへ追加したもの:

- `gom explain` のconcept card search（wave89）
- ordinary `.gom` / `_test.gom` のtest sourceとgenerated test artifact名（wave80/85）
- `GOM_REPORT_FORMAT=text`（wave87）
- `gom inspect`のtype/definition inspectionとrepeatable `--loc`（wave75-84/99。存在自体はwave76でREADME入り済み）

既にREADMEへ入っていたもの:

- `gom inspect` command自体（wave76）
- latest-only/unversioned docs site（wave74）
- `gom init`中心のquick startとproject layout方針（wave74）
- generated `.go`の用途別policyとpublishable CLI artifactの`go install`導線（wave93）
- `gom install`をv1で公開しない方針に沿い、通常の`go install`を使う説明（wave92/93）

READMEへは入れず、spec/guide/decisionへ留めるもの:

- `Go.Slice.append`、`Go.Map.entries`、shallow `List`/`Go.Slice` conversionなどのGo interop詳細（wave76-77）
- `Option.traverse_result`など個別stdlib helper（wave90）
- `.gomi` private claim、W0005/W0006/W0007/E0006、`--repair-private`の詳細（wave90/94-99）
- inspect hit modelやimplementation jumpの細かい境界（wave75-84/99）
- ADT metadata overlay、error recovery、generated `//line`/cache reproducibilityなどcompiler内部/生成物の詳細（wave78-95）
- CI/test cache/fuzz/benchmark運用（wave75/89/92-99）

## release前の台帳・導線

- `TODO.md`にunchecked itemなし
- `docs/implementation-gaps.md`にunchecked itemなし
- liveなopen questionはpost-v0.1.0候補またはCI改善で、初回release artifactのblockerではない
- open issue `#647` / `#648` / `#401` / `#1`と古いsandbox/docs PR群は引き続きreferenceまたはpost-release hygieneであり、runbook上のrelease blockerではない

## tag後に必要な残件

runbookどおり、closeout merge後のclean main release commitで次を行う。

1. GitHub CI successを確認する
2. `git tag -a v0.1.0 -m "gom v0.1.0" <release-commit>`と`git push origin v0.1.0`
3. clean `GOPATH` / `GOMODCACHE` / `GOBIN`で`GOPROXY=https://proxy.golang.org`、`GOSUMDB=sum.golang.org`、`GOWORK=off`を使い、`go list -m github.com/podhmo/gom@v0.1.0`を確認する
4. `go install github.com/podhmo/gom/cmd/gom@v0.1.0`
5. module外smokeが`proxy-ok`を出し、`go.mod`を残さないこと
6. `gom init` projectが`github.com/podhmo/gom v0.1.0`をexact requireし、`replace`なし、`go.sum`にchecksumを持ち、`gom run`がexit 0であること
7. smoke結果と既知制限をrelease note / wave round等へ記録する

## lane内修正

README install節のv0.1.0表現を、tag後の未来条件ではなくrelease対象versionを直接指定する形へ修正した。wave75-99のユーザー可視変更をauditし、`gom explain` concept search、`_test.gom`/test artifact名、`GOM_REPORT_FORMAT`、`gom inspect`の現行能力をREADMEへ反映した。reviewで見つかったalias spelling carryのbrokennessはlane A PR側で修正済み。その他のコード修正はなし。
