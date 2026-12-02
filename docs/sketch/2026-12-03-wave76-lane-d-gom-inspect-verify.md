# wave76 lane D `gom inspect` 命名・発見導線 検証

- 日付: 2026-12-03
- lane: wave76 D
- 対応 decision: [gom-inspect-command-name](../decisions/2026-12-03-gom-inspect-command-name.md)

## 実施

exact-position inspection command を `gom ide` から `gom inspect` へ rename した。`hover` / `peek-def` の subcommand、`--loc FILE:LINE:COL --json` の入力、single JSON object、dependency `.gomi` definition 解決は変えていない。v0.1.0 は初リリースなので `gom ide` alias は残さない。

発見導線は root usage の discovery 文、`gom info -h` の cross-reference、README、embedded `gom-agent-guide` / project-layout referenceへ入れた。`docs/open-questions.md` の命名・発見導線 question は解消として archive へ移し、残る cross-package navigation question は `gom inspect` 表記へ更新した。

## red / green

1. 期待側を先に `inspect` へ更新し、`go test ./cmd/gom -run 'TestInspect|TestSubcommandHelpExplainsPositionalArgs|TestUsageListsAllSubcommands' -count=1` が `unknown command "inspect"` と usage未掲載で fail することを確認した
2. `cmd/gom/ide.go` を `inspect.go` へ移し、dispatch/help/内部名を `inspect` へ更新した
3. 同じ test が pass することを確認した

## 検証コマンド

- `go test ./cmd/gom -run 'TestInspect|TestSubcommandHelpExplainsPositionalArgs|TestUsageListsAllSubcommands' -count=1`
- `go test ./cmd/gom -count=1`（`gom ide` が alias として残らないことも確認）
- repo 全体: `gofmt -l .`、`go vet ./...`、`go test ./...`

## 残件

cross-package implementation jump、reference index、rename、workspace fuzzy search、registry doc searchは従来どおり scope 外。採否は live open question（`gom inspect` vertical sliceの拡張境界）で管理する。
