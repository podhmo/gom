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

- [x] **generic Go fn の `Go.FuncN` パラメータ内の型変数が推論されない**: `Protect[T](fn func() T)` は `Go.Func0 ?1 -> Result ?1 GoError` に import されるが、`Go.func0 thunk` が作る `Go.Func0 Int` と `Go.Func0 ?1` は unify せず E0401/E0510。gom lambda の `Go.Func0` 引数への自動適応もない。wave68 lane F で shape-matched `ProtectResult[T](func() (T,error))` でも再現することを確認し、設計制限ではなく compiler bug として TODO 化（[decision](decisions/2026-11-30-panic-capture-boundary-adapter.md)）。wave69 lane A で expected `Go.FuncN` 内の meta を produced raw view へ bind する実装に修正し、spec §8.8 と guide を正に合わせた（[検証](sketch/2026-11-30-wave69-lane-a-go-func-generic-inference-verify.md)）。自動適応がない点は spec §8.8 の明示変換設計どおり
- [ ] **generic `(T, error)` の `T` が interface に instantiate されると payload の `Option` 情報が落ちる**: wave69 lane A review で確認。`ProtectResult[T](func() (T,error))` に `Result (Option GoError) GoError` thunk を渡すと raw view では `T=GoError` に bind され、呼び出し結果は `Result GoError GoError` に見えるが、nil 成功値は `Ok None` ではなく nil を抱えた `Ok` になる。spec §8.8 の `(I,error)` payload は `Option` に包む規則とずれる。正しい正（instantiate 後の結果写像を再適用するか、raw化で情報が落ちる推論を拒否するか）は未決
- [x] **1-field record 上の `@method` が `gom check` を通るが `go build` で落ちる**: interface underlying の defined type に method は生やせない。spec §8.7/struct-tag 節は defined type emit を説明するが `@method` 側に前段検査がない（arm-C: `Failure { cause: PlaceOrderError }` で発覚）。wave68 lane B で guide へ警告を追加。wave69 lane B で check 段階の E0420 と spec §8.9 の制約に修正し、guide の警告も更新した（[検証](sketch/2026-11-30-wave69-lane-b-method-interface-underlying-verify.md)）
- [x] **named Go interface を対象にした type-test で不可能な concrete case が check を通る**: Go の type switch は subject interface を implement できない concrete case を拒否するが、spec §4.1 と checker には implementability 検査がなく、`match (x: reflect.Type) { s: String -> ... }` が生成 Go のビルド失敗まで進んだ。wave69 lane B review で E0307 検査と spec 明文化を追加し、interface target は従来どおり許すことを確認した（[検証](sketch/2026-11-30-wave69-lane-b-method-interface-underlying-verify.md)）
- [ ] **declared Gom type target の type-test implementability は未判定**: wave69 lane B review 対応で builtin / imported Go concrete target の不可能 case は E0307 にしたが、declared Gom type は `@method` conformance が boundary spelling（例: `Go.Slice Int`）まで exact に評価できないため unproven 扱いで弾かない。interface underlying target は interface として正しく許す。spec §4.1 の impossible concrete case 禁止に対し false negative が残る
- [ ] **`.gomi` 未記載の *型* が exported Go 名で出る**: SKILL.md の private-claims 記述は `fn`/`let` への言及が主で、型の unlisted export が残る点と齟齬（arm-B: 私的 `type Protected a` が `Protected[A]` で出る）。go-boundary.md の abstract-type sealing の説明も Go 側には半分しか効かない。wave68 lane B で guide へ現行挙動を明記。wave69 lane C で `.gomi` を Go 側 type visibility の正にする方針を採択し spec §7 を更新したが、compiler 実装は未対応（[decision](decisions/2026-11-30-gomi-type-export-visibility.md)）
- [x] **型名前置 record literal が toolchain から発見不能**: `gom explain`/stdlib/`gom -h` のいずれからも `Type { }` 前置構文に辿り着けず、arm-A（無スキル）は発見できず E0407 を distinct field name で回避した（guide の language-fundamentals.md には記載あり）。wave68 lane B でメイン guide の core facts へ露出。wave69 lane D で曖昧 record literal の E0407 に type-prefixed literal を示す note を追加し、`gom explain E0407` にも同じ escape hatch を明記した（[検証](sketch/2026-11-30-wave69-lane-d-record-literal-discovery-verify.md)）
