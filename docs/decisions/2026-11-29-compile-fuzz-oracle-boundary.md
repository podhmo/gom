# compile fuzz oracle の package / `@extern` 境界

- 状態: 採用
- 日付: 2026-11-29

## 決定

`FuzzCompile` は **single-file compile canary** のまま維持する。package-unit 相当の multi-file input model へ拡張せず、`@extern` backing を synthetic shim で補う oracle も導入しない。multi-package tutorial capstone と `@extern` shim tutorial を seed から外す現行 filtering は一時回避ではなく、この oracle の seed policy とする。

責務は次で分ける。

- `FuzzCompile`: 1 つの `.gom` 入力に対し、compile pipeline が panic/internal error/hang せず、生成された 1 package の Go source が parse/typecheck/vet-equivalent を通ることを見る
- multi-file package unit: `build.CompileFiles` の deterministic unit test と `testdata/spec/<case>/` fixture で見る
- module-local dependency emit: driver の deterministic integration test / tutorial harness で見る
- `@extern` backing: Gom 側は signature-only declaration と呼び出し側 emission までを検査し、handwritten Go 側の existence/signature drift は spec どおり `go build` / `go test` の境界に任せる

fixed external package backing 自体は禁止しない。`testdata/spec/foreignpkg` のように、変更しない package interface とそれに対応する committed Go backing があれば、single-file input からの import は現行 oracle でも typecheck できる。ただしこれは「fixed dependency を import する 1 ファイル」の coverage であり、source dependency emit の fuzz 化ではない。

## 理由

- `build.CompileFiles` は既に package-unit API として存在するが、native Go fuzz は複数の入力引数を取れるが、可変個数の file unit を直接表す入力型はない。fixed file count なら引数を分けられる一方、package-unit fuzz では file 数・role・path を mutation またぎで意味づける必要があり、可変長 unit には path/file 境界を持つ framing が必要になる。byte mutation は source 本体だけでなく package 分割・import path・file role を壊す。壊れた framing は compiler bug ではなく malformed test input で、accepted input への到達率が低い
- `.gomi` は Gom 側の typecheck boundary として十分だが、generated Go の typecheck boundary ではない。`go/types` importer は compiled package の export data を要求するため、clean checkout で未 emit の module-local dependency を参照する generated caller は typecheck できない。これを in-memory dependency graph まで模倣すると、driver の compile/write scheduling と export-data materialization を fuzz harness 内に再実装することになる
- module-local dependency emit は既に driver 側の決定済み責務で、workspace sibling / module cache / toolchain stdlib / mixed Go-Gom export-data dependency に明示的な境界がある。単体 `build.Compile` oracle を拡張しても、この driver-level coverage は自然に入らない
- `@extern` の handwritten backing は compiler output ではなく user input である。mutation が backing か signature の片方を壊したときの mismatch は compiler bug ではなく、spec が Go compiler に委ねる user-level boundary error なので、generated-output typecheck oracle では compiler failure と区別できない
- `@extern` declaration から synthetic backing を生成すると mismatch は起きないが、caller と backing が同じ typed signature から作られるため oracle が自己確認になる。Go 表現の合成のために codegen の型対応を再実装する成本だけかかり、実 backing の drift は何も検出できない

## 将来の余地

multi-file coverage を fuzz で増やすなら、`FuzzCompile` を拡張するより別 target にする。mutating input は 1 file に限定し、dependency package / sibling files / backing Go は immutable fixture として供給する structured input model が必要になる。これは現行の byte-wise mutation とは別の generator/mutator 設計なので、需要が具体化した時点で別 decision にする。

調査記録: [sketch/2026-11-29-wave62-lane-b-fuzz-oracle-boundary-verify](../sketch/2026-11-29-wave62-lane-b-fuzz-oracle-boundary-verify.md)。
