# wave117 lane A検証 — deferred member applicationの`Go.funcN` seed

- 日付: 2027-01-01
- lane: [wave117 prompts](2026-12-31-wave117-prompts.md) A
- TODO: `GOFUNC-DEFERRED-SEED-1`
- decision: [deferred member applicationの`Go.funcN` conversionをreplay時に検査する](../decisions/2027-01-01-deferred-gofunc-seed.md)

## red-first reproduction

Go fixtureに`Runner` / `NewRunner` / `Do(f func(int64))`を足し、receiver型がlambda適用で後から決まる形を先に追加した。

```gom
fn via_higher_order () -> Unit = {
  let later = fn x -> x.Do (Go.func1 (fn n -> ignore (n + 1)))
  later (goiface.NewRunner ())
}
```

実装前のHEAD worktreeへ同じfixtureだけをコピーして実行した結果、期待する通りredだった。

```text
E0510: `Go.func1` cannot convert the parameter type ?1: its type is not determined yet — add an annotation
E0407: type annotation required: the lambda parameter's type could not be determined
```

これはauditの`runner.New ().Do (...)` direct形ではなく、`fn x -> x.Do (...)`を後から`NewRunner`へ適用するdeferred形である。直接形は従来通り通る。

## 採用した修正

`Go.funcN` conversion検査自体をreplayまで遅らせる方針を採った。

- provisional passでは、exactly one unlabeled inline lambdaを取る直接の`Go.funcN` conversionをplaceholderへ置き換える
- surface syntaxとlexical context（boundary、go depth、test mode、rigid-variable scope）を`pendingApply`へ保存する
- member resolve後の`replayGoApply` / `replayGomApply`で、settled parameter typeを期待型として元のconversionを`checkExpr`し直す
- Go引数タプル要素にあるconversionも同じ経路へ乗せる
- placeholderはquiet metaだけを持つので、member failureやdead branchへ余計なE0407を足さない

retroactiveにtyped lambdaへ型をunifyする方法は採らなかった。wave112のseed修正が必要とした「conversion validation前にbodyを型付ける」効果を再現できないためである。

## fixture

- `ok_go_func_deferred_seed.gom`
  - `x.Do (Go.func1 (fn n -> ignore (n + 1)))`がannotationなしで通る
  - `x.DoBoth (1, Go.func1 ...)`でsurface argument tuple要素のcallbackも通る
- `E0401_go_func_deferred_seed_mismatch.gom`
  - `(n: String)` annotationがsettled signature `func(int64)`と合わない場合、direct形と同じE0401へ戻る

実施:

```text
go test ./internal/build -run 'TestSpec/(ok_go_func_deferred_seed|E0401_go_func_deferred_seed_mismatch)' -count=1
```

結果: pass。

## regression / lint verification

```text
go test ./... -count=1
gofmt -l .
go vet ./...
```

結果: すべてpass / 出力なし。

race detector付きの関連確認:

```text
go test -race ./internal/check ./internal/build -run 'TestSpec/(ok_go_func_deferred_seed|E0401_go_func_deferred_seed_mismatch)|TestDeferred' -count=1
```

結果: pass。

## review follow-up — test helper context復元

Devin Reviewで、deferred `Go.funcN` conversionのreplayが`inTest`だけを復元し`inTestHelper`を落とすため、`@test fn`内ではdirect callなら通る`assert` / `assert_eq`がE0803になることが指摘された。同じcapture patternを使うdeferred field assignment RHS（`assignTarget`）にも同じ穴があった。

red-firstとして次の2 caseをfixtureへ追加し、両方ともE0803で失敗することを確認した。

- `ok_go_func_deferred_seed.gom`: `x.Do (Go.func1 (fn n -> assert_eq n n))`を`@test fn`内のdeferred member applicationで呼ぶ
- `ok_ptr_meta_defer_rhs.gom`: deferred field assignment RHSの`Go.func1` inline lambda内で`assert_eq`を使う

修正では`deferredGoFuncArg`と`assignTarget`の両方へ`inTestHelper`をcapture / restoreするbitを追加した。修正後、対象2 fixtureとfull verificationはpassする。

## 残る制限・scope外

- `Go.funcN`の逆方向propagation、callback result propagation、general constraint inferenceは入れていない
- 通常lambdaのinference規則は変えていない。seedは`Go.funcN`境界専用である
- surface argument tupleの直接要素より深いnested conversionへ期待型を配る一般化は入れていない
- conversion mismatchの診断順はmember resolution後のreplayへ移る。diagnostic内容自体はdirect形と同じである
