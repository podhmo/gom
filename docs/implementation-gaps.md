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

以下は 2026-11-03 の実装・実行検証で発見、または関連資料から確認したもの。
未解消項目は網羅的な未実装機能一覧ではない。
- [x] **builtin moduleのimplementation jumpがcwd依存になる**: spec §12は `.gomi` と同じdirectoryにparse可能な `.gom` implementationがあればjumpするとあるが、`List` / `Result` などbuiltin moduleではdefinition pathが `stdlib/list/list.gomi` のようなlogical relative pathになり、tutorial directoryからは `.gomi` fallback、repo rootからは `.gom` jumpになっていた。wave81 lane Bでbuiltin implementationをtoolchain binaryへembedし、常に `stdlib/<pkg>/<pkg>.gom` へjumpするようにした。検証: [wave81 lane B検証](sketch/2026-12-03-wave81-lane-b-builtin-jump-verify.md)、[decision](decisions/2026-12-03-builtin-inspect-implementation-embedding.md)
- [x] **function-valued / generalized `let` がimplementation jumpで `.gomi` fallbackする**: spec §12はjump対象に `let` を含むが、`testdata/multifile` の `twice` / `empty` / `ident` はimplementationに同名 `let` 宣言がありながら `.gomi` fallbackしていた。consumer側symbolがfunction kindになり、matcherが `fn` declarationだけを探すためだった。wave81 lane Cで `KindFunc` symbolに対して同名 `let` declarationもimplementation jump候補にした。検証: [wave81 lane C検証](sketch/2026-12-03-wave81-lane-c-let-jump-verify.md)
- [x] **type annotation / constructor pattern位置でimplementation jumpへ入れない**: spec §12はimplementation jump対象にtypeとsum variant constructorを含むが、`shapes.Shape` のtype annotation位置は `found:false`、`match` 腕の `shapes.Circle` / `shapes.Rect` 位置はconstructorではなく外側match expressionへhitしていた。wave81 lane Dでconstructor patternをtyped hit化し、type/typevar occurrenceをresolved syntax overlayでhitするmodelにした。検証: [wave81 lane D検証](sketch/2026-12-03-wave81-lane-d-inspect-hit-model-verify.md)、[decision](decisions/2026-12-03-inspect-type-and-pattern-hit-model.md)
- [x] **guideの`_test.gom` filename ruleがwave80仕様とずれる**: spec §3/§10は `x_test.gom` をfile-level test-only sourceとして受け入れ、`__internal_test` suffixだけをE0005で拒否するとあるが、guideは `_test` で終わる `.gom` を一律E0005で拒否すると書いていた。wave81 lane Aでguideをspec側へ合わせた。観測: [spec](spec.md)、[guide SKILL](../skills/gom-agent-guide/SKILL.md)、[project-layout](../skills/gom-agent-guide/references/project-layout.md)
