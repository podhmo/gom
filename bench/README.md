# generated-code benchmarks

`bench/` は生成コードと handwritten Go の小さい比較ペアを置くローカル実行専用の benchmark である。CI では実行せず、performance regression の閾値 failure も持たない。目的は codegen 変更前後の相対比較である。

ペア:

- `BenchmarkDispatch`: generated curried alias `Plus`（Gom source の `let plus`）と handwritten one-closure curried wrapper
- `BenchmarkMatch`: generated `match` type switch と handwritten type switch
- `BenchmarkMatchMatrix`: constructor 数（2/4/8）・payload 数（0/1/2）・nested match の有無を変えた generated/handwritten type switch pair。label は `f2p0`（flat/2 constructors/no payload）や `n8p2`（nested/8 constructors/2 payloads）。呼び出しは opaque function value 経由にし、handwritten 側だけが inline される効果を matrix 本体から外す
- `BenchmarkInlineBoundary`: same body の score functionを direct call と opaque function value call で測る pair。`f2p1` に加え代表shape `f4p1` / `n8p1` を持ち、generated direct、generated opaque、handwritten direct inlining、handwritten opaque を分離する
- `BenchmarkMatchInput`: 代表shape `f4p1` / `n8p1` で input constructorを first fixed・last fixed・deterministic shuffled rotationに変える pair。constructor case固定効果を ratio差から分離する
- `BenchmarkMatchAllocation`: payload付き constructorを benchmark loop内で作って matchする pair。prebuilt inputだけでは見えない interface conversion / allocation込みのcostを見る
- `BenchmarkAllocation`: generated list cons recursion と同じ algorithm の handwritten mirror
- `BenchmarkWitnessProjection`: binary node chainを構築しながら witness recordのwidth（1/4/8 fields）とposition projection方針（child rootを読むlazy / chainを辿るeager）を変えるgenerated scenario。deep chainでeager projectionが線形inputに対して二乗化する境界を見る。1 field recordはGomのzero-cost wrapperになるため、record copy scalingは4/8 fieldsを主に読む

## 実行

```sh
# gom info / gom build で bench/bench.go を再生成してから測る
sh scripts/bench-generated.sh /tmp/gom-bench.txt
```

`COUNT` と `BENCHTIME` で測定時間を変えられる（default: COUNT=3, BENCHTIME=0.2s）。`BENCHRE` は `go test -bench` へ渡す regex、`RUNS` は benchmark binaryの独立実行回数（default: 1）。noise floorを見るときは代表cellへ絞り、独立runを重ねる:

```sh
COUNT=5 BENCHTIME=1s sh scripts/bench-generated.sh /tmp/gom-bench.txt
RUNS=5 COUNT=3 BENCHTIME=0.5s BENCHRE='MatchMatrix/(gom|handwritten)/(f2p0|f4p1|n8p1)$' sh scripts/bench-generated.sh /tmp/gom-bench-noise.txt
```

## 比率と記録

raw output から gom/handwritten ratio を出す。`COUNT` / `RUNS` が複数回なら各 metric の medianを使い、ns/op の min/max spread も出る。ratioだけでなく spreadが小さいことを確認してから構造的差と読む:

```sh
python3 scripts/bench-ratio.py /tmp/gom-bench.txt
```

結果を残すときは ratio output を `docs/sketch/YYYY-MM-DD-<topic>-bench.md` へ貼り、次を添える。絶対値ではなく同じマシン・同じ count の before/after を比較する。

- commit / branch
- `go version`
- `go env GOOS GOARCH`
- 実行コマンドと `COUNT`
- 変更した codegen の対象
