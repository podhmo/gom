# wave60 lane B: bare constructor owner filter 実装検証

- 日付: 2026-11-29

## red-first

実装前に `E0201_bare_ctor_owner_shadowing_negative` fixture を置き、`go test ./internal/build -run 'TestSpec/E0201_bare_ctor_owner' -count=1` が次で失敗することを確認した。

- `data_absent[0]: key "candidates" unexpectedly present in actual data`
- `notes_absent[0]: forbidden note present: "did you mean `Some`?"`

positive fixture は filter 導入前後で候補を残す回帰防止として先に置いた。

## 実装面

- `resolve.Symbol` に constructor の owner type symbol への参照 `Owner` を追加した
- builtin `Option` / `Result` constructor、local sum type constructor、`.gomi` 経由の imported constructor、stdlib module type constructorに owner metadata を付けた
- bare undefined name の `valueTypoCandidates` で、constructor candidate は参照位置の type namespace から見える owner type symbol と一致するものだけを残す。`Owner` を持たない constructor は後方互換のため絞らない
- owner visibility は参照位置の scope から判定する。candidate 収集が builtin scope へ進んだあとにその scope から引き直すと local type shadowing を見落とすためである
- wave59 lane B の candidate 規則と共有するため、sort と最大 3 件化を `sortMemberTypoCandidates` / `capMemberTypoCandidates` へ寄せた。OSA 距離計算は既存の `osaDistance` をそのまま使う
- qualified constructor candidate の解決・候補収集は変えない

## fixture / test

- `E0201_bare_ctor_owner_positive.gom`: local `Circl` → `Circle`、shadowing なしの builtin `Som` → `Some` が残る
- `E0201_bare_ctor_owner_shadowing_negative.gom`: local `type Option` が builtin `Option` を隠すと `Som` に `Some` candidate が出ない
- `TestValueTypoCandidatesConstructorOwnerVisibility`: builtin/local constructor、shadowing、ownerless constructor の互換動作を確認
- `TestValueTypoCandidatesOwnerFilterRunsBeforeCap`: shadowed constructor が候補上限の枠を消費しないことを確認
- `TestLoadTypeCtors` / stdlib type parity test: imported constructor と stdlib module type constructorが owner type symbol を持つことを確認

text renderer でも `go run ./cmd/gom check -format text` で次を確認した。

- positive: `did you mean \`Circle\`?` / `did you mean \`Some\`?` が出る
- shadowing negative: note が出ない

## 境界

safe fix、constructor の型スコープ化、bare constructor 解釈そのものの変更、qualified candidate の責任分界変更は対象外。pattern-position の bare constructor miss（`undefined constructor`）は現行どおり typo candidate を出さない。
