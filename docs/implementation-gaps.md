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

- [ ] **stack を持つ error 値の生成が書けない（`pkg/errors` 系）**: `fmt.Errorf("ctx: %w", e)` のユーザーコードは生成される Go-call で問題なく通る（[errwalk fixture](../testdata/realworld/errwalk/main.gom)）が、`%+v` で stack trace を出す `pkg/errors.Errorf` 相当の「stack を持つ error 値」の生成には `@extern` shim が要った — `%+v` 出力自体は生成コードで動くが、stack を持つ値の作成側だけ shim（selfish 移植の観測 — [sketch](sketch/ja/2026-11-24-selfish-port.md)、wave43 lane F）

以下は DMMF-1 実験（OrderTaking bounded context、3 アーム — [sketch](sketch/2026-11-30-dmmf-1-ordertaking-experiment.md)、issue #401）で発見したずれ。guide/spec の記述と実際の挙動・発見可能性のずれを含む。

- [x] **`Go.funcN` の Result-remap が `func() Result[X, NonGoError]` thunk を全て塞ぐ**: `Go.func0` は `Result _ GoError` 系のみ `(T, error)` に読むので panic-capture 用の `Protect[T](func() T) (T, error)` を直接呼べず E0510。回避は `@extern` + `func(struct{})` backing か record boxing。3/3 アームが被弾したが workaround は guide/spec 未記載（`Unit -> T` が `func(struct{}) T` に emit される点も guide 未記載）。wave68 lane B で `go-interop.md` に現行制限と `@extern` workaround / `Unit` → `struct{}` emit を記載。言語・型推論側の制限自体は wave68 lane F で decision 化し、arbitrary `Result` thunk 適応は intended boundary として採用しないことに決着（[decision](decisions/2026-11-30-panic-capture-boundary-adapter.md)）
- [ ] **generic Go fn の `Go.FuncN` パラメータ内の型変数が推論されない**: `Protect[T](fn func() T)` は `Go.Func0 ?1 -> Result ?1 GoError` に import されるが、`Go.func0 thunk` が作る `Go.Func0 Int` と `Go.Func0 ?1` は unify せず E0401/E0510。gom lambda の `Go.Func0` 引数への自動適応もない。wave68 lane F で shape-matched `ProtectResult[T](func() (T,error))` でも再現することを確認し、設計制限ではなく compiler bug として TODO 化（[decision](decisions/2026-11-30-panic-capture-boundary-adapter.md)）
- [ ] **1-field record 上の `@method` が `gom check` を通るが `go build` で落ちる**: interface underlying の defined type に method は生やせない。spec §8.7/struct-tag 節は defined type emit を説明するが `@method` 側に前段検査がない（arm-C: `Failure { cause: PlaceOrderError }` で発覚）。wave68 lane B で guide へ警告を追加。check 段階で弾く修正は未実装
- [ ] **`.gomi` 未記載の *型* が exported Go 名で出る**: SKILL.md の private-claims 記述は `fn`/`let` への言及が主で、型の unlisted export が残る点と齟齬（arm-B: 私的 `type Protected a` が `Protected[A]` で出る）。go-boundary.md の abstract-type sealing の説明も Go 側には半分しか効かない。wave68 lane B で guide へ現行挙動を明記。spec と実装のどちらを正にするかは未決
- [x] **guide の "fn → curried `func(A) func(B) C`" 記述**: top-level fn は flat に emit され、curry adapter は値使用点でのみ materialize（arm-B/C 両者が指摘）— wave68 lane B で `gom-agent-guide` を修正（[検証](sketch/2026-11-30-wave68-lane-b-dmmf-guide-fixes-verify.md)）
- [x] **改行規則が declaration 側をカバーしていない**: `fn` シグネチャは param group 間で改行不可（E0101、arm-C で 54 件）、複数行 record *type* 宣言は `}` 単独行の前に trailing comma が必要。SKILL.md の Newlines 節は expression のみ記述 — wave68 lane B で declaration 側規則を追加（[検証](sketch/2026-11-30-wave68-lane-b-dmmf-guide-fixes-verify.md)）
- [ ] **型名前置 record literal が toolchain から発見不能**: `gom explain`/stdlib/`gom -h` のいずれからも `Type { }` 前置構文に辿り着けず、arm-A（無スキル）は発見できず E0407 を distinct field name で回避した（guide の language-fundamentals.md には記載あり）。wave68 lane B でメイン guide の core facts へ露出。toolchain (`gom explain` 等) からの発見可能性は未実装
