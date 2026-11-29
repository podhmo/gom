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

- [ ] **TUT-1 既存 tutorial step の freshness を修正する**（依存: なし、**wave61 lane A として採択**）: step 5 の stale な stdlib List 記述を直し、step 14/19/20/10 に wave25–59 の必要な user-visible delta を小さく追加する。record literal/context inference は lane B に分離する（[prompts](docs/sketch/2026-11-29-wave61-prompts.md)、[decision](docs/decisions/2026-11-29-tutorial-examples-freshness.md)）

- [ ] **TUT-2 record literal/context inference を step 5 へ追加する**（依存: TUT-1、**wave61 lane B として採択**）: 型名前置 record literal、same-shaped record の E0407 回避、静的 expected type による bare literal、constructor application 優先の境界を step 5 で教える（[prompts](docs/sketch/2026-11-29-wave61-prompts.md)）

- [ ] **TUT-3 stdlib `str` の短文 tutorial step を追加する**（依存: TUT-2、**wave61 lane C として採択**）: byte length/get/slice/runes、byte index 前提、invalid UTF-8 の U+FFFD、Go `strings` との使い分けを新規 step で教える（[prompts](docs/sketch/2026-11-29-wave61-prompts.md)）

- [ ] **TUT-4 panic observer の advanced tutorial step を追加する**（依存: TUT-3、**wave61 lane D として採択**）: `Panic.install`、JSON Lines report、rethrow、Task 二重報告抑制、plaintext panic が混ざる境界を新規 step で教える。capture API は入れない（[prompts](docs/sketch/2026-11-29-wave61-prompts.md)、[運用検証](docs/sketch/2026-11-29-wave60-lane-e-panic-operations-verify.md)）

- [ ] **TUT-5 multi-file / `.gomi` / tooling capstone tutorial step を追加する**（依存: TUT-4、**wave61 lane E として採択**）: library package + `.gomi` + main package で abstract record invariant、`gom info`、依存 emit を通し、`@extern` は最小 shim 1 つに限定する（[prompts](docs/sketch/2026-11-29-wave61-prompts.md)）

- [ ] **E0201-4 import 追加 safe fix を実装する**（依存: なし）: 未 import stdlib module candidate に default short-name import の safe fix を付ける。canonical sort、import なしファイル、leading comment ownership、alias/重複 import 抑止、複数 diagnostic 同時適用の dedup/ordering、positive/negative fixture を含める（[decision](docs/decisions/2026-11-28-import-addition-safe-fix.md)、[調査](docs/sketch/2026-11-28-wave59-lane-d-import-safe-fix-verify.md)）

- [ ] **DIAG-4 diagnostic free text を text renderer で sanitize する**（依存: TUT-5、**wave61 lane F として採択**）: `message` / `details` / `notes` / fix title / label message に入る terminal-active control character を source snippet と同じ visible replacement へ通す。note/fix title の newline 規則と tab 展開を red-first fixture で決め、E0603 struct tag 経路の end-to-end fixture を含める。JSON payload と `data` は変えない（[decision](docs/decisions/2026-11-29-diagnostic-text-sanitization.md)、[調査](docs/sketch/2026-11-29-wave60-lane-d-text-sanitization-verify.md)）

### 開発基盤 / review tooling

- [ ] **[task] spec fixture の machine-local path を repo check で拒否する**: `testdata/**/*.expected.json` の `span.file` と nested label/fix edit span の file 系 field を JSON scan し、`/home/`・`/tmp/`・checkout 固有の absolute path を拒否する。positive/negative canary を用意し、`make check` / CI へ組み込む。path-like field の exact set は実装時に fixture schema へ合わせる（[調査](docs/sketch/ja/2026-11-29-wave-pitfalls-investigation.md)、[ドラフト](docs/sketch/ja/2026-11-29-pitfall-review-checklist-draft.md)）



### owner improvement ideas audit 由来（[PR #256](https://github.com/podhmo/gom/pull/256)、[audit](docs/sketch/2026-11-26-wave48-lane-g-owner-ideas-audit.md)）

- [ ] **[task] 値表示を rt の単一実装へさらに寄せる**: wave47 lane A の runtime renderer 共通化を前提に、eval 独自の表示・整数幅・float32 丸め・structural equality を rt 公開関数へ寄せ、eval 側は評価順・pattern 振分け・部分適用の oracle に絞る
- [ ] **[task] 生成コードの benchmark 基盤**: `bench/` に代表的な gom/手書き Go のペアを置き、`go test -bench` の比率を記録する。回帰警告の閾値や CI 実行は導入時に決める

### ドキュメント

- [ ] **D-3 `README.md` を書く**: 言語の概要・ビルド/実行の quick start・ツール群（`gom build`/`check`/`fmt`/`info`）・ドキュメントへの導線（spec/design/tutorial）を載せる。**プロジェクト終盤に書く** — 機能が増えるたびに更新対象になるのを避けるため、内容が安定してから一括で書く（ユーザー指定）。PR #3 で英語 README の初版は入ったが、十分性の最終判定は終盤に行う
- [ ] **D-4 tutorial/examples の module 配置の最終整理**: tutorial の章別 go.mod は削除済みで、現行は repository root の go.mod + test/run 時の scratch module 合成。examples/tutorial が利用者からどう見えるかを決める終盤に、quick start・`gom init` 要否・外部依存の扱いと合わせて最終確認する。**D-3 と同程度の後の作業**（ユーザー指定。2026-11-26 に stale な前提を修正）

### P0 Go 出力の実現可能性の検証

完成したコンパイラを作る工程ではない。Gom 構文からの自動変換はなくてよく、各案の Go 実装を手書きし、ビルド・ベンチマーク・Go からの使いやすさを比べる。実験コードは `experiments/p0/<topic>/` に置き、結果は [docs/sketch/](docs/sketch/) にレポートとして書いてから decisions を更新する。各タスクは独立で、すべて並列に進められる。

### P1 最小の型付き言語

中間表現の型（P1-1, P1-2）を先に固めれば、以降の各フェーズは手書きの入力（AST や IR のリテラル）でテストしながら並列に実装できる。フェーズ間の依存は一方向（`syntax` → `resolve` → `check` → `pattern` → `lower` → `codegen`）。

### P3 Go 相互運用の本格実装

Go 相互運用を変えたら両方向（Gom → Go、Go → Gom）のテストを足す。`nil`、スライス、named type、interface を忘れない。

## Bugs

（見つけたバグはここに `- [ ]` で足す）
