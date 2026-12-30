# wave114 lane B検証 — string literal pattern normalization

- 日付: 2026-12-30
- lane: [wave114 prompts](2026-12-30-wave114-prompts.md) B
- decision: [string literal patternをdecode後の値で正規化する](../decisions/2026-12-30-string-literal-pattern-normalization.md)

## lane問いと範囲

lane Bの問いは、同じ値のstring literalを異なるescape spellingで書いた場合、duplicate / exhaustiveness解析で同じものとして扱うか、written spellingを保持するかである。escape規則の変更やchar / byte literal追加はscope外である。

結論は、decode後の意味値で正規化するである。`"\n"`と`"\u{A}"`は同じpattern、`"\012"`と`"\u{0}12"`も同じpatternとして扱う。`"\012"`はGomの`\0` escapeに数字`12`が続く文字列であり、newlineではない。

## red-first reproduction

実装前に`internal/pattern`へ`TestStringLiteralNormalizedAliases`を追加し、`"\n"`の後ろへ`"\u{A}"`を置いたmatchを検査した。結果は次のとおりredだった。

```text
codes = [], want [E0302]
```

この時点のpattern normalizationは`strconv.Unquote`を使っており、Gom固有の`\u{...}`形式を解釈できなかった。また`strconv.Unquote`はGoのoctal escapeを解釈するため、GomではNUL + `"12"`である`"\012"`をnewlineと同一視する可能性があった。

## 採用した修正

checker側の`normLit`とpattern matrix側のfallback`normalizeLit`で、string literalを`strconv.Unquote`ではなく`syntax.DecodeString`でcanonicalizeするようにした。decodeできない入力はupstream diagnosticが所有するため、従来どおりverbatim keyへfallbackする。

`Char` literalは同じshared literal normalization経路に入っているため、`syntax.DecodeChar`へ揃えた。char literalの構文追加やescape規則の再設計はしていない。

## fixture verification

実施:

```text
go test ./internal/pattern -run TestStringLiteralNormalizedAliases -count=1
go test ./internal/build -run 'TestSpec/E0302_string_literal_escape_alias' -count=1
```

結果: すべてpass。

固定した内容:

- `"\n"`の後の`"\u{A}"`はE0302
- `"\n"`と`"\012"`は別値なのでE0302にならない
- `"\012"`の後の`"\u{0}12"`はE0302
- spec fixtureではarm 1とarm 3の2件だけがE0302

## repo verification

実施:

```text
git diff --check
gofmt -l .
go vet ./...
go test ./... -count=1
```

結果: `git diff --check`はpass、`gofmt -l .`の出力は空、`go vet ./...`はpass、`go test ./... -count=1`は全package pass。`go generate ./internal/tool/decisionsdoc`と`go generate ./internal/diag`の後にgenerated差分は残っていない。

## 残る制限・scope外

- Stringは無限型なので、このdecisionはcatch-allを不要にしない。主なvisible effectは重複腕の検出である
- written spellingではなく意味値で比較するため、同じ値を別escapeで書いたarmは残しても到達しない。source整形やlintでspellingを統一する話は別問題である
- octal / hex escapeの追加、byte literal、char literal syntaxの再設計はscope外
- string interpolationは従来どおりpatternに使えない
