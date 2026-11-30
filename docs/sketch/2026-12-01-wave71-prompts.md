# wave71 prompts（草案）

- 日付: 2026-12-01
- 状態: 草案（採否インタビュー未実施）
- 入力: [wave70 round](2026-12-01-wave70-round.md)

## A. N-ary `(T, U, ..., error)` payloadの generic inferenceを調査する（中・候補）

wave70 lane Bは `(T,error)` payloadの method-bearing interfaceへの bindだけを拒否した。3要素以上の tuple payloadでも同じ写像落ちが起きうるか、Option要素の位置ごとに分類し、必要なら同じ provenance付き拒否へ拡張する。

## B. instantiated named Go typeの method-set oracleを設計する（中・候補）

wave70 lane Cは declared Gom concrete typeを exact化したが、instantiated named Go typeは boundary oracleが method setを再構成できず unprovenのまま。type-test false negativeの残量を測り、go/types instantiationを oracleへ載せる可否を調査する。

## C. stackを持つ error値生成の ergonomicsを決める（小〜中・候補）

`pkg/errors`系で `%+v` stackを持つ errorを作るには現状 project-local `@extern` shimが要る。stdlib helperを足すか、shim recipeの guide整備に留めるかを決める。

## D. moonbit `moon ide` コマンド群を調査し、型シグネチャ検索の要否を判断する（小・候補）

Hoogle相当の検索は時期尚早・オーバーエンジニアリングの懸念がある。実装候補へ進める前に、moonbit の `moon ide` コマンド群が何を提供しているかを調べ、gom に必要な水準と過剰な水準を切り分ける。出力は採否判断材料と、やる場合の最小 scope 案。

## E. resolved open questions archive sweep（小・wave70持ち越し候補）

wave70では podhmo指示により実施しなかった。`[x]` open questionを live台帳から archiveへ移す基準と形式を決める候補として残す。
