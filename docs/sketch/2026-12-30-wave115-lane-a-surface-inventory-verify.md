# wave115 lane A検証 — compiler-owned structured Go surface inventory

- 日付: 2026-12-30
- lane: [wave115 prompts](2026-12-30-wave115-prompts.md) A
- decision: [compiler-owned structured Go surface inventoryを`gom surface`のdeterministic JSONで公開する](../decisions/2026-12-30-go-surface-inventory.md)

## lane問いと範囲

lane Aの問いは、wave113 lane Aのauditで決めたcanonical output方針を、compiler-owned structured inventory prototypeとしてどう実装するかである。`gom dump -phase=emit`はpackage-scope名の衝突ledgerであり、method、record field、variant payload、`.gomi` visibility、role-method oracleを表せない。generated Go再解析はlane Bのintegration oracleで、lane Aの一次情報ではない。

結論は、`gom surface FILE|DIR`を最小CLI surfaceとし、`gom.surface.v1`のdeterministic JSONをstdoutへ返すである。row kindは`type` / `variant` / `record_field` / `variant_payload` / `member` / `method_impl` / `generated_internal`。`method_impl`はpackage-level functionとreceiver methodの2 facet、`gomi.function`と`gomi.method_contract`の2 oracleを分けて持つ。generated Go reparse oracle、API diff gate、impact analysis、visibility規範変更はscope外である。

## red-first reproduction

実装前に`testdata/surfacematrix/`のsynthetic matrixと`cmd/gom/surface_test.go`を追加し、help / usage testも更新して実行した。`gom surface`未実装のため次のとおりredだった。

```text
--- FAIL: TestSurfaceMatrixInventory (0.00s)
    surface_test.go:59: gom surface exit 2 stderr "gom: unknown command \"surface\"\n\nUsage: gom <command> [args]\n..." stdout ""
--- FAIL: TestSubcommandHelpExplainsPositionalArgs/surface (0.00s)
    main_test.go:80: gom surface -h: exit 2 stderr "gom: unknown command \"surface\"\n..." stdout ""
--- FAIL: TestUsageListsAllSubcommands (0.00s)
    main_test.go:56: usage missing "surface":
```

matrix fixture自身は実装前に`go run ./cmd/gom check testdata/surfacematrix/matrix.gom`でexit 0を確認し、inventory未実装だけがred原因であることを分けた。

## 採用した実装

`internal/surface`を追加し、production compile resultのCore declaration、codegenの`EmitNames` ledger、`.gomi` visibility factをjoinする。`.gomi`のpublic / abstract / role-method factは`iface`のparser / scannerから取り、generated Go sourceはlane Aでは再解析しない。

CLIは`gom surface [flags] [FILE|DIR]`。file入力は`.gomi` conformanceと同じpackage unitへ展開し、stdoutをinventory JSONだけに使い、診断はstderrへ出す。compile error時はstdoutへpartial JSONを出さない。file pathはcwdや入力spellingへ依存しないよう直接package fileのbasenameへ正規化する。

inventoryの主な分類:

- `type`: visibility（`public-transparent` / `public-abstract` / `public-alias` / `hidden`）、representation、collision suffixを反映したgenerated Go型名
- `variant` / `variant_payload`: sum ownerとvariant struct、payload fieldのphysical spelling
- `record_field`: multi-field recordは`access=field`、1-field recordは`access=defined-type-conversion`
- `member`: generated shapeが`function` / `variable`のpackage-level member。`@extern`は`origin=extern-backing`
- `method_impl`: generated package-level function名とreceiver method名、receiver type visibility、`.gomi` function visibility、method contract（`positive` / `role-method` / `absent`）
- `generated_internal`: sum sealing method、show registration helper、equality/display helper、top-level pattern temporaryなどのnoiseをpublic contract rowと分ける

wave114 lane Cの`gom info Go` row outputは統合しない。あれはcompiler intrinsic catalogの人間向けinspectionで、特定packageがemitしたgenerated Go surfaceではないため、`gom.surface.v1`とは別物とした。

## fixture / CLI verification

実施:

```text
go test ./cmd/gom -run 'TestSurfaceMatrixInventory|TestSurfaceRejectsMultiplePackageDirs|TestSurfaceCompileErrorKeepsStdoutEmpty|TestSubcommandHelpExplainsPositionalArgs|TestUsageListsAllSubcommands' -count=1
```

結果: pass。

synthetic matrixで固定した内容:

- schemaは`gom.surface.v1`、package名は`surface`、fileは`matrix.gom`へ正規化される
- `Public` / `Box` / `Shape`は`public-transparent`、`Abstract`は`public-abstract`、`Alias`は`public-alias`、`Hidden` / `HiddenSum`は`hidden`
- `Box`は`one-field-defined-type`で、field `value`は`access=defined-type-conversion`
- `describe`は`gomi.function=positive` / `method_contract=positive`、physical methodはexported `Describe`
- `render`はrole-method directiveにより`gomi.function=hidden` / `method_contract=role-method`
- `helper`は`.gomi`非公開で`method_contract=absent`だが、physical receiver method `Helper`自体はexported
- hidden receiver上の`serve`はlowercase physical method `serve`を持ち、receiverはunexported `hidden`
- `@extern fn backing`は`origin=extern-backing`でphysical backing名`Backing`を示す
- sum sealing methodとshow registration helperは`generated_internal`へ分類される
- 同一入力の2回実行はbyte-identical
- compile error時はstdoutが空で、診断はstderrに出る
- 複数positional入力は使用エラーになる

manual smokeではmatrixを`gom build`し、inventoryのsimple generated名が生成Go sourceへ出ることを確認した。37 rowのうち`extern-backing`を除くsimple名の欠落は0件だった。また2 file packageでは`files`が`["a.gom","b.gom"]`へ正規化され、siblingのmethod / memberが1つのinventoryへ入ることを確認した。hidden type名とhidden member名が衝突するfixtureでは、inventoryがcollision ledgerのsuffix済み名（例: `x1`）を返すことを確認した。`stdlib/list/list.gom`でもexit 0でinventoryを生成できた。

## repo verification

実施:

```text
git diff --check
gofmt -l .
go vet ./...
go test ./...
go generate ./internal/tool/decisionsdoc
```

結果: `git diff --check`はpass、`gofmt -l .`の出力は空、`go vet ./...`はpass、`go test ./...`は全package pass。`go generate ./internal/tool/decisionsdoc`もpassし、generated差分はindex entryだけである。

## 残る制限・scope外

- lane Aはcompiler-owned inventoryだけで、generated Go再解析との突合はlane Bである
- handwritten additive symbolはまだrowに現れない。lane Bで`origin=handwritten`として最小検出する
- API diff gate、impact analysis、visibility規範変更はscope外
- inventoryは`.gomi` conformanceが通るpackageを対象にする。library packageで`<pkg>.gomi`が欠けている場合は通常のinterface diagnosticが先に出る
- `gom.surface.v1`はmachine-readable tooling入力だが、breaking schema変更時は`gom.surface.v2`へ進める
