# wave69 lane C: `.gomi` 未記載型の Go export contract decision

- 日付: 2026-11-30
- lane: C（`.gomi` 未記載の型を exported Go 名で出す現行挙動の正を decision まで決める）
- prompts: [2026-11-30-wave69-prompts.md](2026-11-30-wave69-prompts.md)
- 入力: DMMF-1 の friend visibility 観測（私的 `type Protected a` が generated Go `Protected[A]` として出る）

## 結論

`.gomi` を generated Go の type visibility の正にする方針を採択した。decision: [2026-11-30-gomi-type-export-visibility](../decisions/2026-11-30-gomi-type-export-visibility.md)。

- `.gomi` に書いた型は exported Go 名
- `.gomi` にない実装型は package-private な Go 名
- 透明 sum の variant struct は exported、abstract sum / 未記載型の variant struct は package-private
- `gom info` の型 private default は変えず、型を隠すには explicit `//gom:private <declaration>` を使う

実装は lane の scope に含めない。実装タスクを TODO に登録し、現行実装とのずれは implementation-gaps に残した。

## 判断材料

- 現行では関数と値だけが `.gomi` 未記載で lowercase private になり、型は常に exported PascalCase で emit される
- DMMF-1 ではこれにより Go 側から smart constructor を迂回できた。Gom consumer 側の privacy は効いている
- `gom info` は型を公開面へ出す default を維持するため、visibility を意識しない package の移行 cost は小さい。影響を受けるのは `.gomi` から型を落とす / private claim を書いた package で、Go 側にも隠す意図と解釈できる
- 公開 signature からの到達性で exported を決める案は、API が implementation の使用関係で変わり interface review できないため却下した

## 更新

- decision を追加
- spec §7 に Go 側 type visibility を明記
- open-questions の該当項目を決着済みに更新
- implementation-gaps の現行ずれを decision リンク付きの未実装項目へ更新
- guide 2 件に「contract は決まったが compiler 実装は未対応」を注記
- TODO に後続実装タスクを追加

## 検証

decision-only lane のため compiler fixture は追加していない。文書間の参照と現行挙動注記を確認し、compiler の full check は lane D / closeout 側で実施する。

## 残件

- compiler 実装（TODO 登録済み）
- abstract sum variant sealing は同じ contract の一部だが、実装では unlisted type 本体と段階を分けてよい
