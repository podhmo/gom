# compile-only検査は単一packageのgenerated outputへ限定してgo/typesを使う

- 状態: 採用（wave94 lane C調査 + restricted prototype、[検証](../sketch/2026-12-05-wave94-lane-c-compile-only-go-types-verify.md)）
- 日付: 2026-12-05

## Context

compileだけを確認するtestの一部は、generated `.go`をscratch moduleへ書いてchild process `go build`を起動している。linkや実行が不要ならprocess起動・module解決・link costは過剰に見える。一方でcompiler testには、Go compilerそのもののdiagnostic、link、実行、位置foldを検査するtestも多く、全部をin-process化できるわけではない。

## Investigation

`FuzzCompile`系は既にgenerated Goをin-process `go/types`で検査している。importerは`go list -export`が返すcompiled export dataを`go/importer.ForCompiler`で読む。これは`import go` loaderと同じ型情報源なので、Gom compilerが見ているGo APIと同じexport-data境界になる。

wave94 lane Cでは`TestCompileFilesTmpVarsDontCollide`をrestricted prototypeとして移行した。このtestは2つのgenerated fileが同じGo package内でtypecheckすることだけを確認し、実行もlinkもしない。移行後はscratch moduleとchild `go build`を消し、generated fileをin-memoryでparse/typecheckする。localでは`go test -count=3 -v`の個別test時間が0.09-0.10sから0.05-0.06sになった。

## Decision

compile-only検査への`go/types`利用は、次の条件を全部満たすgenerated-output testに限定して採用する。

1. 検査対象が1つのGo packageに揃ったgenerated file群である
2. link、実行、binary artifact、Go compilerのstderr、position foldを検査しない
3. import先はcompiled export dataを持つ通常のGo module dependency（`rt`、stdlib、他の公開Go package）である
4. module-localなgenerated dependencyやhandwritten `@extern` backingをtypecheckへ混ぜない

この条件外ではchild `go build`を維持する。特に`gom build -go`、Go diagnostic folding、panic/runtime stack、実行結果比較、native binary cache、realworld exampleは対象外である。

## Boundary

- `rt`/`stdlib`はgenerated codeの普通のGo dependencyとしてexport dataから読む。in-memoryでそれらのsourceを再typecheckしない
- cold export dataのcompile costはGo build cacheへ委ねる。`go/types`化はlink/process起動を減らすが、dependency解決のcold costを消すものではない
- generated callerが未emitのmodule-local Gom dependencyをimportする場合、export dataがないためこの方式では検査できない。dependency compile/materializeを再実装しない
- diagnostic fidelityは`go build`より低い。`go/types`のerror text/positionはGo compilerのfinal diagnosticではなく、linkerやbuild constraint、cgoのerrorも出ない。利用者向けdiagnosticやCLI挙動のtestはchild toolを使う

## Alternatives

- **compile-only testをすべて`go/types`化する**: 不採用。位置fold、CLI、link、実行を検査するtestが混ざり、module-local dependency境界を再実装することになる。
- **source importerを自作する**: 不採用。module resolution、build constraints、generics、export semanticsをGo toolchainへ追従させる保守costが大きい。
- **現行のchild `go build`だけを維持する**: 不採用。単一packageのcompile-only testでは既存fuzz oracleと同じgo/types境界を再利用でき、process/link costを減らせる。

## Consequences

- wave94 lane Cでは`TestCompileFilesTmpVarsDontCollide`だけを移行する。workflowは変更しない
- 追加移行は条件を満たすtestに限り、bench/CI時間の evidence付きで行う
- compile-onlyでもlink/execution/diagnostic fidelityが必要なtestはchild `go build`を正とする
