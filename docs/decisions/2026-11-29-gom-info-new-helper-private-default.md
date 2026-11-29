# `gom info` 再生成の新規 lowercase value は private default にする

- 状態: 採用
- 日付: 2026-11-29
- Supersedes: [gomi-abstract-private-carry](2026-11-26-gomi-abstract-private-carry.md) のうち「prior `.gomi` にないメンバを無条件に private と推測する」案の却下

## 文脈

wave61 lane E では、implementation へ追加した lowercase helper `positive` が `gom info` 再生成でそのまま公開 surface へ出た。`//gom:private` は既存の非公開意図を再生成へ引き継げるが、新規メンバには prior intent がなく、author が `.gomi` diff を見落とすと API を意図せず広げる。

以前は「prior `.gomi` にないメンバを無条件に private と推測する」と新規メンバと既存の非公開メンバを区別できなかった。現在は `//gom:private <declaration>` が既存の非公開メンバを表せるため、prior `.gomi` の公開宣言と private claim のどちらにもないメンバを「新規」として識別できる。

## 決定

`gom info` の再生成では、同じ package directory の prior `.gomi` に公開宣言としても `//gom:private` claim としても現れない新規の lowercase value メンバ（`fn` と単一名 `let`）を公開面へ足さない。代わりに canonical な宣言本文を持つ `//gom:private <declaration>` 行を生成する。

- `.gomi` がまだない初回 draft は従来どおり全トップレベル定義を公開する maximal seed にする。interface 初期作成で全員を手で公開へ戻す作業は避ける
- private default は再生成だけに適用する。公開したい新規メンバは、生成された private claim の宣言を公開面の declaration として `.gomi` へ明示的に写す。declaration だけを消すと次回再生成で再び private claim になる。同名の公開宣言と private claim が両方ある状態では公開宣言を優先し、矛盾した private claim は再生成で落とす
- 既存 `//gom:private` の exact-carry 規則は変えない。canonical 宣言文言が変わったメンバは公開面へ戻し、author が visibility を再確認する
- 型宣言と複数名を束ねる `let` は対象外で、従来どおり公開面へ出す。wave63 lane C の対象は lowercase helper であり、型 export の default は変えない
- prior の package clause が現在の package と違う場合は従来どおり directive seed として使わず、初回 draft と同じく公開する
- private claim の宣言が import qualifier を含むとき、その import は `.gomi` に残す。directive の canonical 比較は import path へ正規化するため、import を落とすと次回再生成で同じ宣言を一致判定できない
- `gom info` のファイル入力は package-wide artifact を作るため、同じ directory の直接 sibling `.gom` を含める。単一ファイルだけで再生成すると sibling の公開宣言が落ち、private default がそれらの復帰を妨げる

この default は API stability を優先する。公開漏れは consumer から見れば不足として分かるが、公開しすぎた API は後から狭めにくい。

## 却下した案

- 新規 lowercase member の語形だけで private と推測する → 現行 Gom では公開関数も lowercase が普通で、case は visibility を表さないため、語形だけでは判断材料にならない。Go 式の大文字 export / lowercase unexported を言語規則へ入れればこの評価は変わりうるが、`.gomi` 所有モデルや既存の lowercase public API を巻き込む大きな再設計なので lane C の scope には入れず、open questions へ分ける
- 公開追加を warning にする → warning は `.gomi` へ書き込まれた後の通知で、CI が warning を failure にしない限り見落とせる。新規 warning 経路だけでは API 拡大を防げない
- `.gom` 側の宣言 annotation で visibility を書く → implementation と `.gomi` の両方に公開面の意思表示ができ、優先順位と conflict 解決が要る。小さい lane の範囲を超える
- 現行 explicit `.gomi` 所有モデルのままにする → `.gomi` 所有モデル自体は維持するが、新規メンバを公開へ足す default は wave61 で観測した事故を再現しやすい

## 検証

prototype 記録: [wave63 lane C gom info default verify](../sketch/2026-11-29-wave63-lane-c-gom-info-default-verify.md)。
