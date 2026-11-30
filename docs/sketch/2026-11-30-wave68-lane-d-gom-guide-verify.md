# wave68 lane D: `gom guide` embedded dist guide resource の検証

- 日付: 2026-11-30
- lane: D（`gom guide` と embedded dist guide resource を実装する）
- 対応 decision: [dist guide と compiler-registered member index](../decisions/2026-11-30-dist-guide-and-builtin-index.md)
- prompts: [2026-11-30-wave68-prompts.md](2026-11-30-wave68-prompts.md)

## 実施

- `skills` package に `GuideFS` を追加し、`gom-agent-guide` / `idiomatic-gom` の `SKILL.md` と `references/*` を `go:embed` で binary に同梱
- `gom guide` を追加。引数なしで embedded file 一覧、file 引数でその本文を stdout に出す。`-o DIR` で全 file、`-o DIR FILE` で指定 file を relative directory structure 付きで copy する
- copy は同一内容なら idempotent、異なる既存 file は上書きせず失敗する。agent 固有 metadata（例: `agents/openai.yaml`）は配布 snapshot に含めない
- `gom -h`、各 command list、`gom init -h` / 成功 output から `gom guide` へ到達できるようにした。`gom init` が生成する project file は変更していない
- spec §12、`gom-agent-guide` の tool inventory、`references/project-layout.md` の command tableを同期
- CLI test で list、個別出力、全件/個別 copy、未知 file、異なる既存 file の non-clobber を確認

## 検証

```sh
go test ./cmd/gom ./skills -count=1
go test ./...
git diff --check
```

pass。最終 commit 前に `gofmt -l .`、`go vet ./...`、`sh scripts/check-sumtype.sh` も確認する。

## 残件・境界

- `gom guide FILE` は embedded snapshot 内の exact relative path を受け取る。skill 名 shorthand や version 間 diff は提供しない
- copy 先の異なる既存 file を保護するため失敗にする。強制上書き flag は decision の要求外なので追加していない
- embedded snapshot は build した toolchain version に一致するが、repository working tree の編集中内容を実行時に反映するものではない
