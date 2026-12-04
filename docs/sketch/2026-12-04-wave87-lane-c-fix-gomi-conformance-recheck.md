# wave87 lane C: `gom fix`の`.gomi`適合検査 再評価

- 日付: 2026-12-04
- 対象: wave87 lane C（小・調査）
- 入力: [gomi-conformance-in-gom-fix](../decisions/2026-11-05-gomi-conformance-in-gom-fix.md)、[wave87 prompts](2026-12-04-wave87-prompts.md)

## 結論

`gom fix`では`.gomi`適合検査を走らせない現行を維持する。定期再評価は終了し、interface診断へsafe fixが入る変更だけを再検討トリガーにする。

## 確認

### `gom fix`の経路

`cmd/gom/tooling.go`の`runFix`は`compileInputs`のdiagnosticsを`planFixes`へ渡し、`planFixes`は`ApplicabilitySafe`かつeditを持つfixだけを適用する。`checkInterfaces`は呼ばれていない。streamは`applied`と`summary`だけで、diagnosticsを表示しない。

### safe fixの現状

production codeで`ApplicabilitySafe`を付けるのは次の2系統だけだった。

- E0402: 非Unit値を落とす文を`ignore (...)`で包むfix
- E0201: 未importのstdlib module qualifierへdefault short-name importを挿入するfix

wave43時点からE0201のimport safe fixは増えているが、interface診断側の状況は変わっていない。`internal/iface/compare.go`のE0603、`cmd/gom/iface.go`のE0601/E0604、interface compile diagnosticsには`diag.Fix`がない。

### 観測差

仮に`gom fix`で`checkInterfaces`を走らせても、E0601/E0603/E0604はsafe fixを持たないため`planFixes`で落ちる。`applied`も`summary.outputs`も変わらず、終了コードも変えない設計なら利用者から見える差はない。逆にdiagnosticsをstreamへ混ぜたり、summary errorへ数えたりすると`gom fix`のrepair toolとしての契約を壊す。

## 判断

定期再評価を終了する。triggerは明確で、interface診断にsafe fixが入ったときだけ再検討すればよい。採用時の形は従来のdecisionどおり、diagnosticsは`planFixes`へだけ供給し、`gom fix`のstreamへ出さず、壊れたcontractでfix applyをgateしない。

## 検証

調査のみで実装変更はない。確認対象:

- `cmd/gom/tooling.go`: `runFix`と`planFixes`
- `cmd/gom/iface.go`: `checkInterfaces`、E0601/E0604
- `internal/iface/compare.go`: E0603
- `internal/check/expr_control.go` / `internal/resolve/importfix.go`: productionのsafe fix

## scope外・残件

- E0601/E0603/E0604へsafe fixを付ける設計そのもの
- `gom info`をsafe fixとして呼ぶかの検討（subprocessではなくcompiler内部editとして表現できるかが未設計）
