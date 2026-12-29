# wave108 lane A verification — type parameter混合union constraint

- 日付: 2026-12-29
- lane: [wave108 prompts](2026-12-29-wave108-prompts.md) A
- 対象: type parameterを含むunion constraintの対応範囲をdecision/prototypeする

## red-first

実装前、`testdata/spec/ok_go_typeparam_union.gom`と`E0508_go_typeparam_union.gom`を追加して実行し、positive/negativeの両方がE0506で失敗することを確認した。代表messageは次だった。

```text
Go symbol `github.com/podhmo/gom/testdata/goiface.ForEach` is not exposed: type parameter V: constraint github.com/podhmo/gom/testdata/goiface.ListValue[T] mixes type parameters into a union
```

つまり、memberwiseな型誤り以前に`ForEach`相当のcallee自体が公開されていなかった。

## fixture

`testdata/goiface/genericnamed.go`にmygo `ui.For`を小さく写した形を追加した。

- `ListValue[T] = []T | func() []T | *GSignal[[]T]`
- `ForEach[T any, K comparable, V ListValue[T]](items V, key func(T) K, row func(item T))`
- scope外確認用として、mapへtype parameterを含む`MapListValue`と、近似項へtype parameterを含む`ApproxListValue`

`internal/goimport/session_test.go`のmodule fixtureには同等の`model.ListValue`/`ForEach`に加え、`ui.Signal[T] = internal/reactive.Signal[T]`のaliasをconstraint termへ使う`ui.ListValue`/`ui.ForEach`を追加した。これはmygoの`ui.Signal` / `ui.Memo`がgeneric alias re-exportである形を写したものである。

## 採択した lane 内 decision

[type parameterを含むunion constraintの限定評価](../decisions/2026-12-29-go-typeparam-union-constraint.md)を採用した。

- exact termかつslice/pointer/non-variadic func/instantiated named type/generic aliasの組み合わせだけ公開する
- type argument確定後にconstraint内type parameterへcall-siteのargumentを代入してmembershipを検査する
- go/typesで再構成できる引数は出力Go型identityで判定する
- Gom宣言型を含む引数は同一Gom型の場合だけ適合とみなすsoundなfallbackにする
- `List`はtype argument位置でnamed `list.List`なので匿名`[]T` exact termへ適合させない
- 近似項、map/chan/array/struct/interface内のtype parameter、variadic/generic func、自己参照、交叉はE0506に留める

## fixture / test evidence

- `testdata/spec/ok_go_typeparam_union.gom`: `Go.Slice String`、`Go.Func0 (Go.Slice String)`、`Ptr (goiface.GSignal (Go.Slice String))`の3形をpositive固定。Gom宣言型`Item`についても同じ3形を固定し、loaderがgo/typesへ再構成できない要素でもexact Gom identity fallbackで通ることを確認する
- `testdata/spec/E0508_go_typeparam_union.gom`: `T=String`確定後の`Go.Slice Int`をE0508で拒否
- `testdata/spec/E0508_go_typeparam_union_list.gom`: `List String`がnamed `list.List`として匿名`[]T` exact termへ適合しないことを拒否
- `testdata/spec/E0506_go_typeparam_union_shape.gom`: map混合とapprox混合がE0506のままであることを固定
- `testdata/golden/go_generics.*`: generated Goが`ForEach[string, string, []string]`、`ForEach[string, string, func() []string]`、`ForEach[string, string, *goiface.GSignal[[]string]]`、およびGom宣言型を使う`ForEach[item, string, []item]`を出力することを固定
- `internal/goimport/loader_test.go`: `ForEach`の`V` constraintがunionとして公開され、`T`（declared index 0）への依存を記録することを固定
- `internal/goimport/session_test.go` `TestModuleInteropGenerics`: generated bridgeを`go test`し、slice/callback/signalの3形とGom宣言型itemのgenerated code compileを確認
- 同 `TestModuleInteropGenericAliasReexport`: alias spellingを持つ`ui.Signal`を含むconstraint termでもpublic alias spellingのまま`ui.ForEach[...]`を出力し、generated bridgeを`go test`で確認

## 実mygo probe

`github.com/egoist/mygo@v1.0.0-beta.16`をrequireする一時moduleで確認した。loaderレベルでは`github.com/egoist/mygo/ui`の`For`が`Hidden`なしで公開された。

さらに次のGom sourceを`gom check`した。

```gom
package main

import go "github.com/egoist/mygo/ui"

fn key_string (s: String) -> String = s
fn row_string (s: String) -> Unit = ignore s
fn use_for (xs: Go.Slice String) -> Unit =
  ui.For xs (Go.func1 key_string) (Go.func1 row_string)

fn main () -> Unit = use_for (Go.nil ())
```

結果は0 errors / 0 warnings。`gom build`の出力には`ui.For[string, string, []string](xs, ...)`が生成され、生成`main.go`に`github.com/podhmo/gom`のreplaceを足した一時moduleで`go build`まで通った。

なおmygo側がgo1.27.3以降を要求するため、probeでは`GOTOOLCHAIN=go1.27.5`を使い、gom binary自体もgo1.27.5でbuildした。go1.27.1でbuildしたbinaryでは、wave107 lane Lで入れたE0203 `export_data_version_mismatch`が正しく出た。

## 検証

```sh
go test ./internal/build -run 'TestSpec/(ok_go_typeparam_union|E0508_go_typeparam_union|E0508_go_typeparam_union_list|E0506_go_typeparam_union_shape)' -count=1
go test ./internal/build -run 'TestGolden/go_generics' -count=1
go test ./internal/goimport -run 'TestGenericSignatureViews' -count=1
go test ./internal/goimport -run 'TestModuleInterop(Generics|GenericAliasReexport)' -count=1
go test ./internal/goimport ./internal/build ./internal/check -count=1
```

いずれも通った。repo-wideも `gofmt -l .`（出力なし）、`go vet ./...`、`go test ./...` が通った。

## 同期した文書

- spec §8.1: type parameterを含むexact unionの限定形を公開対象へ追加し、非対応形を具体化
- spec §8.5: type argument確定後の代入検査、`List`のidentity、scope外形のE0506、Gom宣言型fallbackを追加
- design §2.5: `TypeParamRefs`による確定待ち、go/types identity優先とGom identity fallback、`List`のidentity位置を追加
- [decision](../decisions/2026-12-29-go-typeparam-union-constraint.md)を追加

## 残件・scope外

- Go type set semantics全般、method set、交叉、general union、constraint type inferenceは実装しない
- 近似項へtype parameterを含むunionはbacking ownershipの問題を開くため非公開のまま
- map/chan/array/struct/interface内のtype parameter、variadic/generic func、自己参照は非公開のまま
- Gom宣言型fallbackは同一Gom型だけを認める。表現が等しいだけの別spellingを広く認めるのは別decisionが必要
- `List`を`ui.For`へ直接渡す形はexact `[]T`に適合しない。利用者は`Go.Slice`、callback、signal/reactive holder形を使う
- distributed guide / agent guideの利用者向け反映はwave108 closeoutのguide同期で扱う
