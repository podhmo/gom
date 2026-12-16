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

- [ ] **GOSLICE-EMPTY-1 空で非nilな`Go.Slice`生成APIを実装する**（依存: なし、wave102 lane E1として採択）: `Go.Slice.make` / `Go.Slice.empty` / empty literalのどれか1つにsurfaceを絞り、nilとの意味差、`len`/`cap`、JSON `[]`、type inference失敗時診断をfixtureとdocsで固定する（[gom#670](https://github.com/podhmo/gom/issues/670)、[prompts](docs/sketch/2026-12-16-wave102-prompts.md)）
- [ ] **GOFUNC-DEFINED-CONV-1 raw funcからmethod-less defined function typeへのimplicit conversionを実装する**（依存: なし、wave102 lane D1として採択）: variadic parameter、通常引数、代入/returnのどこまでGo-compatible assignabilityを許すかdecisionし、checker/lowering不整合を解消する。methodを持つdefined function typeやinterface期待値との境界もfixture化する（[gom#668](https://github.com/podhmo/gom/issues/668)、[prompts](docs/sketch/2026-12-16-wave102-prompts.md)）
- [ ] **TEST-HELPER-ASSERT-1 `@test` helper内assertionを実装する**（依存: なし、wave102 lane F1として採択）: helper呼び出しへtest contextを伝えるcalling convention、helper内/呼び出し元の失敗位置、nested helper、複数assertion、table-driven loopをfixture化し、spec/design/E0803 explanation/guideを更新する（[gom#671](https://github.com/podhmo/gom/issues/671)、[prompts](docs/sketch/2026-12-16-wave102-prompts.md)）
- [ ] **DIAG-E0203-2 Gom package import未解決診断へloader contextを出す**（依存: なし、wave102 lane Bとして採択）: `import "path"` 側のE0203も `.gomi` missing/unreadable、`go list -m` failure、module graph不在を区別できるようにする。lane Eは`import go`側だけを対象にした（[lane E検証](docs/sketch/2026-12-16-wave101-lane-e-e0203-import-context-verify.md)）


### examples

### ドキュメント

- [-] **DOC-DIAG-WORKAROUND-1 E0420 / E0803 の回避 pattern を explanation / reference へ同期する**（依存: なし）: E0420 には one-field interface underlying case と multi-field wrapper workaroundを追加した。E0803はhelper assertion自体を修正候補にするため現行workaroundはdocs化せず、実装後にも残る制約だけを必要に応じて書く（[gom#669](https://github.com/podhmo/gom/issues/669)、[gom#671](https://github.com/podhmo/gom/issues/671)、[分析](docs/sketch/ja/2026-12-16-selfish-session-information-transfer.md)）
- [-] **DOC-GO-BOUNDARY-1 Go interop boundary の migration workaround を guide へ追加する**（依存: なし）: cross-package `@method` の現行 call patternは追加した。variadic defined function typeとempty non-nil sliceは修正候補なので暫定workaroundはdocs化せず、実装後にも残る制約だけを必要に応じて書く（[gom#668](https://github.com/podhmo/gom/issues/668)、[gom#670](https://github.com/podhmo/gom/issues/670)、[gom#673](https://github.com/podhmo/gom/issues/673)、[分析](docs/sketch/ja/2026-12-16-selfish-session-information-transfer.md)）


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

- [x] **LINEPATH-1 generated //line pathの直接実行binaryでの二重解決を直す**（依存: なし、wave102 lane Aとして採択）: subdirectory packageを直接実行するとstack traceが`cmd/app/cmd/app/main.gom`のような不存在pathになる。generated file directory基準のrelative pathとartifact reproducibility/cwd非依存を両立させ、nested packageと`-o`出力をfixture化する（[gom#679](https://github.com/podhmo/gom/issues/679)）
