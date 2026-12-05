# wave94 lane G 検証: witness widthとprojection costの計測

- 目的: deep binary chain + witness field数を増やすbenchmarkを追加し、eager position projectionがいつ破綻するかを計測して idiomatic-gom guideへ反映する
- 根拠: goparser composite-head witness / typeparam witness / struct field modernizationの記録
- 検証日: 2026-12-05

## 実装

`bench/bench.gom`へ`Witness1/4/8`と`TreeW1/4/8`を追加した。treeは`Ptr TreeW*`のexplicit indirectionを持つbinary node chainで、各nodeがwitness recordを持つ。`buildlazyw*`はchild rootに保持済みの`pos`を読み、`buildeagerw*`はleft chainを辿ってroot positionを再計算する。

`BenchmarkWitnessProjection`はdepth 8/32/128 × width 1/4/8 × lazy/eagerを測る。width 1のrecordはGomのone-field record zero-cost wrapperになるため、record copy scalingはwidth 4/8を見る。

## 計測

環境:

- commit: lane G working branch（wave94 lane Aの上）
- `go version`: go1.27.1 linux/amd64
- command: `RUNS=1 COUNT=5 BENCHTIME=0.1s BENCHRE='WitnessProjection' sh scripts/bench-generated.sh /tmp/gom-witness-bench.txt`

median ns/op:

| depth / width | lazy | eager | eager/lazy | bytes/op |
| --- | ---: | ---: | ---: | ---: |
| 8 / 1 field | 219 | 260 | 1.19x | 320 |
| 8 / 4 fields | 399 | 491 | 1.23x | 544 |
| 8 / 8 fields | 410 | 402 | 0.98x | 832 |
| 32 / 1 field | 986 | 1,895 | 1.92x | 1,280 |
| 32 / 4 fields | 1,134 | 2,249 | 1.98x | 2,080 |
| 32 / 8 fields | 3,273 | 10,379 | 3.17x | 3,136 |
| 128 / 1 field | 3,991 | 27,467 | 6.88x | 5,120 |
| 128 / 4 fields | 4,356 | 25,762 | 5.91x | 8,224 |
| 128 / 8 fields | 6,044 | 27,350 | 4.53x | 12,352 |

allocation countはlazy/eagerでほぼ同じ（depth 128では256/257 allocs）。bytes/opはwidthに応じて増える。depth 8ではeager/lazy差はnoiseに埋れるが、depth 32でeager walkが見え始め、depth 128ではallocation profileが同じでもtimeが支配的になる。widthを増やすとlazy側のrecord copy/allocation bytesは増えるが、eager側はwidthよりchain walkが支配する。

## guide反映

`skills/idiomatic-gom/references/performance.md`へ次を追加した。

- parser/analyzerがconstruction時点で知っているshapeを後からAST decodeし直すならwitness treeを使う
- recursive childは`Ptr`で明示し、witnessは目的専用に小さく保つ
- rare pathでしか要らないpositionはeagerに全nodeへprojectionせず、lazyまたはincrementalにする
- wide witnessはcentral constructorで管理する

## 検証

- `go run ./cmd/gom info bench`
- `go run ./cmd/gom build bench/bench.gom`
- `go test ./bench -run '^$' -bench 'WitnessProjection/w4/(lazy|eager)/8$' -benchmem -count=1 -benchtime=0.01s`
- 上記matrix benchmark

## 残件

benchmarkはlocal専用でCI thresholdはない。width 8 / depth 32はGC noiseが大きいため、詳細比較では独立runを重ねる。
