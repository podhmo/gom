# wave66 lane A: invalid variant fallback inline cost 検証

- 日付: 2026-11-30
- lane scope: BENCH-4。invalid variant fallback の inline cost を下げる。match lowering 全面、CI benchmark 実行、閾値 failure、benchmark suite 拡張は入れない

## 実装

- `rt.InvalidVariant` が返す error を、型名と値だけを保持する専用の lazy format error にした。`Error()` までは `fmt` を実行しない
- generated code 側の `panic(rt.InvalidVariant(...))` の形は変えない。panic メッセージの文字列も変えない
- `rt.InvalidVariant(...).Error()` の回帰テストを追加
- 実装方針を [decision](../decisions/2026-11-30-invalid-variant-lazy-error.md) として記録し、design 4.1 を同期した

## 計測

- base: `1ea1aee1`（wave65 closeout merge 後の main）
- `go version go1.27.1 linux/amd64`
- `GOOS=linux GOARCH=amd64`
- before command: `COUNT=5 BENCHTIME=0.2s sh scripts/bench-generated.sh /tmp/wave66-inline-before.txt`
- after command: `go test ./bench -run '^$' -bench '^BenchmarkInlineBoundary/' -benchmem -count=5 -benchtime=0.2s`
- allocation はすべて `0 B/op`, `0 allocs/op`

ratio output:

| benchmark | before ns/op ratio | after ns/op ratio |
| --- | ---: | ---: |
| BenchmarkInlineBoundary/direct | 1.69x | 1.04x |
| BenchmarkInlineBoundary/opaque | 1.34x | 0.99x |

`go test ./bench -run '^$' -gcflags=-m=2` の inline cost:

| function | before | after |
| --- | ---: | ---: |
| `scoref2p0` | 74 | 24 |
| `scoref2p1` | 104（budget 80 超過） | 54 |
| `scoref2p2` | 130（budget 80 超過） | 80 |
| `Area` | 121（budget 80 超過） | 71 |
| `handScoreF2P1` | 23 | 23 |

## 読み取り

原因は generated `match` 本体の型 switch ではなく、cold default arm が作る panic payload だった。`fmt.Errorf` による eager format を lazy error へ変えるだけで generated direct call が inline budget に収まり、direct ratio は handwritten 並みの 1.04x へ下がった。opaque ratio は前後とも 1x 前後で、inline boundary 固有の差だったことも確認できる。

generated code の shape は変わらないため golden 更新はない。今回の修正は runtime support の panic payload 構築だけに閉じている。

## 残件

- VM 上の short benchmark であり absolute value は環境依存。before/after は同じ VM・同じ count で比較した
- payload extraction の一時変数は残っている。`scoref2p1` は handwritten cost 23 に対して generated cost 54 で、invalid variant fallback 以外の inline cost 削減は対象外
- CI benchmark 実行と regression threshold は引き続き入れていない
