# wave75 lane E2 benchmark methodology安定化

## scope

constructor/payload matrixを広げず、noise floor確定、input case固定効果、direct/opaque inline境界分離、allocation-sensitive workload追加の4方向だけ整える。tuning、CI閾値、大規模suite恒久化、memory profile整備は行わない。

## 実装

- `scripts/bench-generated.sh`: `BENCHRE` で benchmark selection、`RUNS` で benchmark binaryの独立run回数を指定できるようにした
- `scripts/bench-ratio.py`: benchmark名を汎用に parseし、median ratioに加えて ns/op median [min,max] と spreadを出すようにした
- `BenchmarkMatchInput`: `f4p1` / `n8p1` で first fixed、last fixed、deterministic shuffled rotationを追加
- `BenchmarkInlineBoundary`: 既存 `f2p1` に加え `f4p1` / `n8p1` の direct/opaqueを追加
- `BenchmarkMatchAllocation`: `f8p2` / `n8p2` constructorをloop内で作りmatchする allocation込みworkloadを追加
- `bench/README.md`: 実行方法と判断時の注意を更新

## 実行環境

- branch/HEAD: `devin/1796215483-wave75-lane-e2-bench-methodology` / `e23ada84fd81`（measurement前、bench入力差分あり）
- `go version go1.27.1 linux/amd64`
- GOOS/GOARCH: `linux/amd64`

## noise floor

command:

```sh
RUNS=3 COUNT=3 BENCHTIME=0.3s BENCHRE='MatchMatrix/(gom|handwritten)/(f2p0|f4p1|n8p1)$' sh scripts/bench-generated.sh /tmp/gom-wave75-e2-noise.txt
python3 scripts/bench-ratio.py /tmp/gom-wave75-e2-noise.txt
```

| benchmark | ns/op ratio | B/op ratio | allocs/op ratio | gom ns/op median [min,max] | handwritten ns/op median [min,max] | gom ns spread | handwritten ns spread |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| BenchmarkMatchMatrix/f2p0 | 1.09x | n/a | n/a | 1.611 [1.521,1.909] | 1.473 [1.402,1.569] | 24% | 11% |
| BenchmarkMatchMatrix/f4p1 | 1.16x | n/a | n/a | 2.056 [1.907,2.339] | 1.778 [1.584,2.107] | 21% | 29% |
| BenchmarkMatchMatrix/n8p1 | 1.11x | n/a | n/a | 3.289 [2.947,5.023] | 2.975 [2.490,3.637] | 63% | 39% |

`spread` は `(max-min)/median` であり外れ値を含む広い目安だが、代表cellで 11%〜63% ある。1.09x〜1.16xの median ratioは、この分解能では構造的退行と断定できない。少なくとも現行methodでは 1.2x未満の差は tuning根拠にしない。

## input/inline/allocation effects

command:

```sh
RUNS=3 COUNT=3 BENCHTIME=0.2s BENCHRE='^(BenchmarkMatchInput|BenchmarkInlineBoundary|BenchmarkMatchAllocation)' sh scripts/bench-generated.sh /tmp/gom-wave75-e2-effects.txt
python3 scripts/bench-ratio.py /tmp/gom-wave75-e2-effects.txt
```

