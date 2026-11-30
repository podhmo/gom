# wave71 lane A N-ary generic nilable payload 検証

## 結論

N-ary trailing-error result `(T, U, ..., error)` でも `(T,error)` と同じ写像落ちが起きる。payload の位置に関係なく、generic Go callee type argument が method-bearing interfaceへ bindされる inferenceを E0510 で拒否するように拡張した。

## 調査分類

- trailing error payload: `(T,error)` だけでなく `(T,U,...,error)` の各 payload要素で同じ問題。先頭要素と第2要素で再現
- bare error result: payloadを持たないので対象外
- trailing errorを持たない plain tuple: `Result` 写像と interface payloadの `Option` 規則を通らないので対象外
- non-interface payload: 情報落ちがないので inferenceを許す
- Gom generic pass-through: generic Go calleeの instantiated resultを介さないので許す
- direct concrete adapter: callback declared viewが分かるので許す

## red 確認

実装前に `E0510_go_func_generic_nary_nilable_payload` を追加したところ、boundary の E0510 ではなく downstream で `expected Option ..., got ...` の E0401 になった。これは generic signature側が unwrapped payloadのまま instantiateされる false negative を示している。

## 実装

`genericNilablePayloadLoss` を `(T,error)` 専用から trailing-error payload全要素の検査へ拡張した。診断文言も `(T,error)` 限定ではなく result payload 全般の表現に更新した。

## fixture

- `E0510_go_func_generic_nary_nilable_payload`: 先頭要素 `Option GoError` と第2要素 `Option NetError` の2件を拒否
- `ok_go_func_generic_nary_payload`: non-interface payload inference、Gom generic pass-through、direct concrete adapterを確認
- 既存 `E0510_go_func_generic_nilable_payload`: 文言更新だけで拒否挙動は維持

## checks

- `gofmt -l .`: 空
- `git diff --check`: pass
- `go vet ./...`: pass
- `go test ./...`: pass
- `sh scripts/check-sumtype.sh`: pass
- `sh scripts/check-staticcheck.sh`: pass

## 残件

generic type argumentが callback conversion前に既に束縛されている場合は、lane Aの provenance条件（generic Go calleeの未束縛type argument）に合わず拒否しない。instantiate後の payload shapeを検査して同じ `Option` 情報落ちを拒否する post-instantiation validationは、inference site拒否より広い規則になるため scope外とし、open question / wave72 prompt Aへ登録する。
