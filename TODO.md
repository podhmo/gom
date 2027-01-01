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

- [x] **FD-NARROW-BRIDGE-1 fd取得だけを橋渡しするnarrow bridgeをdecision・実装する**（依存: なし、wave120 lane Bとして採択）: `os.File.Fd` exact shapeだけをGom view `Int` / compiler-internal raw `Go.Uintptr`で公開し、general `uintptr` / `uint32`、file-mode bridge、unsafe相当は公開しない（[decision](docs/decisions/2027-01-01-fd-narrow-bridge.md)、[検証](docs/sketch/2027-01-01-wave120-lane-b-fd-narrow-bridge-verify.md)）
- [x] **BYTE-ASCII-HELPER-1 ASCII/control byte constant helperをdecision・実装する**（依存: なし、wave120 lane Cとして採択）: `ascii` stdlib moduleへC0 control、`space`、`delete`の`Byte` constantsをcanonical ASCII名で追加し、Enter / Backspace keyのsemantic aliasは持たない。`Byte` ordering/arithmetic、byte literal、integer promotionは入れない（[decision](docs/decisions/2027-01-01-ascii-byte-constants.md)、[検証](docs/sketch/2027-01-01-wave120-lane-c-ascii-byte-constants-verify.md)）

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
- [ ] **EMACS-REGEX-INDENT-MATCH-SCRUTINEE-1 Emacs regexp fallbackのmulti-line match scrutinee indentationを直す**（依存: なし）: `gom-mode-indent-formatted-files`が`testdata/fmt/match_complex_scrutinee.out.gom`でredのまま。`match` scrutineeが複数行でclosing parenと`{`がcontinuation lineへ来たとき、brace inner indentationをopener行ではなくmatch statement開始へ寄せる必要がある。wave119 lane Cでwave118後のmainでも再現することを確認した既存bug。検証はpodhmo指定どおりEmacs 31で行う（[検証](docs/sketch/2027-01-01-wave119-lane-c-editor-surface-verify.md)）
- [ ] **EMACS-TREESIT-INDENT-CALL-CONTINUATION-1 Emacs tree-sitter indentationでcall continuationのindentが消える既存bugを直す**（依存: なし）: Emacs 31.1 + tree-sitter runtime 0.25.10で`gom-mode-treesit-active`がpassする環境では、`gom-mode-indent-formatted-files`が`testdata/fmt/match_complex_scrutinee.out.gom` line 10でred。期待`"  parser_state) {"`に対し`indent-region`後は`"parser_state) {"`。regexp fallbackのwave120 lane Aとは別bug（[検証](docs/sketch/2027-01-01-emacs31-gom-mode-verify.md)）