| benchmark | ns/op ratio | B/op ratio | allocs/op ratio | gom ns/op median [min,max] | handwritten ns/op median [min,max] | gom ns spread | handwritten ns spread |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| BenchmarkInlineBoundary/direct | 0.97x | n/a | n/a | 1.274 [1.160,1.867] | 1.310 [1.116,1.614] | 55% | 38% |
| BenchmarkInlineBoundary/f4p1/direct | 1.29x | n/a | n/a | 1.196 [1.127,1.640] | 0.927 [0.829,1.193] | 43% | 39% |
| BenchmarkInlineBoundary/f4p1/opaque | 1.06x | n/a | n/a | 2.161 [2.018,2.831] | 2.030 [1.717,3.408] | 38% | 83% |
| BenchmarkInlineBoundary/n8p1/direct | 1.30x | n/a | n/a | 3.251 [2.797,4.346] | 2.505 [2.326,3.083] | 48% | 30% |
| BenchmarkInlineBoundary/n8p1/opaque | 1.40x | n/a | n/a | 3.497 [3.036,4.087] | 2.495 [2.348,3.246] | 30% | 36% |
| BenchmarkInlineBoundary/opaque | 0.93x | n/a | n/a | 2.356 [2.266,2.542] | 2.526 [2.187,3.384] | 12% | 47% |
| BenchmarkMatchAllocation/f8p2 | 0.99x | 1.00x | 1.00x | 16.280 [14.800,22.790] | 16.450 [15.620,16.850] | 49% | 7% |
| BenchmarkMatchAllocation/n8p2 | 0.97x | 1.00x | 1.00x | 16.890 [14.320,26.800] | 17.390 [15.350,30.680] | 74% | 88% |
| BenchmarkMatchInput/f4p1first | 1.33x | n/a | n/a | 2.255 [1.762,2.788] | 1.696 [1.568,2.339] | 45% | 45% |
| BenchmarkMatchInput/f4p1last | 1.11x | n/a | n/a | 2.248 [2.001,3.009] | 2.021 [1.636,3.078] | 45% | 71% |
| BenchmarkMatchInput/f4p1rotate | 0.76x | n/a | n/a | 2.444 [2.324,3.158] | 3.220 [2.609,3.984] | 34% | 43% |
| BenchmarkMatchInput/n8p1first | 1.46x | n/a | n/a | 3.156 [2.533,6.015] | 2.156 [1.968,4.681] | 110% | 126% |
| BenchmarkMatchInput/n8p1last | 1.38x | n/a | n/a | 3.744 [3.038,7.473] | 2.716 [2.381,5.534] | 118% | 116% |
| BenchmarkMatchInput/n8p1rotate | 1.02x | n/a | n/a | 2.842 [2.765,3.096] | 2.791 [2.542,3.933] | 12% | 50% |

観察:

- input case固定効果は大きい。`n8p1` は first/last fixedで 1.46x/1.38x に見えるが、shuffled rotationでは 1.02x。fixed caseのspreadも 110%前後あり、matrixの単一fixed inputだけではcase差とcodegen差を分けられない
- `f4p1` も first/lastで 1.33x/1.11x、rotationで 0.76x と符号が変わる。constructor inputの選択が小さいcellのratioを支配しうる
- inline境界は一様ではない。`f4p1` は direct 1.29x / opaque 1.06x、`n8p1` は direct 1.30x / opaque 1.40x、`f2p1` は direct 0.97x / opaque 0.93x。shapeごとに効き方が違い、spreadも大きい
- allocation込みworkloadでは B/op ratio・allocs/op ratioが両cellとも 1.00x。ns/op ratioも 0.97x〜0.99xで、allocation-sensitiveな構造的退行は見えない

## 判断

wave75では tuningへ進まない。今回の方法論安定化で、従来matrixの小さい差は input case固定効果・inline境界・測定spreadと分離できていないことが確認できた。allocation込みworkloadではmemory ratio差がないため、現時点で構造的退行と呼べる観測はない。

次にbenchmarkを使うときは、代表cellを `RUNS` 付きで測り、spreadの小さいrotation/allocation workloadを優先して判断する。fixed-input scalar matrixの 1.2x未満の差は tuning根拠にしない。安定した構造的退行が見えた場合だけshape限定tuningを次wave以降で検討する。

## checks

- `go test ./bench -run '^$' -bench 'BenchmarkMatch(Input|Allocation)/' -benchmem -count=1 -benchtime=1000x` pass（smoke）
- `python3 scripts/bench-ratio.py` が nested benchmark labelと CPU suffixなし outputを読むことを確認
- `gofmt -l .` 出力なし
- `go vet ./...` pass
- `go test ./...` pass
- `sh scripts/check-sumtype.sh` pass
- `sh scripts/check-staticcheck.sh` pass
