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

- [ ] **EXTERN-GO-SHARED-1 `extern go` overrideをpackage unitのsibling fileへ共有する**（依存: なし、wave103 lane A1として採択）: `extern go`で宣言したGo function signature viewを同じdirectory/package unitのsibling `.gom`でも使えるようにし、複数fileへのextern block複写をなくす。同一内容の重複overrideを許すか常にconflict diagnosticにするかはlane内で固定する。import aliasはfile-localのまま、signature viewだけをpackage unitへ登録し、same-package multi-file fixture、conflict fixture、spec/design/decision/guideを同期する（[gom#680](https://github.com/podhmo/gom/issues/680)、[prompts](docs/sketch/2026-12-16-wave103-prompts.md)）
- [ ] **ASSERT-TESTONLY-DECISION-1 ordinary codeでのassertion禁止をdecisionしproblemを閉じる**（依存: なし、wave103 lane B1として採択）: ordinary codeの`assert`/`assert_eq`をE0803で禁止する現行を意図した仕様としてdecisionし、`assert`はtest semantic、ordinary codeのvalidationは`Result`返却、panic相当は`todo`やGo boundaryに寄せる語彙を固定する。spec/design/error explanation/problemを同期する。実装は現状維持（[problem](docs/problems/2026-11-02-assert-outside-test.md)、[prompts](docs/sketch/2026-12-16-wave103-prompts.md)）
- [ ] **NAMED-COLLECTION-CONV-1 unnamed compositeからnamed collection typeへのimplicit conversionを実装する**（依存: なし、wave103 lane C1として採択）: wave102 lane D1のGo assignabilityに沿った値位置conversionをnamed slice/mapへ限定して広げ、`Go.Slice.empty ()` / `Go.Map.make ()`を`sort.Float64Slice` / `http.Header`の期待型へ直接渡せるようにする。逆方向のraw collection expected typeも対象。container covariance、method-bearing named collection、interface expected typeの境界はlane内で決める。direct expected-type inferenceとgenerated conversionをfixture化する（[prompts](docs/sketch/2026-12-16-wave103-prompts.md)）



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
