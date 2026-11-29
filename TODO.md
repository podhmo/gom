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

- [ ] **E0201-5 bare constructor typo candidate の owner shadowing filter を実装する**（依存: なし）: constructor symbol に owner type symbol metadata を持たせ、bare candidate では owner type が visible な constructor だけを残す。builtin/local/imported constructor、shadowing positive/negative fixture、lane B との helper 共有を含める。qualified candidate の責任分界は変えない（[decision](docs/decisions/2026-11-28-bare-constructor-shadowing.md)、[調査](docs/sketch/2026-11-28-wave59-lane-e-ctor-shadowing-verify.md)）

- [ ] **E0201-4 import 追加 safe fix を実装する**（依存: なし）: 未 import stdlib module candidate に default short-name import の safe fix を付ける。canonical sort、import なしファイル、leading comment ownership、alias/重複 import 抑止、複数 diagnostic 同時適用の dedup/ordering、positive/negative fixture を含める（[decision](docs/decisions/2026-11-28-import-addition-safe-fix.md)、[調査](docs/sketch/2026-11-28-wave59-lane-d-import-safe-fix-verify.md)）

- [x] **DIAG-3 E0401 provenance を call argument へ広げる**（依存: なし、**wave59 lane C として採択**）: statically resolved な Gom `fn` / constructor の明示 monomorphic parameter annotation を対象に、flattened index `pi` から declaration span を引き、通常 application の mismatch へ `expected type declared here` label を付ける。curried/labeled/partial/spread、 imported `.gomi`、positive/negative fixture、generic parameter exclusion を含める。Go callee・function value・`@method` call は対象外（[decision](docs/decisions/2026-11-28-e0401-call-argument-provenance.md)、[調査](docs/sketch/2026-11-28-wave58-lane-e-call-argument-provenance-verify.md)、[実装検証](docs/sketch/2026-11-28-wave59-lane-c-call-provenance-verify.md)）

- [x] **E0201-3 constructor fallback typo の候補表示を実装する**（依存: なし、**wave59 lane B として採択**）: `Option.Som` の module member miss fallback と `Shape.Circl` / `pkg.Shape.Circl` の direct type-qualified miss で、実際の owning type constructor table から OSA 距離 1 の候補を最大 3 件 note/data に出す。module table との合并 dedup（module table 上の同名が constructor candidate を隠す）、kind filter、text/JSON fixture、shadowing regression を含める。bare constructor shadowing metadata と safe fix は対象外（[decision](docs/decisions/2026-11-28-e0201-ctor-fallback-candidates.md)、[調査](docs/sketch/2026-11-28-wave58-lane-d-ctor-fallback-candidates-verify.md)、[実装検証](docs/sketch/2026-11-28-wave59-lane-b-ctor-fallback-verify.md)）

- [x] **P5-4 goroutine panic reporting policy を実装する**: `go {}` / `Task.spawn` root に observer-only report を入れ、report schema・process-wide install/default no-op（未設定時は recover wrapper 自体を省略）・bounded 1-line message・policy panic fallback・`Task.await` 二重報告抑制を実装する。Go library 内部 goroutine と fatal runtime error は対象外（[decision](docs/decisions/2026-11-28-goroutine-panic-reporting-policy.md)、[調査](docs/sketch/2026-11-28-wave58-lane-b-panic-reporting-verify.md)、[実装検証](docs/sketch/2026-11-28-wave59-lane-a-panic-reporting-verify.md)）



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
