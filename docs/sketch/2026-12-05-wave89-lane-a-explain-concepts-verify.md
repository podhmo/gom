# wave89 lane A: `gom explain` concept catalog/search 実装検証

- 日付: 2026-12-05
- lane: A（`gom explain` concept catalog/searchを実装する）
- prompts: [2026-12-04-wave89-prompts.md](2026-12-04-wave89-prompts.md)
- 状態: 実装検証記録（規範ではない）

## 実施内容

wave88 lane Bの[decision](../decisions/2026-12-04-explain-concept-catalog-design.md)に従い、`gom explain`へ小さい concept catalog/searchを additive に追加した。

- `--concept CONCEPT`: id/title/aliasのexact lookup（大小文字を区別しない）。複数指定可
- `--search QUERY`: id/title/aliases/summary/keywordsへのcase-insensitive substring search。catalog順で返す。複数queryはquery順に集めてidでdedupする
- `--concepts`: concept index。JSONでは全concept object、textではid/title一覧
- JSONの新kind `concept`とschema定義を追加
- seed catalogはsyntax/types/go-interop/packages/toolingの14件。長文を複製せず、spec/guide/related error code/exampleへのpointer中心にした
- positional error codeとconcept flagの同時指定はusage error。実装上の追加境界として、`--concept` / `--search` / `--concepts`の異なるmode同士の同時指定もusage errorにした（同一modeの`--concept`/`--search`の繰り返しは許可）

既存のpositional error code、bare `gom explain`、`kind:"explanation"`のwire shapeは変えていない。

## red-first

実装前に`cmd/gom/cli_test.go`へconcept lookup/search/index/errorのテストを追加し、`go test ./cmd/gom -run 'TestExplainConcept' -count=1`が`flag provided but not defined: -concept`で失敗することを確認した。その後catalog、renderer、CLI、schemaを実装してgreenにした。

## 検証

- `go test ./internal/diag -count=1`: pass
- `go test ./cmd/gom -count=1`: pass
- `go generate ./internal/tool/decisionsdoc`: pass（decision状態変更に伴うREADME再生成）

wave全体の完了前確認（`gofmt` / `go vet` / `go test ./...` / sumtype / staticcheck）は最終closeout前に再実行する。

## 残件・対象外

- compile error textや`gom inspect`からconceptを自動提示する仕組みはwave89 lane Aの対象外。promptsどおり、concept catalog実装後に個別評価する
- error code explanation側からconcept idへの逆向き参照は追加していない。初回はconcept側の`related_codes`だけに限定した
- guide長文の同期（concept検索の使い方の利用者向け導線）はwave締め作業で確認する
