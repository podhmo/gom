# wave61 lane F: DIAG-4 diagnostic text sanitization 検証

- 日付: 2026-11-29
- 状態: 検証記録（規範ではない）
- lane scope: text renderer sanitization 実装。JSON payload/data は変更しない

## 実装

- text renderer が human-facing free text を source snippet と同じ terminal-control policy へ通すようにした
  - `message`
  - `details` の label/lines
  - `notes`
  - fix title
  - `labels[].message`
- C0 control は Unicode control picture、DEL は `␡`、C1 control は `�`
- tab は source snippet と同じく 4 空白へ展開
- note/fix title の newline は内部表現・JSON payload へ手を入れず、text renderer で `␊` へ置き換える。これにより continuation indent を使った診断構造 injection を防ぐ
- JSON Lines payload、`data`、fix edit text、test output は sanitize しない

## fixture / 検証

- `internal/diag` renderer fixture
  - message/detail/note/fix/label に ESC・DEL・C1・tab・newline を混入
  - text output が visible replacement を持ち、raw terminal control を含まないことを確認
  - newline が continuation line を作らないことを確認
- E0603 struct tag end-to-end fixture
  - implementation tag `json:"a<ESC>[2Kb"` / interface tag `json:"safe"` の mismatch を `gom check -format text` で確認
  - text outputに raw ESC が残らず `␛[2K` になることを確認
  - JSON output の message/data.implementation_tag が exact control text を保つことを確認
- 既存 `TestWriteTextNotesAndFixes` は旧来の newline continuation を pin していたため、新規則どおり `␊` 表示へ更新
- `go test ./internal/diag ./cmd/gom` — pass
- spec §12、design §2.3、decision、decision index を同期

## 残件

- attacker-controlled text 経路の網羅的棚卸しは lane scope外。struct tag 経路は end-to-end で固定
- LSP は現行提供面にないため責任分界は従来どおり留保
