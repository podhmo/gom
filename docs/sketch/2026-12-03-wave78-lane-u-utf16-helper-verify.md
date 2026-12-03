# wave78 lane U UTF-16 diagnostic position helper の dead API 整理

- 日付: 2026-12-03
- lane: wave78 U
- 対象: `internal/diag` の UTF-16 conversion helper の存否

## 調査

`rg PosUTF16|OffsetUTF16|ResolveUTF16 --type go` で production caller を検索: **0件**（定義と test のみ）。現行の JSON Lines / text renderer は `Pos` / `Resolve`（Unicode code point 列）だけを使う。LSP は wave24 lane C で撤回済みで復帰 decision はない。

## 実装

[utf16-position-helper-removal](../decisions/2026-12-03-utf16-position-helper-removal.md) に従い削除した。

- `LineIndex.PosUTF16` / `OffsetUTF16` / `ResolveUTF16` / `utf16Len` を削除
- `pos` helper は code point 固定へ単純化（colWidth パラメータ撤去）
- `position.go` の Pos/SpanPos comment から UTF-16 変換への言及を除去
- `lineindex_test.go` の `TestLineIndexPosUTF16` / `TestLineIndexOffsetUTF16`（round-trip 含む）を削除

spec §12 / design §2.3 の「UTF-16 など別座標系は将来出力追加時にオフセットから変換する」という規則記述は変換 helper の存在を意味しないため据え置き。

## checks

- `gofmt -l internal/diag` — 空
- `go vet ./internal/diag` — pass
- `go test ./internal/diag` — pass
- `rg PosUTF16|OffsetUTF16|ResolveUTF16|utf16Len` — 0件
