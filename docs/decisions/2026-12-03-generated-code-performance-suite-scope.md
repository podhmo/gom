# generated-code performance suiteは現行の小さいpair benchmarkのまま維持する

- 状態: 採用
- 日付: 2026-12-03

## Problem

wave75 lane E2で benchmark methodologyを noise-first へ安定化したあと、rotation/allocation workload中心に安定した差が出るかが残っていた。安定した構造的退行があるならshape限定 tuning、差が大きく多形状へ広がるなら大規模suiteやmemory profileの採否を決める必要があった。

## Decision

現時点では **大規模 generated-code performance suite、memory profile整備、shape限定 tuningのいずれも採用しない**。`bench/` は現行の小さい generated-vs-handwritten pair benchmarkのまま維持し、codegen変更前後の相対比較に使う。

判断規則は [generated-code-benchmark-methodology](2026-12-02-generated-code-benchmark-methodology.md) を継続する。fixed-input scalar matrixの1.2x未満の差は tuning根拠にしない。rotation/allocationで 1.2xを超える安定した構造的退行、またはB/op・allocs/opの再現性ある悪化が見えた時点で再評価する。

## 根拠

wave78 lane E3の再測定では、`n8p1rotate` の ns/op ratioが 1.11x / 1.12x と方向は再現したが、絶対差は約0.29 ns/op、spreadは外れ値を含み大きく、既定の1.2x未満だった。allocation込みworkloadでは ns/op ratio 0.96x前後、B/op・allocs/op ratioは1.00xで、memory/allocationの構造的退行は見えなかった。

## Verification

[wave78 lane E3検証](../sketch/2026-12-03-wave78-lane-e3-bench-reevaluation-verify.md)。
