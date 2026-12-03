# wave80 lane D v0.1.0 release準備残件の棚卸し

- 日付: 2026-12-03
- lane: wave80 D（小・調査）
- 対象: tag/publish前に残る release-blocking 項目。tag作成、publish、post-tag proxy smokeは podhmoの release gateなので実行しない

## 方法

既存の [release runbook](../ja/release-runbook.md)、[toolchain-release-preparation](../decisions/2026-11-30-toolchain-release-preparation.md)、[v0.1.0 project template decision](../decisions/2026-12-02-v010-project-template-and-module-layout.md)、README、spec §12、CI/test gate、open issueを棚卸しした。consumer pathはsource buildの `/tmp/gom-wave80` で再確認した。release-installed binaryの exact version 動作は tag前には再現できないため、従来どおり post-tag smokeへ残す。

## 棚卸し結果

| 項目 | 状態 | release blocker判定 |
| --- | --- | --- |
| semver tag / publish | `v*` tagなし。tag作成とproxy/publish確認はrunbookどおりpodhmo側 | release gate。wave laneでは未実施が正しい |
| changelog | `CHANGELOG*` fileなし。ただし toolchain-release-preparationとrunbookはchangelog fileを必須にしておらず、smoke結果や既知制限は issue / release note / wave roundへ残す形 | **blockerではない**。changelogを初回必須にするなら新たなmaintainer判断が必要 |
| README / consumer導線 | READMEに `go install github.com/podhmo/gom/cmd/gom@v0.1.0`、zero-config `gom run`、`gom init` quick start、release binaryとsource checkout binaryのdependency解決の違い、latest-only docs site、module-layoutの参照例定位がある | blockerなし |
| spec整合 | spec §12は `gom run` scratch module / `gom init` の toolchain dependency version解決を持ち、READMEの説明と一致。release binary exact versionはpost-tagでしか確認できない点もrunbookと一致 | blockerなし |
| artifact freshness | `TestStdlibGeneratedFilesAreFresh`、`TestModuleLayout`、module-proxy/init rollbackのunit testが存在し、今回の実行でもpass | blockerなし |
| docs導線 | `README.md`、`examples/module-layout/README.md`、`docs/ja/release-runbook.md` のrelative markdown link欠損なし | blockerなし |
| open issue | openは #401（GUIDE-DIST-1棚卸し）と #1（README）のみ。wave73 lane Rでいずれもrelease blockerではなくrepo hygiene/maintainer判断と分類済み | blockerなし |
| wave80 lane Bのinspect gaps | implementation jumpのcwd依存、function-valued/generalized `let` fallback、type/pattern位置未到達はUX上の既知制限。compile/run/initのconsumer bootstrapや型安全性を壊さず、`.gomi` fallbackは残る | 既存runbook基準ではblockerと断定しない。初回release品質に含めるかはpodhmo判断 |

## 今回の確認

source checkout buildなので `go.mod` は `require github.com/podhmo/gom v0.0.0` + local `replace` になる。これは開発binaryの意図動作であり、release exact version確認ではない。

- module外 `gom run main.gom`: `release-smoke-ok`、stderrなし、scratch `go.mod` は残らない
- `gom init` projectで `gom run main.gom`: `hello`
- `go test ./internal/stdlib -run TestStdlibGeneratedFilesAreFresh -count=1`: pass
- `go test ./examples/module-layout -run TestModuleLayout -count=1`: pass
- `go test ./cmd/gom -run 'TestModuleProxyToolchainBuildIdentity|TestDownloadToolchainStandaloneReleaseModuleWritesSum|TestDownloadToolchainStandaloneDoesNotUpgradePinnedRelease|TestInitNewModuleValidationFailureRollsBackCreatedFiles' -count=1`: pass

## 判断

現時点で棚卸しできた release-blocking項目は **観測なし** だった。tag後に同じversionをやり直せない確認項目（proxy反映、`go install ...@v0.1.0`、release binaryでの exact version/no replace/checksum smoke）はrunbookに既に固定されており、podhmoのpost-tag gateとして残る。

wave80 lane Dとしては「未観測なら見送り」の条件どおり、新規実装や文書追加は行わない。changelogを初回releaseの必須成果物にするかどうかは、現行decisionでは要求されていないため、必要ならpodhmoが別途決める論点である。

## 残件

- lane PR群merge後のrelease commit候補で main CI greenを確認する
- tag/publish後のproxy smokeをrunbookどおり実施する
- smoke結果と既知制限をissue / release note / wave roundのいずれかへ残す
- wave80 lane Bで登録したinspect implementation jump gapsを初回release前に直すかはpodhmo判断

## checks

調査lane。production code変更なし。上記のtargeted testとsmokeに加え、`git diff --check`、`gofmt -l .`（空）、`go vet ./...`、`sh scripts/check-sumtype.sh`、`go test ./...` もすべてpass。
