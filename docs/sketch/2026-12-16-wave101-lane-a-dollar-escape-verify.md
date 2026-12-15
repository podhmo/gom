# wave101 lane A verification — 文字列 escape の generated Go

- 日付: 2026-12-16
- lane: [wave101 prompts](2026-12-15-wave101-prompts.md) A
- 対象: 文字列中の `\$` escape を generated Go で正しく扱う

## red-first

`testdata/golden/string_escapes.gom` と `{"tests": true}` の case を先に追加し、次を実行した。

```sh
go test ./internal/build -run 'TestGolden/string_escapes' -count=1
```

修正前は production/test 両方の compile へ進む前に codegen が失敗し、`unknown escape sequence` を確認した。出力では `"\$NAME"`、`"\0"`、`"\u{1F600}"`、interpolated string の `"\${1}"` が source spelling のまま generated Go へ残っていた。

## 実装

- `internal/syntax` に Gom string/char literal decoderを追加し、`\$`・`\0`・`\u{...}` を含む escape をdecodeする
- codegen は source lexemeをそのまま Go literalへ使わず、decodeした値を `strconv.Quote` / `strconv.QuoteRune` でvalidなGo literalへrequoteする
- evaluator も同じ decoder を使うようにし、evaluator と compiled output のescape解釈が分かれないようにした
- golden fixture では production function と `test` block の両方に `\$` を置いた
- review で見つかった2件も同じlaneで修正した。surrogate escape（`\uD800` / `\u{D800}`）は lexer が E0104 で拒否する。string literal pattern は value と同じ decoder/requote 経路で generated Goへ出すため、`"\012"` が value では NUL + `12`、pattern では Go octal escapeとして newline に読まれる不一致を防ぐ

## 検証

```sh
go test ./internal/syntax ./internal/eval ./internal/codegen ./internal/build -count=1
```

pass。`string_escapes.golden.go` では `"\$NAME"` が `"$NAME"`、`"\0"` が `"\x00"`、`"\u{1F600}"` が `"😀"`、interpolated string の `\$` が literal `$` になっている。`string_escapes__internal_test.golden.go` のtest halfでも `"$"` へrequoteされている。

## 残件・scope外

- 同じ意味のstring literalを異なるspellingで書いた場合のpattern duplicate/exhaustiveness normalizationはこのlaneの対象外。既存のpattern normalizationとは独立に追う必要が出たら別件化する
- grammar.ebnf の literal lexical details は従来どおり provisional。今回は既存 escape setのgenerated Go表現を直しただけで、escape set自体は変えていない
