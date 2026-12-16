# wave102 lane F1 verification — `@test` helper内assertion

- 日付: 2026-12-16
- lane: [wave102 prompts](2026-12-16-wave102-prompts.md) F1
- 対象: `@test` helper内の`assert` / `assert_eq`（TEST-HELPER-ASSERT-1、[gom#671](https://github.com/podhmo/gom/issues/671)）

## red-first

`testdata/spec/ok_test_helper_assert.gom` を先に追加し、issue #671の`Result` helperに加えて、nested helper、複数assertion、table-driven loop、partial application、function valueを入れた。実装前は期待する0件に対して3件のE0803が出た。

```text
`assert_eq` may only be used inside a test block  (ok_test_helper_assert.gom:5)
`assert` may only be used inside a test block     (ok_test_helper_assert.gom:6)
`assert_eq` may only be used inside a test block  (ok_test_helper_assert.gom:15)
```

goldenを仮生成すると、helper本体のassertionはundefinedな`t`を参照し、generated Goがコンパイルできないことも確認した。

## scope decision

[decision](../decisions/2026-12-16-test-helper-assertions.md) のとおり。

- `@test fn`と`_test.gom`のtest-only function内で`assert` / `assert_eq`を許す
- helperがassertionを直接参照するか、contextを必要とするhelperを参照するかをtyped ASTの参照グラフからfixed pointで求める
- contextを必要とするhelperはimplementation-onlyな`gomTestT *testing.T`をgenerated Goの先頭parameterとして受け取る。Gomの型・Coreの関数型・`.gomi`には現さない
- saturated direct callは現在のcontextを先頭へ挿入し、function value/partial applicationはcanonical closureがlexicalにcontextをcaptureする
- failure primary positionはhelper内assertion位置のままにし、runtimeがstack frameからcaller chainを`called from:`へ添える
- `snapshot`はtest名をnamespaceに使うためtest block専用のまま。top-level `@test let` initializerがcontext-needing helperをcaptureするのはE0804

## 実装

- checkerはtest-only `fn`本体では`assert` / `assert_eq`を許し、`snapshot`は引き続き拒否する
- `analyzeTestContexts`がassertion参照とtest-only helper参照を辿り、`resolve.Symbol.TestContext`をtransitiveに設定する
- codegenは`TestContext`なhelperへhidden parameterを足し、direct callへ現在のcontextを挿入する。`gomTestT`はuser binderとの衝突を避けてdeclaration indexing時に予約する
- lowerはcontext-needing helperのarity 1参照でもbare `core.FuncRef`を返さず、canonical closureへadaptする。これでfunction valueの型は変えずにhidden contextをcaptureできる
- `rt.Assert` / `testutil.AssertEq`は`struct{}`を返すようにし、Gomの`Unit`型を持つassertion expressionがhelper関数tailに来てもvalidなgenerated Goになるようにした
- `rt.AppendAssertionCallers`は`rt`/`testutil`/`testing`/`runtime`以外のframeを辿り、helper内assertion自身を除いたcaller位置を`.gom` pathへ正規化して返す

## fixture / generated evidence

- `ok_test_helper_assert`: direct call、nested helper、複数assertion、partial application、bare function value、table-driven loop、`Result` helper、hidden parameter名との衝突、generic helper、lambda-let helper、assertion builtin自体のfunction valueを通る
- `ok_test_helper_assert_file`: `_test.gom`内の注釈なしtest-only helperと別fileのtest block間でcontextを渡す
- `test_helper_assert` goldenは次を固定する
  - `func checkCase(gomTestT *testing.T, input, want int64)`
  - test blockからの`checkCase(t, 1, 1)`
  - nested helperからの`checkCase(gomTestT, input, input)`
  - partial application closure内の`checkCase(t, 6, tmp3)`
  - user parameter `gom_test_t`の`gomTestT1`へのrename
  - generic helperの`func checkId[A any](gomTestT *testing.T, x A) A`
  - lambda-let helperと`assert`を値として返すhelperのcontext capture closure
- `test_helper_assert_file` goldenは、helper定義fileとtest block fileが分かれても同じhidden parameter calling conventionになることを固定する
- `E0803_snapshot_test_helper`: helper内`snapshot`は従来どおり拒否
- `ok_test_helper_assert_lambda_let`: `@test let f = fn ...` も通常のlambda-let規則でfunction declarationになるためassertion helperとして通る
- `E0804_test_fixture_capture`: top-level `@test let`がcontext-needing helperをcaptureするとE0804
- `TestTestHelperAssertionPassingShapes`: 実際に`gom test`を実行し、上記positive shapesがpassすることを確認
- `TestTestHelperAssertionCallerChain`: nested helper内の`assert_eq`失敗が`m.gom:5`をprimary positionに持ち、`m.gom:10`と`m.gom:13`を`called from:`へ出すこと、`assert`失敗もhelper行とcaller行を出すことを確認

## 検証

```sh
go test ./internal/build -run 'TestSpec/ok_test_helper_assert' -count=1
go test ./internal/build -run 'TestGolden/test_helper_assert' -count=1
go test ./cmd/gom -run 'TestTestHelperAssertion(PassingShapes|CallerChain)' -count=1
go test ./internal/check -run TestBuiltinValue -count=1
go test ./cmd/gom -run 'TestExplainExamples' -count=1
go test ./skills -count=1
```

repo全体で `gofmt -l .`（空）、`go vet ./...`、`go test ./... -count=1`、`sh scripts/check-staticcheck.sh` が通った。

## 残件・scope外

- ordinary codeで`assert` / `assert_eq`を使えるようにするかは決めていない。E0803は残る
- `snapshot`をhelper内で使えるようにするかは決めていない。test名namespaceの設計が必要
- top-level `@test let` initializerはtest contextを持たない。context-needing helperのcaptureはE0804
- caller chainはruntime stackのbest-effortな可観測情報である。inliningやruntime boundaryで深いchainが欠けることがあっても、primary assertion位置は残る
