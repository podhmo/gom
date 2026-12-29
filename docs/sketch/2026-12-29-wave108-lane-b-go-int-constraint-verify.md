# wave108 lane B: raw Go `int` constraint適合の検証

- 日付: 2026-12-29
- lane: wave108 lane B（`GOIMPORT-RAW-INT-CONSTRAINT-1`）
- decision: [go-int-boundary-type](../decisions/2026-12-29-go-int-boundary-type.md)

## 採用案

`Go.Int`をraw Go `int`のboundary-only scalarとして公開し、type argument選択は`Go.conv x : Go.Int`で明示する。integer literal既定、`Int`の`int64`表現、算術・ordering演算は変えない。`Go.Uint`は内部viewのまま公開しない。

## red-first

laneのfixtureを先に追加した。

- `ok_go_int_constraint.gom`はimplementation前に`Go` has no member `Int`（E0201）でfailした。これは`Go.Int`を型位置へ綴れない現行制限のredである
- `E0508_go_int_constraint.gom`はimplementation前から、ordinary `Int`がexact `int` termへ適合しないE0508を期待どおり返した。integer literal inferenceと`Int`既定表現を変えないnegative baselineとして固定した
- `E0401_go_int_boundary_only.gom`はimplementation後のboundary-only制約を固定するred fixtureとして追加し、`let x : Go.Int = 1`と`n + 1`がどちらも`expected a numeric type, got Go.Int`になることを確認した

実施コマンド:

```console
go test ./internal/build -run 'TestSpec/(ok_go_int_constraint|E0508_go_int_constraint)$' -count=1 -update
```

最初の`-update`実行はmissing expected fileを生成しただけなので、その時点では有意なgreen/red判定ではない。生成されたpositive expectedがE0201だったことを確認し、implementation後にpositive expectedを空診断へ更新した。

## fixtureと生成物

- `testdata/goiface/fixture.go`へmygo `style.NumberValue`のraw-int部分を縮小した`NumberValue` / `Number`と、`int`・`int64`を両方持つ`WideNumberValue` / `WideNumber`を追加した
- `ok_go_int_constraint.gom`は`Go.conv 1 : Go.Int`、Go.Int引数、Intとのroundtrip、`WideNumber`へのordinary Int適合、`Go.Int`同士の等価比較、`int64`上限値の明示変換を通す
- `E0508_go_int_constraint.gom`は`goiface.Number 1`が`Int`のままE0508になることを固定する
- `E0401_go_int_boundary_only.gom`はliteral defaultと算術へ`Go.Int`が入らないことを固定する
- `E0417_go_int_literal_range.gom`は`Go.conv` targetとしての`Go.Int`が従来どおり64bit rangeで判定され、target-dependentなmachine-width ruleを導入しないことを固定する
- `testdata/golden/go_generics.gom`の生成物では次を確認した

```go
goiface.Number[int](tmp34)
goiface.WideNumber[int64](n)
```

`numberRoundtrip`は`int(n)`で入り`int64(tmp36)`で戻る。constant conversionは`int(1)`へ直接出力される。

## module interop / runtime

`internal/goimport/session_test.go`のmodule fixtureへ`Gap[V NumberValue]`と`WideGap[V WideNumberValue]`を追加し、generated bridgeを`go test`した。生成コードには`model.Gap[int](`と`model.WideGap[int64](`が出る。runtime testは`gapLiteral`、`gapArg`、`gapRoundtrip`、`wideGap`を実行した。

実施コマンド:

```console
go test ./internal/goimport -run TestModuleInteropGenerics -count=1
```

結果: pass。

また、`gom info`が`Go.Int`を含む`.gomi`を`fn number_arg (n: Go.Int) -> Go.Int`の形で出力することを一時moduleで確認した。

実mygo `style.Gap`そのものはまだ検証しない。実constraintには`float32`と`func() float32`系termが残っており、wave108 lane Cまで非公開対象なため、lane Bでは`Gap`相当の縮小fixtureでraw `int`/`int64`の違いだけを固定した。

## 境界確認

- imported Go signatureは従来どおり`int`をGom viewの`Int`へ読む。`Go.Int`は利用者が明示した位置だけへ現れる
- `Go.conv`は`Int`→`Go.Int`と`Go.Int`→`Int`を通し、生成Goでは`int(x)` / `int64(x)`になる
- `Go.Int`同士の`==`はnative equalityへ降りる
- numeric literalは`Go.Int`へdefaultせず、`+`のnumeric constraintにも入らない。これは仕様上の制限であり、計算は`Int`へ明示変換して行う
- `Go.Uint`は公開しない

## 全体検証

```console
gofmt -l .
go vet ./...
go test ./...
```

結果: `gofmt -l .`出力なし、`go vet` pass、`go test` pass。

## 残件

- `float32`を含む実mygo `style.NumberValue` / `style.Padding`はlane Cの対象
- `Go.Int`はboundary-onlyなので、通常の`Int` parameterや算術では明示変換が必要。operator/literal ergonomicsを広げる場合は別decisionが必要
