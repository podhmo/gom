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

- [ ] **DIAG-APP-NEG-HINT-1 application precedence / negative literal diagnostic hintを実装する**（依存: なし、wave105 lane Aとして採択）: `Err e.Error ()`と`assert_eq ... -1`の2つのexact parse/type shapeに限定し、必要な括弧を示すdiagnostic hintまたはnoteを実装する。general precedence redesign、自動fixer、E0401 provenance全体の再設計は入れない（[prompts](docs/sketch/2026-12-16-wave105-prompts.md)）
- [ ] **CONCEPT-NIL-EMPTY-1 `nil-and-empty-values` conceptをcatalogへ追加する**（依存: なし、wave105 lane B1として採択）: `gom explain --concept nil`の需要に対し、`nil` / `null` / `empty slice` / `nil slice` / `zero value`をaliasまたはkeywordとしてcanonical docsへ繋げる。zero-hit warningやsearch algorithm変更は入れない（[prompts](docs/sketch/2026-12-16-wave105-prompts.md)）
- [ ] **EXTERN-TEST-OVERRIDE-SCOPE-1 `_test.gom` extern overrideのscope semanticsをdecisionし修正する**（依存: なし、wave105 lane Gとして採択）: externをtest-only fileで禁止する、override適用をtest-only fileからの参照へ限定する、package unitへ適用するならtest-only markerを外す、のどれにするかをdecisionし、最小修正とfixtureを入れる。test-only declaration一般やE0802の再設計は入れない（[gom#702](https://github.com/podhmo/gom/issues/702)、[prompts](docs/sketch/2026-12-16-wave105-prompts.md)）
- [ ] **FORMAT-E0001-GUIDE-1 format/string assemblyのguide recipeとE0001 noteを実装する**（依存: なし、wave105 lane Eとして採択）: interpolation済み文字列を`fmt.Fprintf`へ渡すcaseについて、`fmt.Fprint`またはconstant format+argsをcanonical recipeとしてguideへ追加し、`non-constant format string`のexact shapeに限ってE0001へ同じ回避策のnoteを出す。言語側format機能やprintf-like stdlib helperは入れない（[prompts](docs/sketch/2026-12-16-wave105-prompts.md)）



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
