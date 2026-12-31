# Record type declaration, literal resolution, and field punning are specified

- 状態: 解決
- 日付: 2026-11-01

## Original question

Grammar 作成時点では、record type の宣言方法、bare record literal の型帰属、expression-level punning、empty record、inline record type の可否が spec に書かれていなかった。

## Resolution

後続の spec / decisions で次の形に決着した。

- record type は `type Point = { x: Int }` のように named type として宣言する。
- bare record literal は文脈推論で named record typeへ帰属し、曖昧なら E0407。型名前置 literal も使える（[record-contextual-inference](../decisions/2026-11-27-record-contextual-inference.md)、[record-type-prefixed-literal](../decisions/2026-11-27-record-type-prefixed-literal.md)）。
- expression-level punningは、1フィールドだけの場合 `{ x, }` のように trailing comma を要求する。`{ x }` は block、`{}` は empty block（`Unit`）である。
- inline / anonymous record type（例: `fn f (p: { x: Int }) -> Int`）は拒否し、named record typeを要求する（[anonymous-record-types-rejected](../decisions/2026-12-31-anonymous-record-types-rejected.md)）。

現行の normative 説明は spec §1.2、§3、§3.2、§3.3、§4.1 と `docs/grammar.ebnf` を参照する。
