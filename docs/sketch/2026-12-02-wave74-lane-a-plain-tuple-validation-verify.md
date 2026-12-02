# wave74 lane A plain tuple nilable payload validation 検証

## 対象

wave73 lane Aは direct `T` / trailing-error `Result` payloadを対象にしたが、plain multi-result `(T, int64)` の direct tuple要素は diagnosticsなく通った。wave74 lane Aでは、この direct tuple要素を single-result `T` と同じ bare nil interface露出として拒否する。`([]T, error)` のcontainer内露出は既存nested import mappingとの衝突が大きいため拒否せず open questionのまま残す。

## fixture-first

`testdata/goiface/funcops.go` に `ProtectPlainPairAfter[T]`（type argumentを先に束縛し、`func() (T, int64)` callbackを受けて `(T, int64)` を返す）を追加し、negative fixture `testdata/spec/E0510_go_func_generic_bound_plain_tuple_payload.gom` を先に用意した。実装前の `go test ./internal/build -run 'TestSpec/E0510_go_func_generic_bound_plain_tuple_payload' -count=1` は `diagnostic count: expected 1, got 0` で redだった。

## 実装

`genericNilablePayloadLoss` は trailing errorの有無で raw result走査範囲を分ける。trailing errorがある `Result` foldでは従来どおり末尾errorを除き、ない plain multi-result tupleでは全result位置をpayloadとして見る。`goGenericResultExposesTypeParam` は callee結果が plain tupleのとき direct tuple要素にtype parameterが露出するかを判定する。nested `List T` などのcontainer内露出は対象外のままである。

positive fixture `testdata/spec/ok_go_func_generic_bound_nilable_boundaries.gom` には intentional bare `(GoError, Int)` plain pairを追加し、`Option` provenanceを持たない既存契約が拒否されないことを固定した。spec §8.8と E0510 catalogを direct plain tuple要素を含む現行規則へ同期し、open questionは plain tuple部分を解決済みとして書き換えた。container内露出だけを残した。

## checks

- red確認: 実装前 `go test ./internal/build -run 'TestSpec/E0510_go_func_generic_bound_plain_tuple_payload' -count=1` fail（expected 1, got 0）
- `go test ./internal/build -run TestSpec -count=1` pass
- `go generate ./internal/diag` pass
- `go test ./internal/diag -run TestErrorCodesDocInSync -count=1` pass
- `gofmt -l .` 出力なし
- `go vet ./...` pass
- `go test ./...` pass
- `sh scripts/check-sumtype.sh` pass
- `sh scripts/check-staticcheck.sh` pass
- `git diff --check` pass

## 残件

`([]T, error)` のcontainer内露出は open questionのまま。nested import mappingでも nested位置の method-bearing interfaceを `Option` wrapしない現行契約との整合を別途決める。
