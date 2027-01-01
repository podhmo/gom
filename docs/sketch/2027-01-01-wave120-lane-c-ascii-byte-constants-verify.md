# wave120 lane C: ASCII/control byte constants検証

- 日付: 2027-01-01
- 対象: `BYTE-ASCII-HELPER-1`
- decision: [ascii-byte-constants](../decisions/2027-01-01-ascii-byte-constants.md)

## red確認

実装前にpositive fixture `testdata/spec/ok_stdlib_ascii.gom`を追加し、期待を空診断としてlane B時点のcompilerで実行した。`import "ascii"`はstdlib短名として未登録だったため、E0203でredだった。

```text
cannot resolve import "ascii" (not in module graph); add the owning module to the build list
package "ascii" is not importable ... no module in the build list provides it
```

確認コマンド:

```sh
go test ./internal/build -run 'TestSpec/ok_stdlib_ascii' -count=1  # red
```

## 実装

新しいstdlib package `stdlib/ascii`を追加し、C0 control codes（0–31）、`space`（32）、`delete`（127）を`Byte`型の`let`として公開した。名前はASCII control nameのsnake_caseで、Enter / Backspace keyを一意に仮定するsemantic aliasは入れていない。

`internal/gomimport`のstdlib短名表、`internal/iface`のcanonical import path表、`gom list`期待値へ`ascii`を追加した。generated-code golden harnessがstdlib短名importをcompileできるよう、`suiteOptionsWith`へspec fixtureと同じGom import oracle配線を追加した。

`Byte`のliteral、ordering、arithmetic、integer promotionは変更していない。negative fixture `testdata/spec/E0401_byte_operators_unchanged.gom`は`<`と`+`が引き続きE0401であることを固定する。

## 検証

### compiler fixture

`testdata/spec/ok_stdlib_ascii.gom`はpass。確認した形は次のとおり。

- `ascii.carriage_return`が`Byte`としてtypecheckする
- `ascii.end_of_text`をCtrl-C byteとして使える
- `ascii.space`をtabwriter padding byteとして使える
- `[ascii.backspace, ascii.delete]`が`List Byte`としてtypecheckする

`gom list`は`ascii`を返し、`gom info ascii`は`stdlib/ascii/ascii.gomi`をread-only inspectionとして表示する。CLI testでもinspection対象へ`ascii`を追加した。

### 値と生成コード

`stdlib/ascii/ascii_test.go`で全公開値がASCIIコードと一致することを確認した。 generated Goは`ascii.CarriageReturn`、`ascii.EndOfText`、`ascii.Space`、`ascii.Backspace`、`ascii.Delete`を参照する。

`testdata/golden/stdlib_ascii.golden.go`ではconsumer側のgenerated Goが`github.com/podhmo/gom/stdlib/ascii`をimportし、`list.List[byte]`の要素として値を使う形を固定した。

scratch moduleでは`import "ascii"`を持つ`package main`を`gom build`し、生成Goを`go test ./...`でcompileしたところpassした。

### repo checks

```sh
gofmt -l .                    # 出力なし
git diff --check              # pass
go vet ./...                  # pass
sh scripts/check-sumtype.sh   # pass
go test ./...                 # pass
```

## scope確認

- `Byte` literalは追加していない
- `Byte` ordering / arithmeticはE0401のまま
- integer promotionは追加していない
- Enter / Backspace keyのsemantic aliasは追加していない
- printable ASCII一般の定数表は追加していない（例外的に`space`だけを収録）
