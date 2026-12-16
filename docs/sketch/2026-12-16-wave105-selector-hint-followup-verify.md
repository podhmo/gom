# wave105 follow-up verification — selector paren hint inference

- 日付: 2026-12-16
- 対象: wave105 lane Aのapplication-selector括弧hintについて、deferred member resolution後の型で判定する修正
- 由来: wave105重複series（closed PR #710側）のreview regressionとmerged版の差分監査

## 背景と採用範囲

重複seriesのlane Aには、merged版にないdeferred member / standing metaのregression testがあった。一方で重複seriesはmerged版が採用したexact shape条件の一部を持たない。

- 採用する: selector引数がdeferred memberのとき、use siteへ先へ束縛されたstanding metaではなく、member resolutionで得た実signatureで0引数function判定する
- 採用する: conformanceで挿入されたAscribe wrapperをhint判定では剥がし、surface上のselector自身の型を見る
- 採用しない: `take_any e.Error ()`のようにcallee residual result typeがselector function typeをproperに含まない形へのnote。merged版のdecision/specではresidual containmentがexact shape条件であり、重複側の広い挙動とは意図が違う
- 採用しない: negative literal側の実装差し替え。重複側はmerged版が追加したoperator whitespace制約を持たず、`f x - 1`との区別が弱い

## red-first

`testdata/spec/E0401_application_selector_deferred_paren_hint.gom`を追加し、期待noteだけを先に足した状態で次の失敗を確認した。

```text
E0401_application_selector_deferred_paren_hint:
diagnostics[1].notes[0]: expected note not found: "the () after a selector argument belongs to the outer application; wrap the selector call in parentheses, for example f (x.M ())" (actual notes: null)
```

## fixture / output evidence

- `testdata/spec/E0401_application_selector_deferred_paren_hint.gom`
  - positive: `Result.map_err (fn e -> Err e.Error ()) r`では、`e`のreceiver typeがouter application経由で後からpinされる。member resolution後も`e.Error`は0引数functionなので、unit extraのE0401へ括弧noteが付く
- `testdata/spec/E0401_application_selector_inferred_wrong_zero_no_hint.gom`
  - negative control: `w.CallF`の実signatureは`Float -> Float`なのに、outer `Result.map_err`によるdeferred resolutionを待つ間、`~y: time.Now`がstanding metaを0引数functionへpinする。member-resolution mismatchとover-application mismatchのどちらにも括弧noteを付けない
  - このfixtureは両diagnosticへ明示的な`notes: []`を持つ。実装を一時的にstanding meta判定へ戻すmutationではover-application mismatchへ誤ったnoteが出て`expected no notes`で失敗することを確認した
- 既存fixture `testdata/spec/E0401_application_selector_paren_hint.gom`
  - `Err e.Error ()`、record spread越しのpositive、labeled/residual-containment negative controlは従来どおり

## 検証

```sh
go test ./internal/build -run 'TestSpec/E0401_application_selector' -count=1
go test ./internal/build -count=1
```

repo全体では次をすべて通した。

```sh
gofmt -l .   # 出力なし
go vet ./...
sh scripts/check-sumtype.sh
go test ./... -count=1
```

## 同期した文書

- design: application-selector hintをinference後に再判定し、deferred memberの実signatureを使う実装方針へ更新
- decision `2026-12-16-application-selector-negative-literal-paren-hints.md`: 実装方針節を同じ内容へ更新。specの利用者向けexact shape条件は変更なし

## 残件・scope外

- residual result type containmentを外して`take_any e.Error ()`系へnoteを広げるかは今回扱わない。現行decisionでは意図的な絞り込み
- note文面をcallee/selector名入りへ変えるかは今回扱わない。現行noteはconditionalなgeneric exampleで、error codeやmachine-readable dataも増やさない
- negative literal側の挙動は変更なし
