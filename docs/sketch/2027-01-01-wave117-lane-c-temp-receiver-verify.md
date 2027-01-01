# wave117 lane C verification — temporary receiver pointer method

## 結論

現行のtemporary receiver semanticsを維持し、Unit-resultのpointer methodを`Ptr`でないtemporary receiverへ呼ぶ直接method callをW0503で警告するようにした。compilerはrejectせず、mutationがtemporaryへ捨てられる疑いのある形だけをlintする。

## decision

[docs/decisions/2027-01-01-temp-receiver-pointer-method.md](../decisions/2027-01-01-temp-receiver-pointer-method.md)

採用内容:

- factory callやtemporary root経由fieldなど、call後に観測できないreceiverをtemporaryとみなす
- 直接variable、package-level value member、およびそれらをrootとするfield chainは観測可能なreceiverとして警告しない
- `Ptr T` receiverと非`Unit` resultは警告しない
- signatureから実際のmutation有無を判定できないためerrorではなくwarningとする

## red-first

`testdata/spec/W0503_temp_receiver_pointer_method.gom`と仮期待を先に追加し、implementation前に次のfailureを確認した。

```text
diagnostic count: expected 1, got 0
```

## 実装

- `internal/goimport`のmethod signature oracleにdeclared receiverが`*T`かどうかを載せた
- `internal/check/lint.go`のpost-inference sweepへW0503を追加した
- staleだった`internal/goimport/method.go`のknown-gap commentをtemporary化される実態へ更新した
- `W0503`をdiagnostic code table、`docs/error-codes.md`、spec §8.1、gom-agent-guideへ登録した

## fixture

`testdata/spec/W0503_temp_receiver_pointer_method.gom`:

- `goiface.NewCounter ().Inc ()`はW0503
- `goiface.NewCounterBox ().C.Inc ()`のようなtemporary root経由field chainもW0503
- `let c = ...; c.Inc ()`、`let b = ...; b.C.Inc ()`、`goiface.SharedCounter.Inc ()`は警告なし
- value receiver `Value`と非`Unit` resultの`IncResult`は警告なし

期待診断は`go test ./internal/build -run 'TestSpec/W0503_temp_receiver_pointer_method' -update`で生成し、warningが上記2件だけであることを確認した。

## 実行コマンド

```sh
go test ./internal/build -run 'TestSpec/W0503_temp_receiver_pointer_method' -count=1
go test ./internal/check ./internal/goimport ./internal/build -count=1
go test ./internal/diag -run TestErrorCodesDocInSync -update -count=1
go test ./internal/build ./internal/check ./internal/goimport ./internal/diag ./internal/tool/decisionsdoc ./skills -count=1
go test ./...
gofmt -l .
go vet ./...
sh scripts/check-sumtype.sh
```

最終結果はpass（`gofmt -l .`は出力なし。`check-sumtype`のnonexhaustive fixture出力はcanary確認でexit 0）。

## 残存制限

- method value化やaliasingを経た間接callは対象外
- `Unit` resultでもreceiver外副作用だけを目的にしたmethodではwarningがfalse positiveになりうる。conditional wordingのlintなのでcompileは妨げない
- bound valueへのpointer method mutation全般のvalue semantics、1-field record representation、cross-package method surfaceはscope外
