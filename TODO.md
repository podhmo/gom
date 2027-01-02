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

- [x] **MIGRATION-DIAGNOSTIC-HINT-1 stdlib label migration前のE0401へcodemod導線を出す**（依存: なし、wave126 lane Aとして採択）: 旧positional callがmigrated stdlib targetのmissing label partial applicationとしてE0401になる形を検出し、diagnostic note / hintへ`gom fix -migration=stdlib-labels FILE|DIR...`を出す。migration tableと診断metadataの重複を避け、一般的なpartial application教師機能や全E0401 rewriteは入れない（[gom#853](https://github.com/podhmo/gom/issues/853)）
- [ ] **EXTERN-AUDIT-USER-INTEGRATION-1 extern callback auditをuser package向けへ統合する**（依存: EXTERN-NOESCAPE-AST-SCANNER-1（完了）、wave126 lane Cとして採択）: repo-internal AST scannerをuser package向けprototypeへ拡張し、`gom extern audit` / `gom check` diagnosticのcommand surface、project-local registry配置、compiler同梱non-retaining helper allow、diagnostic / JSON schemaをdecisionする。multi-GOOS / custom build tag全variant監査、join済みgoroutineのlifetime解析、`result-notaint` value-flow解析は入れない（[prompts](docs/sketch/2027-01-02-wave126-prompts.md)、[open question](docs/open-questions.md)）

### examples

### ドキュメント

- [x] **GO-TOOLCHAIN-BUILD-GUIDE-1 compiler build toolchainとconsumer module toolchainの運用ルールをguideへ書く**（依存: なし、wave126 lane Aとして採択）: consumer moduleが選ぶGo toolchain以上でgom自体をbuildする必要があることを`gom-agent-guide`側へ恒久的な運用知識として記録し、export data version mismatch時の確認順を示す（[gom#853](https://github.com/podhmo/gom/issues/853)）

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
