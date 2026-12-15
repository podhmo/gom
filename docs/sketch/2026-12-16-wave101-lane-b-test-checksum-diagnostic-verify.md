# wave101 lane B verification — 初回 `gom test` checksum diagnostic

- 日付: 2026-12-16
- lane: [wave101 prompts](2026-12-15-wave101-prompts.md) B
- 対象: clean module 初回 `gom test` の go-cmp checksum diagnostic を改善する

## red-first

clean module相当のfixtureを作り、`go test` には `-mod=readonly` を渡して `go.sum` 未解決を再現した。実装前のCLI testは次の状態で失敗した。

- message は `missing go.sum entry for module providing package github.com/google/go-cmp/cmp (imported by github.com/podhmo/gom/rt/testutil); to add:` で終わり、実行すべきコマンドを含まない
- `go get github.com/podhmo/gom/rt/testutil@v0.0.0` は indented continuation として `details` にだけ残る
- JSON diagnostic data に `missing_package` / `imported_by` / `add_command` がない

単体testでも同じ2行入力に対し、messageが `run \`go get ...\`` を含まないことを確認した。

## 実装

- `build.GoToolDiagnostics` が missing `go.sum` entry と indented `go get` continuation の両方を確認したときだけ、messageへ `run \`go get ...\`` を畳み込む
- JSON diagnostic data に `missing_package`・`add_command`・（Goが報告したとき）`imported_by` を載せる。raw tool output と details は残し、remediation lineがない場合はmessageを書き換えない
- text/json両formatのCLI testを追加した
- `spec.md`、E0001 explanation、`gom-agent-guide` diagnostics reference、migration guideを同じ語彙へ同期した

## 検証

```sh
go test ./internal/build -run TestGoToolDiagnosticsMissingGoSumAction -count=1
go test ./cmd/gom -run TestTestMissingGoSumDiagnostic -count=1
```

pass。完了前に `gofmt -l .`（空）、`go vet ./...`、`go test ./...` も通した。手動のclean module reproでは text output が次の1行で始まることを確認した。

```text
error[E0001]: missing go.sum entry for github.com/google/go-cmp/cmp; run `go get github.com/podhmo/gom/rt/testutil@v0.0.0`
```

開発checkoutでは `@v0.0.0` になる。release installでは `gom init` が書いたtoolchain versionへ対応した `@vX.Y.Z` がGoの出力に入る。

## 残件・scope外

- dependency resolution自体は変えていない。`gom init`がtestutil依存を事前取得するか、`go mod tidy`へ自動誘導するかはopen questionのまま
- Goが `go get` 以外のremediationを出す形、network/module proxy起因の失敗はこのlaneの narrow rewrite 対象外。raw message/detailsを残す
