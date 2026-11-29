# wave65 lane C: direct/opaque inline boundary benchmark 検証

- 日付: 2026-11-30
- lane scope: BENCH-3。same function body で generated direct call、generated opaque call、handwritten direct inlining、handwritten opaque call を分離する。CI 実行、閾値 failure、最適化実装は入れない

## 実装

- `BenchmarkInlineBoundary` を `bench/bench_test.go` に追加。対象は flat/2 constructors/1 payload の `scoref2p1` / `handScoreF2P1`
- 4 系列: `gom/direct`、`gom/opaque`、`handwritten/direct`、`handwritten/opaque`
- `scripts/bench-ratio.py` の対象 benchmark 名に `InlineBoundary` を追加
- `scripts/bench-generated.sh` の通常どおり `gom info` / `gom build` を実行し、`bench/bench.go` を byte-fresh にした。line directive は現行 `bench/bench.gom` の実行番号へ更新された

## 計測

- branch base: `197e4585`（wave65 lane B）
- `go version go1.27.1 linux/amd64`
- `GOOS=linux GOARCH=amd64`
- command: `COUNT=3 BENCHTIME=0.2s sh scripts/bench-generated.sh /tmp/wave65-inline-bench.txt`
- allocation はすべて `0 B/op`, `0 allocs/op`

median:

| series | ns/op median |
| --- | ---: |
| gom/direct | 2.064 |
| gom/opaque | 2.349 |
| handwritten/direct | 1.188 |
| handwritten/opaque | 2.341 |

ratio output:

| benchmark | ns/op ratio | B/op ratio | allocs/op ratio |
| --- | ---: | ---: | ---: |
| BenchmarkInlineBoundary/direct | 1.74x | n/a | n/a |
| BenchmarkInlineBoundary/opaque | 1.00x | n/a | n/a |

## 読み取り

opaque 経由では generated/handwritten がほぼ同じため、type switch body 自体の差はこの workload では小さい。direct では handwritten だけ 1.2 ns 程度へ下がり、generated は opaque とほぼ同じ 2.0–2.3 ns に留まる。

`go test ./bench -run '^$' -gcflags=-m=2` では:

- `scoref2p1`: `cannot inline ... cost 104 exceeds budget 80`
- `handScoreF2P1`: `can inline ... cost 23`

generated `scoref2p1` の default arm は `panic(rt.InvalidVariant("F2P1", v))`、handwritten は `panic("unreachable")`。payload extraction の一時変数もあるが、inline budget を超える主な差として invalid variant fallback の call を含む生成形が残っている。

## 次に見る codegen shape（1 件だけ）

invalid variant fallback の生成形。`rt.InvalidVariant` を direct body 内で毎回 call する形ではなく、inlining を阻害しない cold helper / cheaper panic path へ寄せられるかを別 lane で調べる。この lane では実装しない。

## 残件

- VM 上の short benchmark であり absolute value は環境依存。before/after 比較用の記録であり CI 閾値にはしない
- `scoref2p1` 1 workload のみ。constructor 数や nested match を変えた inline boundary matrix はまだない
