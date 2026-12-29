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

- [x] **GOMI-POSITIVE-ONLY-ROLLOUT-1 positive-only regenerationのdefault化とmigration rolloutをdecisionする**（依存: なし、wave111 lane Aとして採択）: bare `gom info`のdefault、selfish/goparser/gom-usecasesへのrollout順、legacy private claim読み込み終了をdecisionし、必要なprototype/runbookとrelease floorの関係を固定した。positive-only本体、method oracle-only表現、impact analysisはscope外（[decision](docs/decisions/2026-12-30-gomi-positive-only-default-rollout.md)、[検証](docs/sketch/2026-12-30-wave111-lane-a-positive-only-default-verify.md)）
- [ ] **GOMI-POSITIVE-ONLY-PROJECT-ROLLOUT-1 positive-only対応release後にselfishとgom-usecasesへprivate claim migrationをrolloutする**（依存: positive-only defaultを含むrelease採番）: project toolchainを先に更新し、selfish（`pkg/commithistory/history` → `pkg/commithistory` → `internal`）、gom-usecases/goparser（`ast` / `scanner` → `parser`）、gom-usecases残件の順で `gom info --drop-private-claims` を適用する。legacy claim reader削除はfirst-party migrationと告知確認後の別wave（[decision](docs/decisions/2026-12-30-gomi-positive-only-default-rollout.md)、[runbook](docs/ja/release-runbook.md)）
- [x] **GOIMPORT-ALIAS-DETERMINISM-1 Go alias emission spellingのcomplete determinismをauditし必要なら修正する**（依存: なし、wave111 lane Bとして採択）: import順reproを確認し、target handleのemission spellingをcopy-on-write session snapshotから遅延解決する方式で修正した。canonical identity変更、public target occurrenceのglobal canonicalization、Gom側`type alias`の意味変更はscope外（[decision](docs/decisions/2026-12-30-go-alias-spelling-late-resolution.md)、[検証](docs/sketch/2026-12-30-wave111-lane-b-alias-determinism-verify.md)）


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
