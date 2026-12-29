# wave112 lane B検証 — method契約のoracle-only表現

- 日付: 2026-12-30
- lane: [wave112 prompts](2026-12-30-wave112-prompts.md) B
- decision: [`.gomi`のmethod契約をoracle-onlyで表現する](../decisions/2026-12-30-gomi-method-oracle-only.md)

## red-first reproduction

`testdata/spec/methodoraclepkg/methodoraclepkg.gomi`へ次のinterfaceを用意した。

```gom
type Shooter = { tag: String }

//gom:oracle-only fire
@method
fn (s: Shooter) fire (n: Int64) -> Int64
```

consumer fixtureは2本である。

- `ok_gomi_method_oracle_only`: `goiface.TakeFirer`へ`methodoraclepkg.Shooter`を渡し、method contractが残ることを見る
- `E0201_gomi_method_oracle_only_call`: `methodoraclepkg.fire`をpackage-level functionとして呼び、oracle-onlyでは見えないことを見る

implementation前はmethod declaration自体がordinary positive memberだったため、positive fixtureは通る一方、negative fixtureはexpected 1 diagnosticに対して0 diagnosticsだった。つまりmethod contractを残すとpackage-level function visibilityまで付く、lane Bの問題を再現した。

## 採用した修正

`//gom:oracle-only <name>`を`.gomi`のauthor-written directiveとして採用した。

- directiveが`@method` declarationへ付着しているとき、gomimportのmember extractionは`<name>`をpackage member tableへ入れない
- 同じdeclarationはreceiver typeのmethod contract tableへ従来どおり登録する
- したがってconsumerは`pkg.fire`を呼べないが、`pkg.Shooter`を`goiface.Firer`へ渡せる
- generated Goのpackage-level function / method emitは変えない
- positive-only regenerationは同名`@method` declarationへdirectiveを保持する。初回draftではintentを推測できないため自動生成しない
- `--drop-private-claims`のmetadata比較はdirective差分を`method_oracle_contract_changed`として検出する

## fixture / unit verification

実施:

```text
go test ./internal/build -run 'TestSpec/(ok_gomi_method_oracle_only|E0201_gomi_method_oracle_only_call)$' -count=1
go test ./internal/iface ./internal/gomimport -count=1
go test ./cmd/gom -run '^TestInfoCarriesOracleOnlyMethodDirective$' -count=1
go test -race ./internal/gomimport ./internal/iface -count=1
git diff --check
gofmt -l .
go vet ./...
go test ./skills
go test ./... -count=1
```

結果: pass。`gofmt -l .`は空、`git diff --check`と`go vet`もclean。

固定した内容:

- `ok_gomi_method_oracle_only`: oracle-onlyでもmethod contractが残り、Go interface引数へ渡せる
- `E0201_gomi_method_oracle_only_call`: package-level functionはconsumerへ見えず、``methodoraclepkg` has no member `fire``になる
- `TestGomiMethodOracleOnlyHidesPackageFunction`: loaderのmember tableから消え、`GomMethodsOf`には残る
- `TestScanOracleOnly` / `TestMetadataDifferences`: directive scanとmigration metadata差分を固定
- `TestInfoCarriesOracleOnlyMethodDirective`: `gom info`再生成でdirectiveが`@method`の前へ保持される

full suiteでは`FuzzCompile`がspec fixtureをseedとしてgenerated Goをtypecheckするため、`.gomi`だけのhelper packageでは`no required module provides package`で失敗した。既存の`foreignpkg` / `abstractsum`と同じ方針で、`testdata/spec/methodoraclepkg/methodoraclepkg.go`へgenerated representation mirrorを追加した。mirrorにはpackage-level functionとreceiver methodの両方を置く。これはoracle-onlyがgenerated Go physical surfaceを変えないことの確認でもある。修正後`go test ./internal/build -run '^FuzzCompile/seed#509$' -count=1`はpassした。

## 残る制限・scope外

- generated Go physical surfaceは変わらない。oracle-onlyはGom import visibility/oracleの分割であり、Go consumer向けencapsulationではない
- lowercase/unexported method emitは別decisionである
- `@method`ではないdeclaration、未知member、malformed directive lineは効果を持たない。既存directive規則と同じくstale commentをcompile errorにはしない
- 初回maximal draftは全`@method`を普通のpositive declarationとして出す。oracle-onlyへするにはauthorが`.gomi`へdirectiveを書く
