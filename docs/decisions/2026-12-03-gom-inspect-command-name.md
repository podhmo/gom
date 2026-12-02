# exact-position inspection command は `gom inspect` とする

- 状態: 採用
- 日付: 2026-12-03
- Supersedes: [gom-ide-vertical-slice](2026-12-01-gom-ide-vertical-slice.md) のうち command 名 `gom ide`、[gom-ide-dependency-gomi-definition](2026-12-02-gom-ide-dependency-gomi-definition.md) のうち command 名 `gom ide`

## 前提: なぜ必要か

`gom ide hover/peek-def` は editor plugin や LSP server ではなく、agent や利用者が exact source position の型と definition を machine-readable に取る read-only inspection command である。しかし bare binary と `gom -h`、embedded skill だけが使える環境では、`ide` という editor 向けの名前から dependency definition/type inspection の入口へ辿り着きにくい。v0.1.0 は初リリースなので、誤解を招く名前を公開後に互換維持するより、公開前に利用目的へ合う名前へ直す方が安い。

## 決定

exact-position inspection command の名前は `gom inspect` とする。公開面は `gom inspect hover --loc FILE:LINE:COL --json` と `gom inspect peek-def --loc FILE:LINE:COL --json` で、unit 構成・JSON shape・exit code・dependency `.gomi` definition 解決は従来の vertical sliceどおり変えない。

`gom ide` alias は残さない。v0.1.0 は初リリースであり、公開前の不正確な命名を互換対象にしない。発見導線は root usage の discovery 文、`gom info -h` の cross-reference、embedded `gom-agent-guide` の command table に置く。`gom info` は package interface / compiler-registered member の inspection、`gom inspect` は exact source-position inspectionとする。

## 理由

`inspect` は editor integration の有無を示唆せず、利用者がやりたい操作（source positionの型・definitionを調べる）に近い。一方 `info` は `.gomi` draft 生成と package-wide interface inspectionを既に持つため、ここへ位置指定 inspectionを畳み込むと input 形と責務が曖昧になる。別commandのまま task-oriented な名前へ変える方が、root helpとskillの双方で発見しやすい。

## 却下した案

- `gom ide` のまま cross-referenceだけ強める案: helpを読めば分かっても、command 名自体が editor/LSP supportを示唆し続ける
- `gom inspect` と `gom ide` の alias併記案: v0.1.0 初リリース前に不要な互換面とテスト対象を増やす
- `gom info` へ統合する案: `.gomi` artifact 生成・package interface inspectionと、file positionを取るtyped AST inspectionの input/output contractが異なる

## 検証

[wave76 lane D検証](../sketch/2026-12-03-wave76-lane-d-gom-inspect-verify.md)
