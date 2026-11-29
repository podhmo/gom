# generated-code benchmarks

`bench/` は生成コードと handwritten Go の小さい比較ペアを置くローカル実行専用の benchmark である。CI では実行せず、performance regression の閾値 failure も持たない。目的は codegen 変更前後の相対比較である。

ペア:

- `BenchmarkDispatch`: generated curried alias `Plus`（Gom source の `let plus`）と handwritten one-closure curried wrapper
- `BenchmarkMatch`: generated `match` type switch と handwritten type switch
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
