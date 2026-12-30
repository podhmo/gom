# wave112 lane B検証 — method契約のrole-method表現

- 日付: 2026-12-30
- lane: [wave112 prompts](2026-12-30-wave112-prompts.md) B
- decision: [`.gomi`のmethod契約をrole-method directiveで表現する](../decisions/2026-12-30-gomi-role-method.md)

## red-first reproduction

`testdata/spec/rolemethodpkg/rolemethodpkg.gomi`へ次のinterfaceを用意した。

```gom
type Shooter = { tag: String }

//gom:role-method fire
@method
fn (s: Shooter) fire (n: Int64) -> Int64
```

consumer fixtureは2本である。

- `ok_gomi_role_method`: `goiface.TakeFirer`へ`rolemethodpkg.Shooter`を渡し、method contractが残ることを見る
- `E0201_gomi_role_method_call`: `rolemethodpkg.fire`をpackage-level functionとして呼び、role-methodでは見えないことを見る

implementation前はmethod declaration自体がordinary positive memberだったため、positive fixtureは通る一方、negative fixtureはexpected 1 diagnosticに対して0 diagnosticsだった。つまりmethod contractを残すとpackage-level function visibilityまで付く、lane Bの問題を再現した。

## 採用した修正

`//gom:role-method <name> [note]`を`.gomi`のauthor-written directiveとして採用した。

- directiveが`@method` declarationへ付着しているとき、gomimportのmember extractionは`<name>`をpackage member tableへ入れない
- 同じdeclarationはreceiver typeのmethod contract tableへ従来どおり登録する
- したがってconsumerは`pkg.fire`を呼べないが、`pkg.Shooter`を`goiface.Firer`へ渡せる
- `<name>`は対象Gom関数名のstale guardである。`[note]`は`as fmt.Stringer or a similar role`のような人間向け注記で、compilerはresolveもenforceもしない
- generated Goのpackage-level function / method emitは変えない
- positive-only regenerationは同名`@method` declarationへdirectiveとnoteを保持する。初回draftではintentを推測できないため自動生成しない
- `--drop-private-claims`のmetadata比較はdirective presence差分を`method_contract_visibility_changed`として検出する。noteだけの差分はimporter semanticsを変えないため無視する

review対応として、最小のGo側例も確認した。`encoding.TextMarshaler`を受け取るGo関数へ`role.Kind`を渡すconsumerは、`encoding.TextMarshaler(v)` conversionを含むGo codeとしてcompileできた。一方`role.marshal_text`のdirect callはE0201だった。この例ではgenerated GoにGom-facing package functionとGo method adapterの両方が残り、directiveがphysical surfaceではなくGom import visibilityだけを変えることを確認した。

## fixture / unit verification

実施:

```text
go test ./internal/build -run 'TestSpec/(ok_gomi_role_method|E0201_gomi_role_method_call)$' -count=1
go test ./internal/iface ./internal/gomimport -count=1
go test ./cmd/gom -run '^TestInfoCarriesRoleMethodDirective$' -count=1
go test -race ./internal/gomimport ./internal/iface -count=1
git diff --check
gofmt -l .
go vet ./...
go test ./skills
go test ./... -count=1
```

結果: pass。`gofmt -l .`は空、`git diff --check`と`go vet`もclean。

固定した内容:

- `ok_gomi_role_method`: role-methodでもmethod contractが残り、Go interface引数へ渡せる
- `E0201_gomi_role_method_call`: package-level functionはconsumerへ見えず、``rolemethodpkg` has no member `fire``になる
- `TestGomiRoleMethodHidesPackageFunction`: loaderのmember tableから消え、`GomMethodsOf`には残る
- `TestScanRoleMethod`: directive scan、note保持、detached/non-method/mismatch無効化を固定
- `TestMetadataDifferences`: migration metadata差分とnote差分の無視を固定
- `TestInfoCarriesRoleMethodDirective`: `gom info`再生成でdirectiveとnoteが`@method`の前へ保持される
- `TestInfoDoesNotTransplantRoleMethodAcrossPackageBoundary`: `gom info -o`先のpackage clauseが異なる場合、directiveを移植しない

full suiteでは`FuzzCompile`がspec fixtureをseedとしてgenerated Goをtypecheckするため、`.gomi`だけのhelper packageでは`no required module provides package`で失敗した。既存の`foreignpkg` / `abstractsum`と同じ方針で、`testdata/spec/rolemethodpkg/rolemethodpkg.go`へgenerated representation mirrorを追加した。mirrorにはpackage-level functionとreceiver methodの両方を置く。これはrole-methodがgenerated Go physical surfaceを変えないことの確認でもある。修正後`go test ./internal/build -run '^FuzzCompile/seed#509$' -count=1`はpassした。

## 残る制限・scope外

- generated Go physical surfaceは変わらない。role-methodはGom import visibilityとmethod contractの分割であり、Go consumer向けencapsulationではない
- lowercase/unexported method emitは別decisionである
- `@method`ではないdeclaration、未知member、`<name>`を欠くdirective lineは効果を持たない。既存directive規則と同じくstale commentをcompile errorにはしない
- noteはcompilerが解決しないdocumentationである。interface名の綴り間違いやstale化は検査しない
- 初回maximal draftは全`@method`を普通のpositive declarationとして出す。role-methodへするにはauthorが`.gomi`へdirectiveを書く
