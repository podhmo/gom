# post-instantiation nilable payload validation

- 状態: 採用
- 日付: 2026-12-01

## 前提: なぜ必要か

Gomは method-bearing interfaceのnil可能性を `Option` payloadとして型へ残し、成功値がbare nil interfaceとして `Ok` に入るのを防ぐ。ところが generic Go calleeへcallbackを渡すと、raw `Go.FuncN` 上では payloadが type parameter経由の Go interface型へ潰れる。instantiation後の型だけからは、もとのGom型が `Option GoError`だったのか intentionalなbare `GoError`だったのかを区別できない。

wave70/71の rejectionは type argumentが未束縛な inference siteだけを止める。しかし `ProtectAfter[T]` のように先に `T` が束縛されると、同じ情報落ちが diagnosticsなく通り、callee結果側でnil payloadをbare interfaceとして受け取りうる。bound済みなら安全に見えるため、なぜ追加validationが必要かを型形だけからは読み取りにくい。ここで記録する provenance-based validationは、この「束縛済みでも表現情報は既に落ちている」穴を塞ぐために必要である。

## 決定

generic Go calleeの type argumentが callback conversion以前に束縛済みでも、method-bearing interfaceを `Option` payloadに持つ callbackをその type argumentへ流す場合は拒否する。ただし全 instantiationを一律に拒否するのではなく、conversion boundaryで次の provenanceがそろった場合だけに限定する。

1. callbackの Gom-facing resultが trailing-error `Result` で、payload要素が `Option T` spellingである
2. `Option` の内側が method-bearing interface（builtin `GoError` または method-bearing named Go interface）へ写る
3. conversion先 `Go.FuncN` の対応する raw payload位置が generic Go calleeの type argument metaである
4. その type parameterが callee結果へ戻り、instantiate後の Gom-facing型では bare `T` / `Result T GoError` / `Result (T, U, ...) GoError` の payloadとして読まれる

4までそろうと、raw FuncN上は `T=error` 等へ落ち、結果側で `Option` を復元する型情報が残らない。wave70/71の unbound inference rejectionと同じ表現落ちなので、metaが boundかどうかで挙動を変えない。

## 実装設計

`checkGoFuncCall` は conversion元の Gom-facing resultと conversion先 `want` を両方見られる。`goFuncRawResults`相当の payload走査で `Option` spellingだった位置を記録し、raw化後の位置比較だけに頼らない。`pendingGens` は metaがどの generic Go callee type argumentかを示す所有者として使い、さらにその callee signatureの結果側へ同じ type parameterが露出するかを見る。これにより、type parameterを Go側でconsumeするだけで結果へ戻さない calleeまでは拒否しない。

実装は wave72 lane Aのscope外の follow-upとし、TODOへ登録する。

## 却下した案

- `validateGoGenerics` で nilable interfaceへ instantiateされた type argumentを一律拒否する案: 意図的に bare `GoError` payloadを選んだ conversionまで false positiveになる
- instantiate後の `Result` shapeから `Option`を再構成する案: generic signatureは既に bare `T`で instantiateされており、Noneとnon-nil payloadの区別を復元する情報がない
- unbound metaだけを拒否する現状維持: 先に束縛された type argumentでは同じ情報落ちが diagnosticsなく通る

## 検証

[wave72 lane A検証](../sketch/2026-12-01-wave72-lane-a-postinstantiation-validation-verify.md)、[wave73 lane A検証](../sketch/2026-12-01-wave73-lane-a-postinstantiation-validation-verify.md)
