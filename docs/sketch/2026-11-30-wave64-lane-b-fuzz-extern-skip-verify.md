# wave64 lane B 検証: compile fuzz mutation-time `@extern` skip

## 結果

`FuzzCompile` の単一 file oracle 対象外判定を `compileOracleOutOfScope` へ集約し、初期 seed filter と fuzz callback の mutation-time gate で共用するようにした。mutation が `@extern` declaration を作った入力は compile 前に skip され、lane A の backing witness によって生成 Go typecheck が missing handwritten backing を正しく検出するようになっても、oracle 対象外入力を false positive として報告しない。

対象外判定は保守的な文字列判定で、`@extern` または tutorial package import を含む入力を除く。これは compile fuzz の seed policy と同じ境界である。

## 検証

- `TestCompileOracleOutOfScope` — mutation-time gate と同じ helper が `@extern` 入力を out-of-scope、通常の single-file 入力を in-scope と判定することを固定
- `go test ./internal/build -run 'TestCompileOracleOutOfScope|TestKnownBugsCompile' -count=1` — pass
- `go test ./...` — pass

残件なし。
