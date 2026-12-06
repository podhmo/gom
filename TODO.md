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

- [ ] **既存public memberのprivate type参照をerrorで止める** — prior `.gomi`に明示public declarationがあるtype/type alias/fn/letがhidden typeを参照する場合、new draft suppressionと分けて専用errorを出しwrite modeでは`.gomi`を更新しない。typed surface判定、stdout/write mode、member種別をCLI testで固定する（wave98 lane A decision、[decision](docs/decisions/2026-12-06-gomi-existing-public-private-reference-error.md)）
- [ ] **`gom inspect`のdeclaration hitとbatch exact-position inspectを実装する** — type/constructor宣言名をhitにし、同じpackage unit内の複数positionsを1 compileで検査するbatch modeを追加する。spec §12とCLI testを更新し、symbol名query/reference searchは入れない（wave98 lane D decision、[decision](docs/decisions/2026-12-06-inspect-batch-declaration-boundary.md)）
- [x] **private reference suppressionのedge coverageを強化する** — type parameter、import alias、multi-file package、exact stale claim、W0006 contradictionの挙動をCLI testで固定し、誤判定があればtyped surface/rendered surface判定を修正する（wave97 lane B採択、[prompts](docs/sketch/2026-12-06-wave97-prompts.md)）


### examples

### ドキュメント



### 計測



### 開発基盤

- [x] **PR test cacheのquota containmentを実装する** — cache entry内訳を測り、PR cacheからGOMODCACHE/staticcheck cacheを外す、GOCACHEと共有dependency cacheを分ける、cross-PR/main seedを使う、のうち最小効果の大きいものをdecisionして実装する（wave98 lane B採択、[prompts](docs/sketch/2026-12-06-wave98-prompts.md)）

### P0 Go 出力の実現可能性の検証

完成したコンパイラを作る工程ではない。Gom 構文からの自動変換はなくてよく、各案の Go 実装を手書きし、ビルド・ベンチマーク・Go からの使いやすさを比べる。実験コードは `experiments/p0/<topic>/` に置き、結果は [docs/sketch/](docs/sketch/) にレポートとして書いてから decisions を更新する。各タスクは独立で、すべて並列に進められる。

### P1 最小の型付き言語

中間表現の型（P1-1, P1-2）を先に固めれば、以降の各フェーズは手書きの入力（AST や IR のリテラル）でテストしながら並列に実装できる。フェーズ間の依存は一方向（`syntax` → `resolve` → `check` → `pattern` → `lower` → `codegen`）。

### P3 Go 相互運用の本格実装

Go 相互運用を変えたら両方向（Gom → Go、Go → Gom）のテストを足す。`nil`、スライス、named type、interface を忘れない。

## Bugs

（見つけたバグはここに `- [ ]` で足す）
