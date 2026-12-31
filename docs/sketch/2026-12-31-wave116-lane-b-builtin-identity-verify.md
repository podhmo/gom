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

review後の追加修正でも、次をred確認した。

- 手動probe: file-local `type Any`を返す関数へ`Go.nil ()`を書くと修正前は`gom check`がexit 0だった。file-local generic `type Ptr`のinstanceをreceiverにした`@method`もexit 0で、generated Goだけがcompile errorになった。
- `testdata/gocall/methodunitshadow/`: 修正前codegenへ戻すと、file-local `type Unit`をpayloadに持つbuiltin `Result Unit GoError`のmethodが`(Unit, error)`ではなく1 resultへ潰れ、Go testが`assignment mismatch`で失敗した。

## 実装

- `goRawNilable` を identity-aware にした。`GoError` / `Ptr` / `Chan` / `RecvChan` / `SendChan` は `isBuiltinCon` で判定し、`Any` / `Slice` / `Map` は `Go` qualified builtin typeとしてだけnil許容とする。
- `goFuncRawResults` / `checkMethodDecl` / `methodBoundaryResultsMatch` の builtin `Result` / `GoError` 判定へ `shadowedBuiltin` / `isBuiltinCon` を使った。
- codegen の `methodResult` / `listElem` / `optionElem` を `g.localT` 参照に変え、file-local `Result` / `List` / `Option` を builtin representationへrewriteしないようにした。
- builtin Result判定を `isBuiltinResultCon` へ集約し、ADT constructor registration scanを含むcodegen内のshape-only判定をidentity-awareにした。
- review指摘を受け、`Go.nil`側の`nilableType`から非修飾`Any` / `Slice` / `Map`のnil許容扱いを外した。これらは`Go.`修飾でのみbuiltin typeであり、非修飾名はuser declarationである。
- `@method` receiverの`Ptr` unwrapを`isBuiltinCon`ベースへし、file-local generic `Ptr`をbuiltin pointer receiverとして剥がさないようにした。
- method boundaryのbuiltin `Unit`判定をchecker/codegen双方でidentity-awareにした。file-local `Unit`はparameter dropや`Result Unit GoError`のbare-error化をしない。

## 検証

- `go test ./internal/build -run 'TestSpec/E0510_builtin_shadow_nilable_payload' -count=1`
- `go test ./cmd/gom -run TestEndToEnd_GoCallsGom -count=1`
- `go test ./internal/build -run 'TestSpec/(E0513_builtin_shadow_nil|E0420_method_shadow_ptr_receiver)' -count=1`
- `go test ./internal/check ./internal/build -count=1`
- `go test ./internal/codegen -count=1`
- `gofmt -l .`（出力なし）
- `go vet ./...`
- `go test ./...`

`methodshadow` end-to-end fixtureは、file-local `Result` / `List` を返すmethodとpackage-level functionの両方をGo test側から呼び、generated Goがcompile・passすることを固定する。`methodunitshadow` fixtureは、file-local `Unit`をpayloadに持つbuiltin `Result Unit GoError`が`(Unit, error)`のままGoへ出ることを固定する。

## 残件・scope外

- `types.Con`自体へ一意なidentityを持たせる再設計は行っていない。現行decisionどおり、各phaseのdeclaration table / `localT`をidentity sourceに使う。
- file-local `GoError` をpayloadに持つboundary型をどう診断するかは既存のshadowing制約の範囲で扱い、新しい利用者向け仕様は追加していない。
- deferred member application inference、temporary receiver semantics、boundary copy semanticsは別の未解決項目のまま。
