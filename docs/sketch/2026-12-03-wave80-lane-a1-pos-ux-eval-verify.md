# wave80 lane A1 診断UX位置表示残件の実現性評価と実装

- 日付: 2026-12-03
- lane: wave80 A1
- decision: [driver / Go tool 診断の位置と text 詳細表示](../decisions/2026-12-03-driver-gotool-diagnostic-positions.md)

## 評価対象

open question「診断UXの位置表示の残件」の3件を probe した。

- (b) 位置を持たない driver 診断（E0001-E0004系）でもファイル位置表示
- (c) `--format text` の snippet / 行番号表示の改善
- (d) `go build` エラーの `.gom` 位置変換の改善

## Probe 結果

### E0003 write failure は text で原因が消える

read-only directoryで `gom build --format text` を実行すると、変更前は次だけだった。

```text
error[E0003]: output could not be written
For more information about this error, run `gom explain E0003`.
```

JSON の `data.error` には `m.go: open m.go: permission denied` があるが、text renderer は data を generic に表示しない規約なので人間向け出力から落ちていた。E0001 の `go test could not run` でも invocation error 本体が同じ構造で落ちる。

### Go compiler continuation line が独立した空の E0001 になる

extern backing を `func foo() string`、Gom 側 signature を `fn foo () -> Int` にした probe では、Go compiler の continuation line `\thave (struct{})` / `\twant ()` が独立した位置なし E0001 になった。text では次のような意味を持たない header が並んだ。

```text
error[E0001]: go build reported a build error

error[E0001]: go build reported a build error
```

一方、`.gom` 位置に解決できた本体の診断では、既存の line number + caret snippet は十分に機能していた。

```text
error[E0001]: cannot use foo (value of type func() string) as func(struct{}) int64 value in variable declaration
  --> m.gom:4:1
   |
4  | fn foo () -> Int
   | ^^^^^^^^^^^^^^^^
```

### `//line` の column は入れ子生成行で誤位置を作る

hand-written Go probe で `//line x.gom:10:5` を置くと、Go compiler は確かに `x.gom:10:17` のような列付き診断を出す。しかし directive の column は次行の先頭文字の位置であり、生成 Go の indentation 分だけ後ろの token がずれる。Gom の生成コードは `.gom` の indent/column と Go の indent/columnが一致しないため、入れ子行に column directive を入れると誤った `.gom` 列を作る。runtime traceback は wave80 lane A0で確認したとおり列を落とす。

したがって列精度は `//line` に足すのではなく、SourceMap inverse mapping 側の責務として維持する。

### E0004 だけは file-level span が自然

E0004 は input filename 自体への診断で、対象ファイルと source bytes が確実に存在する。E0002 の unsafe path、E0003 の output filesystem failure、E0001 の tool startup failureと違い、file-head point span を付けても source error を偽装しない。offset 0 の point spanに限定すれば、filenameがbyte rangeを持たない問題も避けられる。

## 採否

| 項目 | 判断 | 理由 |
| --- | --- | --- |
| driver診断へ一律にspanを付ける | 不採用 | E0002/E0003/E0001 startupはsource位置の問題ではなく、fake spanになる |
| E0004へfile-head point spanを付ける | 採用 | input fileが確定し、IDE/text navigationに有用。範囲を広げずpointに限定 |
| `--format text`でerror/raw情報をexplicit detailsに出す | 採用 | wave56 lane Dの手動details方針に合い、空headerを解消する |
| Go compiler continuation lineを直前診断へ畳む | 採用 | `have`/`want`が独立した空E0001になる実害を確認 |
| `//line`にcolumnを入れる | 不採用 | generated indentationと`.gom` columnが一致せず誤位置になる |
| 近接snippet汎用統合 | 据え置き | wave56 lane Dの再検討条件を満たさない |

## 実装

- E0004に `At(diag.Point(path, 0))` を付けた
- E0001 invocation failure / E0003 write failureに `error` detailを付けた
- `GoToolDiagnostics`で indented continuation lineを直前診断の `<tool> output` detailに畳み、position lineとして解釈できない行も同じdetailにraw lineを残すようにした

## 検証

### extern backing mismatchのtext出力

```text
error[E0001]: cannot use foo (value of type func() string) as func(struct{}) int64 value in variable declaration
  --> m.gom:4:1
   |
4  | fn foo () -> Int
   | ^^^^^^^^^^^^^^^^

error[E0001]: too many arguments in call to foo
  --> m.gom:7:11
   |
7  |   ignore (foo ())
   |           ^^^^^^
   |
   |  go build output:
   |    have (struct{})
   |    want ()
```

独立した空headerが消え、continuation lineが診断のdetailsに入る。

### write failureのtext出力

```text
error[E0003]: output could not be written
   |  error:
   |    m.go: open m.go: permission denied
```

### E0004のtext出力

```text
error[E0004]: platform-constrained file name `x_linux.gom` — write the platform-specific implementation in Go backing an @extern declaration
  --> x_linux.gom:1:1
   |
1  | package main
   | ^
```

### automated tests / repo gates

- `TestGoToolDiagnosticsContinuationDetails`: continuation lineの集約とunpositioned lineのdetail化をpin
- `TestSpec/E0004_platform_linux`: file-head spanをpin（期待値を先に更新しredを確認してから実装）
- `gofmt -l .`: empty
- `go vet ./...`: pass
- `go test ./...`: pass
