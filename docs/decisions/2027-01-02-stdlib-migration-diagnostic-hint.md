# stdlib label migration前のE0401へcodemod導線を出す

- 状態: 採用（wave126 lane A prototype、[検証](../sketch/2027-01-02-wave126-lane-a-migration-recovery-verify.md)）
- 日付: 2027-01-02

## Context

wave118のstdlib label migration以前に書かれた`str.slice 0 10 s`のようなcallは、新signatureではlabel付きparameterを飛ばして後ろのpositional parameterを埋めたpartial applicationとして推論される。このため利用者には`expected a numeric type, got String`や`expected String, got String -> ?1`のような、原因がlabel不足だと分かりにくいE0401が先に見える（[gom#853](https://github.com/podhmo/gom/issues/853)）。

一方、`gom fix -migration=stdlib-labels`はwave119で入った有限なopt-in migrationであり、W0012はfix適用済みを報告するcodeであって通常の`gom check` streamに出る診断ではない。label partial application全般を対象にすると、新しいpartial applicationや利用者定義関数までcodemodへ誘導してしまう。対象をmigration tableそのものへ限定しつつ、関数名やlabelを診断側へ複写しない必要がある。

## Decision

stdlib label migrationの対象表を`internal/migration`へ分離し、arity・label対応・pipeline callee除外を`gom fix`のrewrite合成とtype checkerのrecovery noteで共用する。checkerはresolved callee identityがmigration tableのstdlib symbolそのものであり、finite rewriteが1件以上生じるsimple positional applicationを認識する。rewrite対象外と同じ境界（already-labeled call、spread、hole、arity超過、parenthesized chain外の引数、local shadowing）では何もしない。`List.append`のpipeline calleeも、rewriteが意味再構成を必要とするためnote対象外とする。

この形のapplication内で最初に立つE0401へ、新しいdiagnostic codeやfixは作らず、次のnoteを付ける。

```text
run `gom fix -migration=stdlib-labels FILE|DIR...`
```

あわせて`data.migration="stdlib-labels"`と`data.function=<resolved symbol>`を付ける。noteは1 applicationにつき最初のE0401へだけ付け、残りのE0401は通常どおり出す。これはtype errorの修復を保証するfixではなく、finite codemodへのsignpostである。

Go toolchain mismatchについては自動修復しない。consumer moduleが選ぶGo toolchain以上でgom binary自体をbuildする運用ルールと、E0203 `export_data_version_mismatch`を先に確認する順序を`gom-agent-guide`へ書く。

## 却下した案

- **W0012を通常の`gom check`へ出す**: W0012は`gom fix -migration=stdlib-labels`のapplied messageとして定義済みで、通常check streamには出ない。適用済みwarningとrecovery noteを混同するとdiagnostic意味が変わる。
- **全E0401やlabel partial application全般へhintを出す**: migrationと無関係の型エラーや、新signatureを意図したpartial applicationまでcodemodへ誘導する。対象はfinite migration tableに限る。
- **診断側へ対象関数名とlabel一覧を持つ**: migration対象が増えたときにrewriteと診断がずれる。`internal/migration`の表を唯一の正とする。
- **Go toolchain mismatchを自動修復する**: consumer moduleのtoolchain選択やbinary配布方法はcompilerが安全に書き換えられない運用状態なので、確認順と再buildルールの文書化に留める。

## Consequences

- migration前の代表的な壊れ方では、最初のE0401から直接codemodの存在へ辿れる。JSON利用者は`data.migration`で機械判定できる。
- rewriteできない`str.slice 0`だけのpartial applicationにはmigration noteを付けず、既存の`unfilled_labels` noteだけが出る。
- pipelineの`List.append`はmigration toolが修復できないためnoteも出ない。利用者はupgrade guideの手動migrationへ従う。
- migration tableを将来変更すると、rewriteとrecovery noteの対象が同時に変わる。新しいmigration全般を同じ仕組みへ載せるかは個別に決める。
