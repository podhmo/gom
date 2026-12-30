# wave115 lane B検証 — generated Go reparse integration oracle

- 日付: 2026-12-30
- lane: [wave115 prompts](2026-12-30-wave115-prompts.md) B
- decision: [generated Go reparseを`gom surface -check-generated`のintegration oracleにする](../decisions/2026-12-30-go-surface-reparse-oracle.md)

## lane問いと範囲

lane Bの問いは、lane Aのcompiler-owned inventoryが実際のgenerated Go物理surfaceと一致するかを、inventoryの単なる再出力にならない形でどう検証するかである。あわせて、generated fileへ混ざるhandwritten additive symbolを完全な型情報joinなしに最小検出する。

結論は、`gom surface -check-generated`をopt-in oracleとし、codegenのin-memory outputを`go/parser`で再解析してinventoryと突合するである。結果は`gom.surface.v1`のadditive field `oracle`へ入れ、handwritten exported package-level symbolだけを`origin=handwritten`のmember rowとして追加する。handwritten method、unexported symbol、build tag評価、型情報join、public API compatibility判定、impact analysisはscope外である。

## red-first reproduction

実装前に`internal/surface/oracle_test.go`、`cmd/gom`の`-check-generated` test、handwritten additive fixtureを追加して実行した。内部API未実装のためcompile red、CLI側はunknown flagでredだった。

```text
# github.com/podhmo/gom/internal/surface [github.com/podhmo/gom/internal/surface.test]
internal/surface/oracle_test.go:10:13: undefined: GeneratedUnit
internal/surface/oracle_test.go:17:14: undefined: CheckGenerated
internal/surface/oracle_test.go:57:28: undefined: OracleFinding
FAIL    github.com/podhmo/gom/internal/surface [build failed]
```

```text
--- FAIL: TestSurfaceCheckGeneratedOracle (0.00s)
    surface_test.go:192: gom surface -check-generated exit 2 stderr "flag provided but not defined: -check-generated\n..." stdout ""
```

## 採用した実装

`internal/surface/oracle.go`を追加し、lane Aのinventoryとfresh generated Go sourceを突合する。disk上のstale generated fileは読まず、`build.Result.Output.Source`をparseする。比較対象はtype / package-level function / package-level variable / receiver method / struct fieldである。

`oracle` objectは次を持つ。

- `status`: `match`または`mismatch`
- `missing`: inventoryにあるがgenerated Goにない物理surface
- `unexpected`: generated Goにあるがinventoryにない物理surface

sum sealing methodはvariant structごとの物理methodなので、owner typeのlogical inventory rowから全variant structのmethod existenceへ展開して検査する。`@extern` backingはgenerated outputが宣言を持たない契約名なのでmissing扱いしない。mismatch時もJSONをstdoutへ出し、その後stderrへ件数を出してexit 1を返す。

handwritten additiveはpackage directory直下のproduction `.go`だけを見る。入力`.gom`に対応するgenerated `.go`、generated markerを持つfile、`_test.go`は除外し、inventoryが既に主張する名前（`@extern` backingを含む）は重複計上しない。exported package-level type / function / variable / constantだけを`origin=handwritten`で追加し、Gom declarationがないrowでは`gom` fieldを省略する。

## fixture / CLI verification

実施:

```text
go test ./internal/surface -count=1
go test ./cmd/gom -run 'TestSurface|TestSubcommandHelpExplainsPositionalArgs|TestUsageListsAllSubcommands' -count=1
```

結果: pass。

固定した内容:

- 人工physical surfaceでmissing function `PublicFn`とunexpected function `Extra`を検出し、`status=mismatch`になる
- type / record field / package-level functionがそろう入力では`status=match`になる
- handwritten exported package-level `Shim` / `ShimType` / `ShimConst` / `ShimVar`が`origin=handwritten`で出る
- unexported additive、handwritten method、`_test.go`、generated marker file、generated input対応fileはadditiveへ出ない
- `@extern` backing `Backing`はhandwritten additiveへ重複計上されない
- synthetic matrixで`gom surface -check-generated`が`status=match`、`missing=[]`、`unexpected=[]`になる
- 同一入力の2回実行はbyte-identical

manual smokeでは次も`status=match`を確認した。

- `stdlib/list/list.gom`
- `stdlib/option/option.gom`
- `stdlib/result/result.gom`
- `stdlib/cmp/cmp.gom`
- `examples/rgrep/main.gom`
- `examples/gist-cli/main.gom`
- `examples/module-layout/textkit/textkit.gom`

module-layoutのhandwritten `normalize`は`@extern` backingなのでadditiveへ出ないことも確認した。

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

- handwritten additiveの検出はexported package-level symbolだけである。handwritten methodとunexported symbolは対象外
- build tag評価とGo type checkerによる型情報joinはしない。build constraintで現行buildへ入らないfileも構文的には走査対象になりうる
- public API compatibility判定、reverse-reference / impact analysis、API diff gateはscope外
- oracleはcompiler outputのphysical surfaceを検査するが、Go compilerそのものの型チェックやlink結果の検証ではない
- `origin=handwritten` rowはminimal detectionで、owner typeやsignatureのcanonical joinは持たない
