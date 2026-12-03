# `_test.gom` ファイル名は unsupported とし、test-only boundary は `test` / `@test` に限定する

- 状態: 採用・実装済み（wave80 lane A、検証: [sketch](../sketch/2026-12-03-wave80-lane-a-test-gom-verify.md)）
- 日付: 2026-12-03
- Superseded by: [test-only-gom-file-semantics](2026-12-03-test-only-gom-file-semantics.md)

## Problem

Go では `x_test.go` が test-only file として扱われる。Gom は `.gom` を同名の `.go` へ生成するため、`x_test.gom` は `x_test.go` を生成する。一方 Gom compiler は file name を test-only conditional として解釈せず、`x_test.gom` も通常どおり unconditional な package unit member として compile する。

wave80 lane A の probe で、この齟齬が実害を持つことを確認した。

1. `x_test.gom` だけを `gom build` すると compile は成功し、output は `x_test.go` だけになる。`gom run` では scratch module が production file を持たず、`no non-test Go files` で失敗する
2. `x_test.gom` が `f` を定義し、 sibling の `y.gom` が `f` を参照すると、Gom の shared package scope では compile が通り、`x_test.go` と `y.go` が生成される。しかし Go では `x_test.go` が test-only なので production の `y.go` から `f` は見えず、`go build` は `undefined: f` になる
3. `x_test.gom` に `test` declaration がある場合でも、`gom build` では test code が drop されるため output は production half の `x_test.go` だけになる。`gom test` では test half が `x_test_test.go` になり、production half自体も test-only file に入る

つまり現状は「Gom の package-unit semantics」と「生成 Go の file selection semantics」が一致せず、`gom build` が成功しても壊れた Go artifact を書き得る。

## Decision

`_test` で終わる base nameを持つ `.gom` file（`x_test.gom`、`_test.gom`）は **unsupported とし、compiler が E0005 で拒否する**。file-level の test-only conditional compilation は導入しない。Gom の test-only boundary は既存の declarative な仕組みに限定する:

- `test` declaration
- `@test` を付けた test-only helper の `fn` / `let`

これらは ordinary `.gom` file に書き、`gom build` では drop、`gom test` では generated `_test.go` half に入る。file name による第2の境界は持たない。

診断は E0004 と同じく driver boundary で行い、direct input・directory expansion・module-local transitive dependency emitをまとめてcoverする。span はfile-level diagnosticとしてfile先頭のpoint spanとする。`.gomi` はgenerated `.go`を直接持たないinterface fileなので対象外とする。

## Alternatives

- **`x_test.gom` を Go と同じく test-only source として扱う**: file単位のconditional compilationをGomへ導入することになる。`gom build` / `gom test` / `.gomi` conformance / dependency emit / incremental cache / inspect の全経路で inclusion ruleを二系統に分ける必要がある。既存の `test` declaration と `@test` が同じ需要をよりexplicitに担っており、costに見合わない。
- **生成file名をずらして通常fileにする**（例: `x_test.gom` → `x_test_gom.go`）: 「入力 `.gom` と同名の `.go`」という出力規則を崩し、userが既に持つGoの文件名直感ともずれる。`sibling collision` の扱いも複雑になる。
- **現状維持**: `gom build` が成功してもGo artifactがcompileされないケースを残す。特に sibling からの参照はGom側typecheckが通るため利用者には原因が分かりにくい。

## Consequences

- 新規 error code E0005 を追加する
- spec fixture `E0005_test.gom` で拒否をpinする
- implementation gap「`x_test.gom` は test-only の `x_test.go` を生成する filename conditional」は解消扱いにする
- `gom test` の pre-run failure が text で details を持たない問題はprobe中に再確認したが、本laneのscope外。wave80 lane A1の診断UX残件として closeout 入力へ残す
