# wave105 lane A verification — application precedence / negative literal diagnostic hints

- 日付: 2026-12-16
- lane: [wave105 prompts](2026-12-16-wave105-prompts.md) A
- 対象: `Err e.Error ()`と`assert_eq x -1`で、必要な括弧へ辿りにくい初回つまずき（DIAG-APP-NEG-HINT-1）

## red-first

実装前に4件のspec fixtureを用意し、application-selector側とnegative literal側のE0401へtargeted noteを要求する形へした。実装前は意図どおり次の不足で失敗した。

```text
E0401_application_selector_zero_arg_hint:
diagnostics[1].notes[0]: expected note not found: "`e.Error` is a zero-argument function value here, ..."

E0801_assert_eq_negative_literal_hint:
diagnostics[1].notes[0]: expected note not found: "`assert_eq x -1` parses as binary subtraction ..."
```

実装後は同じfixtureが通る。

## 決定した境界

[decision](../decisions/2026-12-16-parse-shape-diagnostic-hints.md)のとおり。

- 構文規則・型規則・優先順位は変えない
- zero-argument function valueのselector `x.M`がapplicationの第1引数で、直後の`()`がextra argumentになり、その位置でE0401が出たときだけ、`f (x.M ())`またはselector argument自体の`(x.M ())`形を示すconditional noteを付ける。型判定はinference確定後に行い、compilerが挿入したconversion wrapperはこのshape判定では剥がす。deferred memberについてはuse siteへpinされたstanding metaではなく、member resolutionが実際に解決した型で判定する
- builtin `assert_eq`のpartial applicationを左辺、positive numeric literalを右辺とする減算で、左辺の最終的な型がfunctionのときだけ、`(-1)`を示すconditional noteを付ける
- 自動fixer、general precedence redesign、E0401 provenance全体の再設計、他shapeへの一般化は入れない

## fixture / output evidence

- `testdata/spec/E0401_application_selector_zero_arg_hint.gom`: `Err e.Error ()`のE0401へ、`()`が別のapplication argumentであることと`Err (e.Error ())`を示すnoteを固定
- `testdata/spec/E0401_application_selector_zero_arg_any_hint.gom`: 第1引数が`Go.Any`へimplicit conversionされても、conversion wrapperの内側にあるzero-argument function valueを見てnoteを付けることを固定
- `testdata/spec/E0401_application_selector_zero_arg_deferred_hint.gom`: receiver typeがouter callで後から確定するdeferred member selectionでも、inference確定後にnoteを付けることを固定
- `testdata/spec/E0401_application_selector_zero_arg_label_hint.gom`: 後続のlabeled argumentがあるときは、それを落とすcomplete replacement例を出さず、selector argumentだけをparenthesizeするnoteを固定
- `testdata/spec/E0401_application_selector_inferred_wrong_zero_no_hint.gom`: deferred memberのstanding metaが別引数からzero-argument function typeへpinされても、実際のmember typeが引数を取るときはnoteを付けないことを`notes: []`で固定
- `testdata/spec/E0401_overapply_no_selector_hint_negative.gom`: selector + zero-arg function valueではない普通のover-application mismatchではnoteがないことを`notes: []`で固定
- `testdata/spec/E0801_assert_eq_negative_literal_hint.gom`: `assert_eq (const_neg ()) -1`のE0401へ、binary subtraction parseと`(-1)`を示すnoteを固定
- `testdata/spec/E0401_assert_eq_mismatch_no_negative_hint.gom`: 普通の`assert_eq 1 "x"` mismatchではnoteがないことを`notes: []`で固定
- `go run ./cmd/gom check -format text`で両fixtureを確認し、noteがE0401のsnippet直下に出ることを確認した

## 検証

```sh
go test ./internal/build -run 'TestSpec/(E0401_application_selector_zero_arg_hint|E0401_overapply_no_selector_hint_negative|E0801_assert_eq_negative_literal_hint|E0401_assert_eq_mismatch_no_negative_hint|E0401_application_selector_zero_arg_any_hint|E0401_application_selector_zero_arg_deferred_hint|E0401_application_selector_zero_arg_label_hint|E0401_application_selector_inferred_wrong_zero_no_hint)$' -count=1
go test ./internal/build -run TestSpec -count=1
go test ./internal/check ./internal/diag ./internal/build -count=1
go generate ./internal/diag
go generate ./internal/tool/decisionsdoc
gofmt -l .
go vet ./...
sh scripts/check-sumtype.sh
go test ./... -count=1
```

一度目のsumtype検査では`simpleCalleeText`のtype switchがsealed `syntax.Expr`のnon-exhaustive caseとして検出された。型断言へ書き換えて解消した。reviewでは`Go.Any`へのimplicit conversionやdeferred member selectionでnoteが付かないこと、後続labeled argumentを落とす修正例になることが指摘され、shape判定をinference確定後へ移し、複数引数ではselector argumentだけを示す文言へ分けた。さらにdeferred memberのstanding metaが別引数の型でpinされた誤例が指摘され、判定はmember resolutionが解決した実型を見るようにした。最終状態では`gofmt`は空、`go vet`、`check-sumtype`、`go test ./... -count=1`はすべてpass。`check-sumtype`の`missing cases for Shape_Rect`は意図したcanaryで、直後のdetection confirmedが成功条件である。

## 同期した文書

- spec §12: E0401へ付く2つのexact parse-shape noteと、優先順位規則を変えないことを明記
- `gom explain E0401`（`internal/diag/codes.go`）と生成物`docs/error-codes.md`を同期
- decision追加: application precedence / negative literalのexact shapeに診断noteを付ける
- guide `gom-agent-guide`は既に負数引数の括弧とselector precedenceを説明しているため、このlaneでは本文を変えていない

## 残件・scope外

- `Err`以外のconstructorや多引数関数でも同じsurface shapeは出るが、今回のnote条件は第1引数がselectorで直後のunitがextra argumentになる形に限る。より広いapplication precedence支援は行わない
- noteはE0401側に付く。application-selector側で先に出るE0407、negative literal側で先に出るE0801のmain messageは変えていない
- `assert_eq`以外の関数での`f x -1`、alias経由の`assert_eq`、複雑なreceiver expressionの具体例表示は対象外
- 後続argumentをソース文字列として再構成したcomplete replacement例は出さない。`f (x.M ())`の形を示せるのはselector + unitの2引数だけで、追加argumentがある場合は`(x.M ())`へ括ることだけを示す
