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

- [ ] **EXTERN-NAMED-COLLECTION-VIEW-1 named collection conversionをextern signature view照合へ繋ぐか決める**（依存: なし、wave106 lane Aとして採択）: extern result/parameter viewでもcollection equivalenceをcompatibleとしboundary conversionを生成するか、externはexact/raw spelling限定と明記するかをdecisionする。compatibleにする場合はresult/parameter双方、method-bearing collection、copy/ownership、E0509 fixtureをlane内で固定する（[prompts](docs/sketch/2026-12-16-wave106-prompts.md)）
- [ ] **CONCEPT-ZERO-HIT-WARNING-1 concept search zero-hit warningを実装する**（依存: なし、wave106 lane Dとして採択）: `gom explain --search`が0件のとき、textで無言成功せず`no matching concepts`を出し、JSONでも0件であることをmachine-readableに出す。出力形はwarning diagnostic、summary拡張、text stderrのどれにするかlane内で決め、spec §12とCLI fixtureを同期する（[prompts](docs/sketch/2026-12-16-wave106-prompts.md)）
- [ ] **CONCEPT-NEWLINE-CATALOG-1 `newline-and-block-separation` conceptのcatalog入替を決める**（依存: なし、wave106 lane Eとして採択）: `record-spread-arguments`を最初の比較対象にfrequency evidenceとstructural coverageを比較し、追加/入替/見送りをdecisionする。採用する場合はcatalog上限20を維持し、入替対象とevidence比較をdecision本文へ書く（[prompts](docs/sketch/2026-12-16-wave106-prompts.md)）
- [ ] **FORMAT-E0001-NOTE-EXPAND-1 non-constant format noteを`fmt.Printf` / `fmt.Sprintf`へ拡大するか決める**（依存: なし、wave106 lane Fとして採択）: counterpart（`fmt.Print` / `fmt.Sprint`）込みでnoteを拡大するか、`fmt.Fprintf`限定を維持するかを決める。custom printf wrapperまでは広げず、message shape fixtureはgo vet実出力で固定する（[prompts](docs/sketch/2026-12-16-wave106-prompts.md)）


### examples

### ドキュメント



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
