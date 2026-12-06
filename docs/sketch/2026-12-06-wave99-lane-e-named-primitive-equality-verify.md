# wave99 lane E: Go named primitive equality fallback検証

- 日付: 2026-12-06
- decision: [Go named basic typeのequalityをnative comparisonへ下ろす](../decisions/2026-12-06-go-named-basic-equality-native.md)

## 調査対象

gom-usecases goparserのgenerated Goでは、`token.Token`/`token.Pos` comparisonが`rt.Equal`へ落ちていた。baseline生成物では`parser/parser.go`と`scanner/scanner.go`に347箇所あった。

## semantic差

`*types.Go` handleがbasic underlyingを持つ場合、値はconcreteなnamed scalar/pointerである。

- NaN: native `==`も`reflect.DeepEqual`も自分自身と不等
- nil: bool/string/numeric underlyingにはnilがない。`unsafe.Pointer` underlyingだけnilを持つが、native `==`とDeepEqualは同じnil/pointer identityを返す
- dynamic type: static typeが同じnamed typeでありinterfaceではないので、dynamic type比較は関係ない
- structなどnon-basic comparable type: interface fieldのdynamic valueがnon-comparableだとnative `==`はpanicし、DeepEqualと分かれる。対象外にする

したがってbasic underlying限定ではper-type comparatorは不要で、native `==`がそのまま最小実装になる。

## 実測

対象はgom-usecases `goparser`の`BenchmarkParserResourceComparison/real-go-parser/gom-core`である。baselineとprototype compiler生成物を同じ`go test` flags（`-benchtime=300ms -count=8`）で比較した。

| generated code | median ns/op | min | max | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| baseline (`rt.Equal` 347箇所) | 12,953,839 | 12,771,990 | 15,033,562 | 45,296 |
| prototype (native `==`) | 9,935,967 | 9,305,547 | 11,574,143 | 45,296 |

median比で約1.304倍速（約23.3%時間削減）。prototype生成物では`rt.Equal`は0箇所になり、例として`s.Tok == token.COMMENT`へ直接下りる。payloadがnative化したことで`Option token.Pos`用のgenerated comparatorも消え、ADT interface自体の`==`へ畳まれる。

## correctness検証

- lowering unit test: `time.Duration`形の`*types.Go`がoracle付きで`EqNative`、oracleなしで`EqRuntime`になる
- evaluator/compiled comparison: `time.Duration`のtrue/falseとfloat32-width NaNの`n == n == false`が`true:false:false`で一致
- golden: `assert_eq`のgenerated Goが`rt.Equal(a, b)`から`a == b`へ変わる
- `genVersion`を7から8へ上げ、incremental build cacheのgenerated artifactを無効化する
- review修正: builtin `Result`はpayload native化とは独立に、inactive exported fieldをGo callerが変えられるためnative struct `==`へ寄せない。`Result`は常にtag+active payload comparatorへ戻した（[decision](../decisions/2026-12-06-result-equality-active-payload.md)）

## 残件

- imported Go named scalarの大小比較・算術に必要な`Go.conv` noiseは別open questionのままである
- non-basic/unknown named Go typeは`rt.Equal`のままである。struct equalityをnativeへ広げるにはinterface fieldのpanic semanticを別途解決する必要がある
