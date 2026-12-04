# `_test.gom` 移行のstale generated artifactはgom testが削除する

- 状態: 採用（prototype検証済み、検証: [sketch](../sketch/2026-12-04-wave85-lane-g-stale-test-artifact-verify.md)）
- 日付: 2026-12-04

## Problem

file-level test導入前のcompilerは `<base>_test.gom` から `<base>_test_test.go` を生成した。現行compilerは `<base>_test.gom` 全体をtest-only sourceとして自然な `<base>_test.go` へ生成する。移行後に古い `<base>_test_test.go` が残ると、新旧両方のgenerated fileが同じ `Test*` を定義し、Go側は `redeclared in this block` を報告する。利用者にはGom側の原因が見えにくい。

## Decision

`gom test` は `<base>_test.gom` を処理するとき、gom generated markerを持つ `<base>_test_test.go` をstale artifactとして削除する。markerのないfileは手書きとみなし、従来どおり触れない。

warningやcleanup候補の表示だけにはしない。compiler-generated artifactの旧layoutであり、利用者が保持する意味はない。既存の「テストを持たなくなった `.gom` のgenerated test fileを消す」規則と同じ safety boundary で自動削除できる。

## 採らなかった案

### warningだけ出す

不採用。warningを読んで手動削除する必要があり、移行コストが残る。generated markerがあるfileはcompiler-owned artifactなので安全に削除できる。

### 何もしない

不採用。goast再評価で実際に `Test*` redeclarationを観測しており、エラーメッセージだけでは旧layout artifactの存在に気付きにくい。

## 影響

`_test.gom` を `gom test` へ通すだけで旧layoutのgenerated artifactが消え、新旧outputのredeclarationを避けられる。手書きfileは削除しない。`gom build` はfile-level test sourceをproduction outputへ書かない規則のままで、このcleanup責務はtest runner側に置く。

## Verification

wave85 lane Gとして、`basic_test.gom` とgom-generated marker付きの `basic_test_test.go` を置き、`gom test` が旧fileを削除してtest成功へ進むことを確認した。実装前はGoのredeclaration errorでredだった。詳細は [検証レポート](../sketch/2026-12-04-wave85-lane-g-stale-test-artifact-verify.md)。
