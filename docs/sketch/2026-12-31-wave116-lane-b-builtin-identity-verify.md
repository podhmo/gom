# wave116 lane B検証 — builtin shadowing判定をidentityベースへ揃える

- 日付: 2026-12-31
- lane: [wave116 prompts](2026-12-30-wave116-prompts.md) B
- decision: [builtin type identity](../decisions/2026-11-02-builtin-type-identity.md)
- 状態: 検証メモ（規範ではない）

## 問い

Go boundary で builtin type を名前だけで判定している箇所を、[builtin type identity](../decisions/2026-11-02-builtin-type-identity.md)の declaration-aware identity に揃えられるか。対象は `Go.funcN` の nilability 判定、`@method` の boundary 判定、generated Go の method boundary / builtin Result rendering である。

## red 確認

実装前に次を追加し、redを確認した。

- `testdata/spec/E0510_builtin_shadow_nilable_payload.gom`: file-local `type Any` / `type Ptr` / `type Chan` を `Option` payloadに使う3件が、期待E0510 3件に対して diagnostic 0件だった。
- `testdata/gocall/methodshadow/`: file-local `type Result` / `type List` を返す `@method` が、generated Go側で `result.ToGo` 型推論失敗と `List[int64]` の slice 代入失敗を起こした。

## 実装

- `goRawNilable` を identity-aware にした。`GoError` / `Ptr` / `Chan` / `RecvChan` / `SendChan` は `isBuiltinCon` で判定し、`Any` / `Slice` / `Map` は `Go` qualified builtin typeとしてだけnil許容とする。
- `goFuncRawResults` / `checkMethodDecl` / `methodBoundaryResultsMatch` の builtin `Result` / `GoError` 判定へ `shadowedBuiltin` / `isBuiltinCon` を使った。
- codegen の `methodResult` / `listElem` / `optionElem` を `g.localT` 参照に変え、file-local `Result` / `List` / `Option` を builtin representationへrewriteしないようにした。
- builtin Result判定を `isBuiltinResultCon` へ集約し、ADT constructor registration scanを含むcodegen内のshape-only判定をidentity-awareにした。

## 検証

- `go test ./internal/build -run 'TestSpec/E0510_builtin_shadow_nilable_payload' -count=1`
- `go test ./cmd/gom -run TestEndToEnd_GoCallsGom -count=1`
- `go test ./internal/check ./internal/build -count=1`
- `go test ./internal/codegen -count=1`
- `gofmt -l .`（出力なし）
- `go vet ./...`
- `go test ./...`

`methodshadow` end-to-end fixtureは、file-local `Result` / `List` を返すmethodとpackage-level functionの両方をGo test側から呼び、generated Goがcompile・passすることを固定する。

## 残件・scope外

- `types.Con`自体へ一意なidentityを持たせる再設計は行っていない。現行decisionどおり、各phaseのdeclaration table / `localT`をidentity sourceに使う。
- file-local `GoError` をpayloadに持つboundary型をどう診断するかは既存のshadowing制約の範囲で扱い、新しい利用者向け仕様は追加していない。
- deferred member application inference、temporary receiver semantics、boundary copy semanticsは別の未解決項目のまま。
