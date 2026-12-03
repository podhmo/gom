# wave83 lane B: builtin `Option` constructor definitionの扱い

- 日付: 2026-12-04
- lane: wave83 B
- decision: [builtin-ctor-definition-source](../decisions/2026-12-04-builtin-ctor-definition-source.md)

## 調査

`Some` / `None` / `Ok` / `Err` は `internal/resolve` の `builtinScope` が作る bare な `KindCtor` symbol で、`Def` を持たなかった。型 `Option` / `Result` も同様。一方で spec §3.1 はこれらを「標準ライブラリで定義された通常の sum type」と説明し、§3.2 が `type Option a = | Some a | None` の宣言形を canonical に示す。つまり declaration の *形* は canonically 存在するが、source identity を持つ場所がなかった。

definition を持たせる実装 cost の見積もり:

1. embedded logical source 1 file（`stdlib/prelude.gom`）に spec §3.2 の宣言形を写す
2. `builtinScope` で type/ctor symbol の `Def` に parse 済み node（TypeDecl / Variant）を配線する — file-declared sum と同じ node 種なので inspect 側の変更不要
3. bytes を diagnostic/inspect の resolver へ note する1行

`Def` の consumer 監査: `internal/check`・`lower`・`pattern` で `.Def` を読む箇所は `*syntax.FnDecl` への type assertion（FnDecl にしかマッチしない）か `DefSpan()` の位置情報のみで、constructor/type symbol に非nil Def が入っても意味解釈の経路は変わらない。`pattern/narrowing.go` の `Def == nil` チェックは変数 symbol 対象で constructor は無関係。

## 実装

- `internal/resolve/prelude.gom`: `Option` / `Result` の sum declaration と doc comment。positional payload（`Some a` / `Ok a` / `Err e`）は spec §3.2 の表記どおり
- `internal/resolve/prelude.go`: embed + 1回だけ parse。`BuiltinPreludeSource` が logical path と bytes を返す。宣言・variant の lookup は panic ベース（toolchain 同梱物なので parse/lookup 失敗は broken toolchain）
- `internal/resolve/scope.go`: `builtinScope` で `Option` / `Result` type symbol と 4 constructor symbol の `Def` を配線
- `cmd/gom/cli.go`: `compileOptions` で embedded stdlib source と同じく prelude bytes を `gomi.note` する
- `cmd/gom/inspect.go`: `inspectDoc` が `*syntax.Variant` の doc を返すようにした（file-declared constructor の definition doc もこれで返るようになる）

## 検証

1. red: `go test ./cmd/gom -run TestInspectHoverBuiltinOptionConstructorDefinition` を先に追加し、definition 不在で fail することを確認
2. green: 修正後 PASS。`peek-def` は `Some` から `stdlib/prelude.gom` の variant declaration（line 16）へ jump し、doc comment を返す
3. 回帰: `go test ./...` 全件 PASS。spec fixture の診断 JSON へ builtin definition 位置が紛れ込む懸念があったが、既存 fixture の期待値は変わらなかった
4. `go vet ./...` / `gofmt` / sumtype / staticcheck は完了条件で確認

## 残件

- `Int` / `List` など他の builtin type 名には declaration がなく、今回も定義を持たせていない。`Option` / `Result` は spec が「通常の sum type」と説明し宣言形を示すから source identity の意味があるが、primitive type に宣言形はない。需要が出たら別途検討
- user が `type Option` を shadow 宣言した場合の診断で builtin 側 definition 位置として `stdlib/prelude.gom` が参照されうる。embedded stdlib と同じ振る舞いだが、host に実 file がない点は同様に注意が要る

## 結論

「compiler-owned builtin representation に source identity を持たせる」案を採用し、小さい実装（embed 1 file + 配線 + note）で済んだ。definition なしの仕様化は採らなかった。
