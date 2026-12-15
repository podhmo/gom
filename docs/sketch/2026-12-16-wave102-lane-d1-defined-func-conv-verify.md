# wave102 lane D1 verification — raw funcからmethod-less defined func typeへのimplicit conversion

- 日付: 2026-12-16
- lane: [wave102 prompts](2026-12-16-wave102-prompts.md) D1
- 対象: raw `Go.FuncN`からmethod-less defined function typeへのimplicit conversion（GOFUNC-DEFINED-CONV-1、[gom#668](https://github.com/podhmo/gom/issues/668)）

## red-first

`testdata/spec/ok_go_defined_func_implicit.gom` を先に追加し、#668と同じvariadic option形、annotation/return、record field、通常引数、`Go.Slice.append`のgeneric要素位置を入れた。実装前は期待する0件に対して2件のE0516が出た。

```text
implicit use of Go.Func1 (Ptr goiface.Client) as defined function type goiface.ClientOptionsFunc is not supported yet; use `Go.conv <value> : goiface.ClientOptionsFunc`
```

位置は `goiface.NewClient opt`（variadic要素）と `Go.Slice.append fs opt`（`Go.Slice goiface.ClientOptionsFunc`の要素）だった。annotation/returnは当時もcheckerを通ったが、loweringがnamed typeを保持するconversionを持たないため、generated Goだけでは意図したstatic typeを固定できなかった。

## scope decision

[decision](../decisions/2026-12-16-defined-func-implicit-conversion.md) のとおり。

- raw `Go.FuncN` → method-less defined func typeを値位置でimplicit conversionする
- variadic要素、通常引数、annotation/binding、record field、return、`|>`経由の引数、extern signatureのresult viewを対象にする
- type constructorの内側はinvariantのまま。slice自体の型は同一視しない
- method-bearing defined func typeとmethod interfaceへはimplicit conversionしない。`Go.conv`を残す
- named handle → raw `Go.FuncN`方向も利用者castなしで通す。explicitなreturn/annotationではcompilerがunnamed func targetへのconversion `(func(...))(x)`をemitし、Coreのexact typeを保つ。Go call argumentではassignabilityだけで足りるためpass-throughのままにする

## 実装

- checkerの`conformExpr`がraw `Go.FuncN` → method-less named handleの適合をnon-conversion `Ascribe`として残す
- lowerはそのペアを`core.ConvNamed`へ落とし、`pkg.F(x)`をemitする
- `goConvKindOf`も同じdirectionを`ConvNamed`と判定し、ascriptionを通らないGo call argument経路をカバーする
- golden harnessの`suiteOptionsWith`にproductionと同じ`FuncNOfNamed` hookを配線した。hookなしではgolden生成だけがE0901になり、実装経路を検証できなかった
- wave101 lane Dで追加したE0516 emitterは不要になったため削除し、E0516はretired codeへ変更した（番号は再利用しない）

## fixture / generated evidence

- `ok_go_defined_func_implicit`: variadic要素、top-level let、annotation、bare return、record field、通常引数、`|>`、`Go.Slice.append`、named handleからraw `Go.FuncN` returnへの逆方向を通る
- `ok_go_defined_func_extern`: extern signatureがraw factory resultを`ClientOptionsFunc`として公開するviewを通し、goldenが`goiface.ClientOptionsFunc(tmp1)`を固定する
- `go_defined_func_implicit` goldenは次を固定する
  - `tmpN := goiface.ClientOptionsFunc(opt)`（variadic/generic要素）
  - `var defaultOption goiface.ClientOptionsFunc = ... goiface.ClientOptionsFunc(tmp3)`（top-level letのnamed static type）
  - `return goiface.ClientOptionsFunc(tmpN)`（return）
  - `rt.SliceAppend[goiface.ClientOptionsFunc](fs, tmpN)`（generic要素）
  - `return (func(*goiface.Client))(f)`（named handle → raw `Go.FuncN`）
- `E0401_defined_func_container_invariant`: `Go.Slice (Go.Func1 ...)`と`Go.Slice goiface.ClientOptionsFunc`は別型のまま拒否
- `E0401_defined_func_method_implicit`: method-bearing `goiface.Handler`と`Firer` interfaceへのimplicit conversionは拒否
- `ok_go_defined_func_method_conv`: method-bearing typeへの明示`Go.conv`は通り、その値はmethod interfaceへ渡せる
- `TestDefinedFuncImplicitConversionRuns`: generated Goを実際に`go build`/runし、variadic constructorで`HTTPClient`が設定され、annotation/return/appendのclosureが呼べ、named handleからraw funcへ戻した値も呼べることを確認

## 検証

```sh
go test ./internal/build -run 'TestSpec/ok_go_defined_func_implicit' -count=1
go test ./internal/build -run 'TestGolden/go_defined_func_implicit' -count=1
go test ./internal/build -run TestDefinedFuncImplicitConversionRuns -count=1
go test ./internal/check ./internal/lower ./internal/build -count=1
go test ./internal/diag -run TestErrorCodesDocInSync -count=1
go test ./skills -count=1
```

最後にrepo全体で `gofmt -l .`（空）、`go vet ./...`、`go test ./... -count=1` を通す。

## 残件・scope外

- method-bearing defined func typeへのimplicit conversionは入れない。Goのassignabilityはmethodの有無を区別しないが、Gomはmethod surfaceを持つnominal typeとして扱うため、method取得はexplicit `Go.conv`に残す
- Go call argumentのnamed handle → raw `Go.FuncN`はassignabilityによるpass-throughのままである。explicitなannotation/returnではunnamed func conversionをemitする
- `Go.FuncN`の形を超えるfunc type（arity 4以上、variadic func type自体）は従来どおり公開対象外
