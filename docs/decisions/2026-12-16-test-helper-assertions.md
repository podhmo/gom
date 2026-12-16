# `@test` helper内のassertionとtest context伝播

- 状態: 採用（wave102 lane F1実装、[検証](../sketch/2026-12-16-wave102-lane-f1-test-helper-assert-verify.md)）
- 日付: 2026-12-16

## 文脈

`assert` / `assert_eq` は generated test functionの `*testing.T` を必要とするため、従来は `test` ブロックの syntacticな内側にだけ許可していた。`@test fn` helper内で使うとE0803になり、table-driven testやfile setup + assertionの共通化ができなかった（[gom#671](https://github.com/podhmo/gom/issues/671)）。

## 決定

`assert` / `assert_eq` を test-only functionの本体でも使えるようにする。対象は `@test fn` だけでなく、file全体がtest-onlyな `_test.gom` の普通の `fn`、および通常のtop-level lambda-let規則でfunction declarationになる `@test let f = fn ...` も含む。利用者の書く型や呼出し構文は変えない。

1. helperが `assert` / `assert_eq` を直接参照するか、contextを必要とするhelperを参照するとき、そのhelperはtest contextを必要とする。checkerはtyped AST上の参照グラフをfixed pointで辿り、この性質をtransitiveに伝える。参照はcallに限らない。partial applicationやfunction valueとしてのcaptureも、その値を作る時点でcallerのtest contextが要るため同じ依存として扱う。
2. contextを必要とするhelperのgenerated Goは、user-declared parameterの前にimplementation-onlyな `gomTestT *testing.T` を1つ取る。Gomの型・`.gomi`・Coreの関数型にはこのparameterを現さない。`gomTestT` はuser binderと衝突しないよう codegen が予約する。
3. test declarationでは既存の `t`、contextを必要とするhelper内では `gomTestT` が現在のcontextである。saturated direct callでは現在のcontextを先頭引数へ挿入する。helperをfunction valueやpartial applicationとして使う場合は、通常のcanonical closureへadaptし、そのclosureがlexicalに現在のcontextをcaptureする。したがってtable-driven loop、nested helper、higher-orderなtest helperのいずれでも同じcalling conventionが使える。
4. assertion failureのprimary positionはhelper内のassertion位置に残す。generated helperへ `t.Helper()` を付けてcallerへ寄せるのではなく、runtime assertionがstack frameをbest-effortに辿り、helper callからtest blockまでの `.gom` 位置を `called from:` としてfailure messageに添える。これでhelper内位置とcaller位置の両方を追える。
5. `snapshot` は対象外とし、従来どおり `test` ブロック内にだけ許可する。snapshotのnamespaceは呼ばれているtest declaration名であり、複数のtestから呼ばれるhelperでは一意に決まらないからである。
6. トップレベルの `@test let` のうち、lambda-letとしてfunction declarationになるものはtest helperとして扱う。それ以外のinitializer（partial application、helper値をcaptureするrecord/value、一般化されたnon-lambda thunkなど）はtest contextを持たないため、contextを必要とするhelperを参照・captureできない。これはE0804とする。helper自体をtest blockまたは別のtest helperから呼ぶ分には制約はない。
7. `rt.Assert` / `testutil.AssertEq` は `struct{}` を返す形にする。Gomの `Unit` 型を持つassertion expressionがhelper関数のtailに来ても、generated Goがそのまま `return` できるようにするためのimplementation detailであり、statement位置での従来利用は変わらない。

## 却下した形

- **helperに利用者向けのtest context parameterを見せる**: Gomの型体系には `*testing.T` を表す公開型がなく、テスト実装詳細を普通のsignatureへ漏らす。helperを呼ぶたびに利用者がcontextを書く必要も出る。
- **direct saturated callだけを許し、function value/partial applicationを禁止する**: 実装は小さいが、table-driven testで自然なhelper値の再利用を妨げる。canonical closureへadaptすれば既存のfunction value表現を保ったまま対応できる。
- **`t.Helper()` だけでfailure attributionを解決する**: これはcaller位置をprimaryにできる代わりにhelper内のassertion位置を隠す。逆に付けなければhelper位置だけになる。要求は両方なので、primary position + caller chain messageの形にする。

## 影響

`@test` helper内でassertionを書ける。assertionに到達しない既存helperのgenerated signatureは変わらない。contextを必要とするhelperのgenerated Go signatureだけが変わるが、test-only codeなので `.gomi` とproduction outputには影響しない。`assert` / `assert_eq` をordinary codeで使う制限、`snapshot` の制限、test-only visibility規則は変わらない。
