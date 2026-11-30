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

- [ ] **generic `(T, error)` の `T` が interface に instantiate されると payload の `Option` 情報が落ちる**: wave69 lane A review で確認。`ProtectResult[T](func() (T,error))` に `Result (Option GoError) GoError` thunk を渡すと raw view では `T=GoError` に bind され、呼び出し結果は `Result GoError GoError` に見えるが、nil 成功値は `Ok None` ではなく nil を抱えた `Ok` になる。spec §8.8 の `(I,error)` payload は `Option` に包む規則とずれる。正しい正（instantiate 後の結果写像を再適用するか、raw化で情報が落ちる推論を拒否するか）は未決
- [ ] **declared Gom type target の type-test implementability は未判定**: wave69 lane B review 対応で builtin / imported Go concrete target の不可能 case は E0307 にしたが、declared Gom type は `@method` conformance が boundary spelling（例: `Go.Slice Int`）まで exact に評価できないため unproven 扱いで弾かない。interface underlying target は interface として正しく許す。spec §4.1 の impossible concrete case 禁止に対し false negative が残る
- [ ] **`.gomi` 未記載の *型* が exported Go 名で出る**: SKILL.md の private-claims 記述は `fn`/`let` への言及が主で、型の unlisted export が残る点と齟齬（arm-B: 私的 `type Protected a` が `Protected[A]` で出る）。go-boundary.md の abstract-type sealing の説明も Go 側には半分しか効かない。wave68 lane B で guide へ現行挙動を明記。wave69 lane C で `.gomi` を Go 側 type visibility の正にする方針を採択し spec §7 を更新したが、compiler 実装は未対応（[decision](decisions/2026-11-30-gomi-type-export-visibility.md)）
