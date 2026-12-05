# Option.traverse_result を stdlib に追加する

- 状態: 採用
- 日付: 2026-12-05

## 決定

`Option.traverse_result (f: a -> Result b e) (o: Option a) -> Result (Option b) e` を `stdlib/option` の公開 member にする。`Some x` では `f x` を実行し `Ok` payload を `Some` へ戻し、`None` は `Ok None` のまま通す。`f` の最初の `Err` はそのまま返る。

実装は pure Gom とし、`stdlib/option` に置く。`List` へ依存しないため wave49 の forwarding member 問題は発生しない。

## 根拠

wave49 では `Result.sequence` / `List.traverse_result` に限定し、Option 側は需要と命名が弱いとして見送った。wave90 の再調査では、`examples/rgrep` の optional flag validation が同じ形（`None -> Ok None`、`Some v` だけ Result 検証）を実利用として持ち、`experiments/dmmf-fit` にも同型の local helper 草案が残っていた。名称は既存 `List.traverse_result` と同じ traversal 語彙で `Option.traverse_result` に固定でき、wave49 の命名上の弱さは解消された。

`Option.to_result` とは意味が違う。`to_result` は `None` を即時失敗へ変える presence check で、`traverse_result` は optional value がある場合だけ検証・変換し、absence を成功として保つ。

## 却下した案

- 追加しない: 小さい helper だが、optional validation で手書き `match` を繰り返す。実利用が確認できたため generic surface にする
- `Option.sequence_result : Option (Result a e) -> Result (Option a) e` だけ入れる: 直接需要がなく、`traverse_result` から `map` 済み値への特殊形として導ける
- `bind_result` など別名: 既存の `List.traverse_result` と対にならず、探索性が悪い

## 再検討条件

`Option.traverse_result` の error accumulation 版や `Validation` 専用版が複数箇所で必要になった場合は、Applicative validation surface として別途検討する。本決定は fail-fast な Result traversal に限定する。
