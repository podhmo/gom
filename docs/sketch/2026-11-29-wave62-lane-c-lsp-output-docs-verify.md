# wave62 lane C: LSP 前提の診断出力文書整理 検証

- 日付: 2026-11-29
- 状態: 検証記録（規範ではない）
- lane scope: spec/design/diag comment の文書・comment 修正。仕様変更なし

## 変更

- spec §12
  - 出力形式の列挙から LSP を外し、現行の JSON Lines / text が内部診断データの変換である形へ修正
  - 位置規則は byte offset を正、現行出力の列は Unicode codepoint と明示
  - UTF-16 など別座標系は「将来出力を追加する場合の変換先」という条件付き記述へ変更
- design §2.3
  - 現行 renderer を JSON Lines / text と明記
  - 将来の SARIF/editor integration も内部表現からの変換とする方針は維持
  - LSP は wave24 lane C で撤回済みで現行出力面にないことを decision へのリンク付きで明記
- `internal/diag`
  - package comment と `Diagnostic` comment の `JSON Lines, text, LSP` を現行 2 出力へ修正
  - UTF-16 conversion helper の comment は、現行 JSON/text では使わない future conversion helper として説明
  - test comment から LSP 固有表現を除去

## 確認

- `rg -n "LSP|Language Server|language server|lsp" docs/spec.md docs/design.md internal/diag` で残るのは design §2.3 の撤回済み注記だけ
- free text sanitization の記述は変更していない。JSON payload/`data`/fix edit text/test output を sanitize しない境界と矛盾しない
- `PosUTF16` / `ResolveUTF16` / `OffsetUTF16` の実装と test は削除していない。現行出力で使わないが、将来の UTF-16 座標系出力に備えた conversion helper として comment 上の位置づけだけを修正した
- `go test ./internal/diag` — pass

## 残件

- LSP を復帰するかどうかは今回の対象外。復帰する場合は client capability、plaintext/markup context、UTF-16 座標変換を含めて別 decision にする
- UTF-16 helper は現行 production caller がない。dead API を残すか自体は本 lane の文書整理 scope 外
