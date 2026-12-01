# wave73 lane A post-instantiation nilable payload validation 検証

## 対象と前提

wave72 lane Aでは、generic Go calleeの type argumentが先に束縛されると、callbackの `Option` payload情報が raw `Go.FuncN` viewへ落とされても diagnosticsなく通る false negativeを再現した。採用済みdecisionは、instantiate後の型だけを見るのではなく、conversion元の `Option` payload provenanceと generic callee結果への type parameter露出を組み合わせて拒否する方針である。

このlaneの対象は decisionで先に実装すると決めた範囲 — direct `T`、trailing-error `Result T GoError`、`Result (T, U, ...) GoError` の direct payload — である。nested shapeの扱いは拡張せず、観測を残す。

## 実装

`checkGoFuncCall` 側で次を行った。

- `goFuncRawResults` が raw result列と同じ長さの `Option` provenance列を返す。`Result (Option GoError) GoError` と intentional bare `Result GoError GoError` は raw viewでは同じ `(error, error)` だが、前者だけ payload位置が trueになる
- `genericNilablePayloadLoss` は unbound metaだけでなく、既にbound済みの generic Go callee type argument metaオブジェクトも調べる。`types.Chase` するとbound metaが concrete typeへ消えるため、expected `Go.FuncN` の対応payload位置に残る metaオブジェクト自体を見る
- `pendingGens` の所有者情報から、callee signatureの rigid type variableが結果で direct `T` / trailing-error `Result` payloadとして露出するかを判定する
- 結果へ露出しない type parameterは拒否しない。intentional bare payloadは `Option` provenanceを持たないので拒否しない
- arity 1以上でも result indexが parameter count分ずれるため、provenance lookupは `i-n` で行う

spec 8.8と E0510 catalogの説明も、provenanceベース・bound/unbound両対象・consume-only許可の現在形へ同期した。

## spec fixture

negative fixture:

- `testdata/spec/E0510_go_func_generic_bound_nilable_payload.gom`
  - `ProtectAfter`: trailing-error `Result T GoError` 露出、type argumentは第一引数で先にbound
  - `ProtectValueAfter`: direct `T` 露出、同じく先にbound
  - `ProtectTripleAfter`: N-ary trailing-error payloadの direct要素露出、同じく先にbound
- `testdata/spec/E0510_go_func1_generic_bound_nilable_payload.gom`
  - `Go.func1` で result provenanceの indexずれがないこと

positive fixture:

- `testdata/spec/ok_go_func_generic_bound_nilable_boundaries.gom`
  - bound/unbound両方の intentional bare `Result GoError GoError`
  - bound/unbound両方の consume-only type parameter
  - concrete `Go.FuncN` round-trip

fixture追加直後、negative fixtureは実装前に `diagnostic count: expected 2, got 0` で redだった。実装後は追加した negative/positiveと既存の generic inference/nilable fixtureがすべて passする。

## nested shapeの観測

一時fixture（検証後に削除）で次の2形をprobeした。

```gom
fn plain_pair () -> (GoError, Int) =
  goiface.ProtectPlainPairAfter ((errors.New "x"), (Go.func0 cb))

fn nested_list () -> Result (List GoError) GoError =
  goiface.ProtectListAfter ((errors.New "x"), (Go.func0 cb))
```

ここで `cb` は `Result (Option GoError) GoError`。helperはそれぞれ `(T, int64)` と `([]T, error)` を返す。現行実装ではどちらも diagnosticsなく通った。

解釈:

- plain multi-resultの direct tuple要素 `(T, int64)` は、single-result `T` と同じく bare nil interfaceを Gom側へ返しうる。v0.1.0前に扱いを決めるべき release blocker候補として open questionへ残す
- `[]T` のcontainer内露出も nil interfaceを内側へ運びうるが、従来の import mappingも nested位置の method-bearing interfaceを `Option` wrapしない。単一/多値payloadの `Ok` contractと同じ問題かは未決なので、同じく open questionで分ける

## 残件

- nested result shapeの rejection範囲は未決。`docs/open-questions.md` の post-instantiation validation項目を更新した
- direct/trailing-error対象の実装自体は完了したため、TODO W72-Aは `[x]` にした

## checks

- red確認: `go test ./internal/build -run 'TestSpec/E0510_go_func_generic_bound_nilable_payload' -count=1` が実装前に fail（expected diagnosticsなし）
- `go test ./internal/build -run TestSpec -count=1` pass
- `go test ./internal/diag -run TestErrorCodesDocInSync -count=1` pass
- `gofmt -l .` 空
- `go vet ./...` pass
- `go test ./...` pass
- `sh scripts/check-sumtype.sh` pass
- `sh scripts/check-staticcheck.sh` pass
- `git diff --check` pass
