# wave123 lane B: `@method` receiver pointer underlying 検証

- 日付: 2027-01-02
- lane: wave123 B / `GOMETHOD-POINTER-UNDERLYING-1`
- decision: [gom-method-pointer-underlying](../decisions/2027-01-02-gom-method-pointer-underlying.md)

## red-first

先に`testdata/spec/E0420_method_pointer_underlying.gom`と4件のE0420を期待するfixtureを追加して実行した。実装前は`gom check`相当のspec compileがdiagnostic 0件で通り、invalid generated Goへ進む穴を再現した。

```text
diagnostic count: expected 4, got 0
```

このred確認後にchecker実装へ入り、transparent alias caseを追加して期待は5件へ更新した。PR作成後のwave差分確認では、instantiated generic named Go typeがlen(type args)>0でunproven扱いになり、`NamedPtrGeneric Int`を見落とすことを確認した。期待6件のfixtureでは`diagnostic count: expected 6, got 5`のredを再現し、generic originでpointer underlyingを判定する修正を加えた。Gom宣言型をtype argumentへ使ってもorigin shapeの証明は変わらないため、expected 7件へ拡張した。

## 実装した境界

- `type Box = { x: Ptr Int }` / `Ref Int`はE0420、`underlying_kind=pointer`
- `type Outer = { inner: Inner }`のような1フィールドrecord chainを剥がした先が`Ptr Int`なら同じE0420
- `type alias PtrAlias = Ptr Int`のようなtransparent alias経由も同じE0420
- named Go typeはgo/types oracleがpointer underlyingと証明した場合だけE0420。`pointertypes.NamedPtr`はrejectし、`pointertypes.NamedInt`はacceptする
- instantiated generic named Go typeはgeneric originで判定する。`pointertypes.NamedPtrGeneric Int`とGom宣言型`Item`をtype argumentへ使う`pointertypes.NamedPtrGeneric Item`はrejectし、`pointertypes.NamedIntGeneric Int`はacceptする
- file-local declarationでshadowされた`Ptr` / `Ref`はbuiltin pointer扱いしない。`ok_method_shadowed_pointer_names`がこのregressionを固定する
- workaroundは既存のinterface-underlying caseと同じmulti-field record wrapper。representation、generic receiver、cross-package call surfaceは変えない

## fixture

- `testdata/spec/E0420_method_pointer_underlying.gom`: direct `Ptr` / `Ref`、defined type chain、transparent alias、named Go pointer underlying、instantiated generic named pointer underlyingの7件がE0420、valid named scalarとvalid instantiated generic named scalarは無診断
- `testdata/spec/ok_method_shadowed_pointer_names.gom`: file-local `Ptr` / `Ref` shadowがfalse positiveにならない
- `testdata/spec/pointertypes/pointertypes.go`: named pointer / named scalarのgo/types oracle入力

## 検証コマンド

PR作成時点で次を実行した。

```sh
git diff --check
sh scripts/check-sumtype.sh
gofmt -l .
go vet ./...
go test ./...
go test ./internal/build -run 'TestSpec/E0420_method_pointer_underlying$|TestSpec/ok_method_shadowed_pointer_names$|TestSpec/E0420_method_interface_underlying$|TestSpec/E0420_method_abstract_underlying$' -count=1
```
