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

- [ ] **DMMF-1 DMMF 的なコードが `.gomi` と modifier を使って実際に書けるか検証する**: [fit レポート](docs/sketch/ja/2026-11-26-dmmf-order-taking-fit.md)（監査: [wave48 lane H](docs/sketch/2026-11-27-wave48-lane-h-dmmf-fit-audit.md)）は紙面＋小さい probe で「書ける/代替/不足」を判定済みだが、OrderTaking 相当の bounded context を `.gomi` 非公開・`@extern`/`@method` 等の modifier・JSON DTO・panic capture adapter まで含むまとまった形で書いた記録はない。`experiments/dmmf-fit/` を拡張するか別途 module を立て、9 点の摩擦（record literal 推論・型名 module 相当・friend visibility・traverse helpers・panic capture・JSON tagged union・exact decimal・constructor 名衝突・zero value bypass）が実作業でどこまで残るかを確かめる

### ドキュメント

- [x] **GUIDE-DIST-1 `gom-agent-guide` の配布対象と compiler repo 開発向け記述を分離する**: 現在の skill には Gom repository 内で compiler 開発する前提の記述（repo layout、compiler checks、内部ハーネス）が混ざる。`gom` コマンドとして publish された環境で使うエージェント向け説明書として、配布に残す言語/ツール利用知識と repo 専用 knowledge の分離基準・配置を整理する（[decision](docs/decisions/2026-11-30-guide-dist-split.md)、[実験](docs/sketch/2026-11-30-guide-dist-experiment.md)、issue #401）
- [ ] **IDIOMATIC-1 idiomatic-gom skill を作る**（依存: なし、wave66 lane B で採択）: なぜ Gom で書くか、設計・意思決定の思考、sum types + exhaustive pattern matching、nil safety、performance caveats を扱う利用者向け skill を作る。compiler 内部 guide と分離し、言語仕様は変えない
- [ ] **TUTHTML-3 tutorial HTML を GitHub Pages で公開する**（依存: TUTHTML-2、wave66 lane C で採択）: generated static site を commit せず、main branch への push 時に CI で生成して Pages artifact として deploy する最小経路を実装する。custom domain/versioned archive/external static site dependency は入れない

- [ ] **D-3 `README.md` を書く**: first-read の user-facing README として、言語の概要・compiler 入手/ビルド・最短 `gom run` / `gom init` quick start・主要ツール群・ドキュメント/examples への link map を載せる。module/publish story の詳細は D-4 へ残す（[分割境界](docs/decisions/2026-11-30-d3-d4-split-boundary.md)）。**プロジェクト終盤に書く** — 機能が増えるたびに更新対象になるのを避けるため、内容が安定してから一括で書く（ユーザー指定）。PR #3 で英語 README の初版は入ったが、十分性の最終判定は終盤に行う
- [ ] **D-4 tutorial/examples の module 配置の最終整理**: tutorial/examples が repository 内教材・copy template・publishable module example のどれを主役にするか、generated `.go` commit/ignore、external dependency、実 publish/versioning、multi-package/workspace、`gom init` advanced semantics を最終確認する。**D-3 と同程度の後の作業**（[分割境界](docs/decisions/2026-11-30-d3-d4-split-boundary.md)、ユーザー指定。2026-11-26 に stale な前提を修正）

### 計測

- [ ] **BENCH-4 invalid variant fallback の inline cost を下げる**（依存: BENCH-3、wave66 lane A で採択）: generated match の direct call inline を阻害している invalid variant fallback を調べ、cold helper / cheaper panic path / 生成形の小さい修正と before/after benchmark を入れる。match lowering 全面や benchmark suite 拡張は入れない


### P0 Go 出力の実現可能性の検証

完成したコンパイラを作る工程ではない。Gom 構文からの自動変換はなくてよく、各案の Go 実装を手書きし、ビルド・ベンチマーク・Go からの使いやすさを比べる。実験コードは `experiments/p0/<topic>/` に置き、結果は [docs/sketch/](docs/sketch/) にレポートとして書いてから decisions を更新する。各タスクは独立で、すべて並列に進められる。

### P1 最小の型付き言語

中間表現の型（P1-1, P1-2）を先に固めれば、以降の各フェーズは手書きの入力（AST や IR のリテラル）でテストしながら並列に実装できる。フェーズ間の依存は一方向（`syntax` → `resolve` → `check` → `pattern` → `lower` → `codegen`）。

### P3 Go 相互運用の本格実装

Go 相互運用を変えたら両方向（Gom → Go、Go → Gom）のテストを足す。`nil`、スライス、named type、interface を忘れない。


## Bugs

（見つけたバグはここに `- [ ]` で足す）

- [ ] **CLI help の identity と positional args を整備する**: `gom -h` は言語の identity（Go へのトランスパイラ、ML 系構文）と `gom explain` が例付きカタログを出すことへの誘導を持たない。`gom info -h` 等のサブコマンド usage は flag のみで positional arg を説明せず、`gom info <stdlib 短名>` 形は help から発見不能（クリーン環境実験で無スキルエージェントが「メンバ一覧を出す術がない」と誤結論 — [実験](docs/sketch/2026-11-30-guide-dist-experiment.md)、issue #401）。PR #402 で `gom -h` に identity + discovery pointer、`gom info -h`/`gom explain -h` に positional arg の説明を追加済み — 残りは他サブコマンド（build/check/test/run/fmt/fix/list/schema/dump/init）の positional 記述と arm5 実験結果の評価
- [ ] **`gom info` の stdlib 短名 inspection がビルド機の絶対パスを出力する**: 埋め込み stdlib `.gomi` の表示パスにビルドホストの絶対パスが出る — 配布バイナリでは環境リーク相当（実験で観測、issue #401）
- [ ] **module 外 `gom run` / `gom init` が未公開ローカルビルドで失敗する**: scratch module が `require github.com/podhmo/gom` に HEAD の pseudo-version を書くため、未 publish のバイナリ + オフライン環境では `go mod download` が 404/接続失敗になる（実験で観測、issue #401）
- [ ] **`TestBuildRejectsDanglingSymlinkOutputCollision` が macOS で失敗する**: main のクリーンな状態でも `gom build` が collision rejection せず exit 0 になる（cmd/gom/cli_test.go:795、dangling symlink の扱いが環境依存か要調査）
