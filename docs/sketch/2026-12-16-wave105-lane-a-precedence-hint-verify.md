# wave105 lane A verification — application precedence / negative literal diagnostic hint

- 日付: 2026-12-16
- lane: [wave105 prompts](2026-12-16-wave105-prompts.md) A
- 対象: `Err e.Error ()`と`assert_eq ... -1`のexact parse/type shapeに限定した括弧hint（DIAG-APP-NEG-HINT-1）

## red-first

`testdata/spec/E0401_application_selector_paren_hint.expected.json`と`testdata/spec/E0801_negative_literal_paren_hint.expected.json`を先に追加し、実装前は意図どおりnote不足で失敗した。

```text
E0401_application_selector_paren_hint:
diagnostics[1].notes[0]: expected note not found: "the () after a selector argument belongs to the outer application; wrap the selector call in parentheses, for example f (x.M ())" (actual notes: null)

E0801_negative_literal_paren_hint:
diagnostics[0].notes[0]: expected note not found: "a negative literal cannot start an application argument; wrap it in parentheses, for example f x (-1)" (actual notes: null)
diagnostics[1].notes[0]: expected note not found: "a negative literal cannot start an application argument; wrap it in parentheses, for example f x (-1)" (actual notes: null)
```

実装後は同じfixtureが通る。

## 決定した出力形

[decision](../decisions/2026-12-16-application-selector-negative-literal-paren-hints.md)のとおり。

- application-selector shapeでは、over-applied unit literal `()`、直前の0引数function typeを持つselector、callee residual result typeへのfunction type含有の3条件がそろうときだけE0401へ`f (x.M ())`を示すnoteを付ける
- negative literal shapeでは、`f x -1`の空白位置まで限定したbinary minusで、左辺typeがfunction typeへ解決してnumeric constraintに失敗するときだけE0401へ`f x (-1)`を示すnoteを付ける
- test bodyではsyntax shapeとtyped body shapeが両方合うときだけ、先に出るE0801へも同じnoteを付ける
- general precedence redesign、自動fixer、新しいerror code、E0401 provenance全体の再設計には入らない

## fixture / output evidence

- `testdata/spec/E0401_application_selector_paren_hint.gom`
  - positive: `Err e.Error ()`でE0401にselector call括弧noteが付く
  - valid control: `Err (e.Error ())`は通る
  - negative control: `drop e.Error ()`は同じくover-application errorになるが、callee resultがselector function typeを含まないためnoteなしのE0401になる
  - positive: `wrap ~..(Opts { seed = 1, extra = 2 }) e.Error ()`ではrecord spread展開でtyped argument数が変わってもsurface source orderのselector/unit shapeへnoteが付く
  - negative control: `wrap_labeled ~value: e.Error ()`では直前引数がlabeledなのでnoteなしのE0401になる
- `testdata/spec/E0801_negative_literal_paren_hint.gom`
  - positive: `assert_eq (const_neg ()) -1`でE0801/E0401の両方にnegative literal括弧noteが付く
  - valid control: `assert_eq (const_neg ()) (-1)`は通る
  - negative control: `const_neg () -1`はapplication結果が数値でsubtraction自体は成立し、E0801だけになる。noteは付かない
  - negative control: `assert_eq (const_neg ()) - 1`はminusのあとに空白があるordinary subtraction spellingで、E0801/E0401にnoteは付かない
  - negative control: `assert_eq (const_neg ())- 1`はminusの前に空白がないordinary subtraction spellingで、E0801/E0401にnoteは付かない
- CLI text outputを`go run ./cmd/gom check --format text`で確認し、両noteがsnippetのあとに`= note:`として出ることを確認した

## 検証

```sh
go test ./internal/build -run 'TestSpec/(E0401_application_selector_paren_hint|E0801_negative_literal_paren_hint)' -count=1
go test ./internal/build -count=1
go generate ./internal/diag
go generate ./internal/tool/decisionsdoc
```

repo全体では次をすべて通した。

```sh
gofmt -l .   # 出力なし
go vet ./...
sh scripts/check-sumtype.sh
go test ./... -count=1
```

## 同期した文書

- spec §12: 2つのexact shape、E0801へのnote伝播、fix/error codeを増やさない境界を明記
- design: transient diagnostic-note context、surface/typed argumentのspan対応、negative literalのoperator spanとmeta constraint recordを明記
- `gom explain E0401` / `gom explain E0801`（`internal/diag/codes.go`）と生成物`docs/error-codes.md`を同期
- `skills/gom-agent-guide/references/diagnostics.md`: 利用者向けのnote条件と修正例を追加
- decision追加: application-selectorとnegative literalの括弧hintを診断へ出す

## 残件・scope外

- general precedence redesign、parserのapplication規則変更、自動fixer、E0401 provenance全体の再設計は入れない
- noteはhintであり型判断を変えない。method値を渡す合法形やover-applicationが成立する形では診断自体が出ない
- negative literal shapeはnoise抑制のため空白位置まで限定する。`f x  -1`のような複数空白、`f x- 1` / `f x - 1`のようなsubtraction spellingへの包括的な復旧は対象外
