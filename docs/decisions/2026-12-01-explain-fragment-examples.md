# `gom explain` fragment exampleの検証方針

- 状態: 採用
- 日付: 2026-12-01

## 前提: なぜ必要か

`gom explain` の `Example` は長く「短い例」として積み増されてきたが、その多くは説明したい診断だけを triggerする fragmentであり、package宣言や補助定義を持たない。coverage meta-testやdocs品質の文脈では executable exampleのように見えるため、self-contained化を求めるべきか、説明用fragmentとして正式に許すかが曖昧だった。このままでは example追加ごとに検証基準が揺れ、compile不能な例を無理に直して説明力を失うか、未検証の例が無秩序に増えるかのどちらかになる。schema上の種別を先に決める必要があった。

## 決定

`gom explain` の `Example` は self-contained programではなく diagnostic-trigger fragmentと明文化する。coverage meta-testやcompile validationの対象にはしない。診断挙動の正は従来どおり `testdata/spec` / CLI / unit coverageであり、`Example` は説明用の最短 illustrationに留める。

## 理由

現行81件の `Example` のうち package宣言を持つのは1件だけで、50件が複数行fragmentである。syntax error、未閉鎖comment、未定義識別子、import失敗などを示す例は、そもそも compile-cleanではない。すべてを self-contained化すると、モジュール宣言・import・補助定義が本題を埋め、説明として読みにくくなる。compile validationを通すための外形整備は、むしろ fragmentが意図した triggerを失う危険がある。

## 実施

`internal/diag.CodeInfo.Example` と `gom explain`転送structのコメントで、fragmentが self-containedを要求しない schema境界を明示する。coverage meta-testは diagnostic emitter coverageだけを扱い、exampleの compile/実行は見ない。

## 却下した案

- 全fragmentを self-contained exampleへ育てる案: 81件に module/import/helper contextが必要で、説明文の可読性と保守性を下げる。診断 fixtureと重複するだけで追加の正確性は小さい
- fragmentを compile必須にする案: syntax errorやimport失敗を説明する例と両立しない

## 検証

[wave72 lane E検証](../sketch/2026-12-01-wave72-lane-e-explain-fragments-verify.md)
