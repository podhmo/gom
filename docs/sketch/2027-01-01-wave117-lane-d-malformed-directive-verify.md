# wave117 lane D verification — malformed known directive preservation

## 結論

payload / guard / 付着 / 対象宣言が壊れた登録済みinterface directiveを、positive-only regenerationでwarning付きのままverbatim保存するようにした。保持は意味解釈ではなく、unknown directiveと同じpositional preservationである。file kind不一致のdirectiveはinterface metadataになりえないため保存しない。legacy `//gom:private` claimは既存のpositive-only / migration規則に残す。

## decision

[docs/decisions/2027-01-01-gomi-malformed-directive-preserve.md](../decisions/2027-01-01-gomi-malformed-directive-preserve.md)

採用内容:

- W0009 / W0010 / W0011のうち、file kind不一致以外のbroken interface metadataをverbatim保存する
- 宣言直上の連続comment / attribute runにあるlineはmemberの前へ、detached lineはtop-level blockへ保持する
- malformed directiveの意味解釈は変えない。修正後は通常のscannerが消費し、canonical形へ戻る
- `.gom`専用directiveやGo shim directiveが`.gomi`へ紛れ込んだ場合は保持しない

## red-first

`TestInfoPreservesMalformedKnownDirective`を先に追加し、implementation前に次のfailureを確認した。

```text
regenerated draft dropped a malformed role-method directive:
package lib

type Handler = { tag: String }

//gom:result-notaint fire 0 1
@method
fn (h: Handler) fire () -> Unit
```

## 実装

- `internal/build/directives.go`のmetadata validationを`internal/gomdirective`へ移し、compiler pipelineとinterface drafterの共有oracleにした
- `internal/iface`のunknown directive preservationをgeneralizeし、validationがbrokenと診断したknown directive lineもpositionalに保持するようにした
- wrong-file-kind directiveだけはW0009でも保持対象から外した
- W0009 / W0010 / W0011のexplain文、spec付録A、design、gom-agent-guideを同期した
- malformed directiveをregeneration markerに使っていた既存testは、新仕様では保持されるためplain comment markerへ更新した

## fixture

`TestInfoPreservesMalformedKnownDirective`:

- guard typoした`//gom:role-method fir ...`はW0011を出し、再生成後も`@method`の前へ残る
- payloadが数値でないdetached `//gom:noescape fire nope`はW0010を出し、再生成後も残る
- `.gomi`にある`.gom`専用の`//gom:allow W0004`はW0009を出し、再生成では落ちる

## 実行コマンド

```sh
go test ./cmd/gom -run TestInfoPreservesMalformedKnownDirective -count=1
go test ./cmd/gom -run 'TestInfoAlternateOutputSeedsItsOwnDirectives|TestInfoPreservesMalformedKnownDirective' -count=1
go test ./internal/tool/decisionsdoc -run TestDecisionsReadmeInSync -update -count=1
go test ./internal/diag -run TestErrorCodesDocInSync -update -count=1
go test ./...
go vet ./...
gofmt -l .
git diff --check
sh scripts/check-sumtype.sh
```

最終結果はpass（`gofmt -l .`は出力なし。`check-sumtype`のnonexhaustive fixture出力はcanary確認でexit 0）。

## 残存制限

- malformed lineの保持はpositional preservationであり、directiveの意味解釈や付着規則の再設計ではない
- 従来scannerが部分的に消費できたmalformed lineは、従来どおりcanonical carry対象にもなりうる。今回はその意味解釈を変えない。例えばwrong targetな`//gom:mutable Queue`はcanonical `//gom:mutable Queue`とbroken原文の両方を出しうることを手動fixtureで確認した。warningを継続し修理対象を残すことを優先し、今回はdedupしない
- legacy `//gom:private` claimのreader整理、directive意味の再設計、unknown `.go` directive全般の警告はscope外
