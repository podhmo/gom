# wave78 lane E3 generated-code performance suite再評価

- 日付: 2026-12-03
- lane: wave78 E3
- 対象: rotation/allocation workload中心の安定差、大規模suite・memory profile・shape限定tuningの採否

## 実行環境

- branch/HEAD: `devin/1796260383-wave78-e3-bench-reevaluation` / `a7cf9ad5` + `bench/bench.go` regeneration（M1 metadata output差分）
- `go version go1.27.1 linux/amd64`
- GOOS/GOARCH: `linux/amd64`
- benchmark scriptは毎回 `gom info bench` / `gom build bench/bench.gom` でartifactを再生成する

M1でADT metadata registrationが増えたため、今回の測定で `bench/bench.go` を再生成した。このregistrationはpackage init時だけで、benchmark loop内のmatch/allocation計測には入らない。

## 測定1: rotation + allocation代表cell

command:

```sh
RUNS=5 COUNT=2 BENCHTIME=0.3s \
BENCHRE='BenchmarkMatch(Input|Allocation)/(gom|handwritten)/(f4p1rotate|n8p1rotate|f8p2|n8p2)$' \
sh scripts/bench-generated.sh /tmp/gom-wave78-e3.txt
python3 scripts/bench-ratio.py /tmp/gom-wave78-e3.txt
```

| benchmark | ns/op ratio | B/op ratio | allocs/op ratio | gom ns/op median [min,max] | handwritten ns/op median [min,max] | gom ns spread | handwritten ns spread |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| BenchmarkMatchAllocation/f8p2 | 0.98x | 1.00x | 1.00x | 12.975 [12.670,13.860] | 13.205 [12.960,17.520] | 9% | 35% |
| BenchmarkMatchAllocation/n8p2 | 0.96x | 1.00x | 1.00x | 13.290 [12.770,31.690] | 13.785 [13.250,14.010] | 142% | 6% |
| BenchmarkMatchInput/f4p1rotate | 0.84x | n/a | n/a | 2.103 [2.061,2.476] | 2.509 [2.333,3.790] | 20% | 58% |
| BenchmarkMatchInput/n8p1rotate | 1.11x | n/a | n/a | 2.561 [2.514,2.826] | 2.315 [2.271,2.765] | 12% | 21% |

## 測定2: n8 rotation/allocationの追認

`n8p1rotate` だけが1.1x方向だったため、benchtimeとcountを増やして追認した。

command:

```sh
RUNS=5 COUNT=3 BENCHTIME=0.5s \
BENCHRE='BenchmarkMatch(Input|Allocation)/(gom|handwritten)/(n8p1rotate|n8p2)$' \
sh scripts/bench-generated.sh /tmp/gom-wave78-e3-n8.txt
python3 scripts/bench-ratio.py /tmp/gom-wave78-e3-n8.txt
```

| benchmark | ns/op ratio | B/op ratio | allocs/op ratio | gom ns/op median [min,max] | handwritten ns/op median [min,max] | gom ns spread | handwritten ns spread |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| BenchmarkMatchAllocation/n8p2 | 0.96x | 1.00x | 1.00x | 12.920 [12.720,29.180] | 13.470 [13.190,24.670] | 127% | 85% |
| BenchmarkMatchInput/n8p1rotate | 1.12x | n/a | n/a | 2.609 [2.551,4.073] | 2.323 [2.272,4.974] | 58% | 116% |

## 観察

- `n8p1rotate` の ratioは 1.11x / 1.12x と方向は再現した。ただし絶対差は約0.29 ns/opで、外れ値を含むspreadも大きい。wave75で決めた「1.2x未満はtuning根拠にしない」を超えない
- `f4p1rotate` は 0.84xで逆向きであり、constructor数やshapeをまたぐ一様な退行ではない
- allocation込みworkloadは `f8p2` / `n8p2` とも B/op ratio 1.00x、allocs/op ratio 1.00x。ns/opも0.96x〜0.98xで、allocation-sensitiveな構造的退行は見えない
- M1のADT metadata registrationはinit-onlyであり、今回のloop内ratio差の説明にはならない。benchmark artifactはcurrent compilerで再生成済み

## 採否

| 候補 | 採否 | 理由 |
| --- | --- | --- |
| 大規模 generated-code performance suite | 不採用 | 観測された差は小さく形状依存。大規模化しても判断材料が増えない |
| memory profile整備 | 不採用 | B/op・allocs/op ratioはallocation workloadで1.00x。見るべきmemory signalがない |
| shape限定 tuning | 不採用 | `n8p1rotate` は再現したが1.12x・約0.29ns/opに留まり、既定の1.2x未満。`f4p1rotate`は逆向き |
| 現行小さいpair benchmark維持 | 採用 | codegen変更前後の相対比較には使える。判断はrotation/allocationとspreadを優先する |

## 決定

[generated-code-performance-suite-scope](../decisions/2026-12-03-generated-code-performance-suite-scope.md) を追加し、現行の小さいpair benchmarkのまま維持する。open questionはcloseする。

## checks

- 上記2系統のbenchmark runはいずれもexit 0
- lane変更は `bench/bench.go` regenerationとdocsのみ。Go全体testはM1 laneでrace付きpass済み、E3ではcompiler変更なし
