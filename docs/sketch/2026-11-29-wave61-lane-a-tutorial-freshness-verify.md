# wave61 lane A: 既存 tutorial step freshness 検証

- 日付: 2026-11-29
- 状態: 検証記録（規範ではない）
- lane scope: step 5 stale 修正、step 14/19/20/10 の既存 step 更新。record literal/context inference は lane B に分離

## 変更内容

- step 5: 「`List.map` and friends — is not implemented yet」という stale な文を除去し、recursion は traversal の一方法で step 14 が stdlib combinators を教える形へ修正
- step 14: `List.filter_map` / `List.find_map` / `List.traverse_result` / `Result.sequence` の実行例を追加
- step 19: `Int`/`Int64`/`Uint`/`Uint64`/`Int32` の width と literal range を `Go.conv 3000000000` で追加
- step 20: `@method(GoName)`、`Result T GoError` の `(T, error)` unwrap、`io.Seeker` の raw width 規則を追加
- step 10: secondary label / typo candidate / `gom explain` / structured data の読み方をコメントへ追加
- tutorial README の step 14/19/20 行を同期

## 検証

- main baseline: wave60 closeout merge 後の `9c55e4587d705cc1258aa30e3616ec54a68e819f` で CI / fuzz advisory success を確認してから着手
- `go test ./tutorial` — pass
- `gom fmt -w tutorial/05-lists-records/main.gom tutorial/10-errors/badmatch.gom tutorial/14-stdlib/main.gom tutorial/19-go-boundary/main.gom tutorial/20-go-callbacks/main.gom` — pass
- step 14 / 19 / 20 は `gom run` の実出力を `expected.txt` へ反映

## 観測

- step 20 で interface 型へ直接 `let handler : http.Handler = { tag = "x" }` と書くと、expected type は record ではなく interface なので bare record literal は E0401 になる。現行の正しい形は `Handler { tag = "x" }` / `Cursor { pos = 0 }` の型名前置 literal。lane B で step 5 に教える題材としてそのまま重要
- `gom fmt -w` は既存 tutorial ファイル内の古い `ignore (fmt.Println ...)` 形も canonical な `ignore fmt.Println ...` へ直すため、lane A の diff には変更対象ファイル内の formatting normalization が含まれる

## 残件

- record literal/context inference 本体は lane B
- `str` / panic observer / capstone step は lane C–E
- step 10 は実際の candidate/provenance を出す新しい broken fixture までは増やしていない。低優先のコメント補強に留めた
