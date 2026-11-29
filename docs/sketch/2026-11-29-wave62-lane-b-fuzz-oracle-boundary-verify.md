# wave62 lane B: compile fuzz oracle の multi-package / `@extern` 境界調査

- 日付: 2026-11-29
- 状態: 調査記録（規範ではない）
- lane scope: 調査と決定のみ。実装しない

## 結論

`FuzzCompile` は single-file oracle として維持する。package-unit 相当への拡張も、`@extern` backing の synthetic shim 化も採用しない。決定は [compile fuzz oracle の package / `@extern` 境界](../decisions/2026-11-29-compile-fuzz-oracle-boundary.md) に記録した。

## 現行 oracle の形

- `FuzzCompile` は 1 byte string を `build.Compile(build.Input{Path: "fuzz.gom"})` へ渡す
- 生成物は `gen.go` と必要時だけ `gen_test.go` を同じ 1 package として parse/typecheck/vet-equivalent する
- generated Go typecheck は `go/types` + `go list -export` の importer で、compiler が emit した in-memory source を compiled dependency の export data に接続する
- seed は root-level の spec/golden/tutorial `.gom` に handwritten seed を足したもの。multi-file spec case は `testdata/spec/<case>/` へあるため最初から glob に入らない
- wave61 lane E で追加された除外は 2 種類: `import "github.com/podhmo/gom/tutorial/..."` を持つ tutorial capstone と、`@extern` を含む入力

## 生成依存 emit と clean checkout

`.gomi` と generated `.go` は別の境界を持つ。

- Gom 側 typecheck: dependency の `.gomi` だけで足りる。`internal/gomimport` は interface file を compile して公開面を作り、implementation `.gom` や generated `.go` を必要としない
- generated Go typecheck: `.gomi` では足りない。`go/types` importer は Go package の export data を読むため、import 先の compiled Go package が必要になる
- tutorial capstone の generated `.go` は commit されない。`tutorial/.gitignore` は `[0-9]*/*.go` を ignore し、`26-packages-tooling/fraction/fraction.go` / `ops.go` も ignore する。clean checkout では dependency emit 前に fraction package の export data が存在しない
- `gom build` / `gom run` は module-local `.gom` dependency を推移的に compile 対象へ加え、dependency output を source の隣へ書く。これは `build.Compile` の外側にある driver の compile/write scheduling である
- wave48 lane C の boundary にあるとおり、workspace sibling/module cache/toolchain stdlib は対象外で、mixed Go-Gom export-data dependency は compile/write を layer ごとに materialize する設計変更が残っている

したがって、single-file oracle が generated caller の typecheck まで行ったまま module-local source dependency を扱うには、dependency emit と export-data materialization を in-memory で再実装する必要がある。これは fuzz harness の責務を大きく超える。

## `.gomi` だけで typecheck できる範囲

できる:

- importing `.gom` の resolve/check
- imported package の公開 member/type/constructor/method/interface conformance
- `.gomi` directives（abstract/private/noescape/result-notaint 等）に基づく Gom 側 checking
- interface 依存の diagnostic span resolution

できない:

- generated Go caller の `go/types` typecheck に必要な export data の供給
- dependency implementation の codegen correctness
- `@extern` backing が実際に存在するか、handwritten Go signature が emitted caller と一致するか

`testdata/spec/foreignpkg` はこの境界を埋める既存 fixture である。`foreignpkg.gomi` に加えて、generated output を mirror した committed `foreignpkg.go` があるため、single-file fuzz input からの fixed dependency import は export data 経由で typecheck できる。ただしこれは dependency implementation を fuzz しているのではなく、fixed backing を import する caller の coverageである。

## mutation が nested input / extern boundary を壊す意味

### multi-file input

native `testing.F` は複数の入力引数を取れるが、可変個数の file unit を直接表す入力型はない。fixed file count なら引数を分けられるが、一般的な multi-file unit には framing が要る。byte mutation は次を同じ確率で壊す。

- file 本体
- file separator / length framing
- path/package 名
- import path
- `.gom` / `.gomi` / backing file の role

framing が壊れた入力は compiler input として invalid であり、「reject された」ことは compiler correctness の evidence にならない。framing を強くする custom encoding/generator を用意しない限り、accepted input への到達率が低い。

### dependency boundary

import path mutation の多くは E0203 の unresolved import に落ちる。reject は正しい応答だが、codegen/typecheck oracle へ進まない。coverage を保つには dependency graph を immutable fixture 化し、mutate するのは caller file だけに限定する必要がある。

### `@extern` boundary

`@extern` backing は compiler output ではなく user-supplied Go である。mutation が signature を変えた場合、fixed backing との mismatch は compiler bug ではない。backing 側を mutation しても同じである。spec はこの drift を `go build` / `go test` に委ねるため、generated-output typecheck oracle が mismatch を compiler failure として扱うと false positive になる。

synthetic shim を signature から作る方法もあるが、caller と backing が同じ typed signature から生成されるため drift を発見できない。しかも arbitrary Gom type の Go spelling/zero value を作るには codegen の型対応を oracle 側へ再実装する必要があり、自己確認の成本が高い。

## 比較

| 案 | 得られるもの | 成本/問題 | 判定 |
| --- | --- | --- | --- |
| package-unit driver 相当へ拡張 | sibling scope/name allocation/init cycle の mutation coverage | framing、diagnostic span ownership、unit output aggregation、dependency export-data materialization、driver scheduling の再実装が要る | 不採用 |
| handwritten backing を synthetic shim で表す | `@extern` seed を compile 後段へ進められる | caller/backing が同じ signature から作られる自己確認。実 backing drift は検出できず、mutation mismatch は false positive | 不採用 |
| single-file oracle として seed policy を明示 | oracle の責務が安定し、false positive がない | package graph/extern shim は mutation coverage から外れたまま | 採用 |

## 既存 coverage

- package-unit semantics: `internal/build/files_test.go`、`testdata/spec/ok_sibling_let/`、`E0605_package_clause_siblings/`、`E0907_init_cycle_siblings/` など
- dependency emit / clean checkout: `cmd/gom` integration tests、wave48 lane C fixture、wave61 tutorial harness
- fixed dependency import: `testdata/spec/foreignpkg` の `.gomi` + committed Go backing
- `@extern`: `testdata/spec/ok_extern_fn/`、stdlib handwritten implementation、tutorial step 27 の `go test` harness

## 残件

- mutation coverage を増やす場合は `FuzzCompile` 拡張ではなく、immutable package context を持つ structured fuzz target として別 decision にする
- review で指摘されたとおり、現行の除外は初期 seed だけで、mutation が `@extern` を作った場合の skip は未実装。oracle 対象外入力として無視する小さい follow-up が要る
- `@extern` backing の existence/signature drift を toolchain が optional check するかは別 open question のまま。今回決めたのは compile fuzz oracle に入れないことだけである
