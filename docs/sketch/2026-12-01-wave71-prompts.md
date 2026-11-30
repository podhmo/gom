# wave71 prompts

- 日付: 2026-12-01
- 状態: lane A–E 採択済み（2026-12-01、実行順 A → B → C → D → E）
- 入力: [wave70 round](2026-12-01-wave70-round.md)

## A. N-ary `(T, U, ..., error)` payloadの generic inferenceを調査する（中）

wave70 lane Bは `(T,error)` payloadの method-bearing interfaceへの bindだけを拒否した。3要素以上の tuple payloadでも同じ写像落ちが起きうるか、Option要素の位置ごとに分類し、必要なら同じ provenance付き拒否へ拡張する。

## B. instantiated named Go typeの method-set oracleを設計する（中）

wave70 lane Cは declared Gom concrete typeを exact化したが、instantiated named Go typeは boundary oracleが method setを再構成できず unprovenのまま。type-test false negativeの残量を測り、go/types instantiationを oracleへ載せる可否を調査する。

## C. stackを持つ error値生成の ergonomicsを決める（小〜中）

`pkg/errors`系で `%+v` stackを持つ errorを作るには現状 project-local `@extern` shimが要る。stdlib helperを足すか、shim recipeの guide整備に留めるかを決める。

## D. moonbit `moon ide` コマンド群を調査する（小）

Hoogle相当の検索実装は前提にしない。moonbit の `moon ide` コマンド群がどの機能をどういう UX で提供しているかを調べ、gom の tooling が真似る価値のある最小機能と、現時点では過剰な機能を切り分ける。出力は調査メモと、次候補へ進める場合の最小 scope 案。

## E. resolved open questions archive sweep（小）

wave70では podhmo指示により実施しなかった。`[x]` open questionを live台帳から archiveへ移す基準と形式を決め、採用できるなら sweep を実施する。
