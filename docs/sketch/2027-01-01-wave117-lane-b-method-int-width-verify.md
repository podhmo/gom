# wave117 lane B verification — `@method` result integer width

## 結論

現行写像を維持し、`@method` resultの`Int` / `Uint`がraw Go `int` / `uint` signatureへ合わせてGo conversion `int(v)` / `uint(v)`を通ることをspecへ明示した。compiler implementationは変えない。

## decision

[docs/decisions/2027-01-01-method-int-width-result.md](../decisions/2027-01-01-method-int-width-result.md)

採用内容:

- parameter側は`int64(x)` / `uint64(x)`へのwideningなのでlossless
- result側は`int(v)` / `uint(v)`のGo conversionで、32-bit targetでは64-bit値をnarrowingしうる
- fixed widthが必要なら`Int64` / `Uint64`を使い、Go側interfaceも`int64` / `uint64`で宣言する
- warning、32-bit target reject、`Go.Int`系への全面移行は採用しない

## 検証対象

このlaneは仕様欠落のcloseであり、compiler behaviorの変更ではない。red-first fixtureは追加していない。既存の executable oracle が決定した写像をすでに固定していることを確認した。

- `testdata/spec/ok_method_iface_width.gom`: `io.Seeker`の`int64` / `int`位置を`Int64` / `Int`で書き分ける正例
- `testdata/spec/E0401_method_iface_width.gom`: 幅を書き分けない実装がE0401になる反例
- `testdata/spec/ok_method_iface_uint_width.gom`: `Uint` / `Uint64`の対応
- `testdata/golden/method_result.golden.go`: `Result Int GoError` method wrapperが`return int(v), err`をemitすること
- `testdata/golden/method_iface.golden.go`: `Uint` result wrapperが`uint(...)`をemitすること

## 実行コマンド

```sh
go test ./internal/check ./internal/codegen
go test ./internal/tool/decisionsdoc
gofmt -l .
git diff --check
```

結果はすべてpass（`gofmt -l .`と`git diff --check`は出力なし）。

## 残存制限

- 32-bit targetで`Int` / `Uint` resultを返す`@method`は、Go conversion規則どおり値がnarrowingしうる。これは採用した仕様であり、warningやrejectは入れない
- publicな`Go.Uint`は導入しない
- parameter側、general integer inference、`Go.Int` default化はこのlaneのscope外のまま
