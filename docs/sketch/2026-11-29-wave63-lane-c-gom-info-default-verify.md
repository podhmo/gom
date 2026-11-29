# wave63 lane C: `gom info` 新規 helper public default 調査・検証

- 日付: 2026-11-29
- 状態: 調査・prototype 記録（規範ではない）
- lane scope: 採用時の実装は小さい範囲に限定する

## 結論

同じ package directory の既存 `.gomi` を種にした再生成では、公開宣言にも `//gom:private` claim にもない新規 lowercase value メンバ（`fn` / 単一名 `let`）を公開せず、canonical 宣言を持つ `//gom:private` 行として書く方式を採用した。決定は [`gom-info-new-helper-private-default`](../decisions/2026-11-29-gom-info-new-helper-private-default.md)。

初回 draft は変更しない。`.gomi` がない package では、従来どおり全トップレベル定義を公開する maximal seed にする。

## 比較

| 案 | 利点 | 問題 | 判定 |
| --- | --- | --- | --- |
| 再生成時の新規 lowercase value を private default にする | 既存 private claim と公開宣言の差分で「新規」を識別できる。API を誤って広げにくい。`.gomi` 所有モデルを保つ | 公開したい helper は declaration を明示的に写す必要がある | 採用 |
| lowercase という語形だけで private 寄りにする | 実装は小さい | Gom の公開関数も lowercase が普通で、case は visibility を表さない | 不採用 |
| 公開追加 warning | 既存 draft 契約を変えない | warning は後通知で、strict failure にしない限り事故を防げない | 不採用 |
| `.gom` 宣言側 annotation | implementation 上で意図を書ける | `.gomi` との二重管理・conflict 解決が要り、lane scope を超える | 不採用 |
| 現行 explicit `.gomi` 所有モデル維持 | 仕様が単純 | wave61 lane E と同じ公開漏れを再現しやすい | 不採用 |

## 実装

- `internal/iface/private.go` に prior `.gomi` の公開メンバ名 scan を追加した。signature 保持ではなく、author が公開面へ書いた member existence を見る
- `internal/iface/draft.go` は、prior に公開宣言も private claim もない `fn` / 単一名 `let` を、生成した canonical 宣言を持つ `//gom:private` 行へ落とす
- hidden member の import は private directive の canonical 比較に必要なので `.gomi` へ残す。import を落とすと、外部型を使う helper が次回再生成で一致判定に失敗して公開面へ戻る。同名の公開宣言と private claim が両方あるときは公開宣言を優先し、矛盾した private claim を落とす。`gom info` のファイル入力は package-wide artifact なので同じ directory の直接 sibling `.gom` を含める
- 型宣言と複数名 `let` は対象外で従来どおり公開面へ出す
- 既存 private claim の exact-carry は変えない。canonical declaration が変わったメンバは公開面へ戻る

## 確認

実装後の主要確認:

```text
go test ./cmd/gom ./internal/iface -count=1
ok github.com/podhmo/gom/cmd/gom
ok github.com/podhmo/gom/internal/iface
```

`TestInfoRegenerationHidesNewMembers` は次を固定する。

1. prior `.gomi` が `public` だけを持つとき、新規 `helper` は `//gom:private fn helper (x: Int) -> Int` になる
2. 2 回目の `gom info` で同じ `.gomi` になり、regeneration が stable
3. 既存公開メンバは public のまま
4. 新規型は lane scope どおり公開面へ残る

既存テストも同時に通し、初回 draft は全メンバ公開、既存 private claim の carry、signature 変更時に公開面へ戻す挙動が変わっていないことを確認した。

## 残件

- 複数名を束ねる `let` は既存 private claim と同じく個別 member identity を持たず、private default の対象外。必要なら interface member identity の仕様として別途決める
- hidden member が import qualifier を含む場合、その import は private directive の canonical 比較のため `.gomi` に残る。alias collision まで含む比較の更なる強化は既存 private carry 全体の残件であり、この lane では変えない
- 新規型の public default は今回の対象外。type export も private 寄りにするかは、型と値で公開意図の頻度が違うため別 decision にする
