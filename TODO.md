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

- [x] **GOFUNC-DEFERRED-SEED-1 deferred member applicationで`Go.funcN` inline lambdaの期待型seedを通す**（依存: なし、wave117 lane Aとして採択）: 直接の`Go.funcN` inline lambda conversionをreplayまで遅らせ、settled Go method signatureのexpected typeでcheckし直すようにした。逆方向propagation、callback result propagation、general constraint inferenceはscope外のまま（[decision](docs/decisions/2027-01-01-deferred-gofunc-seed.md)、[検証](docs/sketch/2027-01-01-wave117-lane-a-deferred-seed-verify.md)）
- [x] **GOMETHOD-INT-WIDTH-1 `@method` resultのinteger width narrowingをdecisionする**（依存: なし、wave117 lane Bとして採択）: 現行写像を維持し、result conversionがtarget width依存のGo conversionであることをspec/guideへ明記した。warning、target依存reject、`Go.Int`系全面移行は不採用。parameter側、general integer inference、`Go.Int` default化はscope外のまま（[decision](docs/decisions/2027-01-01-method-int-width-result.md)、[検証](docs/sketch/2027-01-01-wave117-lane-b-method-int-width-verify.md)）
- [x] **GOMETHOD-TEMP-RECEIVER-1 temporary receiverへのpointer method呼び出しをdecisionする**（依存: なし、wave117 lane Cとして採択）: 現行semanticsを維持し、Unit-result pointer methodを`Ptr`でないtemporary receiverへ呼ぶ直接method callをW0503で警告するようにした。1-field record representationやcross-package method call surfaceはscope外のまま（[decision](docs/decisions/2027-01-01-temp-receiver-pointer-method.md)、[検証](docs/sketch/2027-01-01-wave117-lane-c-temp-receiver-verify.md)）
- [x] **GOMI-MALFORMED-DIRECTIVE-PRESERVE-1 malformed known directiveのregeneration preservationをdecisionする**（依存: なし、wave117 lane Dとして採択）: payload / guard / 付着 / 対象宣言が壊れた登録済みinterface directiveをwarning付きでpositional verbatim保存するようにした。file kind不一致directiveは保持しない。directive意味の再設計、legacy private claim reader削除、unknown `.go` directive全般の警告はscope外のまま（[decision](docs/decisions/2027-01-01-gomi-malformed-directive-preserve.md)、[検証](docs/sketch/2027-01-01-wave117-lane-d-malformed-directive-verify.md)）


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
