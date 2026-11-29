# wave61 lane B: record literal/context inference 教材化 検証

- 日付: 2026-11-29
- 状態: 検証記録（規範ではない）
- lane scope: step 5 へ小さく追加。独立 step は作らない

## 変更内容

- `Point` と同じ field set を持つ `Size` を追加し、bare literal が E0407 になる状況を教材化
- `Point { x = 10, y = 20 }` / `Size { x = 3, y = 4 }` の型名前置 record literal を実行例に追加
- `let zero : Point = { x = 0, y = 0 }` で、静的な expected type が bare record literal を解決することを追加
- `Wrap { value = 7 }` で、頭が constructor に解決できる場合は型名前置 literal ではなく constructor application のままであることを追加。constructor payload type から argument literal が推論されることも示した
- tutorial README の step 5 行を同期

## 検証

- `gom check tutorial/05-lists-records/main.gom` — pass
- `gom run tutorial/05-lists-records/main.gom` — 実出力を `expected.txt` へ反映
- `gom fmt -w tutorial/05-lists-records/main.gom` — pass
- `go test ./tutorial` — pass

## 観測

- lane A で見つけた interface 型 target の例（`let handler : http.Handler = { ... }` が E0401）と異なり、record 型注釈・constructor payload では bare literal が文脈から解決できる。この違いは「静的に分かる record 型がある位置に限る」という境界を教えるのに重要
- step 5 の実行 output は既存 4 行を保ちつつ、`size` / `zero` / `wrapped` の 3 行だけ増えた

## 残件

- 高度な callback/pipe propagation は step 5 に入れていない。基本の annotation/constructor payload で止めた
- `str` / panic observer / capstone step は lane C–E
