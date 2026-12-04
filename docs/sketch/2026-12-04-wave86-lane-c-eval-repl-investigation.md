# wave86 lane C verification: `gom eval` / REPL公開の採否調査

## Lane scope

`internal/eval` oracleとcompiled semanticsの差、Go interop/並行の扱い、需要を整理し、公開範囲または再送りを決める。実装laneではない。promptsのとおり公開を約束しない。

## 結論

v1では `gom eval` / REPL を公開しない。decision: [2026-12-04-eval-repl-not-public-v1](../decisions/2026-12-04-eval-repl-not-public-v1.md)。

## 調査結果

### evaluatorの現在の責務

`internal/eval/doc.go` は、package unitのtyped ASTを評価し、生成Goと評価順・pattern dispatch・partial application・error behaviorを比較するoracleだと明示している。E90xx diagnosticを返し、resource budgetを持ち、`go`/`select`/channel `for` をunsupportedとする境界も documented である。

CLI側には `gom eval` / REPL はない。`cmd/gom/main.go` の公開commandは build/check/dump/test/run/fmt/fix/info/guide/init/list/explain/schema/inspect で、式評価surfaceはない。

### compiled semanticsとの差

1. **Go interop**: evaluatorはGoコードそのものを解釈しない。`CallGo`・method selection・module memberはharnessがhost function/valueを `Env.Bind` した場合だけ評価できる。user-facing CLIには任意のGo APIへこのstubを供給する仕組みがない。したがって通常のGom programはcompiledで動いてもevalではE9001になりうる。
2. **並行**: `go`/`select`/channel `for` は意図的にcompiled-only（[decision](../decisions/2026-11-04-eval-concurrency-compiled-only.md)）。deterministic oracleの責務から外れており、今後evaluatorへ実装しても比較可能なdeterministic programは増えない。
3. **session semantics**: evaluatorはpackage unitを1回初期化して実行するAPIで、REPLが必要とする宣言蓄積、再定義、shadowing、import、resetなどは持たない。REPLはevaluator公開ではなくincremental front-endの設計になる。
4. **表示**: `rt.Shape`系のdisplay共有により、scalar/composite表示はおおむねcompiledと揃う方向にある。表示は公開を阻む主因ではない。

### 公開案の検討

| 案 | 判定 | 理由 |
| --- | --- | --- |
| pure subsetだけ `gom eval` | 見送り | Go interopへすぐ到達し、unsupported境界を利用者が予測しにくい |
| unsupported時だけcompiled fallback | 見送り | evaluatorではなくbuild/run pipeline。副作用の観測時点と性能特性を説明しにくい |
| すべてcompiledへ落とすeval | 見送り | 意味論は正しいが `gom run` と差が小さいrunnerであり、`internal/eval`公開ではない |
| REPL | 見送り | 宣言蓄積・再定義・import・reset・completionのsession semanticsとincremental front-endが必要 |

### 需要

wave84では「価値を感じにくいかも。優先度下げる」、wave85では不採用で繰り越し。wave86のreviewでpodhmoから、Go自体にfirst-classなREPLがなく外部Go REPLも実用上まともに動くものが少ないこと、Gom実行はGo翻訳後のGo runtimeを必要とするためeval/REPLの嬉しさが薄いことが補足された。決定は「永遠に作らない」ではなく、v1では公開しないこと。将来は学習用pure expression、debug用式評価、documentation example runnerなどの具体的需要とGo interop/並行の境界を一緒に再検討する。開発体験側の次候補としては、eval/REPLより生成GoとGom source位置をdebugger/profilerへ対応づけるsource mapが有力とし、別open questionで追う。

## Red fixture

このlaneは実装/診断fixtureを伴わない採否調査なのでred fixtureはない。既存の `internal/eval` testsは公開surface変更なしのため追加/変更しなかった。

## 確認

- decisionを追加し、`docs/decisions/README.md` を `go generate ./internal/tool/decisionsdoc` で再生成した
- CLI公開面を変えないため `docs/spec.md` は変更しない
- `docs/design.md` のeval役割説明へ非公開decisionを参照させた
- open questionの `gom eval` / REPL項目を決着済みとして外し、v1後の再検討条件をfuture workへ移した

## Scope out

- experimental REPLのprototype実装
- compiled-backed expression runnerの設計
- Go host stubをCLIへ注入する仕組み
- evaluatorのoracleとしてのカバー範囲拡大
