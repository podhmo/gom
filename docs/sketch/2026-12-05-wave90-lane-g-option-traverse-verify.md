# wave90 lane G: Option.traverse_result 検証

## 調査

- `examples/rgrep/args.gom` の `optional_positive_int` は `None -> Ok None`、`Some v` だけ `positive_int` で検証する実利用だった
- `experiments/dmmf-fit/main/main.gom` には同型の `bind_option` 草案があるが未使用だった
- 既存 `Option.to_result` は `None` を `Err err` へ変換するため、optional validation の absence-as-success とは別意味だった

## red-first

`stdlib/option/option.gom` の inline test へ未実装の `traverse_result` 呼び出しだけを先に追加し、`go run ./cmd/gom test stdlib/option` が E0201 `undefined name` で失敗することを確認した。

## 実施

- `Option.traverse_result` を pure Gom で実装し、inline testで `Some` 成功、`None` 成功、`Err` 伝播を確認
- `.gomi` の新規 lowercase member は regeneration 既定では private claim になるため、公開宣言を explicit surface へ追加して regeneration した
- `examples/rgrep` の `optional_positive_int` を `s |> Option.traverse_result (positive_int "--max-count")` へ置き換えた
- spec §5 の traversal 一覧を同期した

## 結果

- `go run ./cmd/gom test stdlib/option`: pass（追加 test を含む）
- `go run ./cmd/gom info stdlib/option`: pass（`traverse_result` を公開 surface に保持）
- `go run ./cmd/gom check examples/rgrep`: pass
- `go test ./stdlib/option ./internal/stdlib -count=1`: pass（初回は public surface反映前の lowercase artifactでfail。公開 `.gomi` 確定後に `gom test` を再実行してexported artifactへ更新）

## 注意

`gom test` は wave80 以降の compiler-internal test half 名 `option__internal_test.go` を出力するが、freshness harnessは committed `option_test.go` を比較対象にする。この lane では生成内容を `option_test.go` へ写し、一時的な `option__internal_test.go` は残さなかった。この naming 不整合自体は lane G の scope 外。
