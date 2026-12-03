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
- [x] **`gom inspect` で module qualifier 自体の hover type が `?a` になる（未確認・要分類）**: 解消（wave79 lane C）— module qualifierはtypeを持たないので `type` を省略しsymbolだけ返すよう修正。`fmt.Println`のqualifierでも再現確認。spec §12に明記、test `TestInspectHoverModuleQualifierOmitsType` でpin: `examples/module-layout` で `textkit` の qualifier 位置へ hover すると module symbol の型が `?a` と表示される。spec は exact position の最小 typed expression/binder を返すとあり、module qualifier の扱いは明記がない。退行ではないが inspect UX として改善余地。観測は [wave78 lane I2検証](sketch/2026-12-03-wave78-lane-i2-inspect-dogfood-verify.md)
- [x] **`x_test.gom` は test-only の `x_test.go` を生成する filename conditional（未確認・要分類）**: 解消（wave80 lane A）— `_test` suffixの `.gom` をfile-level test-only sourceとして受け入れ、production/test visibilityとgenerated output ownershipをGo側の `_test.go` semanticsへ揃えるdecisionを採用。ordinary fileのcompiler-internal test halfは `__internal_test.go` に分離した。spec §5・E0005 fixture・[decision](decisions/2026-12-03-test-only-gom-file-semantics.md)・[検証](sketch/2026-12-03-wave80-lane-a-test-gom-verify.md)を参照。元の観測: wave79 lane Bで `_GOOS`/`_GOARCH` suffixはE0004拒否にしたが、`_test` suffixはGoではtest-only fileの意味を持ち、同じ構造の齟齬が残っていた
- [x] **editor 向け構文定義が `@method`・receiver-first fn・blank Go import など現行構文に追従していなかった**: [spec](spec.md) / [EBNF](grammar.ebnf) には `@method(GoName)`、receiver-first method signature、`.gomi` の type alias、`import go _`、属性後の明示的な区切り、test-only builtin の `snapshot` がある一方、[tree-sitter grammar](../tree-sitter-gom/grammar.js) と [emacs mode](../editor/emacs/gom-mode.el) が不足していた。Emacs の regexp fallback でも receiver-first method名と type alias が font-lock / imenu に出ていなかった。2026-12-03 に両者と EBNF の `.gomi` 側を現行構文へ同期し、`tree-sitter test`（39/39）と `go test ./...` で確認した。
- [ ] **builtin moduleのimplementation jumpがcwd依存になる**: spec §12は `.gomi` と同じdirectoryにparse可能な `.gom` implementationがあればjumpするとあるが、`List` / `Result` などbuiltin moduleではdefinition pathが `stdlib/list/list.gomi` のようなlogical relative pathになり、tutorial directoryからは `.gomi` fallback、repo rootからは `.gom` jumpになる。同じsource位置で結果が変わる。観測: [wave80 lane B検証](sketch/2026-12-03-wave80-lane-b-inspect-jump-dogfood-verify.md)、[実装](../cmd/gom/inspect.go)
- [ ] **function-valued / generalized `let` がimplementation jumpで `.gomi` fallbackする**: spec §12はjump対象に `let` を含むが、`testdata/multifile` の `twice` / `empty` / `ident` はimplementationに同名 `let` 宣言がありながら `.gomi` fallbackする。consumer側symbolがfunction kindになり、matcherが `fn` declarationだけを探すため。観測: [wave80 lane B検証](sketch/2026-12-03-wave80-lane-b-inspect-jump-dogfood-verify.md)
- [ ] **type annotation / constructor pattern位置でimplementation jumpへ入れない**: spec §12はimplementation jump対象にtypeとsum variant constructorを含むが、`shapes.Shape` のtype annotation位置は `found:false`、`match` 腕の `shapes.Circle` / `shapes.Rect` 位置はconstructorではなく外側match expressionへhitする。value positionのconstructor使用ではjumpできる。観測: [wave80 lane B検証](sketch/2026-12-03-wave80-lane-b-inspect-jump-dogfood-verify.md)
