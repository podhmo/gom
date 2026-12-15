> 転記元: [PR #667](https://github.com/podhmo/gom/pull/667) の `sandbox/recheck.md`（sandbox 探索 run 3）

# sandbox run 3 recheck

対象: run 2（`docs/sketch/ja/2026-11-24-sandbox-explorer2-*.md`）と、そのときの gotchas。今回は repository 内 compiler ではなく module proxy の `github.com/podhmo/gom/cmd/gom@v0.1.0` を使う。

## 解消確認

| 項目 | 結果 | probe / 観測 |
| --- | --- | --- |
| stdlib の surface を clone なしで引けない | 解消 | consumer module 内で `gom info str` / `gom info list` / `gom info cmp` が `.gomi` を出した。`gom info Go.Map` など compiler-registered inspection も出る |
| `text/tabwriter` が uint flags で使えない | 解消 | `recheck/tabwriter` が check/run 成功。`a\tbb` / `longer\tc` が整形されて出た。padchar は `Byte` で、Char literal `' '` は E0401。`str.get 0 " "` から取る必要はある |
| gom 依存を `gom run` が推移的に build しない | 解消 | `recheck/transbuild/app` を lib の `.go` なしで `gom run` しただけで `42`。lib を先に build する必要はなかった |
| `gom test` 初回の go.sum 不備 | 未解消 | 何も足さない初回 `gom test` は `github.com/google/go-cmp/cmp` の go.sum entry 不足で E0001。診断の `to add:` 行は空で、詳細側にだけ `go get github.com/podhmo/gom/rt/testutil@v0.1.0` がある |

## 残っている罠

| 項目 | 結果 | probe / 観測 |
| --- | --- | --- |
| `fmt.Println` の `any` 引数へ partial application を渡す | 未解消 | `recheck/printfn` は check success / warning なしで、実行出力は `0x4c1d40` のような関数値。`ignore (add 1)` の W0901 とは別の穴が残っている |
| `Byte` の literal/arithmetic がない | 未解消（仕様どおりだが摩擦） | tabwriter の padchar や terminal Enter/Backspace を `str.get 0 "..."` から取る必要があった。`let b : Byte = 97` は E0401。ただし decision どおり `Go.conv 97 : Byte` は使える（`probes/byte_conv.gom` は `a` を出力） |
| `uintptr` / `uint32` をまたぐ tty API | 未解消 | `os.Stdin.Fd()` は result `uintptr` で E0501、`syscall.Open` は parameter `uint32` で E0501。`syscall.Stdin` は使えるので stdin tty 限定なら迂回できる |

## 今回新たに確認したずれ

| 項目 | 結果 | probe / 観測 |
| --- | --- | --- |
| `\$` escape が generated Go を壊す | compiler bug | `probes/string_escape_dollar.gom` は check success なのに build で generated Go が `"\$"` を出し `unknown escape sequence`。guide/spec の escape 一覧には `\$` がある |
