# wave87 lane E: `GOM_REPORT_FORMAT` 実装検証

- 日付: 2026-12-04
- 対象: wave87 lane E
- decision: [report-format-env](../decisions/2026-12-04-report-format-env.md)

## 実装

`cmd/gom`に`reportFormatFlag` / `warnInvalidReportFormatEnv`を追加し、`-format`を持つcompiler report command全員で共有する。

対象:

- `gom build`
- `gom check`
- `gom test`
- `gom run`
- `gom fix`
- `gom fmt`
- `gom info`
- `gom explain`
- `gom dump`

優先順位:

1. 明示した`-format`
2. 有効な`GOM_REPORT_FORMAT`（`json` / `text`）
3. `json`

invalidなenv値は`-format`未指定のときだけstderr warningを出し、JSONへfallbackする。`-format`明示時はenvを使わずwarningも出さない。大小文字は正規化しない。

## red/green

先に加えたCLI regression testsは初回実装後に通過した。

- `TestCheckReportFormatEnvDefaultsToText`
- `TestCheckFormatFlagOverridesReportFormatEnv`
- `TestCheckInvalidReportFormatEnvWarnsAndFallsBack`
- `TestCheckInvalidReportFormatEnvDoesNotWarnWhenFlagWins`

確認コマンド:

```sh
go test ./cmd/gom -run 'TestCheck.*ReportFormatEnv|TestCheckFormatFlagOverrides' -count=1
```

結果: pass。

## 文書

- spec 12章に`GOM_REPORT_FORMAT` semanticsを追加
- `gom-agent-guide`のcommand table / diagnostics referenceへ反映

## 検証

```sh
go test ./cmd/gom -count=1
```

結果: pass（9.454s）。

## scope外

- `gom inspect --json`や`gom schema`など`-format`を持たない出力
- `GOM_REPORT_FORMAT`以外のoutput関連env一般化
- invalid env warning自体のJSON diagnostic化（現行のCLI usage warningと同じくstderrのplain text）
