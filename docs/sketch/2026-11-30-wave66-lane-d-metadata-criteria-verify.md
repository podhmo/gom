# wave66 lane D: `@`-attribute / `//gom:` directive 選択基準 調査

- 日付: 2026-11-30
- lane scope: 実装しない。宣言 semantics/codegen 本体、`.gomi` interface metadata、診断 suppression、file-scope/declaration-attached、machine-written/author-written、`//gom:embed` の例外性を整理し decision まで行う

## 調査した正本

- attribute catalog: `docs/spec.md` §1（`@test` / `@tailrec` / `@extern` / `@method`、未知は E0204）
- directive catalog: `docs/spec.md` 付録 A
- 個別 decision: strict mode、scope escape、result taint、mutable structures、gomi abstract/private carry、record field struct tag、extern backing、embed 関係
- scanner/reader: `internal/diag/allow.go`、`internal/iface/noescape.go`、`internal/iface/notaint.go`

## 分類結果

主な軸は「author-written か machine-written か」ではなく、**metadata が declaration そのものの意味を作るか**だった。

- `@` は author が `.gom` declaration に書く semantic/codegen contract: `@test`、`@tailrec`、`@extern`、`@method`
- `.gomi` metadata は interface artifact の事実なので author-written でも `//gom:`: `mutable`、`abstract`、`private`
- machine-written inference の import 側伝播も `//gom:`: `noescape`、`result-notaint`
- diagnostic policy は program semantics を変えないので `//gom:`: `allow`
- `embed` は唯一 `.gom` 内 declaration-attached codegen directive だが、`//go:embed` の mirror なので例外と読むのが自然

詳細な選択基準と却下した単純境界は [decision](../decisions/2026-11-30-metadata-attribute-directive-boundary.md) に記録した。

## 実装しなかったこと

- 構文変更、新しい attribute/directive、unknown directive の診断追加
- 既存 metadata の移動
- `.gomi` grammar の変更

## 残件

- unknown `//gom:` directive 全般を診断するかは今回決めていない。選択基準では `@` の方が parser の closed vocabulary による綴り検査を得やすい点だけを確認した
- `@` の引数文法をどこまで複雑に許すかは、具体 proposal が出たときに decision ごと決める
