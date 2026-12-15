# generated Go の `//line` path を generated file 基準の relative path にする

- 状態: 採用（wave102 lane A実装、[検証](../sketch/2026-12-16-wave102-lane-a-linepath-verify.md)）
- 日付: 2026-12-16
- Supersedes: [generated-line-path-stability](2026-12-05-generated-line-path-stability.md)

## 文脈

2026-12-05 の decision は、commit 対象になりうる generated `.go` の artifact bytes を invocation cwd と入力 path spelling から独立させるため、`//line` file operand を module root 基準にした。これは artifact reproducibility では意図どおり動いたが、Go toolchain は relative な `//line` file operand を generated `.go` のある directory 基準で解決する。そのため、subdirectory package の generated `.go` を ordinary `go build` で compile して gom を介さず直接実行すると、stack trace が `cmd/app/cmd/app/main.gom` のような存在しない path を指した（[gom#679](https://github.com/podhmo/gom/issues/679)）。

`gom build -go`、`gom test`、`gom run` では compiler 側の alias folding が位置を戻すため、このずれは surface しにくい。一方で publish された generated `.go` は ordinary Go package として consume されるのが仕様上の境界であり、direct binary、debugger、downstream tool が gom の alias folding に依存しないことが求められる。

## 決定

generated Go の `//line` file operand は、generated `.go` file の directory から `.gom` source への slash-separated relative path にする。

1. 通常の colocated output では generated `.go` と `.gom` は同じ directory にあるので、operand は `main.gom` のような basename になる。subdirectory package でも module root の prefixは付けない。
2. `gom build -o` で別 directory / file へ出す場合は、その output file の directory から source への relative path を使う。結果は `../../sub/pkg/main.gom` のように `..` を含みうる。自動追加された module-local dependency は従来どおり source の隣へ書くので、それらの operand は basename のままである。
3. relative path の計算では source path と output directory をまず absolute path 化し、source 側は symlink を解決する。これにより invocation cwd と入力 path spellingには依存しない。volume またぎなど relative path を作れない場合だけ absolute pathを使う。
4. compiler diagnostic の `span.file` は従来どおり入力の source identity を使う。go tool position を compiler の message stream へ戻す側は、generated artifact の output-relative pathを入力 pathの aliasとして解決する。
5. incremental build cache の生成方式 version をこの出力規則変更に合わせて上げる。output modeごとの cache keyは従来どおり `-o` の有無・形を含める。

artifact reproducibility の意味は「同じ source と同じ output location に対して、cwd / input spelling / module root のどこから呼んでも bytes が変わらない」である。output location そのものは `//line` operand の意味を決める入力なので、異なる `-o` 先の bytes は一致しない。これは退行ではなく、direct Go consumer が実在する source pathへ解決できることと両立しないための明示的な境界である。

## 却下した形

- **module root基準を維持する**: artifact bytesは安定するが、direct binary / debugger では generated file directory基準で二重解決される。alias foldingはgomを介した実行にしか効かない。
- **absolute pathを使う**: direct binaryでは実在pathになるが、checkout先やcontainer pathがgenerated artifactへ漏れ、commit対象artifactのreproducibilityを壊す。
- **virtual module pathを仕様化し、editor/downstream toolへalias解決を要求する**: gom以外の普通のGo consumer全員へ統合コストを移す。generated codeは普通のGo packageとして読める・デバッグできるという既存方針に反する。
- **output locationに依存しない1つのrelative spellingを探す**: `-o` で任意directoryへ出せる以上、generated file基準で実在sourceへ届くrelative pathはoutput directoryに依存する。reproducibilityを保てるのはoutput locationを固定した比較までである。

## 影響

committed generated artifactは次の再生成で `//line` pathだけ一度だけ大きくdiffになる。`gom build -o` を freshness checkのために使う既存testは、同じoutput layoutどうしを比較するか、colocated outputとして生成した一時copyを比較する必要がある。release runbookが固定cwdを要求しない点は変わらない。
