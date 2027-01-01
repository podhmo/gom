# wave118 lane C verification — W0503 indirect coverage

## 結論

W0503をmethod value / whole-symbol alias経由callへ広げた。temporary receiverから作られたmethod valueを`let inc = temporary.Inc; inc ()`または`let again = inc; again ()`の形で呼ぶと、direct callと同じ条件で警告する。同一method valueのreceiver captureは1回なので、繰り返しcallではwarningを1件へdedupする。

## decision

[docs/decisions/2027-01-01-w0503-indirect-coverage.md](../decisions/2027-01-01-w0503-indirect-coverage.md)

採用内容:

- direct call `temporary.M(args)`の判定は維持する
- method value bindingとwhole-symbol alias chainをlintで追跡する
- warning位置は元のreceiver expressionとし、同一method valueは1回だけ報告する
- parameter、callback、aggregate、closure capture経由は対象外のままとする

## red-first

`testdata/spec/W0503_temp_receiver_indirect.gom`とplaceholder期待を先に追加し、implementation前に次のfailureを確認した。

```text
diagnostic count: expected 1, got 0
```

## 実装後の検証

```sh
go test ./internal/build -run 'TestSpec/W0503_temp_receiver_indirect' -update
go test ./internal/build -run 'TestSpec/W0503_temp_receiver' -count=1
go test ./internal/check ./internal/build ./internal/goimport ./cmd/gom -count=1
gofmt -l .
go vet ./...
go test ./...
```

結果はすべてpass（`gofmt -l .`は出力なし。`sh scripts/check-sumtype.sh`のnonexhaustive fixture出力はcanary確認でexit 0）。

## 検証した振る舞い

- top-level `let shared_inc = goiface.NewCounter ().Inc`をcallするとW0503
- local `let inc = goiface.NewCounter ().Inc; inc ()`はW0503
- 同じ`inc`を2回callしてもwarningは1件
- `let again = inc; again ()`のalias chainでもW0503
- `let c = goiface.NewCounter (); let inc = c.Inc; inc ()`は警告なし
- `IncResult`のような非`Unit` method valueは警告なし
- 既存direct fixture `W0503_temp_receiver_pointer_method`の診断は変わらない

## 残存制限

- method valueをparameter、callback、record / tuple / closure captureなどへ渡した先でのcallは追跡しない
- method valueを作っただけでcallしない形は警告しない
- receiver外副作用だけを目的にしたUnit-result methodでは従来どおりfalse positiveになりうる。conditional wordingのlintなのでcompileは妨げない
- bound valueへのpointer method mutation全般のvalue semantics、1-field record representation、cross-package method surfaceはscope外
