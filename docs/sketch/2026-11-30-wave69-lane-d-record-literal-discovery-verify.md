# wave69 lane D: 型名前置 record literal の toolchain discoverability

- 日付: 2026-11-30
- lane: D（型名前置 record literal を toolchain から発見可能にする）
- prompts: [2026-11-30-wave69-prompts.md](2026-11-30-wave69-prompts.md)
- 入力: DMMF-1 arm-A（スキルなし）が type-prefixed literal を発見できず、E0407 を distinct field name で回避した観測

## 調査結論

導線は E0407 の candidate 表示へ付ける方式を採った。`gom explain` catalog に concept entry を足す案もあるが、現行 explain は error code catalog で、concept だけの検索導線はない。曖昧 record literal の当事者が必ず見る E0407 に直接書く方が小さく、発見タイミングも正しい。

## 実装

- ambiguous record literal の E0407 diagnostic に note を追加:
  `choose the record type directly with a type-prefixed literal, for example TypeName { field = ... }`
- `gom explain E0407` の説明にも同じ escape hatch を明記
- 構文、推論、candidate 選択は変更していない

## red/green

1. `E0407_record_candidates{,_foreign,_truncate}` の expected に note を先に追加し、3 件とも missing note で red を確認
2. diagnostic に note を追加
3. 同 fixture が green になったことを確認

## 検証

- `go test ./internal/build -run 'TestSpec/E0407_record_candidates' -count=1`: pass
- full check（`gofmt -l .` / `go vet ./...` / `go test ./...` / `sh scripts/check-sumtype.sh`）: pass

## 更新

- implementation-gaps の toolchain discoverability 項目を解消済みに更新

## 残件

- concept 検索型の explain catalog は作っていない。今回の対象は E0407 から type-prefixed literal へ辿れることであり、error code catalog の範囲で閉じた
