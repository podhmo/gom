# wave122 lane D: cross-package `@method` call surface検証

- 日付: 2027-01-02
- 対象: `GOMETHOD-CROSS-PACKAGE-CALL-1`
- decision: [gom-method-cross-package-call-surface](../decisions/2027-01-02-gom-method-cross-package-call-surface.md)
- 入力: [wave101 lane H evidence matrix](2026-12-16-wave101-lane-h-go-interop-evidence-matrix.md)、[gom#673](https://github.com/podhmo/gom/issues/673)

## lane問いと結論

lane Dの問いは、exported Gom functionも生成するoption、receiver expressionに対するmethod call構文、`.gomi`でmethodを公開する仕組みのどれをcross-package call surfaceにするかである。scopeはGomからのcall surfaceに限り、lowercase emit、generated Go physical hiding、external interfaceのmethod set全般は入れない。

結論は、`.gomi`のpositiveな`@method` declarationが公開するordinary package-level functionをcanonicalとする。consumerは`pkg.file_path c name`のようなfunction-call styleで呼び、receiver expressionへのmethod call構文は導入しない。exported functionの自動生成・自動公開も導入しない。

visibilityとmethod contractは次の三状態で表す。

- positive `@method` declaration: direct callとmethod contractの両方を公開する
- `//gom:role-method`付き`@method` declaration: method contractだけを公開する
- declarationなし: どちらも公開しない

## 事前probeと見つかった穴

wave101 lane Hの結論どおり、transparent recordではpositive `.gomi`へ`@method` fnのordinary signatureを書けば、consumerは`pkg.file_path c name`で呼べた。初回`gom info` draftもpositive-only regenerationでは`@method` declarationを出す。

ただしabstract receiverではこのcanonical仕組みが使えなかった。`/tmp/w122d-probe`で次の形を確認した。

```gom
package xpkg

type Config

fn make_config (name: String) -> Ptr Config

@method(FilePath)
fn (c: Ptr Config) file_path (name: String) -> Result String GoError
```

修正前は`.gomi`自体がE0420 `an "@method" receiver must be a record type declared in this package`だった。checkがinterface fileでもconcrete record bodyを要求していたためである。さらにcompileを仮に通しても、consumer側のmethod-set oracleはabstract typeを「sealed interfaceかもしれない未知の表現」として扱い、method contractをGo interface適合へ使えない設計だった。

## red確認

実装前にspec fixtureを追加し、次でredを確認した。

```sh
go test ./internal/build -run 'TestSpec/ok_gomi_method_abstract' -count=1
```

結果:

- `ok_gomi_method_abstract`: abstract receiverの`.gomi`がE0420で失敗
- `ok_gomi_method_abstract_call`: dependency `.gomi`がcompileできず、consumer importがE0203で失敗

このredは、decisionでcanonicalにしたい`.gomi`仕組みがrepresentation hidingと両立しないことを示していた。

## prototype実装

prototypeでは2点だけを変えた。

1. `checkMethodDecl`で、`.gomi`のbare abstract typeを`@method` receiverとして許す。implementation側のreceiver制約は変えず、generic receiver、sum/alias receiver、`@extern`併用、interface-underlying 1-field recordの制約は残す。
2. `gomMethodSetOf`で、abstract typeに`.gomi`経由のmethod contractがある場合だけ、そのtypeをGo interface satisfactionではconcrete record implementorとして扱う。method contractのないabstract typeは従来どおり表現不明とし、Go interface適合を推測しない。review指摘を受け、type-test impossibilityでは`gomExactMethodSetOf`を分けた。`.gomi`のmethod contractはvisible lower boundで、private physical methodを隠せるため、abstract typeとimported Gom typeはE0307のexact oracleではunprovenとする。

generated Go surface、parser、lowercase verbatim method emit、receiver method call syntaxは変えていない。

## fixture / CLI verification

追加・既存の対象testはすべてpass。

```sh
go test ./internal/build -run 'TestSpec/(ok_gomi_method_abstract|ok_gomi_method_abstract_call|ok_gomi_method_abstract_type_test|ok_imported_record_type_test_hidden_method|ok_gomi_abstract_role_method_iface|E0201_gomi_abstract_role_method_call|ok_gomi_role_method|E0201_gomi_role_method_call|E0502)' -count=1
go test ./internal/check -run TestMethodOnGomValue -count=1
go test ./cmd/gom -run TestCheckMethodAbstractReceiver -count=1
```

固定した内容:

- `ok_gomi_method_abstract`: abstract receiverの`@method` declarationを持つ`.gomi`がcompileできる
- `ok_gomi_method_abstract_call`: positive declarationのordinary functionを`abstractmethodpkg.fire s 1`としてcross-package callでき、同じabstract receiverを`goiface.TakeFirer`へ渡せる
- `ok_gomi_abstract_role_method_iface`: role-method declarationではpackage-level functionを公開せずにmethod contractだけでGo interface boundaryへ渡せる
- `E0201_gomi_abstract_role_method_call`: 同じrole-methodのdirect callは`abstractrolepkg`にmember `fire`がないE0201になる
- `ok_gomi_method_abstract_type_test`: `.gomi`へ出ない`Hidden` physical methodを持つabstract receiverが`goiface.Hidden`のtype-test armでE0307にならない。review対応として追加前はE0307でred、exact oracle分離後はgreenを確認した
- `ok_imported_record_type_test_hidden_method`: transparent imported recordでも`.gomi`へ出ないphysical methodがあればtype-test armをpossibleへ残す
- `TestCheckMethodAbstractReceiver`: abstract `.gomi` receiverとrecord implementationが適合し、ordinary same-shaped functionだけのimplementationはE0609になる
- `TestMethodOnGomValue`と既存E0502 fixture: Gom valueへのreceiver method call構文は引き続き拒否される

## scratch probe

`/tmp/w122d-probe`でabstract `.gomi`、consumer、implementationを個別に確認した。

```text
gom check xpkg/xpkg.gomi  # exit 0
gom check use/use.gom     # exit 0
gom check xpkg/x.gom      # exit 0
```

`gom info xpkg/x.gom`は既存のabstract declarationと`@method(FilePath)` declarationを保持し、再生成diffはなかった。

`gom surface xpkg/x.gom`では`method_impl` rowが次を示し、direct call visibilityとmethod contractを分けてreviewできることを確認した。

```json
"gomi": {
  "function": "positive",
  "method_contract": "positive"
}
```

receiver自体は`visibility: public-abstract`のままなので、representation hidingとmethod contract公開が混ざらない。

制限確認では、generic abstract receiverは引き続きE0420 `receiver cannot be a generic record type`、concrete sum receiverはE0420 `receiver must be a record type`だった。

## repo verification

実施:

```sh
git diff --check              # pass
gofmt -l .                    # 出力なし
go vet ./...                  # pass
sh scripts/check-sumtype.sh   # pass（nonexhaustive canaryは意図された検出）
go test ./... -count=1        # pass
go test ./skills -count=1     # pass
go generate ./internal/tool/decisionsdoc # decisions index更新、PASS
```

## 残件・scope外

- receiver expressionへのmethod call構文は採用しなかった。Gom valueへのselector method callはE0502のままである
- `@method` implementationのgenerated Go physical hidingやexported/unexported method名のemit規則は変えない
- external interfaceのmethod set全般はscope外である。`.gomi`にmethod contractのないabstract typeをGo interface適合と推測する仕組みは入れない
- `.gomi`のmethod contractはlower boundであり、generated Go physical method setのexhaustive inventoryではない。E0307ではabstract typeとimported Gom typeをunprovenとしてpossible側へ残す
- 1-field recordがinterface underlyingへ潰れる制約はlane Eの対象であり、このlaneでは変更しない
