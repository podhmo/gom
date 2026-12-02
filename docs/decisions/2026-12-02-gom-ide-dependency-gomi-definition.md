# `gom ide` dependency `.gomi` definition

- 状態: 採用
- 日付: 2026-12-02

## 決定

`gom ide hover/peek-def --loc FILE:LINE:COL --json` は imported Gom package memberについて、dependency `.gomi` の definition spanを返す。`compileInputs` が観測した invocation-scoped `.gomi` bytesを優先し、読めない場合は従来どおり definitionを省略する。

## 理由

library利用中に imported symbolの型は見えるのに定義へ行けない落差は、editor/ripgrep/`go doc`では埋めにくい。compilerは import resolution、`.gomi` cache、resolved symbol identity、Gom-facing typeを既に持つため、小さいvertical sliceでこの経路を埋められる。

## 境界

dependency `.gomi` への definition表示だけを対象とする。`.gom` implementation jump、reference index、rename、workspace fuzzy search、registry doc searchは含めない。既存の [`gom-ide-vertical-slice`](2026-12-01-gom-ide-vertical-slice.md) を拡張する。
