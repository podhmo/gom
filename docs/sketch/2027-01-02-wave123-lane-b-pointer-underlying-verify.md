# wave123 lane B: `@method` receiver pointer underlying 検証

- 日付: 2027-01-02
- lane: wave123 B / `GOMETHOD-POINTER-UNDERLYING-1`
- decision: [gom-method-pointer-underlying](../decisions/2027-01-02-gom-method-pointer-underlying.md)

## red-first

先に`testdata/spec/E0420_method_pointer_underlying.gom`と4件のE0420を期待するfixtureを追加して実行した。実装前は`gom check`相当のspec compileがdiagnostic 0件で通り、invalid generated Goへ進む穴を再現した。

```text
diagnostic count: expected 4, got 0
```

このred確認後にchecker実装へ入り、transparent alias caseを追加して期待は5件へ更新した。

## 実装した境界

- `type Box = { x: Ptr Int }` / `Ref Int`はE0420、`underlying_kind=pointer`
- `type Outer = { inner: Inner }`のような1フィールドrecord chainを剥がした先が`Ptr Int`なら同じE0420
- `type alias PtrAlias = Ptr Int`のようなtransparent alias経由も同じE0420
- named Go typeはgo/types oracleがpointer underlyingと証明した場合だけE0420。`pointertypes.NamedPtr`はrejectし、`pointertypes.NamedInt`はacceptする
- file-local declarationでshadowされた`Ptr` / `Ref`はbuiltin pointer扱いしない。`ok_method_shadowed_pointer_names`がこのregressionを固定する
- workaroundは既存のinterface-underlying caseと同じmulti-field record wrapper。representation、generic receiver、cross-package call surfaceは変えない

## fixture

- `testdata/spec/E0420_method_pointer_underlying.gom`: direct `Ptr` / `Ref`、defined type chain、transparent alias、named Go pointer underlyingの5件がE0420、valid named scalarは無診断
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
