# runtime panic 表示の `.gom` file:line:col 化

- 状態: 採用・実装済み（wave80 lane A0、検証: [sketch](../sketch/2026-12-03-wave80-lane-a0-rt-pos-ux-verify.md)）
- 日付: 2026-12-03
- Supersedes: [gom-run](2026-11-18-gom-run.md) のうち「成功時の stderr は常に byte-identical に素通しする」という細部

## Problem

Go runtime の panic traceback は `file:line` までしか出さない。生成 Go の `//line` directive によって compiled binary の frame は既に `.gom` の file:line を指すが、列は失われる。`//line file:line:col` は Go compiler の診断位置には効く一方、runtime traceback の表示形式には列がないため、生成 binary 単体の standard panic output だけでは列を復元できない。

一方で compiler は `SourceMap`（生成 Go 行 → `.gom` span）を持ち、`gom run` / `gom test` は process 起動側で panic output を解釈できる。eval 側の E90xx は既に span 付き診断なので、残っている主な gap は compiled program の runtime panic 表示である。

## Decision

runtime panic 表示を次の 3 層で `.gom` の file:line:col へ近づける。

1. `gom run` は child process の stderr を通常時は streaming のまま素通しし、`panic:` / `fatal error:` で始まる crash output だけを process 終了時に `GoPosIndex` で書き換える。source map が 1 つの construct に解決した frame は `file:line:col` にし、PC offset trailer は落とさない。ambiguous・unmapped な frame は生の `file:line` のまま残す。
2. `gom test` の既存 2 部構成 panic output でも、source map が解決した frame の rendered half を `file:line:col` にする。raw half は従来どおり残す。
3. `todo ()` の生成コードは hole の `.gom` file:line:col を `rt.Todo` へ渡し、panic message を `gom: todo at FILE:LINE:COL` にする。これにより `gom run` を介さない直接実行や、frame の逆引きが ambiguous な場合にも hole 位置が残る。

除算ゼロ・nil dereference・index out of range など Go runtime 自身が出す panic には explicit check を生成しない。意味・性能・inline化へ影響し、全 runtime error を compiler が列挙する必要があるためである。直接実行される compiled binary の standard traceback に列を出せない制約は Go runtime 側の表示形式の制限として残す。

## Alternatives

- **`gom run` の stderr を全量 capture してから書き換える**: 実装は単純だが、正常終了する long-running / interactive program の stderr まで遅延する。panic header 以降だけを capture する streaming writer にした。
- **rendered trace と raw traceの 2 部構成を `gom run` にも出す**: `gom test` と揃うが、terminal 上の crash output が倍になり読みにくい。`gom run` では PC offset を残したまま 1 本の trace を in-place に補強する。
- **runtime error ごとに explicit check を生成する**: 列だけでなく operator 位置も正確にできるが、全数式・index・nil dereference に検査が入り、生成コードと性能を大きく変える。需要に対して重すぎる。
- **何もしない**: `//line` の file:line は既に出るが、wave80 RT-POS-UX の目的である列表示を満たさない。

## Consequences

- spec 12 節の `gom run` / `gom test` panic output 規定と design 2.2 / 4.8 を更新する。
- `GoPosIndex.RenderStack` は source-map mapped frame に列を付ける。新しい `RenderStackInPlace` は `gom run` 用に PC offset trailer を保持する。
- `rt.Todo` は optional position を受ける。既存生成物が zero-arg call のままコンパイルできるよう variadic にするが、新しい生成コードは常に位置を渡す。
