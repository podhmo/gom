# generated code benchmark methodologyはnoise-firstで安定化する

- 状態: 採用
- 日付: 2026-12-02

## 文脈

wave74 lane Eの match constructor matrixでは constructor/payload/nested shapeに単調な悪化傾向がなかったが、cellの絶対時間は 1.2〜3.0 ns/op と小さく、1.2x前後の ratioが測定ノイズと分離できなかった。matrix段数を増やしても、この分解能では構造的退行かどうか判断できない。

## 決定

constructor/payload matrixを広げず、測定方法を noise-first で安定化する。benchmark判断では median ratioだけでなく、独立runを含む repeated sampleの min/max spreadを併記し、spreadが大きいcellの小さい差は構造的退行と読まない。

`bench/` の見る方向は次の4つに限定する。

1. `RUNS` / `BENCHRE` / `COUNT` / `BENCHTIME` で代表cellへ絞った独立run測定を行い、noise floorを記録する
2. `BenchmarkMatchInput` で input constructor固定効果を first/last/shuffled rotationで分離する
3. `BenchmarkInlineBoundary` で direct callとopaque callを generated/handwritten両側で分離する
4. `BenchmarkMatchAllocation` で constructor allocationを含むmatch workloadの B/op・allocs/op を見る

CI閾値、大規模suite恒久化、memory profile整備、tuning実装は含めない。安定した構造的退行が見えた場合だけ、そのshapeに限定した tuningを次wave以降で検討する。

## 検証

[wave75 lane E2検証](../sketch/2026-12-02-wave75-lane-e2-bench-methodology-verify.md)。
