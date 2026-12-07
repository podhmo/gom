# `gom inspect`はdeclaration hitとbatch exact-position inspectへ広げ、reference searchはwrapperへ残す

- 状態: 採用（wave98 lane D調査[検証](../sketch/2026-12-06-wave98-lane-d-navigation-boundary-verify.md)、wave99 lane B実装[検証](../sketch/2026-12-06-wave99-lane-b-inspect-batch-verify.md)）
- 日付: 2026-12-06
- 関連: [gom-inspect-reference-index-boundary](2026-12-03-gom-inspect-reference-index-boundary.md)、[gom-ide-vertical-slice](2026-12-01-gom-ide-vertical-slice.md)

## Context

gom-usecasesの大きな`parser.gom`では、exact `FILE:LINE:COL`さえ正確ならtype/constructor/cross-package definition jumpは既に有用だった。一方、agentが`rg`結果からidentifier本体の列を作る操作はbrittleで、`ParserState`級のsymbolは1 fileに174 lexical occurrenceある。

gom-usecases側wrapperはlexical occurrenceを集めて各点を`gom inspect`でsemantic filteringし、この操作性問題を大きく下げた。残ったcompiler側のgapは2つある。

1. type/constructor declaration名位置が`found:false`になり、declaration occurrenceだけがfilter結果から落ちる
2. wrapperがoccurrenceごとに`gom inspect` processを起動するため、同じpackage unitのcompileを繰り返す

## Decision

compiler nativeの最小拡張は次の2つとする。

1. declaration名位置でも、そのdeclarationがintroduceするsymbolをhitとする。少なくともtype/constructor宣言名を`fn`宣言名と同じくinspect対象にする
2. 1回のcompileで、同じpackage unit内の複数exact positionsを検査するbatch inspectを提供する。batchもinputはexact positionsであり、出力は各positionのhit/definition情報である

逆に、workspace symbol search、semantic references、rename、query的なsymbol名入口はcompilerへ入れない。これらのoccurrence列挙とscope選択はwrapperへ残す。

wrapper側の責務は次とする。

- 対象`.gom` file集合の選択とlexical occurrence scan
- comment/stringの近似処理
- package unitごとのposition grouping
- inspect結果の`symbol.name`/definitionによるsemantic filteringとdedupe
- max/jobs/timeoutやtext/json presentation

## 理由

declaration名位置はreference indexではなく、exact-position hit modelの穴である。`resolve.Resolved.Defs`は既にdeclaration名identifierとsymbolの対応を持つため、compiler nativeで埋めるcostは小さい。

batch inspectはsemantic searchを追加せずに重複compileだけを除去できる。大きなpackageではwarmでも1 inspectあたり約0.08sで、174 occurrenceの全件検査ではwrapperのparallel実行でも約6.3sかかった。batchは現行のexact-position contractを保ったまま、このcostを1 compileへ寄せられる。

workspace references/queryはagent体験としては強いが、dependents列挙、project境界、全occurrence index、incremental/cache整合を必要とする。wrapperのlexical scan + compiler semantic filteringで今回観測した問題はほぼ解けるため、その大きな基盤をcompilerへ入れる根拠はまだ弱い。

## Consequences

- 実装laneでは、declaration hitとbatch inspectを`gom inspect`へ追加し、spec §12とCLI testを更新する
- batchのwire schema（repeated flagまたはJSONL入力、per-position output、一部miss時のexit semantics）は実装laneで最小形に決める。ただしsymbol名を受け取ってcompiler側がoccurrenceを探す形にはしない
- gom-usecases wrapperはbatch対応へ内部実装を寄せられるが、lexical scanとresult presentationは残る
- native reference indexは引き続き持たない。wrapper運用でも精度や性能が不足する具体的workflowが集まったら再評価する

## 実装メモ（wave99 lane B）

batch wire schemaはrepeated `--loc FILE:LINE:COL`とする。positionsは先頭fileを含む同じpackage unit内に限り、1回のcompileでinput順に検査する。出力はpositionごと1 objectのJSON Linesで、各objectは入力を示す`loc`を持つ。single `--loc`も長さ1の同じ形であり、従来objectへ`loc` fieldが加わるだけに留める。いずれかのpositionがmissまたは`peek-def`でdefinitionなしでも全positionを出力し、exit 1を返す。usage/input errorは従来どおりexit 2で、batch出力を始めない。
