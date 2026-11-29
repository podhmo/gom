# wave60 lane E: panic reporting 運用検証

- 日付: 2026-11-29
- lane: E（運用検証のみ。仕様変更・capture API なし）
- 対象 decision: [../decisions/2026-11-28-goroutine-panic-reporting-policy.md](../decisions/2026-11-28-goroutine-panic-reporting-policy.md)

## 検証方法

`/tmp/wave60-panic-op` に小さな module を作り、`gom run` で実行した。いずれも policy に `rt.PanicReportJSONL os.Stderr` を install する。repo 内の example/tutorial/implementation は変更していない。

1. `jsonl/main.gom`: `go { todo () }`
2. `awsjsonl/main.gom`: local Go helper `panics.Boom` が newline と ESC を含む string で panic する
3. `taskdouble/main.gom`: `Task.spawn` が panic し、別の `go { ignore (Task.await t) }` root で rethrow される
4. `concurrency/main.go`: `rt.PanicReportJSONL` を 64 goroutine から直接呼び、JSON line の完整性を見る

## 結果

| 検証 | 結果 | 観察 |
| --- | --- | --- |
| JSON Lines encoder example | 実用できる | compiled Gom program の `go { todo () }` で 1 行 JSON が panic 出力より先に出た。keys は `message` / `payload_type` / `stack` / `goroutine` / `spawn` で raw `payload` はなかった |
| `.gom` 位置 | 実用できる | `go` root は `/tmp/wave60-panic-op/jsonl/main.gom:9:3`、Task は `/tmp/wave60-panic-op/taskdouble/main.gom:11` を報告した。stack も `//line` 経由で `.gom` 位置を含んだ |
| newline/control を含む payload | JSON report として安全 | panic string `first line\nsecond \x1b[2K controlled` は JSON 上 `first line\\nsecond \\x1b[2K controlled` になり、report は 1 physical line だった。raw ESC は report line に出なかった |
| AWS 風の line-oriented log 運用 | 条件付きで実用できる | report line 自体は CloudWatch 風 collector が扱いやすい 1 object/line。ただし observer は rethrow するため、その直後に Go runtime の plaintext panic（newline と raw control を含む）が同じ stderr に出る。ストリーム全体は JSON Lines ではないので、plaintext を混ぜてよい運用か、collector 側で分離する前提が必要 |
| concurrent writer | 問題なし | 64 goroutine からの direct encoder call は 64/64 line が valid JSON で unique message だった。encoder 内部 mutex で write が interleave しなかった |
| Task double-report suppression | 仕様どおり | `Task.spawn` 時の JSON report は 1 行だけで、`go` root で `Task.await` が rethrow した propagated panic では追加 report が出なかった。final output は `panic: gom: todo [recovered, repanicked]` で internal marker type 名は見えなかった |

## 運用上の注意

- `rt.PanicReportJSONL` は Go runtime package の helper であって `Panic` module の member ではない。probe では Gom から `import go "github.com/podhmo/gom/rt"` して `rt.InstallPanicPolicy (rt.PanicReportJSONL os.Stderr)` と書けたが、tutorial 向けの first-class な形ではない。pure Gom callback で同等の encoder を書くには raw payload ではなく tuple の safe fields を使う必要がある
- report の `stack` は runtime format の raw stack string で、JSON escape されるため 1 physical line に収まる。一方で event size は payload ではなく stack depth に比例する
- `spawn` は `go` root では column まで出るが、`Task.spawn` では runtime frame の file:line までだった。best-effort 仕様の範囲内だが、例を書くときは同じ精度と期待しないほうがよい
- plaintext panic を抑える capture/suppression API は今回の policy にない。AWS 風 JSON-only log を厳密に要求する運用は observer-only policy だけでは構成できない

## 結論

observer-only policy は小さな example/tutorial 相当でも仕様どおり動いた。JSON Lines encoder example は report 順序・bounded message・spawn/stack・Task 二重報告抑制の面で実用できる。AWS 風運用では report line は structured logging に適するが、rethrow 後の plaintext panic と混ざる点だけは利用者向け example で明示する必要がある。

仕様変更・capture API・実装修正は行わない。
