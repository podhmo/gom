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

- [x] **GENGO-INVALID-DIAG-1 invalid generated Go を前段診断へ寄せる**（依存なし、[wave116 prompts](docs/sketch/2026-12-30-wave116-prompts.md)）: record / variant / method の emitted Go member 名衝突を E0421、`@method` の `Result (Option T) GoError` で `T` が nil 許容でない case を E0420 とし、surface reparse oracle は duplicate declaration を unexpected へ返す（[decision](docs/decisions/2026-12-31-invalid-go-member-diagnostics.md)、[検証](docs/sketch/2026-12-31-wave116-lane-a-invalid-go-verify.md)）
- [x] **BUILTIN-SHADOW-IDENTITY-1 Go boundary の builtin shadowing 判定を identity ベースへ揃える**（依存なし、[wave116 prompts](docs/sketch/2026-12-30-wave116-prompts.md)）: file-local `type Any` / `Result` / `Ptr` / `Chan` が builtin 判定を混乱させる問題を、名前ではなく意味上の identity で判定する helper へ寄せる。`goRawNilable` / `@method` / codegen の整合と regression fixture を追加した（[検証](docs/sketch/2026-12-31-wave116-lane-b-builtin-identity-verify.md)）
- [x] **CACHE-MODULE-ABI-1 build cache の rt/stdlib ABI key を module context へ寄せる**（依存なし、[wave116 prompts](docs/sketch/2026-12-30-wave116-prompts.md)）: `cacheKey()` の `go list` / `go env` 評価を invocation cwd 1 回ではなく package dir または module pool key ごとへ分ける。resolution failure を key へ fold し、異なる gom replacement を持つ 2 module の regression test を追加した（[検証](docs/sketch/2026-12-31-wave116-lane-d-cache-module-abi-verify.md)）
- [x] **MODAUDIT-NOescape-1 stdlib extern 高階関数の noescape 注釈漏れを直す**（依存なし、[監査](docs/sketch/ja/2026-12-31-modifier-directive-consistency-audit.md)）: `List.map` / `List.filter` / `cmp.sort_by` の handwritten Go implementation がcallbackを保持しないことを確認し、`.gomi` へ `//gom:noescape ... 0` を足した。Scope 内利用の regression test を追加した（[検証](docs/sketch/2026-12-31-wave116-lane-e-stdlib-noescape-verify.md)）
- [x] **MODAUDIT-ROLEMETHOD-1 `//gom:role-method` の mismatch を警告する**（依存なし、[監査](docs/sketch/ja/2026-12-31-modifier-directive-consistency-audit.md)）: staleness guard の `<name>` typo、payload なし、対象が `@method` でない場合に、少なくとも main module `.gomi` で W0011 warning を出す。`gom info` の prior interface 読み込みでも報告し、再生成で directive が消える前に気付けるようにした（[検証](docs/sketch/2026-12-31-wave116-lane-g-directive-warnings-verify.md)）
- [x] **MODAUDIT-DIRECTIVE-WARN-1 malformed/misplaced directive の診断を整理する**（依存なし、[監査](docs/sketch/ja/2026-12-31-modifier-directive-consistency-audit.md)）: file kind / attachment / target mismatch を W0009、payload typoやguard mismatch を W0010、embed head token boundary と連続する 2 個目 attribute の E0101 message を実装した（[decision](docs/decisions/2026-12-31-directive-metadata-warnings.md)、[検証](docs/sketch/2026-12-31-wave116-lane-g-directive-warnings-verify.md)）

### examples

### ドキュメント

- [x] **MODAUDIT-SPEC-1 modifier 関連 spec のずれを修正する**（依存なし、[監査](docs/sketch/ja/2026-12-31-modifier-directive-consistency-audit.md)）: `@extern let` 許可、`@tailrec` body 内限定、directive index、attribute cardinality、panic install timing、anonymous record type、grammar/eval doc を現行仕様へ揃えた（[検証](docs/sketch/2026-12-31-wave116-lane-f-modifier-docs-verify.md)）

### 計測



### 開発基盤

- [ ] **EDITOR-SURFACE-UPDATE-1 エディタ側の拡張をsurface inventoryへ追従させる**（依存: GOSURFACE-INVENTORY-1）: inventory schemaとCLI出力を確定したあと、対象となるeditor拡張と更新範囲を特定し、compiler-owned surface情報を利用する側の表示・連携を更新する。schema確定前にeditor拡張から安定依存を作らない

### P0 Go 出力の実現可能性の検証

完成したコンパイラを作る工程ではない。Gom 構文からの自動変換はなくてよく、各案の Go 実装を手書きし、ビルド・ベンチマーク・Go からの使いやすさを比べる。実験コードは `experiments/p0/<topic>/` に置き、結果は [docs/sketch/](docs/sketch/) にレポートとして書いてから decisions を更新する。各タスクは独立で、すべて並列に進められる。

### P1 最小の型付き言語

中間表現の型（P1-1, P1-2）を先に固めれば、以降の各フェーズは手書きの入力（AST や IR のリテラル）でテストしながら並列に実装できる。フェーズ間の依存は一方向（`syntax` → `resolve` → `check` → `pattern` → `lower` → `codegen`）。

### P3 Go 相互運用の本格実装

Go 相互運用を変えたら両方向（Gom → Go、Go → Gom）のテストを足す。`nil`、スライス、named type、interface を忘れない。

## Bugs

（見つけたバグはここに `- [ ]` で足す）
