# wave61 lane C: stdlib `str` tutorial step 検証

- 日付: 2026-11-29
- 状態: 検証記録（規範ではない）
- lane scope: 短文の新規 tutorial step

## 変更内容

- `tutorial/24-strings` を追加
- `str.length` / `str.get` / `str.slice` / `str.runes` を `"hé🙂"` で実行し、3 runes / 7 bytes、byte index、UTF-8 decode を示した
- Go boundary 由来の invalid byte sequence が `runes` で U+FFFD へ decode されることを、`List Byte` → `String` conversion で示した
- Go `strings` package と `str` の使い分けをコメントへ明記
- tutorial README に step 24 を追加

## 検証

- `gom check tutorial/24-strings/main.gom` — pass
- `gom run tutorial/24-strings/main.gom` — 実出力が `expected.txt` と一致
- `gom fmt -w tutorial/24-strings/main.gom` — pass
- `go test ./tutorial` — pass

## 観測

- `/tmp` 直下の probe は Go が system temp root の go.mod を無視するため `gom run` の scratch module 解決に使えなかった。repo 内の一時 file では問題なく実行できた
- 表示は `str.get 1 "hé🙂"` が `Some 195`、`str.runes` が `['h', 'é', '🙂']`、invalid byte `255` を含む conversion 結果が `['a', '�']` だった

## 残件

- `str` の surface 拡張は lane scope 外。open question のまま
- panic observer / capstone step は lane D–E
