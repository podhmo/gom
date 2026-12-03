# UTF-16 diagnostic position helper は残さず削除する

- 状態: 採用・実装済み（wave78 lane U）
- 日付: 2026-12-03

## Problem

`internal/diag` の `LineIndex.PosUTF16` / `OffsetUTF16` / `ResolveUTF16` は UTF-16 code unit 座標系の変換 helper だが、production caller が1件もない。wave62 lane C で LSP 前提の文書を現行 JSON/text renderer へ揃えた際、dead API を残すかどうかは open question として残った。

## Decision

**削除する**。将来 UTF-16 座標系の出力（LSP 等）を追加するときに必要になれば、そのときに再実装する。

## 理由

- v0.1.0 は初リリースであり後方互換性の制約はない。加えて `internal/diag` は internal package で利用者面の API ですらない
- 実装は surrogate pair の幅計算と inverse mapping だけの小さい純粋関数で、test ごと git history に残る。将来 LSP を復帰する場合の再実装 cost はほぼゼロ
- LSP は wave24 lane C で撤回済みで、復帰 decision も需要もない。復帰するか分からない出力のために変換 helper と round-trip test を保守し続ける方が cost になる
- dead API が残ると「使われている座標系」という誤ったシグナルを reader へ出す

## Verification

wave78 lane Uの実装検証。詳細は [検証レポート](../sketch/2026-12-03-wave78-lane-u-utf16-helper-verify.md)。
