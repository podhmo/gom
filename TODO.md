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

- [x] **PATTERN-STRING-LITERAL-NORMALIZE-1 同値string literalのpattern normalizationをdecisionする**（依存: なし、wave114 lane Bとして採択）: escape decode後の意味値で正規化し、written spellingの違いはcoverage keyを分けないことを決めた。`"\012"`はNUL + `"12"`として扱い、escape規則やchar/byte literal追加は変更しない（[decision](docs/decisions/2026-12-30-string-literal-pattern-normalization.md)、[検証](docs/sketch/2026-12-30-wave114-lane-b-string-literal-pattern-verify.md)）
- [x] **GOINFO-INTRINSIC-INSPECTION-1 intrinsic inspection残件をnarrow implementationで解消する**（依存: なし、wave114 lane Cとして採択）: `gom info Go`のnamespace indexと`Go.FuncN` / `Go.funcN` / `Go.fnN`の最小detailを、`row <kind> <name> - <summary>`のread-only synthetic inspectionとして実装した。surface inventory統合、汎用inspection再設計、`gom inspect`拡張、compiler intrinsic全般catalogはscope外（[decision](docs/decisions/2026-12-30-go-intrinsic-info-inspection.md)、[検証](docs/sketch/2026-12-30-wave114-lane-c-go-intrinsic-info-verify.md)）
- [ ] **GOMI-POSITIVE-ONLY-PROJECT-ROLLOUT-1 positive-only対応release後にselfishとgom-usecasesへprivate claim migrationをrolloutする**（依存: positive-only defaultを含むrelease採番）: project toolchainを先に更新し、selfish（`pkg/commithistory/history` → `pkg/commithistory` → `internal`）、gom-usecases/goparser（`ast` / `scanner` → `parser`）、gom-usecases残件の順で `gom info --drop-private-claims` を適用する。legacy claim reader削除はfirst-party migrationと告知確認後の別wave（[decision](docs/decisions/2026-12-30-gomi-positive-only-default-rollout.md)、[runbook](docs/ja/release-runbook.md)）
- [ ] **GOSURFACE-INVENTORY-1 compiler-owned structured Go surface inventoryをprototypeする**（依存: なし、wave113 lane A残件）: deterministic JSONをcanonical outputとし、type / record-field / package-level member / method / generated-internal rowを分類する。receiver type visibility、`.gomi` package-function visibility、method oracle state、generated Go package-level functionとreceiver methodを1つのmethod matrixへ載せ、synthetic matrix fixtureで固定する。露出は最小CLI surfaceを1つ選び、schemaはlane内で確定する（[audit](docs/sketch/2026-12-30-wave113-lane-a-surface-report-audit.md)）
- [ ] **GOSURFACE-REPARSE-ORACLE-1 generated Go reparseをsurface inventoryのintegration oracleにする**（依存: GOSURFACE-INVENTORY-1、wave113 lane A残件）: compiler-owned inventoryとgenerated Goの物理surfaceを突合し、handwritten additive symbolを`origin=handwritten`として最小検出する。完全な型情報joinやAPI diff gateはscope外（[audit](docs/sketch/2026-12-30-wave113-lane-a-surface-report-audit.md)）


### examples

### ドキュメント

- [ ] **DOC-POSITIVE-ONLY-RELEASE-FLOOR-1 positive-only対応release採番時にtoolchain下限を具体versionへ更新する**（依存: なし、wave109 lane F残件、wave114 lane Aとして採択）: 現在の下限は「positive-only regenerationを含む最初のrelease / 両flagを持つsource build」としてspec/guide/W0008へ記録済み。次回release採番時に、そのversionが下限であることをREADME・guide・必要ならW0008 explanationへ明記する（[lane F検証](docs/sketch/2026-12-29-wave109-lane-f-private-claim-migration-verify.md)）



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
