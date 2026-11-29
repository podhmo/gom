# generated code benchmark pair を bench/ に置く

- 状態: 採用
- 日付: 2026-11-29
- Supersedes: [generated-code-benchmark-harness](2026-11-05-generated-code-benchmark-harness.md) の配置三分類のうち、generated shape と handwritten mirror を比較する恒常 benchmark の置き場

## 文脈

P5-3 の benchmark は `stdlib/<pkg>/bench_test.go` と `experiments/p5` の scratch mirror に分かれていた。これは artifact 直測定と shape probe には合うが、codegen 変更前後に「生成コードと handwritten Go の比率」を同じ手順で記録する恒常基盤にはなっていなかった。wave62 lane D/E で runtime representation や codegen shape を変えるたびに、dispatch・allocation・match の小さい信号を同じ環境で取りたい（wave62 lane E）。

## 決定

generated code と handwritten Go の比較ペアは repository root の `bench/` に置く。

- `bench/bench.gom` が測定対象の小さい Gom workload、`bench/bench.gomi` と `bench/bench.go` が interface/generated artifact、`bench/handwritten.go` が人手で書いた比較実装、`bench/bench_test.go` が pair benchmark
- 最初の workload は小さい dispatch / allocation / match に限定する。大きい benchmark suite や最適化対象の網羅は目的にしない
- `scripts/bench-generated.sh` は `gom info` / `gom build` で artifact を再生成してから `go test ./bench -bench` を実行する。raw output はファイルに残せるが、`bench/results/` は gitignore する
- `scripts/bench-ratio.py` は raw output から `gom` / `handwritten` subbenchmark の ns/op・B/op・allocs/op ratio を Markdown table で出す
- 結果を残すときは `docs/sketch/YYYY-MM-DD-<topic>-bench.md` に ratio・commit・`go version`・GOOS/GOARCH・実行コマンドを記録する。machine variance があるため絶対値や単発 ratio で判定しない
- CI job には追加せず、閾値 failure も入れない。`go test ./...` が benchmark function を compile するのは許容するが、benchmark 自体はローカル実行専用

`stdlib/<pkg>/bench_test.go` と `experiments/p5` は残す。前者は committed stdlib artifact の直接計測、後者は捨てる shape probe であり、`bench/` は codegen 変更前後の pair ratio を記録する入口とする。

## 却下した案

- `experiments/p5` に追加する → scratch module 前提で発見しにくく、恒常の記録手順と生成 artifact の freshness 管理が弱い
- CI で benchmark を実行し閾値を持つ → hosted runner の variance が大きく、絶対閾値は誤検知する。lane E の採択 scope でも禁止されている
- benchstat 依存を入れる → ratio 計算だけなら小さい local script で足り、toolchain footprint を増やさない

## 検証

prototype 記録: [wave62 lane E benchmark foundation verify](../sketch/2026-11-29-wave62-lane-e-benchmark-foundation-verify.md)。
