# `Float32`を第一級の固定幅数値型として公開する

- 状態: 採用（wave108 lane C prototype、[検証](../sketch/2026-12-29-wave108-lane-c-float32-verify.md)）
- 日付: 2026-12-29

## 文脈

mygo `style.Padding`は`func Padding[V EdgesValue](v V, more ...float32) Attr`の形を持つ。variadic tailはgeneric type parameterではなくconcreteな`float32`なので、lane Bの`Go.Int`のようなtype argument専用のboundary spellingでは足りない。同じくmygoの`NumberValue` / `EdgesValue`はexact union termとして`float32`を含む。

従来のGomは公開数値型を`Float`（`float64`）中心に保ち、raw `float32`を非公開対象としていた。一方、underlyingが`float32`のnamed Go typeは既にwidth-awareなeval/codegen/display機構を持ち、`16777217.0`の構築時丸めやwidth 32での算術・表示はそのnamed型では決まっていた。raw `float32`だけを隠すと、同じ幅の意味論を型spellingによって不連続にする。

## 決定

`Float32`をIEEE 754 binary32の固定幅数値型として公開する。

- `Float32`は型位置に綴れ、出力Go型は`float32`である
- `Float32`は`+ - * /`、`<`などのordering、`==` / `!=`の対象とする。`Float`（`float64`）や整数型との暗黙混合はしない
- 期待型が`Float32`の位置では数値リテラルを直接置ける。リテラルは構築時に`float32`の値へ丸め、算術もwidth 32で1演算ずつ評価する。eval、生成Go、文字列補間・assert表示はこの幅を共有する
- 型なしfloat literalのdefaultは従来どおり`Float`である。generic type argumentの推論でも明示的に`Float32`型の値または`Go.conv`を使わない限り、bare float literalは`Float`を選ぶ
- `Float`と`Float32`の間に暗黙変換は入れない。幅をまたぐ場合は`Go.conv x : Float32` / `Go.conv x : Float`を使う
- imported Go signatureの`float32`は`Float32`へ読み、parameter、result、variadic element、generic exact union termでそのまま公開する。constraint検査は従来どおり出力Go型identityで行い、`Float32`はexact `float32` termへ適合する
- `Float`の既定幅や既存の浮動小数点算術仕様は変更しない

## 理由

`style.Padding`の実用上重要な面は2つある。variadic tailの`more ...float32`はconcrete parameterなので、boundary-only conversionしかない設計でも表せるが、すべての数値へ`Go.conv`が必要になり、Go APIの通常の呼び方から大きく外れる。一方、generic union内のexact `float32` termはtype argument位置なので、値変換だけでは選べない。したがってraw `float32`を型として表す必要がある。

固定幅整数型が既に第一級であり、`Float32`だけを「境界専用だが算術不可」とすると、数値型の体系がさらに複雑になる。named Go `float32` underlying向けのwidth-aware機構は既にあり、同じ幅規則をbuiltin `Float32`へ適用する方がeval/codegen/displayの例外を増やさない。`Float`のdefaultや暗黙変換を変えなければ、既存コードの数値意味論は保たれる。

`float32`を隠したままbridgeへ委ねる案は、ユーザーごとに小さなGo shimを要求し、generic type argumentの選択もshimのsignature依存になる。`Float32`を公開する方が、mygoの公開APIをbridgeなしで呼ぶというlaneの目的に直接合う。

## 適用範囲

このdecisionはraw `float32`のspelling、数値演算、conversion、Go interop上のconstraint適合に限る。`Float`の既定幅、浮動小数点リテラル推論全般、整数推論、type set評価全般、machine-width arithmeticの再設計には適用しない。

既知の制限は次のとおりである。

- bare float literalはgeneric type argument推論で`Float`を選ぶ。exact `float32` termを選ぶには、`Float32`型の引数か`Go.conv x : Float32`を使う
- `Float32`と`Float`の演算・代入は暗黙には混ざらない。幅をまたぐ計算は`Go.conv`で明示する
- evaluatorは`Go.conv`式全般を実行しないため、conversionを含む意味論検証はcompiled sideのmodule interop testで行う。eval/compiled両側で比較するfixtureはリテラル構築・算術・表示に限定する
- mygo `style.Attr`はnon-generic aliasで、関数の戻り値型として明示注釈するとgenerated Goがinternal target名を参照し得る。これは`Float32`とは独立したalias spellingの制限であり、このdecisionでは変更しない
