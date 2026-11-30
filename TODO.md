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

- [ ] **generic Go func の `Go.FuncN` parameter 内 type argument inference を直す**（wave69 lane A として採択）: `ProtectResult[T](func() (T, error)) (T, error)` に `Go.func0` の `Result T GoError` thunk を渡す shape-matched adapter で、現行は expected `Go.Func0 ?1 GoError` と produced `Go.Func0 Int GoError` が unify せず E0407/E0401。`Go.funcN` の raw-view 互換判定を保ちつつ expected `Go.FuncN` 内の type argument meta を bind する（[decision](docs/decisions/2026-11-30-panic-capture-boundary-adapter.md)、[probe](docs/sketch/2026-11-30-wave68-lane-f-panic-adapter-verify.md)）
- [ ] **interface underlying の 1-field record に `@method` を付けたとき check 段階で弾く**（wave69 lane B として採択）: DMMF-1 で `Failure { cause: PlaceOrderError }` のような interface underlying defined type へ `@method` を付けると `gom check` は通るが generated Go が `go build` で落ちる。前段診断と positive/negative fixture を入れる（[gap](docs/implementation-gaps.md)、[wave69 prompts](docs/sketch/2026-11-30-wave69-prompts.md)）
- [ ] **`.gomi` 未記載型を generated Go でも package-private に emit する**: wave69 lane C で採択された visibility contract の実装。type declaration の export bit を lower/core/codegen へ通し、unlisted type と abstract/unlisted sum variant を private spelling にし、collision detection と golden/spec fixture を更新する（[decision](docs/decisions/2026-11-30-gomi-type-export-visibility.md)）

### examples


### ドキュメント


- [ ] **型名前置 record literal を toolchain から発見可能にする**（wave69 lane D として採択）: `Type { field = ... }` へ `gom explain` または diagnostic/help から辿れる小さい導線を実装する。構文自体は変えない（[gap](docs/implementation-gaps.md)、[wave69 prompts](docs/sketch/2026-11-30-wave69-prompts.md)）
- [ ] **D-3 `README.md` を書く**: first-read の user-facing README として、言語の概要・compiler 入手/ビルド・最短 `gom run` / `gom init` quick start・主要ツール群・ドキュメント/examples への link map を載せる。module/publish story の詳細は D-4 へ残す（[分割境界](docs/decisions/2026-11-30-d3-d4-split-boundary.md)）。**プロジェクト終盤に書く** — 機能が増えるたびに更新対象になるのを避けるため、内容が安定してから一括で書く（ユーザー指定）。PR #3 で英語 README の初版は入ったが、十分性の最終判定は終盤に行う
- [ ] **D-4 tutorial/examples の module 配置の最終整理**: tutorial/examples が repository 内教材・copy template・publishable module example のどれを主役にするか、generated `.go` commit/ignore、external dependency、実 publish/versioning、multi-package/workspace、`gom init` advanced semantics を最終確認する。**D-3 と同程度の後の作業**（[分割境界](docs/decisions/2026-11-30-d3-d4-split-boundary.md)、ユーザー指定。2026-11-26 に stale な前提を修正）

### 計測



### P0 Go 出力の実現可能性の検証

完成したコンパイラを作る工程ではない。Gom 構文からの自動変換はなくてよく、各案の Go 実装を手書きし、ビルド・ベンチマーク・Go からの使いやすさを比べる。実験コードは `experiments/p0/<topic>/` に置き、結果は [docs/sketch/](docs/sketch/) にレポートとして書いてから decisions を更新する。各タスクは独立で、すべて並列に進められる。

### P1 最小の型付き言語

中間表現の型（P1-1, P1-2）を先に固めれば、以降の各フェーズは手書きの入力（AST や IR のリテラル）でテストしながら並列に実装できる。フェーズ間の依存は一方向（`syntax` → `resolve` → `check` → `pattern` → `lower` → `codegen`）。

### P3 Go 相互運用の本格実装

Go 相互運用を変えたら両方向（Gom → Go、Go → Gom）のテストを足す。`nil`、スライス、named type、interface を忘れない。


## Bugs

（見つけたバグはここに `- [ ]` で足す）

- [ ] **`TestBuildRejectsDanglingSymlinkOutputCollision` が macOS で失敗する**: main のクリーンな状態でも `gom build` が collision rejection せず exit 0 になる（cmd/gom/cli_test.go:795、dangling symlink の扱いが環境依存か要調査）
