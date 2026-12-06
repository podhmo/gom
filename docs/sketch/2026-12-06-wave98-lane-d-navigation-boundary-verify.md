# wave98 lane D 検証: 大きなfileでのsymbol navigation境界

- 目的: exact `FILE:LINE:COL` inspectは強いが列位置生成がbrittleという問題に対し、最小のcompiler native機能とwrapperへ残す境界を決める
- 調査日: 2026-12-06
- 入力: gom-usecasesの[inspect-wrapper記録](https://github.com/podhmo/gom-usecases/blob/main/docs/sketch/ja/2026-12-06-goparser-inspect-wrapper.md)、`cmd/gom/inspect.go`、goparser実測

## 現状の強さ

gom-usecases側の観測どおり、exact位置さえ正確ならdefinition jumpは既に強い。`goparser/parser/parser.gom`（4,251行）で次を再確認した。

| 位置 | 対象 | 結果 |
| --- | --- | --- |
| `76:23` | type annotation `ParserState` | definition `parser.gom:50:1-70:2` |
| `83:53` | constructor use `BailoutNesting` | definition `parser.gom:33:5-33:19` |
| `101:7` | cross-package constructor `ast.ExprBad` | definition `ast/types.gom` |

不足はjump精度ではなく、agentがqualifierではなくidentifier本体の列を繰り返し作る操作である。

## declaration名位置のgap

宣言位置は一貫していない。`fn`宣言名はtyped hit側で特別に考慮されている一方、type/constructor宣言名は`found:false`だった。

| 位置 | 結果 |
| --- | --- |
| `parser/parser.gom:50:6`（`type ParserState`の名） | `found:false` |
| `parser/parser.gom:33:5`（`BailoutNesting`宣言名） | `found:false` |

`resolve.Resolved`は既に`Defs`へdeclaration名identifierとsymbolの対応を持つ。したがってこれはreference indexではなく、exact-position hit modelの小さい穴である。宣言位置をdefinition自身へ解決できないと、wrapperがlexical occurrenceを検査したとき declarationだけが常にmatchedから落ち、結果件数の説明が歪む。

## wrapper prototypeの実効性

gom-usecasesの`goparser-inspect` wrapperは、lexical occurrenceを集め、各点を`gom inspect peek-def`でsemantic filteringする。記録では次の通りだった。

- `TypeParamShape`: lexical 7 / inspected 7 / matched 6。declaration 1件を除くuseがdefinitionへ辿れた
- `ExprBad`: lexical 16 / matched 16、cross-package definitionが1件へdedupeされた
- `ParserState`: lexical 174 / inspected 174 / matched 173、definitionは`parser.gom:50:1`だけ。`go run`込みで約6.3s

つまり brittleness の主原因である手動の列計算はwrapperで解ける。一方、process-per-positionのcompile costが残る。

## inspect起動cost

goparserで現在の`gom inspect`を測ると、warmでも`parser/parser.gom:101:7`の1回あたり約0.08sで、50回sequentialでは4.14sだった。小さいfixtureでは20回0.13sなので、大きなpackageではcompile/AST走査が支配的である。

wrapperは`-jobs 4`で並列化しても`ParserState`全件で約6.3sかかる。各invocationが同じpackage unitをcompileし直すためである。batch inspectで1 compileに複数位置を渡せれば、少なくともこの重複compileを除去できる。batchはsemantic reference searchではなく、呼び出し側がexact positionsを供給する点で現行hit modelを変えない。

## 比較

| 案 | benefit | cost/問題 | 判定 |
| --- | --- | --- | --- |
| declaration名位置をhitにする | declaration/useをまたいだ一貫したidentity。`Defs` overlayで小さい | 単独ではoccurrence発見を解かない | 採用 |
| batch inspect | 同じpackage unitの重複compileを除去。wrapperの全件探索を実用時間へ寄せる | CLI schemaとexit semanticsを決める必要があるが、検査modelは同じ | 採用 |
| workspace symbol search/references | symbol名から直接 semantic referencesを引ける | project/dependents境界、全occurrence index、incremental/cache整合が必要。cross-package useをどこまでCompileするかが核心 | 不採用 |
| query的な入口 | agentには使いやすい | 実質的にworkspace referencesのfront-endであり、core complexityを減らさない | 不採用 |
| 外部wrapper継続だけ | 既にbrittlenessを大きく下げる | process-per-position costが残り、projectごとに同じwrapperを抱える | wrapperは残すが単独解にしない |
| LSP側へ寄せる | editor workflowでは自然 | agentの使い方はone-shot CLIで、現行LSPもreferences/definitionを持たない。今回の最短ではない | 不採用 |

## 決める境界

compiler nativeには次だけを入れる。

1. declaration名位置でもそのdeclaration symbolをhitとする
2. 1回のcompileで同じpackage unit内の複数exact positionsを検査するbatch inspect

compilerはoccurrence列挙、symbol名query、workspace横断referencesを持たない。wrapper側には次を残す。

- `.gom` file集合の選択とlexical occurrence scan
- comment/stringの近似処理
- package unitごとのposition grouping
- inspect結果の`symbol.name`/definitionによるsemantic filteringとdedupe
- max/jobs/timeout、text/json presentation

詳細は[decision](../decisions/2026-12-06-inspect-batch-declaration-boundary.md)。実装は別laneとする。
