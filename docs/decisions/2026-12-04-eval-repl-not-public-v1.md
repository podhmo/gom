# v1 では `gom eval` / REPL を公開しない

- 状態: 採用（wave86 lane C の調査で決定、検証: [sketch](../sketch/2026-12-04-wave86-lane-c-eval-repl-investigation.md)）
- 日付: 2026-12-04

## Problem

`internal/eval` は生成 Go と意味論を比較するための tree-walking evaluator として育っている。一方、利用者向けの `gom eval` や REPL があれば、式の確認、学習、デバッグが速くなる可能性がある。公開するなら、evaluator がそのまま実行できる範囲と compiled semantics との差をどう説明するかを先に決める必要がある。

## Decision

v1 では `gom eval` コマンドも REPL も公開しない。`internal/eval` は compiler 開発用の deterministic semantics oracle に留め、CLI surface へ出さない。

利用者が式や小さなプログラムを試す経路は、引き続き `gom run` と `gom test` とする。将来具体的な需要が出たら、この decision を supersedes する新しい decision で公開範囲を設計する。その場合も「`internal/eval` をそのまま公開する」ではなく、pure subset なのか compiled fallback を持つ runner なのかを明示する。

## 理由

### Go系言語としてREPLの素地が薄く、需要も弱い

Go自体はfirst-classなREPLを持たず、外部のGo REPLも実用上まともに動くものが少ない。Gomの通常実行はGoへの翻訳とGo runtimeによる実行なので、利用者が期待する「書いた式をそのまま試す」体験も最終的にはGo側のruntime/interopへ依存する。compiler内部のtree-walking evaluatorを公開しても、そのギャップを埋められず、得られる嬉しさは小さい。

### Go interopを一般には実行できない

evaluator は Go 関数そのものを解釈しない。`CallGo` / method / module member は、harness が `Env.Bind` で host function を差し込んだ場合だけ評価できる。これは comparison test では強みだが、user-facing CLI には同じ stub 供給経路がない。import した Go API を持つ普通の Gom program が、compiled では動き eval では E9001 になる。

### 並行構文は意図的にcompiled-only

`go` / `select` / channel に対する `for` は evaluator で E9001 とする決定済みである。goroutine scheduling を再現しても deterministic oracle としての価値は増えず、実装面は大きい。この差は bug ではなく evaluator の責務から導かれる固定的な境界なので、公開すると利用者が「eval は partial implementation」に見える状態になる。

### fallback付きevalは別物になる

unsupported な式だけ compile して実行する hybrid は設計できるが、それは evaluator ではなく build/run pipeline である。式ごとに tree-walking evaluation と compiled execution が混ざると、評価順・副作用の観測時点・性能特性の説明が難しい。単にプログラムを実行したい用途は既存の `gom run` が担っている。

### REPLにはevaluator以外の基盤が足りない

REPL は式を1回評価するだけでなく、宣言の蓄積、再定義、shadowing、import、多行入力、エラー回復、session reset、表示、completion を扱う。現在の compiler pipeline は file/package unit を前提に parse/resolve/check しており、`internal/eval` も typed AST package unit の evaluator である。公開可能な REPL にするには incremental front-end と session semantics の設計が必要で、evaluator公開だけでは到達しない。

### 表示は主要な阻害要因ではない

値表示は `rt.Shape` / comparison display と evaluator 側でかなり揃っている。したがって公開しない理由は display 欠如ではなく、Go interop・並行・session semantics の意味論境界と、それを説明するコストである。

## 採らなかった案

### pure subsetだけの `gom eval` を公開する

見送り。純粋な小さな式は動かせるが、実用例は Go interop にすぐ到達する。unsupported になる条件を利用者が予測しにくく、compiler内部の検査器具を製品機能へ見せることになる。

### すべてcompiledへ落とす `gom eval` を作る

見送り。意味論はcompiledで正しいが、これは evaluator ではない。ビルド cache や一時 main 生成を含む別の runner 設計が要り、`gom run` との差分が小さい。

### REPLを先にexperimental公開する

見送り。experimental であっても session semantics と incremental front-end が必要で、内部的な evaluator を露出するだけでは実装できない。wave84/85でも需要は低いと確認されており、v1の公開面を増やす理由がない。

## 影響

CLI の公開面は変わらない。`internal/eval` の既存責務（生成コードとの deterministic comparison oracle）も変わらない。開発体験へ投資するなら、eval/REPLより生成GoとGom source位置をdebugger/profilerへ対応づけるsource map方向のほうが有望だが、これは別のopen questionとして扱う。

将来需要が出た場合の再検討条件は、特定の利用場面（学習用のpure expression、debug用の式評価、documentation example runnerなど）と、Go interop/並行をどう扱うかの境界を一緒に提示することとする。
