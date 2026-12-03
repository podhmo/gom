# wave77 lane B1 `gom info` ADT payload括弧落ち修正 検証

- 日付: 2026-12-03
- lane: wave77 B1
- 対象: `GOMI-PTR-PAYLOAD`

## 実施

`gom info` の `.gomi` draft で、sum variant の positional payloadが型 applicationのとき括弧を落としていた問題を修正した。例えば `type X = | A (Ptr Y)` は従来 `| A Ptr Y` と出力され、これは interface として読み直すと `Ptr` へ型引数を渡さない別構文になっていた。

`internal/iface/draft.go` の positional payload renderingを、型 constructor引数と同じ precedence context (`precArg`) で出力するようにした。named/labeled payload `(name: T)` / `(~label: T)` は括弧内なので従来どおり `precTop` のまま。

## red / green

1. `TestInfoDraftParenthesizesAppliedPositionalPayload` を先に追加し、`go test ./cmd/gom -run TestInfoDraftParenthesizesAppliedPositionalPayload -count=1` が `draft dropped positional payload parentheses` で failし、実際の出力が `| A Ptr Y` であることを確認した
2. positional payloadを `precArg` でrenderする修正を入れた
3. 同じtestがpassし、`gom info`で生成した `.gomi` をそのまま `gom check` できることを確認した

## 検証コマンド

- `go test ./cmd/gom -run TestInfoDraftParenthesizesAppliedPositionalPayload -count=1`
- `go test ./cmd/gom ./internal/iface -count=1`
- repo 全体: `gofmt -l .`、`go vet ./...`、`go test ./...`

## 残件

なし。
