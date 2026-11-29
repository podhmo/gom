# wave63 lane A: examples `read_all` traversal 化検証

- 日付: 2026-11-29
- 状態: 検証記録（規範ではない）
- lane scope: `examples/gist-cli/files.gom` と `examples/linkcheck/files.gom` の手書き recursion を、意味を変えず `List.traverse_result` へ寄せる

## 実装

- `gist-cli`: `read_all` は `List.traverse_result read_named paths` にした。`read_named` は `read_text` の `GoError` を既存の `text_error` で `String` error へ写し、成功側へ `(basename, content)` を付ける。basename duplicate は従来どおり読み込み前に `load_files` が弾く
- `linkcheck`: task 生成は従来どおり `List.map Task.spawn`、await 側だけ `List.traverse_result Task.await` にした。`Task.await` は input order に適用され、inner `Result` の first error で traversal が止まる。task 内 panic は従来どおり await 時に rethrow されるため、traversal helper の意味には入らない
- concurrency pattern、HTTP/config/JSON 周り、report 順序の構造は変更していない

## 意味確認

- `List.traverse_result` の contract は「要素順に適用し、最初の `Err` で停止し、`Ok` payload を入力順に集める」（`stdlib/list/list.gomi`）。gist-cli の逐次 read recursion と linkcheck の input-order await recursion はどちらもこの contract の適用対象だった
- linkcheck では `Task.await : Task a -> a` の `a` が `Result (String, String) GoError` なので、外側の traversal が short-circuit する前に各 task は既に spawn される。これは変更前の `await_all` でも同じで、今回の差分で並行度は変わらない

## 実行確認

- `/tmp/gom check examples/gist-cli` — pass
- `/tmp/gom check examples/linkcheck` — pass
- `/tmp/gom fmt -w examples/gist-cli/files.gom examples/linkcheck/files.gom` — canonical form 済み
- `go test ./examples/gist-cli ./examples/linkcheck` — pass

既存 integration test は、linkcheck の URL/report/ref 順、missing/invalid input error、HTTP/concurrency behavior、gist-cli の入力エラー時に request を送らないことを引き続き固定する。`read_all` 自体の実装形だけを変えたため新しい CLI behavior fixture は追加していない。

## 残件

- なし。examples 全面改修や tutorial 側の traversal 教材化は lane scope 外
