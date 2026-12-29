# wave108 lane C: `Float32`公開面の検証

- 日付: 2026-12-29
- lane: wave108 lane C（`GOIMPORT-FLOAT32-1`）
- decision: [float32-first-class](../decisions/2026-12-29-float32-first-class.md)

## 採用案

`Float32`を第一級の固定幅数値型として公開する。`Float`（`float64`）の既定や暗黙変換規則は変えず、幅をまたぐ値は`Go.conv`で明示する。raw `float32`をparameter/result/variadic element/generic exact union termで公開し、既存のnamed Go `float32` underlying向けwidth-aware機構と同じ幅規則をeval/codegen/displayへ適用する。

boundary-only conversion案は、concreteな`more ...float32`では`Go.conv` noiseが大きく、generic type argument位置のexact `float32` termを選ぶ型が残るため不採用とした。現行制約維持案はmygo `style.Padding`をbridgeなしで呼ぶlane目的に合わない。

## red-first

laneのfixtureを先に追加した。

- `ok_float32_interop.gom`はimplementation前に17件の診断を出した。主なものは`undefined type Float32`（E0201）と`Pad32` / `Half32`の`float32 is not supported yet`（E0501）で、raw `float32`を型にもGo signatureにも使えない現行制限のredである
- `E0401_float32_mix.gom`はimplementation前も回復過程で`expected Float32, got Float`を含んだが、同時に未定義型E0201を出していた。したがってこのfixtureの有意なredはpositive側であり、negative側はimplementation後にE0401だけへ絞った最終形を固定した
- `E0417_float32_range.gom`はimplementation後のwidth 32 range規則を固定する追加fixtureで、`3.4028236e38`が`float literal ... overflows Float32`になることを確認した

実施コマンド:

```console
go test ./internal/build -run 'TestSpec/(ok_float32_interop|E0401_float32_mix)$' -count=1 -update
```

最初の`-update`実行はmissing expected fileを生成しただけなので、その時点では有意なgreen/red判定ではない。生成されたpositive expectedがE0201/E0501だったことを確認し、implementation後にpositive expectedを空診断へ更新した。

## fixtureと生成物

- `testdata/goiface/fixture.go`へconcrete variadic shapeの`Pad32(v float32, more ...float32)`と通常のparameter/result shapeの`Half32`を追加した。`NumberValue`はmygo `style.NumberValue`のscalar部分である`int | float32 | float64`へ戻した
- `ok_float32_interop.gom`はvariadic literal、parameter/result、`Float`との`Go.conv` roundtrip、`Float32`算術、width 32で丸まるliteral、exact `float32` union termへの適合、bare float literalがgeneric inferenceで従来どおり`Float`を選ぶことを通す
- `E0401_float32_mix.gom`は`Float32`と`Float`が暗黙混合しないことを固定する
- `E0417_float32_range.gom`はbinary32 overflowを固定する
- `testdata/golden/go_float32.gom`の生成物では次を確認した

```go
goiface.Pad32(float32(1.0), float32(2.0), float32(3.0))
tmp1 := float32(x)
return float64(tmp2)
return goiface.Number[float32](x)
return goiface.Number[float64](1.0)
strconv.FormatFloat(float64(x), 'g', -1, 32)
```

implementation中のdifferential testで、short variable bindingへuntyped float literalを出すとGoでは`float64`へ推論され、`let x : Float32 = 16777217.0`のwidthが失われることが分かった。compiled sideが`diff` / `kept`を返すredを確認し、codegenで`Float32`型のfloat literalを`float32(lit)`へ物質化してgreenにした。これはlaneの主要な幅semantics落ち穴だった。

## eval / compiled differential

`internal/build/compare_test.go`へ4件追加した。

- `float32_builtin_literal_rounding`: `16777217.0`と`16777216.0`がwidth 32構築で同値になる
- `float32_builtin_arithmetic`: `16777216.0 + 1.0`がwidth 32では加算へ吸収される
- `float32_builtin_display`: `16777217.0`の表示が`1.6777216e+07`（width 32の最短表示）になる
- `float32_builtin_boxed_any_dynamic_width`: `Go.Any`へ入れた`Float32`はdynamic typeとして`float32`を保ち、cross-width比較は`false`、同幅比較は`true`になる

