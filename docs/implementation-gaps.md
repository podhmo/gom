# 仕様・実装・文書のずれ

このリポジトリで見つけた「こことここがずれている」を残す台帳。
セッションをまたいで使う。仕様と実装だけでなく、文書同士、評価器と
生成コード、説明とテストのずれも含む。この台帳自体は規範ではない。

## 使い方

- 見つけたら末尾に `- [ ] **短い説明**` と該当箇所へのリンクを足すだけでよい。
  原因・優先度・修正方針・担当・番号付けは登録の条件にしない。
  未確認なら「未確認」と書いて登録してよい。既存項目があれば追記する。
- 解消したら `[x]` にし、「何を合わせたか」と検証・変更へのリンクを1行足す。
  作業中という理由だけでは解消扱いにしない。`[x]` 項目は定期的に
  [implementation-gaps-archive.md](implementation-gaps-archive.md) へ移し、live 台帳には未解消だけを残す。
- ここで正しい側を決めない。規範の所在は [AGENTS.md](../AGENTS.md) に従う。
  決定が必要なら decisions の draft → prototype → 検証の手順を使う。
- 実装する作業は [TODO.md](../TODO.md)、詳しい懸念・検証は problems / sketch に置き、
  台帳からリンクする。同じ説明を長く複製しない。台帳だけのメモでもよい。
- 未解消だけを探すときは `rg '^- \[ \]' docs/implementation-gaps.md`。

追記例: `- [ ] **短い説明**: A にはこう書かれているが、B ではこうなっている。`
次の行に `[仕様](spec.md)`、`[実装](../internal/goimport/mapping.go)` などの参照を足す。

## 記録

以下は実装・実行検証で発見、または関連資料から確認したもの。
未解消項目は網羅的な未実装機能一覧ではない。

- [x] **abstract type の説明が Go consumer 側の表現露出をまたいでいる**: `skills/idiomatic-gom/SKILL.md` は `.gomi` が handwritten Go callers が見て構築できるものも決める境界として説明しつつ、abstract type を「bypass できない」invariant 境界のように案内する。一方 spec 8.7 は record field を exported field として公開し、1 field record は conversion 可能な defined type とする。Gom consumer には隠れても Go consumer には隠れない。調査メモ: [visibility exploration](sketch/ja/2026-12-17-visibility-control-exploration.md)。wave109 lane Lとして採択。[lane L監査](sketch/2026-12-29-wave109-lane-l-visibility-gaps-audit.md)ではdocs修正`DOC-ABSTRACT-GO-SURFACE-1`を残件として切り分け。wave110 lane Eとして採択。
  解消: spec §7/§8.7、idiomatic-gom、gom-agent-guide、対象tutorial/exampleへ3層（Gom import visibility / type oracle / generated Go physical surface）を明記し、abstractはGom consumer向けrepresentation hidingであってGo ABI hidingではないことへ揃えた。検証: [wave110 lane E検証](sketch/2026-12-29-wave110-lane-e-abstract-go-surface-verify.md)。
- [ ] **`@method` と `.gomi` private claim の Go method surface が未明確**: spec 8.9 は `.gomi` で宣言された method 名が契約になると述べるが、`.gomi` から外した `@method` implementation が generated Go method を export し続けるかは明確でない。selfish#52 では private claim 化しても generated Go method が残り、Gom importer 側の interface satisfaction だけが失われた。visibility list と Go interop type oracle のどちらを `.gomi` の責務とみなすかを仕様化する必要がある。調査メモ: [visibility exploration](sketch/ja/2026-12-17-visibility-control-exploration.md)。wave109 lane Lとして採択。[lane L監査](sketch/2026-12-29-wave109-lane-l-visibility-gaps-audit.md)ではprivate claimがmethod oracleを構成しないこと、positive-only lane E/Fの保存責務、残るoracle-only/surface report論点を切り分け。
- [x] **`internal/build` の package comment がキャッシュ配置について実装とずれている**: `internal/build/doc.go` は前半で package graph / caching を package build の責務と述べつつ、後半では両方が未実装で `cmd/gom` が thin layerとも述べる。採用済み decision は永続 build cache を driver (`cmd/gom`) 側に置き、実装も `cmd/gom/buildcache.go` が担う。design.md は今回修正したが、Go package comment 側は未修正。wave110 lane Dとして採択。
  解消: package commentをdriver側cache配置へ合わせ、`internal/build`の責務を1 package compile unitのpipelineへ限定。検証: [wave110 lane D検証](sketch/2026-12-29-wave110-lane-d-build-package-comment-verify.md)。
  参照: [incremental build cache decision](decisions/2026-11-18-incremental-build-cache.md)、[internal/build/doc.go](../internal/build/doc.go)。
- [x] **`gom schema` の concept category enum に `concurrency` がない**: 実際の `gom explain --concepts` 出力には `category: "concurrency"` の concept が含まれ、spec 12.3 も controlled vocabulary に含める。一方 `internal/diag/schema.go` が出力する JSON Schema の category enum は `syntax` / `types` / `go-interop` / `packages` / `tooling` のみで、`concurrency` を受理しない。wave110 lane Cとして採択。
  解消: schema enumへ`concurrency`を追加し、catalogのemit categoryをschemaが受理することを`TestSchemaConceptCategoryEnum`で固定。検証: [wave110 lane C検証](sketch/2026-12-29-wave110-lane-c-schema-concurrency-verify.md)。
  参照: [spec.md](spec.md)、[internal/diag/schema.go](../internal/diag/schema.go)、[internal/diag/concept_test.go](../internal/diag/concept_test.go)。
