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

- [x] **contradictory private claim落下時にwarningを出す** — `.gomi`でpublic宣言と矛盾する`//gom:private` claimが現在はwarningなしで落ちる。accidental public blockが先に生成された状態へ後からclaimを足すと、memberはpublicのままなのにprivateだと思い込み、依存側で`undefined type`連鎖まで進みうる。W0005の兄弟として新しいwarning（またはW0005範囲拡張）+ spec/`gom info`の挙動注記。根拠: [goparser struct-field再現](https://github.com/podhmo/gom-usecases/blob/main/docs/sketch/ja/2026-12-05-goparser-struct-field-modernization.md)

### examples

### ドキュメント

- [x] **goparserのparser-internal witness/treeパターンをidiomatic-gom guideへ反映する** — sentinelの代わりのroot witness（type assertion/composite head/typeparam shape）、broad internal treeをboundaryまで運ぶ形（SimpleStatement/ParamType）、小さなstate sum type（SyncState）。eager position projectionとwitness widthのperformance上の落とし穴も併記する。根拠: gom-usecases `docs/sketch/ja` 2026-12-05 series

### 計測

- [x] **deep immutable treeでのwitness width + position projection costを計測する** — goparser composite-head再現: 全`ParsedExpr`構築でのeager `ast.expr_pos`計算がbinary-chain nesting testを時間内に終わらなくし、lazy/conditional positionで解消した。`bench/`へdeep binary chain + witness field数を増やすシナリオを足し、codegenのrecord copy/projection costを可視化する。結果はidiomatic-gom performance guideへ反映する。根拠: [composite-head-witness](https://github.com/podhmo/gom-usecases/blob/main/docs/sketch/ja/2026-12-05-goparser-composite-head-witness.md) + [typeparam-witness](https://github.com/podhmo/gom-usecases/blob/main/docs/sketch/ja/2026-12-05-goparser-typeparam-witness.md)

- [x] **PR CIでouter `go test`の`-count=1`を外す** — PRとmain pushでtest commandを分け、PR側はtest result cacheを使い、main push側はrace/schedule auditとして`-count=1`を残す。workflow commentのstaleなopen question説明も同時に更新する（wave93 lane B残件、[decision](docs/decisions/2026-12-05-ci-test-cache-race-boundary.md)）

### 開発基盤

- [ ] **fuzz advisoryをmain push + 週次scheduleへ絞るworkflow変更を入れる** — PR既定実行をやめ、issue起票条件をscheduleへ広げる。`FUZZTIME=25s`は維持。wave94 lane D decision実装（[decision](docs/decisions/2026-12-05-fuzz-advisory-frequency.md)）

### P0 Go 出力の実現可能性の検証

完成したコンパイラを作る工程ではない。Gom 構文からの自動変換はなくてよく、各案の Go 実装を手書きし、ビルド・ベンチマーク・Go からの使いやすさを比べる。実験コードは `experiments/p0/<topic>/` に置き、結果は [docs/sketch/](docs/sketch/) にレポートとして書いてから decisions を更新する。各タスクは独立で、すべて並列に進められる。

### P1 最小の型付き言語

中間表現の型（P1-1, P1-2）を先に固めれば、以降の各フェーズは手書きの入力（AST や IR のリテラル）でテストしながら並列に実装できる。フェーズ間の依存は一方向（`syntax` → `resolve` → `check` → `pattern` → `lower` → `codegen`）。

### P3 Go 相互運用の本格実装

Go 相互運用を変えたら両方向（Gom → Go、Go → Gom）のテストを足す。`nil`、スライス、named type、interface を忘れない。

## Bugs

（見つけたバグはここに `- [ ]` で足す）

- [x] **[bug] lambda返り値のscope escape解析がnil pointerでpanicする**: `fn a()->A=(fn()->Scope.defer A)` 形で、`check.escape` の `escWalk` がnil参照panicする。compilerはinvalid inputでもpanicせずdiagnosticを返す必要がある。wave93 closeout検証中のlocal fuzz detection（corpus `internal/build/testdata/fuzz/FuzzCompile/c7d6f091ed59ecc3`）
