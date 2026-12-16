# ordinary codeのassertionはtest-onlyのまま禁止する

- 状態: 採用（wave103 lane B1決定、[検証](../sketch/2026-12-16-wave103-lane-b1-ordinary-assertions-verify.md)）
- 日付: 2026-12-16
- 関連: [test-helper-assertions](2026-12-16-test-helper-assertions.md)、[problem](../problems/2026-11-02-assert-outside-test.md)

## 文脈

`assert` / `assert_eq` は generated test functionが束縛する `*testing.T` を必要とするtest assertionとして実装された。当初はordinary codeでもbuiltin nameが見え、lowering後のGoが壊れる問題があったため、checkerはordinary codeでのcall/value referenceをE0803で拒否するようになった。wave102 lane F1では `@test fn` / `_test.gom` のtest-only helperへcallerのtest contextをhidden parameterで伝え、test code内のscopeは広げた。

残っていた問いは、ordinary codeでもassertionを使えるようにし、失敗時をpanicや構造化errorにするかである。debug用途に `assert` を書きたい需要はあり得る一方、Gomには期待される失敗を表す `Result` と、programmer error / contract violationとしてのpanic境界が既にある。

## 決定

ordinary codeの `assert` / `assert_eq` はE0803で禁止する現行を仕様とする。`assert` / `assert_eq` はtest oracleであり、ordinary codeのvalidation/error handling構文ではない。

語彙は次で固定する。

- 入力や状態の検証、callerが処理すべき失敗は `Result` を返す
- 未実装の穴・生成されたplaceholderは `todo` とし、実行するとpanicする
- representation contractやGo boundaryのcontract failure（不正なADT値、nil pointer dereference、never-nil宣言違反など）はpanicのままとする

したがってordinary code assertionへpanic semanticsを追加しない。test codeでは従来どおり `test` ブロックとtest-only helper内で使える。

## 理由

test assertionの失敗は「その場でpanicしてプログラムを止める」意味ではなく、test runnerへ観測結果を報告する意味を持つ。ordinary codeへ同じ綴りを入れると、testの失敗報告、入力validation、contract violationの3つが1つの構文へ混ざる。Gomでは期待される失敗を `Result` のデータフローとして書き、panicは型やGo境界の契約が破れたときに限定する方が、error handling設計を一貫させられる。

## 実装上の意味

実装は変えない。checkerがordinary codeのcall/value referenceをE0803で報告し、loweringのガードはIR契約のbackstopとして残る。`snapshot`もtest名をnamespaceに使う観測機構なのでtest block専用のままである。

## 却下した形

- **ordinary assertionをpanic semanticsで実装する（wave103 B2）**: debug assertionとしては便利だが、test assertionとruntime assertionの意味を混ぜる。Gomではpanicがcontract failureを意味し、validationの失敗は`Result`で書くため、同じ`assert`に別の意味を持たせない
- **構造化errorを返すordinary assertionにする**: 失敗を無視できる`Result`と異なり暗黙の制御フローになり、呼び出し側のerror型をどうするかという新しい設計が必要になる。現時点の観測需要は弱い
- **debug buildだけで有効なassertionにする**: Gomはbuild modeによって意味が変わる構文を持たない。テスト用の観測はtest codeへ書く
