# 初回 toolchain release は手動 runbook + 既存 CI freshness gate で行う

- 状態: 採用
- 日付: 2026-11-30

## 文脈

`github.com/podhmo/gom` にはまだ公開 semver tag がない。[module-publish-workflow-boundary](2026-11-30-module-publish-workflow-boundary.md) は toolchain release を前提にし、wave66 lane F は runbook 方針だけを記録した。wave67 lane H では、初回 release の実行前に必要な checklist、artifact freshness gate、proxy/consumer smoke、rollback/retract 方針を、docs にするか workflow にするかを決める。実際の version 採番・tag push は maintainer 作業なのでこの decision には含めない。

## 比較

### tag-triggered release workflow

利点: tag 後の proxy smoke を自動化できる。

問題:

- Go module proxy の反映は非同期で、workflow が tag push 直後に安定して `go install ...@vX.Y.Z` できる保証がない
- proxy が一度 version を fetch すると、同じ version の公開物を安全に unpublished には戻せない。workflow 内の失敗は「やり直し」ではなく retract/patch release の判断になる
- 初回 release では version 採番と公開タイミング自体が maintainer の判断で、自動化で省けるのは後半の smoke だけ
- repository には現時点で module zip 以外の release artifact（OS/arch binary、checksum、GitHub Release asset）がない。workflow 化する対象が薄い

### 手動 runbook

利点: version 採番、tag push、proxy propagation wait、smoke 失敗時の判断を人が順に確認できる。必要コマンドを固定できる。

問題: 手順を読み違える余地は残る。artifact freshness を runbook だけに頼ると実行漏れがありうる。

### 既存 CI / test gate

- `go test ./...` には `internal/stdlib` の `TestStdlibGeneratedFilesAreFresh` が含まれ、stdlib generated `.go` / `_test.go` の byte freshness を compiler pipeline から検査する
- 同じく `examples/module-layout` の integration test が `.gomi` / generated `.go` freshness と consumer build/run を検査する
- CI は main push / PR-to-main で `go test -race ./...`、sumtype、staticcheck、experiments を実行する

したがって artifact freshness は新しい release workflow を足さなくても release commit の CI で既に強制できる。release checklist 側は、この CI green を確認し、必要なら個別 test を明示 rerun する形で十分である。

## 決定

初回 toolchain release は **tag-triggered workflow を作らず、手動 runbook + 既存 CI freshness gate** で行う。

1. release runbook は `docs/ja/release-runbook.md` に置く。これは maintainer 向け運用文書であり、利用者向け README/tutorial/examples のどこへ公開するかという最終配置は D-3/D-4 に残す
2. release commit は main CI green を前提とし、artifact freshness は既存 test gate（stdlib freshness、module-layout integration freshness）を正とする。追加の tag workflow は作らない
3. proxy/consumer smoke は runbook に固定する。`go install github.com/podhmo/gom/cmd/gom@vX.Y.Z` で入れた binary が、clean な `GOPATH`/`GOMODCACHE`・module 外・local copy/replace なしで `gom run` でき、`gom init` が exact version require・no replace の project を作って `gom run` できることを確認する
4. rollback は publish 前後で分ける。remote tag push 前なら tag 削除でよい。push 後、特に proxy fetch の可能性がある状態では tag の再利用・force update をしない。不良 release は corrective patch release で直し、重大なら newer version の `go.mod` に `retract` を入れる
5. release automation は少なくとも初回 release 完了後に再評価する。GitHub Release asset や multi-platform binary を配布するようになった時点で、workflow の対象ができる

## 影響

この lane では workflow を追加しない。runbook は実施時にそのまま使えるコマンド列を持つが、version 番号は例示であり、実際の採番は podhmo が決める。

調査記録: [wave67 lane H](../sketch/2026-11-30-wave67-lane-h-release-prep-verify.md)。
