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

- [x] **CACHE-TRUST-MODEL-1 build cache hit時の信任modelをdecisionする**（依存: なし、wave118 lane Aとして採択）: generated outputはSHA-256 byte hash一致時だけcache hitとし、warning replayはせず、compile-time Go resolutionでは`-mod=mod`をreadonlyへ寄せるようにした。cache shard内並行干渉、CI cache population、generated outputの内容的検証全般はscope外のまま（[decision](docs/decisions/2027-01-01-build-cache-trust-model.md)、[検証](docs/sketch/2027-01-01-wave118-lane-a-cache-trust-verify.md)）
- [x] **GOMI-MALFORMED-DIRECTIVE-SCANNER-1 malformed directiveのscanner消費とwarning semanticsを揃える**（依存: なし、wave118 lane Bとして採択）: warning済みmalformed lineをscannerへ供給せず、`mutable` / indexed directive scannerがtarget declaration kindとguard名を確認するようにした。canonical carryは発生しないためdedup規則は追加しない。directive意味の再設計、legacy private claim reader削除、unknown `.go` directive全般の警告はscope外のまま（[decision](docs/decisions/2027-01-01-malformed-directive-scanner-semantics.md)、[検証](docs/sketch/2027-01-01-wave118-lane-b-malformed-directive-scanner-verify.md)）
- [x] **W0503-INDIRECT-COVERAGE-1 W0503をmethod value / alias経由callへ広げるかdecisionする**（依存: なし、wave118 lane Cとして採択）: temporary receiverからcaptureしたmethod valueのwhole-symbol alias経由callをW0503へ追加し、warning位置をreceiver capture、同一method valueを1件へdedupするようにした。parameter / callback / aggregate / closure capture経由、bound value semantics、1-field record representation、cross-package method surfaceはscope外のまま（[decision](docs/decisions/2027-01-01-w0503-indirect-coverage.md)、[検証](docs/sketch/2027-01-01-wave118-lane-c-w0503-indirect-verify.md)）
- [x] **STDLIB-SURFACE-LABELS-1 stdlibの公開helperとnon-leading label migrationをdecisionする**（依存: なし、wave118 lane Dとして採択）: 内部helper 7個を`.gomi`とgenerated Go exported surfaceから外し、`str.slice` / `List.range` / `List.fold` / `cmp.member` / 辞書合成関数群をlabel migrationした。`List.append`はall-labeled、`List.rev_append`はaccumulator shape維持。consumer全般の自動migrate toolはscope外のまま（[decision](docs/decisions/2027-01-01-stdlib-surface-labels.md)、[検証](docs/sketch/2027-01-01-wave118-lane-d-stdlib-surface-verify.md)）

### examples

### ドキュメント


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
