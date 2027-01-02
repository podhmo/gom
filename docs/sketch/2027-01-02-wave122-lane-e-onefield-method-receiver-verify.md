# wave122 lane E: 1フィールドrecordの`@method` receiver表現の検証

- 日付: 2027-01-02
- lane: [wave122 prompts](2027-01-02-wave122-prompts.md) E
- decision: [1フィールドrecordの`@method` receiver表現は現行制約を維持する](../decisions/2027-01-02-onefield-method-receiver-representation.md)

## 結論

現行制約をrepresentation契約として維持する。interface underlyingへ潰れる1フィールドrecordは従来どおりGo defined typeとしてemitし、そのreceiverへ`@method`は付けられない。named record wrapper化と`@method` receiver用途だけのwrapper化は、generated Go API breakと`.gomi` / abstract representationの一意性costが大きいため採用しない。

実装変更は診断改善に限定する。E0420のこのcaseはmessageでmulti-field record wrapperを示し、structured dataに`receiver` / `underlying` / `workaround` / `workaround_detail`を載せる。

## red確認

`testdata/spec/E0420_method_interface_underlying.expected.json`のmessageを先に更新して実行した。

```text
go test ./internal/build -run 'TestSpec/E0420_method_interface_underlying$' -count=1
=> FAIL
expected "...; use a multi-field record wrapper",
got      "an \"@method\" receiver cannot be a one-field record whose emitted underlying type is an interface"
```

6件とも同じmessage差でfailし、既存診断がworkaroundを示さないことを確認した。

## prototype / fixture

`internal/check/method.go`のone-field interface underlying caseだけを変更し、 representation / lowering / codegenには触れていない。

fixtureでは次を確認した。

- `type Failure = { cause: PlaceOrderError }`（sum interface）: `receiver=Failure`、`underlying=PlaceOrderError`
- `type FailureChain = { inner: Failure }`: chainを剥がして`underlying=PlaceOrderError`
- `GoError` / `Go.Any` / `fmt.Stringer` / `Option Int`: 各underlyingがdataへ出る
- 既存の`ok_method_interface_field.gom`は変更なくpassし、multi-field record、非interface payload、struct emitの`Result` wrapperは従来どおりmethodを持てる

## scratch probe

`/tmp/w122e-probe`で、abstract typeをfieldに持つtransparent 1-field recordの境界を確認した。

```gom
# lib.gom
type Hidden =
  | HiddenA

type Box = { h: Hidden }
```

```gom
# lib.gomi
type Hidden

type Box = { h: Hidden }

@method
fn (b: Box) string () -> String
```

結果:

```text
/tmp/gom-w122e check lib/lib.gomi
=> exit 0

/tmp/gom-w122e check lib
=> exit 1
E0603: interface member `string` has no implementation
```

implementationへ`@method fn (b: Box) string ...`を足すと、updated diagnosticでfailした。

```text
E0420: an "@method" receiver cannot be a one-field record whose emitted underlying type is an interface; use a multi-field record wrapper
data.receiver=Box
data.underlying=Hidden
data.workaround=multi-field-record-wrapper
```

このprobeは、abstract fieldのhidden implementationがinterfaceかどうかでmethod implementabilityが変わることを示す。representationをinterface underlyingに応じて変える場合、consumerが見る`.gomi`だけからは同じ判定を再現できず、implementationとimport oracleを一致させるには新しいrepresentation contractが必要になる。これはwrapper化を採用しない主要根拠である。

## 完了前確認

```sh
git diff --check              # pass
gofmt -l .                    # 出力なし
go vet ./...                  # pass
sh scripts/check-sumtype.sh   # pass（nonexhaustive canaryは意図された検出）
go test ./... -count=1        # pass
go test ./skills -count=1     # pass
go generate ./internal/diag   # error catalog更新、PASS
go generate ./internal/tool/decisionsdoc # decisions index更新、PASS
```

## scope外

- 1フィールドrecord representation全般の再設計
- pointer underlyingなどinterface以外のGo receiver base制約
- cross-package `@method` call surface（lane Dで決定済み）
- handwritten Go adapterの具体的なselfish migration
