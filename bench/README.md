# generated-code benchmarks

`bench/` は生成コードと handwritten Go の小さい比較ペアを置くローカル実行専用の benchmark である。CI では実行せず、performance regression の閾値 failure も持たない。目的は codegen 変更前後の相対比較である。

ペア:

- `BenchmarkDispatch`: generated curried alias `Plus`（Gom source の `let plus`）と handwritten one-closure curried wrapper
- `BenchmarkMatch`: generated `match` type switch と handwritten type switch
- `BenchmarkMatchMatrix`: constructor 数（2/4/8）・payload 数（0/1/2）・nested match の有無を変えた generated/handwritten type switch pair。label は `f2p0`（flat/2 constructors/no payload）や `n8p2`（nested/8 constructors/2 payloads）。呼び出しは opaque function value 経由にし、handwritten 側だけが inline される効果を matrix 本体から外す
- `BenchmarkInlineBoundary`: same body の `scoref2p1` / `handScoreF2P1` を direct call と opaque function value call で測る pair。generated direct、generated opaque、handwritten direct inlining、handwritten opaque を分離する
- `BenchmarkAllocation`: generated list cons recursion と同じ algorithm の handwritten mirror

## 実行

```sh
# gom info / gom build で bench/bench.go を再生成してから測る
sh scripts/bench-generated.sh /tmp/gom-bench.txt
```

`COUNT` と `BENCHTIME` で測定時間を変えられる（default: COUNT=3, BENCHTIME=0.2s）:

```sh
COUNT=5 BENCHTIME=1s sh scripts/bench-generated.sh /tmp/gom-bench.txt
```

## 比率と記録

raw output から gom/handwritten ratio を出す。`COUNT` が複数回なら各 metric の median を使う:

```sh
python3 scripts/bench-ratio.py /tmp/gom-bench.txt
```

結果を残すときは ratio output を `docs/sketch/YYYY-MM-DD-<topic>-bench.md` へ貼り、次を添える。絶対値ではなく同じマシン・同じ count の before/after を比較する。

- commit / branch
- `go version`
- `go env GOOS GOARCH`
- 実行コマンドと `COUNT`
- 変更した codegen の対象
