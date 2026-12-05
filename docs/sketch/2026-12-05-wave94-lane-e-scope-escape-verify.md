# wave94 lane E 検証: lambda返り値のscope escape panic

- 目的: invalid inputでもcompilerがpanicせずdiagnosticを返すように、`fn a()->A=(fn()->Scope.defer A)` 形のescape解析nil pointer panicを修正する
- 関連: wave94 prompts lane E、corpus `internal/build/testdata/fuzz/FuzzCompile/c7d6f091ed59ecc3`
- 検証日: 2026-12-05

## 結果

修正した。原因は、resolverが未解決と診断したnameのrecovery `Var`がnil symbolを持つ一方、escape解析のcapture収集とdanger walkがresolved symbol前提で扱っていたこと。lambdaの返り値側でclosureがdanger文脈に置かれると、未解決nameがcapture扱いされ、`sym.Name`参照でnil pointer panicになった。

`capturedVars`はnil symbolのrecovery `Var`をcaptureへ入れず、`escWalk`の`Var` caseもnil symbolをescape意味なしとして返すようにした。未解決name自体の診断はresolver/type checker側の既存diagnosticが正であり、escape解析は二重報告しない。

## red/green

実装前に`testdata/spec/recovery_escape_unresolved_lambda.gom`を追加し、`go test ./internal/build -run 'TestSpec/recovery_escape_unresolved_lambda' -count=1`で`escape.go:1462`のnil pointer panicを再現した。

修正後は同testがpanicせずdiagnostic比較へ進み、`-update`で期待値を固定した。`gom check /tmp/repro.gom`でもexit 1のJSON diagnostic（E0201/E0401）になり、panicしないことを確認した。

## 検証

- `go test ./internal/build -run 'TestSpec/recovery_escape_unresolved_lambda' -count=1`
- `go test ./internal/build -run 'FuzzCompile/c7d6f091ed59ecc3' -count=1`
- `go test ./internal/build -count=1`
- `go run ./cmd/gom check /tmp/repro.gom` — panicなし、4件のerror diagnostic

## 残件

なし。knownBugs entryは除去し、corpus fileはlive regression seedとして残した。TODO entryはこのPRで`[x]`へ更新した。
