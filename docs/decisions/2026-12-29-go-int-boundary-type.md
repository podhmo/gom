# `Go.Int`をboundary-only scalarとして公開する

- 状態: 採用（wave108 lane B prototype、[検証](../sketch/2026-12-29-wave108-lane-b-go-int-constraint-verify.md)）
- 日付: 2026-12-29

## 文脈

Goのuntyped integer constantは`int`へ落ちる。mygo `style.NumberValue`は`float32 | int | float64 | ...`のようなexact union termを持ち、`Gap[V NumberValue]`のtype argumentは`int`と`int64`を区別する。

Gomのinteger literalと`Int`は`int64`へ出力する。importしたGo関数の`int` parameter/resultもGom viewでは`Int`へ読み、lowerが`int`との変換を挿入する。値位置ではこの2 view設計で足りるが、generic type argument位置はidentity positionなので変換を挟めず、`Int`はexact `int` termへ適合しない。`Gap 1`は`V=int64`と推論されてE0508になり、利用者は`1.0`へ逃げるかGo bridgeを書く必要があった。

## 決定

`Go.Int`をraw Go `int`を表すboundary-only scalar typeとして公開する。

- `Go.Int`は型位置に綴れる。出力Go型は`int`である
- 値を作る境界は明示的にする。integer literalは`Go.Int`へdefaultせず、`+`などの算術演算と`<`などのordering演算の対象にもしない。`Go.conv x : Go.Int`および逆方向の`Go.conv x : Int`を使う
- `Go.Int`と`Int`の間に暗黙変換は入れない。`Go.Int`同士の`==` / `!=`は通常のcomparable scalarとして使える
- imported Go signatureのGom viewは従来どおり`int`を`Int`へ読み、lowerがraw `int`との変換を入れる。`Go.Int`は利用者が明示した位置だけに現れる
- generic constraint検査の規則は変えず、出力Go型identityで判定する。したがって`Go.Int`はexact `int` termへ適合し、`Int` / `Int64`は`int64` termへ適合する
- `Go.Uint`は今回公開しない

## 理由

type argument位置は値変換を挟めないため、raw `int`を選ぶ明示的な型が必要である。`Go.Int`という内部表現はloaded signatureのGo viewとcodegenに既にあり、公開面へ出すだけでgenerated codeの`int`とconstraint validationのgo/types identityが一致する。

一方で、Goの`int`はmachine-widthであり、Gomの数値仕様は`Int`=`int64`を既定に据えることで幅を分かりやすく保ってきた。`Go.Int`を算術型として全面公開すると、integer literal推論、constant fold、演算幅、eval/codegenの例外が増える。boundary-only scalarに限定すると、type argument選択という必要な用途だけを開け、数値意味論の再設計を避けられる。

generic type argument位置だけ有効な特殊なconversionやannotationは、呼び出し構文の意味をcontext-dependentにし、生成される関数signatureではraw `int`を保持できない。`Go.Int`を型として綴れる方が、parameter/result/record fieldでも同じ意味を持ち、実装も小さい。

## 適用範囲

このdecisionはraw Go `int`のspellingとconversion、generic constraint適合に限る。integer literal全体の推論、`Int`の既定表現、`Go.Uint` / `uint8`以外のunsigned integer、`float32`、machine-width arithmeticの再設計には適用しない。

既知の制限は次のとおりである。

- `Go.Int`はGomの算術型ではない。`n + 1`や`n < 10`はE0401なので、計算は`Int`へ明示変換して行う
- integer literalは`Go.Int`へdefaultしない。`let x : Go.Int = 1`はE0401で、`Go.conv 1 : Go.Int`を使う
- 通常の`Int` parameterへ`Go.Int`を暗黙には渡せない。boundaryで明示変換する
- `int`の幅はGoのmachine widthだが、既存のrange検査と同じくcompilerは64bit前提で扱う。32bit target向けの独立した意味論は入れない
