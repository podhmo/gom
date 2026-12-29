# TODO

> **Note on updating this file:** upkeep rules live in
> [`.claude/skills/todo-md/SKILL.md`](.claude/skills/todo-md/SKILL.md) —
> follow them whenever you add or complete a task. Short version: this file
> lists actionable work only (`[ ]` / `[-]`); mark finished work `[x]` — a
> periodic GC sweep appends such entries to `TODO-archive.md`.

決まっていて手を動かすだけのものを書く。設計が決まっていないものは
[docs/open-questions.md](docs/open-questions.md)、懸念事項は
[docs/problems/](docs/problems/)、調査・検証の記録は [docs/sketch/](docs/sketch/)。
開発順序の理由は [decisions/development-order](docs/decisions/2026-11-01-development-order.md)。

## 読み方（オーケストレーター向け）

- 各タスクには ID（`P1-3` など）と `依存:` を付ける。依存がすべて `[x]` になったタスクは並列に着手してよい。依存の書かれていないタスクはいつでも着手できる
- 1 タスク = 1 worktree = 1 squash merge を目安にした粒度。大きすぎたら `[-]` の親にして子タスクへ分ける
- 完了の条件（全タスク共通）: `gofmt -l .` が空、`go vet ./...` と `go test ./...` が通る。仕様の規則を実装したら `testdata/spec/` に、生成コードを変えたら `testdata/golden/` にテストを足す（[CLAUDE.md](CLAUDE.md)）
- Go は 1.27 以上。モジュールパスは `github.com/podhmo/gom`
- 実装中に決めたことは `docs/decisions/` に `状態: draft` で追加し、prototype で検証してから状態を更新する（[decisions/README](docs/decisions/README.md)）
- 方針: 機能を積み上げる前に、Go との表現の境界を実験で確かめる。現実の Go パッケージを使う小さなプログラムを早く動かす

## To Be Implemented

### compiler

- [x] **GOFUNC-CALLBACK-INFERENCE-1 `Go.funcN` callback parameter typeのgeneric inferenceを改善する**（依存: なし、wave112 lane Aとして採択）: `ui.For`形状のred fixtureを作り、全term parameterizedなexact union constraintからの一意なstructural matchで参照先type argumentをforward inferenceするようにした。general constraint type inferenceやcallback result propagation拡張はscope外（[decision](docs/decisions/2026-12-30-go-union-forward-inference.md)、[検証](docs/sketch/2026-12-30-wave112-lane-a-callback-inference-verify.md)）
- [x] **GOMI-ROLE-METHOD-1 method契約のrole-method表現をdecisionする**（依存: なし、wave112 lane Bとして採択）: `.gomi`の`@method` declarationへ`//gom:role-method <name> [note]`を付けると、receiver method contractを残しつつpackage-level functionをGom import visibilityから外すようにした。lowercase method emitやgenerated Go physical surfaceの強い隠蔽はscope外（[decision](docs/decisions/2026-12-30-gomi-role-method.md)、[検証](docs/sketch/2026-12-30-wave112-lane-b-role-method-verify.md)）
- [ ] **W0501-GOMI-INTERFACE-CONTRACT-1 W0501 contractの`.gomi` / interface伝播をdecisionする**（依存: なし、wave112 lane Cとして採択）: Gom extern interfaceやinterface method宣言へ`//gom:slice-nonmutating`相当を置く需要、canonical form、`gom info` regenerationでのcarry、interface契約とimplementation契約の優先順位をdecisionする。escape/taint解析やownership transfer一般契約はscope外（[prompts](docs/sketch/2026-12-30-wave112-prompts.md)）
- [x] **GOMI-METHOD-ORACLE-ONLY-1 method契約のoracle-only表現をdecisionする**（依存: なし、wave112 lane Bとして採択）: `.gomi`の`@method` declarationへ`//gom:oracle-only <name>`を付けると、receiver method contractを残しつつpackage-level functionをGom import visibilityから外すようにした。lowercase method emitやgenerated Go physical surfaceの強い隠蔽はscope外（[decision](docs/decisions/2026-12-30-gomi-method-oracle-only.md)、[検証](docs/sketch/2026-12-30-wave112-lane-b-method-oracle-only-verify.md)）
- [x] **W0501-GOMI-INTERFACE-CONTRACT-1 W0501 contractの`.gomi` / interface伝播をdecisionする**（依存: なし、wave112 lane Cとして採択）: `.gomi` directiveとinterface method contract propagationは導入せず、W0501 contractをdirect Go implementation scopeへ固定した。interface経由呼び出しでinterface宣言のdirectiveがwarningを消さないfixtureを追加。escape/taint解析やownership transfer一般契約はscope外（[decision](docs/decisions/2026-12-30-w0501-contract-propagation-boundary.md)、[検証](docs/sketch/2026-12-30-wave112-lane-c-w0501-propagation-verify.md)）
- [ ] **GOMI-POSITIVE-ONLY-PROJECT-ROLLOUT-1 positive-only対応release後にselfishとgom-usecasesへprivate claim migrationをrolloutする**（依存: positive-only defaultを含むrelease採番）: project toolchainを先に更新し、selfish（`pkg/commithistory/history` → `pkg/commithistory` → `internal`）、gom-usecases/goparser（`ast` / `scanner` → `parser`）、gom-usecases残件の順で `gom info --drop-private-claims` を適用する。legacy claim reader削除はfirst-party migrationと告知確認後の別wave（[decision](docs/decisions/2026-12-30-gomi-positive-only-default-rollout.md)、[runbook](docs/ja/release-runbook.md)）


### examples

### ドキュメント

- [ ] **DOC-POSITIVE-ONLY-RELEASE-FLOOR-1 positive-only対応release採番時にtoolchain下限を具体versionへ更新する**（依存: なし、wave109 lane F残件）: 現在の下限は「positive-only regenerationを含む最初のrelease / 両flagを持つsource build」としてspec/guide/W0008へ記録済み。次回release採番時に、そのversionが下限であることをREADME・guide・必要ならW0008 explanationへ明記する（[lane F検証](docs/sketch/2026-12-29-wave109-lane-f-private-claim-migration-verify.md)）



### 計測



### 開発基盤


### P0 Go 出力の実現可能性の検証

完成したコンパイラを作る工程ではない。Gom 構文からの自動変換はなくてよく、各案の Go 実装を手書きし、ビルド・ベンチマーク・Go からの使いやすさを比べる。実験コードは `experiments/p0/<topic>/` に置き、結果は [docs/sketch/](docs/sketch/) にレポートとして書いてから decisions を更新する。各タスクは独立で、すべて並列に進められる。

### P1 最小の型付き言語

中間表現の型（P1-1, P1-2）を先に固めれば、以降の各フェーズは手書きの入力（AST や IR のリテラル）でテストしながら並列に実装できる。フェーズ間の依存は一方向（`syntax` → `resolve` → `check` → `pattern` → `lower` → `codegen`）。

### P3 Go 相互運用の本格実装

Go 相互運用を変えたら両方向（Gom → Go、Go → Gom）のテストを足す。`nil`、スライス、named type、interface を忘れない。

## Bugs

（見つけたバグはここに `- [ ]` で足す）
