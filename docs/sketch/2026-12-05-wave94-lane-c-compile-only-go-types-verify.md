# wave94 lane C 検証: compile-only検査のgo/types化

- 目的: compile-only E2Eをchild `go build`からin-process `go/types`へ寄せられる範囲を調べる
- 検証日: 2026-12-05
- 決定: [compile-only-go-types-boundary](../decisions/2026-12-05-compile-only-go-types-boundary.md)

## 調査結果

### scope

実行・link・Go compiler diagnostic・position foldを必要としないtestだけが候補になる。`TestCompileFilesTmpVarsDontCollide`は、2つのgenerated fileが同じGo package内でtypecheckすることだけを見るcompile-only testなのでrestricted prototypeとして移行した。

対象外:

- `compiledDiff` / runner / realworld examples: binary executionが目的
- `gom build -go`とGo diagnostic folding: child Go compilerそのものが目的
- panic/runtime stack test: linked binaryとruntime tracebackが目的
- native binary cache test: Go compiler/linker keyとbinary artifactが目的

### export data / importer boundary

既存`FuzzCompile` oracleは`go list -export`のcompiled export dataを`go/importer.ForCompiler`で読み、generated Goをin-process `go/types`で検査している。prototypeでも同じhelperを使った。`rt`やstdlibはsourceを再typecheckせず、compiled packageのexport data経由で見る。

この方式は未emitのmodule-local Gom dependencyやhandwritten `@extern` backingを混ぜられない。dependency compile/export materializationをtest harnessへ再実装しない。

### rt/stdlib handling

generated codeがimportする`rt`やstdlibは通常のGo module dependencyとしてexport dataから読む。cold時のcompile costはGo build cacheに残る。`go/types`化で消えるのは対象packageのchild `go build` processとlink中心のcostで、Go API解決そのものではない。

### diagnostic fidelity

`go/types`はtype errorを返すが、Go compiler final diagnostic、linker error、build constraint/cgo error、stderr foldingは再現しない。したがってdiagnosticやCLIを検査するtestはchild `go build`を維持する。

## prototype計測

`TestCompileFilesTmpVarsDontCollide`の`go test -count=3 -v`で、個別test時間はchild `go build`版0.09-0.10s、go/types版0.05-0.06sだった。`go test ./internal/build -run '^TestCompileFilesTmpVarsDontCollide$' -count=1`はgo/types版で0.053sだった。

## 検証

- `go test ./internal/build -run '^TestCompileFilesTmpVarsDontCollide$' -count=3 -v`
- `go test ./internal/build -run '^TestCompileFilesTmpVarsDontCollide$' -count=1`

workflowは変更していない。
