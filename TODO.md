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

### examples

- [ ] **EX-1 examples の `read_all` を stdlib traversal へ寄せる**（依存: なし、**wave63 lane A として採択**）: `examples/gist-cli/files.gom` と `examples/linkcheck/files.gom` の手書き recursion を、意味を変えず `List.traverse_result` へ寄せる小さい modernization。wave62 lane F で実装可能と確認したが調査専用だったため後続へ分離（[decision](docs/decisions/2026-11-29-examples-remaining-freshness.md)、[監査](docs/sketch/2026-11-29-wave62-lane-f-examples-freshness-verify.md)）

### ドキュメント

- [ ] **D-5 tutorial static HTML generator を実装する**（依存: なし、wave63 lane F で採択）: `tutorial/README.md` と numbered `.gom` fixture から static HTML を生成し、index/prev/next/current position/mobile/keyboard navigation を備える。source を fork せず、生成 HTML は commit しない。comment extraction 規則と navigation acceptance test を先に決める（[decision](docs/decisions/2026-11-29-tutorial-html-generation.md)、[調査](docs/sketch/2026-11-29-wave63-lane-f-tutorial-html-verify.md)）
- [ ] **D-3 `README.md` を書く**: 言語の概要・ビルド/実行の quick start・ツール群（`gom build`/`check`/`fmt`/`info`）・ドキュメントへの導線（spec/design/tutorial）を載せる。**プロジェクト終盤に書く** — 機能が増えるたびに更新対象になるのを避けるため、内容が安定してから一括で書く（ユーザー指定）。PR #3 で英語 README の初版は入ったが、十分性の最終判定は終盤に行う
- [ ] **D-4 tutorial/examples の module 配置の最終整理**: tutorial の章別 go.mod は削除済みで、現行は repository root の go.mod + test/run 時の scratch module 合成。examples/tutorial が利用者からどう見えるかを決める終盤に、quick start・`gom init` 要否・外部依存の扱いと合わせて最終確認する。**D-3 と同程度の後の作業**（ユーザー指定。2026-11-26 に stale な前提を修正）

### 計測

- [x] **BENCH-1 generated-code benchmark baseline を記録する**（依存: なし、**wave63 lane E として採択**）: `bench/` の dispatch/match/allocation pair を同一マシンで実行し、ratio baseline を記録して次に測る generated shape を 1 件選ぶ。CI 実行や閾値 failure は入れない（[prompts](docs/sketch/2026-11-29-wave63-prompts.md)）
- [ ] **BENCH-2 match constructor matrix benchmark を追加する**（依存: BENCH-1、wave63 lane E で採択）: constructor 数（2/4/8 程度）、payload 数（0/1/2）、nested match の有無を変える generated/handwritten pair を `bench/` に追加し、match の 1.32x baseline が type switch 自体か payload lowering かを分離する。CI 実行や閾値 failure は入れない（[decision](docs/decisions/2026-11-29-generated-code-next-benchmark-workload.md)、[baseline](docs/sketch/2026-11-29-wave63-lane-e-benchmark-baseline-verify.md)）

### P0 Go 出力の実現可能性の検証

完成したコンパイラを作る工程ではない。Gom 構文からの自動変換はなくてよく、各案の Go 実装を手書きし、ビルド・ベンチマーク・Go からの使いやすさを比べる。実験コードは `experiments/p0/<topic>/` に置き、結果は [docs/sketch/](docs/sketch/) にレポートとして書いてから decisions を更新する。各タスクは独立で、すべて並列に進められる。

### P1 最小の型付き言語

中間表現の型（P1-1, P1-2）を先に固めれば、以降の各フェーズは手書きの入力（AST や IR のリテラル）でテストしながら並列に実装できる。フェーズ間の依存は一方向（`syntax` → `resolve` → `check` → `pattern` → `lower` → `codegen`）。

### P3 Go 相互運用の本格実装

Go 相互運用を変えたら両方向（Gom → Go、Go → Gom）のテストを足す。`nil`、スライス、named type、interface を忘れない。

- [ ] **EXTERN-1 `@extern` backing の generated type witness を実装する**（依存: なし、wave63 lane D で採択）: non-embed の `@extern fn` / `@extern let` ごとに、宣言型の Go 表現で backing を参照する未使用 witness を generated `.go` へ emit し、unused backing の missing/signature drift も `go build` / `go test` で検出できるようにする。generic backing、Unit パラメータ、emit-name collision suffix、`//gom:embed` 除外、golden を確認する（[decision](docs/decisions/2026-11-29-extern-backing-validation-boundary.md)）

## Bugs

（見つけたバグはここに `- [ ]` で足す）

- [ ] **compile fuzz の mutation-time `@extern` input を skip する**: `FuzzCompile` の除外は初期 seed にだけ効き、mutation が `@extern` declaration を作ると handwritten Go backing 欠落を generated-output typecheck failure と誤判定し得る。oracle 対象外入力として compile 前に skip する。wave62 lane B review で確認されたが調査専用 lane だったため follow-up へ分離（[decision](docs/decisions/2026-11-29-compile-fuzz-oracle-boundary.md)）
