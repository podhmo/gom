# `GOM_REPORT_FORMAT` でcompiler reportの既定formatを切り替える

- 状態: 採用（実装・検証した — [検証](../sketch/2026-12-04-wave87-lane-e-report-format-env-verify.md)）
- 日付: 2026-12-04

## Context

compiler reportの出力形式はJSON Linesが既定で、人間向けには各commandの`-format text`が必要だった。繰り返し人間が読む用途では毎回のflag指定が煩雑である。wave87 lane Eとして、podhmoは「`-format`最優先、envは既定値。不正なenv値はwarningを出してjsonへfallback」を指定した。

## Decision

環境変数`GOM_REPORT_FORMAT`に`json`または`text`を設定すると、`-format`を持つcompiler report commandの既定formatをその値へ変える。優先順位は次のとおり。

1. 明示した`-format`
2. 有効な`GOM_REPORT_FORMAT`
3. `json`

envが空なら既定の`json`のままとする。envが`json`/`text`以外なら、そのcommandのstderrへwarningを出し、formatは`json`へfallbackする。ただし`-format`が明示されているときはenvを読む必要がないためwarningも出さない。値の大小文字は正規化しない。

対象は`-format`を持つcompiler report command全体とする: `gom build` / `check` / `test` / `run` / `fix` / `fmt` / `info` / `explain` / `dump`。`gom schema`や`gom inspect --json`のようにformat flagを持たない出力は対象外である。

## Alternatives

- **`GOM_OUTPUT_STYLE` / `GOM_OUTPUT_FORMAT`**: outputは生成物全体を連想させる。対象はcompiler reportなので`REPORT`を使う。
- **invalid envをusage errorにする**: envはshell profileなどに残り得るため、全commandを使えなくするほうが害が大きい。warningして安全側のJSONへ落とす。
- **commandごとに個別実装する**: 優先順位やwarningがずれやすい。`cmd/gom`の共通helperで`-format` flagを定義する。

## Consequences

- spec 12章と`gom-agent-guide`がenv semanticsを説明する。
- CLI実装は`reportFormatFlag` / `warnInvalidReportFormatEnv`に集約する。
- 既存のJSON Lines契約はenv未設定時と同じで、machine consumerへの既定は変わらない。
