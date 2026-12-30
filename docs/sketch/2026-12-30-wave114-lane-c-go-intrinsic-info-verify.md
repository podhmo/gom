# wave114 lane C検証 — Go intrinsic inspection narrow implementation

- 日付: 2026-12-30
- lane: [wave114 prompts](2026-12-30-wave114-prompts.md) C
- decision: [`gom info`のGo intrinsic inspectionをrow schemaで狭く公開する](../decisions/2026-12-30-go-intrinsic-info-inspection.md)

## lane問いと範囲

lane Cの問いは、`gom info Go` / `gom info Go.Func1` / `gom info Go.func1` / `gom info Go.fn1`がfile lookupへ落ちて`stat ... no such file or directory`になる発見不能を、広いinspection surface再設計なしにどう解消するかである。

結論は、compiler-ownedな`Go` namespace indexと`Go.FuncN` / `Go.funcN` / `Go.fnN`（N=0..3）だけを、`row <kind> <name> - <summary>`のread-only synthetic inspectionとして表示するである。structured inventory統合、JSON schema、`gom inspect`拡張、compiler intrinsic全般catalogはscope外である。

## red-first reproduction

実装前に`internal/stdlib`と`cmd/gom`のtestを追加して実行した。結果は次のとおりredだった。

```text
--- FAIL: TestRenderGoIntrinsicInspection (0.00s)
    inspect_test.go:48: Go namespace inspection missing
--- FAIL: TestCompilerRegisteredModuleNames (0.00s)
    inspect_test.go:100: registered module names missing Go: [Array Chan Go.Map Go.Slice List Option Panic Ptr Ref Result Scope Task View]
    inspect_test.go:100: registered module names missing Go.Func1: [Array Chan Go.Map Go.Slice List Option Panic Ptr Ref Result Scope Task View]
    inspect_test.go:100: registered module names missing Go.func1: [Array Chan Go.Map Go.Slice List Option Panic Ptr Ref Result Scope Task View]
    inspect_test.go:100: registered module names missing Go.fn1: [Array Chan Go.Map Go.Slice List Option Panic Ptr Ref Result Scope Task View]
```

CLI側も同じくredだった。

```text
gom info Go: exit 2; stderr="gom info: stat Go: no such file or directory\n" stdout=""
```

## 採用した実装

`internal/stdlib`のcompiler-registered inspectionへ、`Go`とarity 0..3の`Go.FuncN` / `Go.funcN` / `Go.fnN`を追加した。これらはhand-written backing functionを持たないため、既存の`fn` signature renderingへ混ぜず、kind / name / summaryを持つcompiler inventory rowとしてrenderする。

- `gom info Go`: namespace index。`Any` / `Int` / `Slice` / `Map`、`conv` / `nil` / `try_as`、`FuncN`と両方向adapterを列挙する
- `gom info Go.FuncN`: raw Go-view type argument数、結果0..8、直接適用不可、関連adapterを表示する
- `gom info Go.funcN` / `gom info Go.fnN`: direction、arity、input/output、直接適用形式を表示する
- `Go.Map` / `Go.Slice`は従来どおりbacking function付きoperation inspectionを使い、indexからそこへリンクする

compilerの型検査、adapter semantics、generated Go outputは変更していない。変更は`gom info`のinspection surfaceとそのdocsだけである。

## fixture / CLI verification

実施:

```text
go test ./internal/stdlib -run 'TestRenderGoIntrinsicInspection|TestRenderGoIntrinsicInspectionAllArities|TestCompilerRegisteredModuleNames' -count=1
go test ./cmd/gom -run 'TestInfoGoIntrinsicInspection|TestInfoCompilerRegisteredInspection' -count=1
```

結果: すべてpass。

固定した内容:

- `gom info Go`がexit 0でnamespace indexを返し、`summary.ok=true`になる
- indexは`Go.Func1` / `Go.func1` / `Go.fn1`のdetail commandと、`conv` / `nil` / `try_as`を発見できる
- `gom info Go.Func1`は1個のparameter type argumentと0..8個のresult type argumentを表示する
- `gom info Go.func1`はgom-to-go方向と`Go.Func1` outputを表示する
- `gom info Go.fn1`はgo-to-gom方向とcurried Gom function outputを表示する
- arity 0..3の12個のtype / adapter名すべてがrenderできる
- 既存の`gom info Go.Map`のbacking function renderingは変わらない

manual smokeでも`gom info Go`と`gom info Go.fn2`がread-only outputと`ok:true` summaryを返すことを確認した。

## repo verification

実施:

```text
git diff --check
gofmt -l .
go vet ./...
go test ./... -count=1
go generate ./internal/tool/decisionsdoc
```

結果: `git diff --check`はpass、`gofmt -l .`の出力は空、`go vet ./...`はpass、`go test ./... -count=1`は全package pass。`go generate ./internal/tool/decisionsdoc`もpassし、generated差分はindex entryだけである。

## 残る制限・scope外

- `Go.Any` / `Go.Int`の個別detailはない。indexで存在は分かるが、今回のdetail対象は`FuncN`とadapterだけである
- `row` textは人間向けの最小schemaであり、machine-readable JSON schemaやstable external APIではない
- structured Go surface inventory、generated Go reparse oracle、`gom inspect`の拡張、compiler intrinsic全般catalogは後続laneのscopeである
- inspection outputはvalidな`.gomi` seedではなく、`-o FILE`も従来どおり拒否される
