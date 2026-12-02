# wave74 lane D README最終化・module配置 検証

## 対象と前提

wave73 lane R は README と module 配置を v0.1.0向けの仮置きに留めた。wave74 lane D の採択 scope は D-1 minimum である: `gom init` を project template の正とし、`examples/module-layout` は copy templateではなく publishable library / consumer / generated artifactの配置を示す参照例とする。copy template用の `replace` 除去/version書き換え、external dependency example、multi-package/workspace、実publish versioningは v0.1.0では扱わない。

## 決定と実装

[v0.1.0では `gom init` を project template の正とし module-layout は参照例とする](../decisions/2026-12-02-v010-project-template-and-module-layout.md) を追加し、従来の module-layout project-template 位置づけを一部 supersede した。

- `README.md`
  - `gom init` を canonical project template として明示
  - advanced semanticsは spec / project layout guide へ委ね、READMEは最小 quick startに留める方針を明示
  - generated `.go` の用途別 policy（tutorial ignore、publishable library commit、consumer example commit、CLI examples temp output）を追加
  - module-layout linkを reference example 表現へ修正
- `examples/module-layout/README.md`
  - project template表現を reference example へ修正
  - `example.com` path / local `replace` が repository-local harnessであり copy/paste publishing templateではないことを明示
  - generated artifact policyと `gom-app/main.go` / `textkit/textkit.go` / handwritten `go-app/main.go` / `shim.go` の区別を明文化
- `docs/design.md` の examples配置説明、open-questions archiveの module-layout entry、decisions indexを同期
- `TODO.md` の D-3 / D-4 を wave74採択scopeの完了として更新

`gom init` 実装、`examples/module-layout` の moduleファイル、external dependency example、multi-package/workspace、実publish versioningの手順は変更していない。

## 検証

- `go generate ./internal/tool/decisionsdoc` pass（module-layout decisionの partial Supersedes表示を確認）
- `git diff --check` pass
- `gofmt -l .` 出力なし
- `go vet ./...` pass
- `go test ./...` pass
- `sh scripts/check-sumtype.sh` pass（canary検出を確認）
- `sh scripts/check-staticcheck.sh` pass

## 残件

copy template用の `replace` 除去/version書き換え、external dependency example、multi-package/workspace、実publish versioningは v0.1.0では扱わず先送り。実publish versioningを利用者向けに扱う場合は module publish workflow decisionを前提に別途設計する。
