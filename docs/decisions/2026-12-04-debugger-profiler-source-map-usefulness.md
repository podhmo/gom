# generated Go↔Gom source対応のdebugger/profilerでの有用性

- 状態: 採用（現行の`//line`対応は有用と確認。追加実装は見送り）
- 日付: 2026-12-04
- 検証: [wave87 lane D source map probe](../sketch/2026-12-04-wave87-lane-d-sourcemap-debug-profiler-probe.md)

## Context

wave86 lane Cで`gom eval`/REPLをv1の公開面にしない判断をした際、「generated Go↔Gom source対応をdebugger/profilerで活かせるか」がopen questionとして残った。現行compilerは生成Goにper-line re-pinした`//line`を出し、compiler内部には列を持つ`SourceMap`がある。

## Findings

- Delveは`//line`を通して`.gom` file:lineを表示し、`break main.gom:9`のようなbreakpoint指定、`.gom` source listing、`next`による行単位の進行、Gom由来の局所変数表示が動いた。
- `go tool pprof -lines` / `-list`も`.gom` file:lineへ帰属し、CPU profileのhot lineを`.gom` source付きで表示できた。
- 制約も明確である。`//line`は行粒度なので、1行へlowered展開された複数の中間計算は区別できない。`()`のようなruntime codeを持たない行には止まれない。optimized binaryではinlining/reorderingの影響を受ける。これらはGo debugger/profiler一般の制約であり、Gom固有の追加欠陥ではない。
- `-o`でsource treeと別dirへ生成した場合、`//line`のfile operandはcompiler入力pathのverbatimなので、debugger/profiler側のsource lookupはpath依存になる。absolute path入力なら安定するが、生成物へmachine-local pathを残す。relative path入力なら生成物と`.gom`の相対配置が必要で、配置が崩れた環境ではsource listingが落ちる。

## Decision

generated Go↔Gom source対応は現時点でもdebugger/profilerに有用であると結論づける。ただしwave87では追加実装しない。compiler内部の`SourceMap`を使うGom-aware debugger adapter、column付き`//line`、`gom run/test`へのdebug/profile起動補助、`-o`向けpath正規化は、実利用でどの不足が痛いか分かってから個別に検討する。

直近の実用導線は、生成Goをsource tree内に置く通常の`gom build`結果をDelve/`go tool pprof`へ渡すこと、必要なら`-gcflags=all='-N -l'`でunoptimized binaryを使うことである。

## Consequences

- open question「generated Go↔Gom source対応をdebugger/profilerで活かせるか」はcloseできる。
- 本decisionは新しいtooling surfaceを採用しない。仕様変更はない。
