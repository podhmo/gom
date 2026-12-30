# string literal patternをdecode後の値で正規化する

- 状態: 採用（wave114 lane B prototype、[検証](../sketch/2026-12-30-wave114-lane-b-string-literal-pattern-verify.md)）
- 日付: 2026-12-30

## 文脈

Gomのstring literalは、source上のescape spellingと実行時の値を分ける。たとえば`"\n"`と`"\u{A}"`は同じ値である。一方、Gomの`\0` escapeは`\0`だけでNULを表し、後続の数字は普通の文字である。したがって`"\012"`はGoのoctal escapeのようなnewlineではなく、NULの後に`12`が続く文字列であり、`"\u{0}12"`と同じ値である。

pattern matrixはliteral同士の重複をsignature keyで判定する。数値literalはすでに型幅を見て正規化していたが、string / char literalは`strconv.Unquote`へ委ねていた。Goのunquote規則はGomのescape規則と一致しないため、2方向のずれがあった。

- Gomだけの`\u{A}`形式を解釈できず、`"\n"`と`"\u{A}"`を別literalとして扱う
- Gomでは存在しないoctal escapeとして`"\012"`をnewlineへ解釈し、`"\n"`と重複判定する可能性がある

残っていた設計問いは、duplicate / exhaustiveness解析でwritten spellingを保持するか、decode後の意味値で同一視するかである。

## 決定

string literal patternは、escape decode後の意味値で正規化する。written spellingの違いはcoverage keyを分けない。

1. `"\n"`と`"\u{A}"`のような同値literalは同じpatternとして扱い、後続のunguarded armはE0302になる
2. `\0`はGomのescape規則どおり1文字のNULだけを表す。`"\012"`はNUL + `"12"`であり、`"\n"`とは別値、`"\u{0}12"`とは同値である
3. decodeできない入力は upstream lexer / parser diagnosticsが所有する。pattern normalizationはverbatim keyへfallbackし、新しい診断を追加しない
4. 数値literalの既存規則（期待型の幅でcanonicalizeする）は変えない。escape規則、char / byte literalの追加も変更しない

実装上は、checkerとpattern fallbackの両方で`strconv.Unquote`ではなく`syntax.DecodeString`を使う。`Char` literalは既存のshared literal normalization経路に載っているため、同じく`syntax.DecodeChar`でGom escape規則へ揃える。これはchar literal syntaxの追加や再設計ではない。

## 理由

pattern matchingの意味はsource spellingではなく値に対して定義するほうが一貫する。実行時には`"\n"`と`"\u{A}"`を区別する方法がないため、片方だけが実行され得るかのようなcoverage modelは嘘になる。逆に`"\012"`をGoのoctal escapeとして読むと、Gomのlexerが定義する値とmatrixのcoverage keyがずれる。

written spellingをcoverage keyに残す案は、同じ値のarmを並べても到達可能とみなす。duplicateを検出したい目的に反し、公開後に意味値側へ変えると既存コードへ新しいE0302が出る。release前に小さく意味値側へ固定するほうがよい。

## 却下案

- **written spellingを保持する**: 同じ値のduplicateを見逃し、将来意味値へ変えたときの互換性コストが大きい
- **Goの`strconv.Unquote`へ寄せたままにする**: `\u{...}`を解釈できず、octal escapeをGomへ誤って持ち込む
- **escape規則そのものをGo互換へ広げる**: `\0`の意味やoctal/hex escape追加は別の言語設計であり、wave114 lane Bのscope外
- **文字列補間やbyte literalまで同時に決める**: 補間stringはpatternに使えず、byte literal追加も今回の問題ではない

## 影響

同値のstring literal armが重複しているコードは、spellingが違ってもE0302になる。`"\012"`はnewline扱いされず、Gomのdecode規則どおりNUL + `"12"`として比較される。無限型であるStringの網羅性には引き続きcatch-allが必要で、このdecisionはexhaustivenessの緩和ではない。

generated Go output、string literalの実行時decode、escape grammarは変わらない。変わるのはpattern matrixの同一性判定だけである。

## 検証

- `internal/pattern` unit testで、`"\n"` / `"\u{A}"`の重複、`"\012"`がnewlineと衝突しないこと、`"\012"` / `"\u{0}12"`の重複を固定
- `testdata/spec/E0302_string_literal_escape_alias.gom`で、2件のE0302と`"\012"`側の非衝突をend-to-endに固定
