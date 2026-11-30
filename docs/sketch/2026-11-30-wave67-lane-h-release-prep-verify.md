# wave67 lane H: 初回 toolchain release 準備調査

- 日付: 2026-11-30
- lane scope: release checklist、artifact freshness gate、proxy/consumer smoke、rollback/retract 方針を決める。実際の tag push はしない

## 入力

- [module-publish-workflow-boundary](../decisions/2026-11-30-module-publish-workflow-boundary.md): toolchain release 前提で versioned dependency を正とする
- [wave66 lane F verification](2026-11-30-wave66-lane-f-module-publish-verify.md): 初回 release runbook の骨子。release automation / docs 配置は後続
- `.github/workflows/ci.yml`: main push / PR-to-main で gofmt、`go vet`、race test、sumtype、staticcheck、experiments を実行
- `internal/stdlib/fresh_test.go`: stdlib generated `.go` / `_test.go` の byte freshness gate
- `examples/module-layout/integration_test.go`: publishable library example の `.gomi` / generated `.go` freshness + consumer build/run gate
- wave67 lane F: module-proxy install binary と VCS-stamped local build を区別し、proxy binary は `require github.com/podhmo/gom vX.Y.Z` を書く

## 観測

1. artifact freshness は既存 `go test ./...` に入っている。stdlib gate は `TestStdlibGeneratedFilesAreFresh`、module-layout gate は `TestModuleLayout`。tag 専用 workflow を足さなくても、release commit の main CI green で freshness は強制できる
2. Go module proxy 反映は非同期で、tag push workflow が直後に `go install ...@vX.Y.Z` できる保証はない
3. proxy が version を一度 fetch すると、tag delete/force update では公開状態を安全に巻き戻せない。smoke 失敗は retry ではなく corrective patch / retract の問題になる
4. 現在の公開物は Go module zip と `go install` 可能な `cmd/gom` だけで、GitHub Release asset や multi-platform binary はない。tag-triggered automation で得るものは proxy smoke の省力化だけで、初回では人の判断を外せない
5. `gom run` / `gom init` の versioned dependency は lane F で module-proxy build identity に接続済みなので、proxy install binary の smoke は clean `GOPATH`/`GOMODCACHE` で作れる

## 決定

[toolchain-release-preparation](../decisions/2026-11-30-toolchain-release-preparation.md) を採用した。

- 初回 release は手動 runbook + 既存 CI freshness gate。tag-triggered workflow は作らない
- runbook は [docs/ja/release-runbook.md](../ja/release-runbook.md)
- proxy/consumer smoke は `go install github.com/podhmo/gom/cmd/gom@vX.Y.Z` した binary が clean module 外で local copy/replace なしに `gom run` でき、`gom init` project が exact version require / no replace / checksum を持って `gom run` できること
- publish 後は tag の再利用をしない。不良 release は corrective patch、重大なら newer version の `go.mod` に `retract`

## 未実施（意図的）

- 実際の version 採番、tag 作成、tag push、proxy smoke の実行: maintainer の release 作業
- release workflow の追加: 初回では採用しない。GitHub Release asset / multi-platform binary が出た時点で再評価
- runbook の利用者向け README/tutorial への配置: D-3/D-4 の docs 整理に残す

## 検証

docs-only 変更。`go generate ./internal/tool/decisionsdoc` と decisionsdoc test を通す。wave 完了前の全量 check は closeout で実施する。
