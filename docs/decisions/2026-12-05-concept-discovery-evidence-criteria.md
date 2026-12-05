# concept導線はcurated explanation優先を維持しcatalog入替は頻度実証とguide coverageで行う

- 状態: 採用（wave92 lane A調査 — 実装なし、[検証](../sketch/2026-12-05-wave92-lane-a-concept-guidance-verify.md)）
- 日付: 2026-12-05

## Context

wave91 lane Dでconcept catalogは19件（上限20）まで拡張され、wave91 lane Cではcompile error text・JSON diagnostic・`gom explain CODE`へのconcept自動提示を行わない決定をした。一方、go/ast書き換えsessionの予備集計ではE0101/E0401/W0501が見え、catalog entryの需要実証とguide章coverageをどう分けて入替判断へ使うかが未決定だった。

## Investigation

go/ast rewrite系の9 sessionを対象に、shell event中のcompiler diagnosticを再集計した。8 sessionでparse可能なdiagnosticが得られ、E0401が30件、E0101が21件、W0501が6件、E0301が2件だった。E0409/E0418/E0507はこのsampleでは観測されなかった。E0101には `expected a newline, ";" or "}" between match arms` / `between block items` が含まれ、改行・block/match arm区切りに対応するconceptがcatalogへないことを確認した。

`gom explain --search` の代表queryでは、`partial application` / `record spread` / `equality` / `channel` / `pipeline` / `gomi` は期待entryへhitした。一方、`newline` と `newline between match arms` は0件、`block` は `concurrency-primitives` と `tests-and-assertions` だけへhitし、`copied slice` は0件だった。`copy` は `go-slice-ownership` へhitする。現行searchはquery全体のcase-insensitive substring matchなので、複数語の自然文そのものより、高signalな単語・短い用語でhitするかを評価する必要がある。

curated explanation側では、E0101 explanationが改行規則とmatch armの典型例を説明し、E0301 explanationがmissing patternとwildcard規則を説明し、W0501 explanationがcopied ListとGo.Sliceによる回避を説明していた。E0401はbroad diagnosticだが、expected/actual typeと`gom inspect`案内を持つ。今回のsampleから、curated explanationでは不足する具体例は見つからなかった。

## Decision

`gom explain CODE`へのprimary concept表示は引き続き追加しない。wave91 lane Cの決定を覆すほどのcurated explanation不足は確認できなかった。conceptへの誘導はerror code explanationのcurated本文と、利用者が明示する`gom explain --search/--concept`に留める。

catalog入替は次の基準で行う。

1. **頻度実証とstructural coverageを分ける。** compiler diagnostic・session中の困りごと・明示的な`--search/--concept`利用は頻度実証とする。major guide章や言語の中核conceptを入口として持つことはstructural coverageとする。
2. **頻度0だけでentryを外さない。** workload依存の偏りがあるため、structural coverageを持つentryは頻度だけでは落とさない。特に`concurrency-primitives`はconcurrency guide章の入口なので、go/astのようなbatch workloadで未観測でも維持候補とする。
3. **narrow feature entryは需要実証を重く見る。** `record-spread-arguments`のような特定構文entryは、major guide章の入口ではないため、20件上限に対する最初の入替候補とする。ただし自動削除せず、代替entryの需要とdocs中心性を比較する。
4. **新規entryはcanonical docsと観測需要の両方を持つものを優先する。** 次候補は`newline-and-block-separation`とし、E0101、spec 1.5、guideのnewline/block規則へpointerを持たせる。`newline`・`block item`・`match arm`系の検索語をkeywords/aliasesへ含めるべきである。
5. **search algorithm変更はまだ行わない。** 現行のdeterministic substring searchを前提に、まずkeywords/aliasesの不足を直す。複数語queryのtoken化やrankingは、単語queryでも必要entryへ届かない事例が蓄積してから再検討する。

## Alternatives

- **`gom explain CODE`へprimary conceptを今すぐ表示する**: 不採用。E0101/E0301/W0501のcurated explanationは既に直接の修正指針を持ち、E0401では単一conceptがprimary原因を表せない。
- **頻度だけで20件を入替える**: 不採用。go/ast parserはconcurrencyやtest構文を使わないbatch workloadなので、catalog全体の需要を代表しない。
- **searchをtoken化・rankingへ変える**: 現時点では不採用。`newline`未収録や`copied slice`のようなalias不足と、algorithm不足を分けて扱う。

## Consequences

- wave92 lane Aではcatalog entryやsearch algorithmを変更しない
- 次にcatalogを変更するときは、`newline-and-block-separation`追加を第一候補とする。現行19件なら20件目として追加でき、上限を超える場合のみ`record-spread-arguments`を最初の比較対象とする
- primary concept表示を再検討するには、codeごとのcurated explanationに書けない・書くべきでない具体例を少なくとも1件必要とする

## Correction（2026-12-05 closeout二次 pass）

wave92 lane A作成時点の「catalogは20件上限まで埋まった」という前提は誤りだった。main / goast feedback branchの`conceptTable`と`gom explain --concepts -format text`を再確認すると19件だった。したがって`newline-and-block-separation`追加そのものに入替は不要で、20件上限を超える追加が必要になった時点で入替判断へ戻る。
