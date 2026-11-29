# wave64 lane D 検証: tutorial static HTML generator

## 結果

`internal/tool/tutorialsite` に small Go generator を実装した。`go run ./internal/tool/tutorialsite` または `scripts/tutorial-html.sh` で、`tutorial/README.md` の Steps table と numbered fixture directory から static HTML を生成する。外部 static site tool、Node/Python/Rust toolchain、永久 dependency は追加していない。生成先 default は gitignored な `tutorial/_site/` で、生成 HTML は commit しない。

## extraction / navigation acceptance

実装前に決めた規則は decision へ追記した。要点:

- standalone `//` comment は reading order を保つ prose block、`//gom:` directive は code に残す、trailing comment は code に残す
- `.gom` に加えて sibling `.gomi`、handwritten Go shim、`expected*.txt` を読む。generated marker 付き `.go` は除く
- index は README Steps table を正とし、step 番号連続性と directory existence を generator が検査する
- 全 page に index/current position/prev/next を出し、端では無効化。ArrowLeft/ArrowRight は存在する端だけに出力
- mobile は 680px media query・1 column index・48px nav target

## 確認

- `go test ./internal/tool/tutorialsite -count=1` — pass
  - index completeness
  - first/last prev/next と current position
  - keyboard navigation output
  - mobile CSS acceptance
  - comment extraction rule
  - deterministic regeneration
  - step 26 companion `.gom`/`.gomi`、step 27 handwritten shim の包含、generated `.go` 排除
- `go run ./internal/tool/tutorialsite -out /tmp/tutorial-site` — 27 step を生成
- `go test ./...` — pass

生成物は `/tmp/tutorial-site` で確認したが commit していない。theme screenshot 実測は残っていないが、structural acceptance は test に固定した。
