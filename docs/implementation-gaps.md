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
- [x] **qualified record literalのtype名がinspect definitionへ進めない**: spec §12のtype-hit modelではtype expression位置をhitするが、`ast.BadExpr { ... }` の `BadExpr` 位置ではouter expression型 `Ptr ...BadExpr` が返るだけでsymbol/definitionがなく、`peek-def` はexit 1になる。観測: [wave82 lane A検証](sketch/2026-12-03-wave82-lane-a-inspect-dogfood-verify.md) 解消: type hitをexpression hitよりstrictに小さいspanで優先するようhit選択を修正（wave83 lane A、[検証](sketch/2026-12-04-wave83-lane-a-record-type-hit-verify.md)）
- [x] **builtin `Option` constructorにinspect definitionがない**: `Some` / `None` のexpression/patternではconstructor symbolkindと型は返るがdefinitionがない。`Option` はcompiler-registered builtin representationで `.gomi` に通常のsum declarationがなく、implementation jumpの対象declarationを持たない。観測: [wave82 lane A検証](sketch/2026-12-03-wave82-lane-a-inspect-dogfood-verify.md) 解消: compiler-owned logical declaration source `stdlib/prelude.gom` をdefinitionに持たせる（wave83 lane B、[decision](decisions/2026-12-04-builtin-ctor-definition-source.md)、[検証](sketch/2026-12-04-wave83-lane-b-option-ctor-def-verify.md)）