実施コマンド:

```console
go test ./internal/build -run TestEvalMatchesCompiled -count=1
```

結果: pass。evalとcompiled binaryは同じ出力になった。

`Go.Any`のeval側boxingが初回実装で`float64`へ落ちていたため、`float32`へ直した。compiled側は変換後の変数が既に`float32`を持つため変更不要だった。

## module interop / runtime

`internal/goimport/session_test.go`のmodule fixtureへ`Pad32` / `Half32`を追加し、`NumberValue`を`int | float32 | float64`へ更新した。Gom側sourceはconcrete variadic literal、parameter/result、typed `Float32`値による`Gap`呼び出し、bare float literalの`Float`選択を通す。generated bridgeには`model.Gap[float32](x)`と`model.Gap[float64](1.0)`が出る。runtime testは`pad32`、`half32`、`gap32`、`gapDefaultFloat`を実行した。

実施コマンド:

```console
go test ./internal/goimport -run TestModuleInteropGenerics -count=1
```

結果: pass。

## interface inspection

`gom info`が`Float32`を含む`.gomi`を次の形で出力することを一時moduleで確認した。

```gom
fn half (x: Float32) -> Float32
```

## 実mygo probe

実mygo `github.com/egoist/mygo@v1.0.0-beta.16`を使う一時moduleで、lane A/B/Cの積み上がった形を確認した。

```gom
import go "github.com/egoist/mygo/style"

fn main () -> Unit = {
  ignore (style.Padding 8.0 12.0)
  ignore (style.Padding (Go.conv 8.0 : Float32) 12.0)
}
```

`gom check` / `gom build`はpassし、生成Goは次の形になった。

```go
style.Padding[float64](8.0, float32(12.0))
style.Padding[float32](tmp6, float32(12.0))
```

最初の呼び出しではbare float literalがgeneric type argument推論で`Float`（`float64`）を選び、variadic tailだけが`Float32`になる。これはdecisionどおりである。exact `float32`の`V`を選ぶには2件目のように明示する。生成Goの`go build ./...`もpassした。

実施コマンド（probeディレクトリ内）:

```console
GOTOOLCHAIN=go1.27.5 /tmp/gom-wave108 check main.gom
GOTOOLCHAIN=go1.27.5 /tmp/gom-wave108 build main.gom
GOTOOLCHAIN=go1.27.5 go build ./...
```

結果: いずれもpass。

## 境界確認

- `Float32`はbuiltin type scope、型arity、goimport basic type mapping、Go boundary reconstructionへ入った
- numeric / floating constraint、ordering、equality、show/display、`Go.conv`、literal range、constant folding幅、lower/codegen、evalのwidth oracleへ入った
- imported Go `float32`は`Float32`へ読み、generated Goは`float32`を出力する
- `Float32`と`Float`は別型であり、`x + y`の混在はE0401、幅変換は`Go.conv`である
- generic type argument推論は変えない。bare float literalは`Float`を選び、exact `float32` termへはtyped valueまたは明示conversionで入る

## 全体検証

```console
gofmt -l .
go vet ./...
go test ./...
```

結果: `gofmt -l .`出力なし、`go vet` pass、`go test` pass。

## 残件

- evaluatorは`Go.conv`式全般を実行しないため、conversionを含む意味論検証はcompiled module interop側で行った。eval/compiled両側のdifferential fixtureはリテラル構築・算術・表示に限定する
- mygo `style.Attr`はnon-generic aliasで、helper関数の戻り値へ`style.Attr`と注釈するとgenerated Goがinternal target名`internal/styleattr.Attr`を参照し、外部moduleの`go build`に失敗する。probeでは`style.Padding`の結果をinlineで消費する形ならpassした。alias spellingの公開名保持は`Float32`とは独立した残件であり、このlaneでは変更しない
- `style.NumberValue`のreactive termや`EdgesValue`のnamed/reactive termはlane A/Mの対象範囲に依存する。scalar termとconcrete variadic tailは今回確認したが、reactive valueのend-to-end UI動作はこのlaneの検証範囲外である
