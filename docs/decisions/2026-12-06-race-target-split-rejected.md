# race対象分割は計測benefit不足のため採用しない

- 状態: 採用（wave95 lane C計測 — 分割そのものは不採用、[検証](../sketch/2026-12-06-wave95-lane-c-race-split-verify.md)）
- 日付: 2026-12-06
- 関連: [race-target-ast-registry](2026-12-05-race-target-ast-registry.md)、[ci-test-cache-race-boundary](2026-12-05-ci-test-cache-race-boundary.md)

## Context

wave94 lane BのAST registryは、`cmd/gom`、`internal/build`、`internal/fuzzutil`、`internal/goimport`、`rt`を保守的なrace targetとして登録した。wave95 lane Cでは、このregistry入力でroot module testを「targetだけ`-race`、残りはraceなし」へ分割したときのbenefitを測った。

## Decision

race対象分割は採用しない。`go test -race ./...`とAST registry gateを維持する。

理由は3つある。

1. warmでもCPU削減が小さい。今回の計測では、full raceがwall 23.73s / CPU 149.05s、分割逐語実行がwall 26.26s / CPU 145.87sだった。CPU差は約2.1%で、wallは逐語実行では悪化する。
2. coldではrace/non-race両方が同じdependencyを別build variantとしてcompileするため、full raceより悪い。full raceはwall 81.86s / CPU 516.23s、分割合計はwall 94.44s / CPU 536.64sだった。
3. coverage判断が benefit を上回る複雑さを持つ。target package自体のtestはraceを維持できるが、examples/tutorialのようなnon-target testも同じprocess内で`internal/build`やloaderを使う。splitではそのin-process呼び出しがrace instrumentationから外れる。child-process binaryは従来どおりrace coverage外なので変わらない一方、このin-process coverage lossはregistryだけでは境界を証明できない。

## Consequences

- `scripts/race-targets.txt`と`check-race-targets`は維持する。新規並行signalの取りこぼし防止としての価値は分割不採用でも残る。
- CI workflowは変更しない。race分割を再検討する場合は、少なくともin-process利用を含むcoverage matrixと、cold時のduplicate compileを避ける構成が先に必要である。
- PR test result cache populationとは独立の問題として扱う。
