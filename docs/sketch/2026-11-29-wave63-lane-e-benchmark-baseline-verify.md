# wave63 lane E — generated-code benchmark baseline

2026-11-29。wave62 lane E の `bench/` を使い、同一マシンで最初の baseline ratio を記録した。CI 実行・閾値 failure は入れない。

## 実行条件

- branch baseline commit: `1aa35d4c20635cfd62aec10f45d483996b3aff58`（lane D head）
- `go version go1.27.1 linux/amd64`
- `go env GOOS GOARCH` = `linux amd64`
- command: `sh scripts/bench-generated.sh bench/results/wave63-baseline.txt`
- default `COUNT=3`, `BENCHTIME=0.2s`
- ratio command: `python3 scripts/bench-ratio.py bench/results/wave63-baseline.txt`
- raw output は gitignored な `bench/results/wave63-baseline.txt`

## Baseline ratio

| benchmark | ns/op ratio | B/op ratio | allocs/op ratio |
| --- | ---: | ---: | ---: |
| BenchmarkAllocation/64 | 1.02x | 1.00x | 1.00x |
| BenchmarkAllocation/8 | 1.02x | 1.00x | 1.00x |
| BenchmarkDispatch | 1.09x | 1.00x | 1.00x |
| BenchmarkMatch | 1.32x | n/a | n/a |

## 読み方

- allocation は時間・memory・allocation count がほぼ一致する。現行 workload では generated recursion lowering が handwritten loop mirror と実用上同じ cost に見える
- dispatch は 1.09x。generated `Plus` が outer function + inner closure の形を取る構造差はあるが、memory/allocation count は一致する
- match は 1.32x で最大。ただし handwritten 約 1.45 ns/op、generated 約 1.9–2.0 ns/op と絶対差が小さく、matrix を増やさずに最適化対象へ確定はしない

## 次 workload

decision: [generated-code-next-benchmark-workload](../decisions/2026-11-29-generated-code-next-benchmark-workload.md)。constructor 数・payload 数・nested match の有無を変える match constructor matrix を次に測る。

## 残件

- matrix benchmark の実装は wave63 lane E の scope 外。BENCH-2 として TODO へ登録
- baseline は同一マシン比較の起点であり、CI 上の絶対閾値には使わない
- large performance suite の恒久化は open question のまま。今回の結果は、小さい pair でも match の shape 差を分離する matrix が先に要るという入力になる
