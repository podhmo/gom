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

- [x] **GOMETHOD-CROSS-PACKAGE-CALL-1 `@method`操作のcross-package Gom call surfaceをdecisionする**（依存: なし、wave122 lane Dとして採択）: cross-package call surfaceは`.gomi`のpositive `@method` declarationが公開するordinary package-level functionとし、receiver method call構文と自動公開は導入しない。abstract receiverをmethod contractへ載せられるようにし、positive / role-method / absenceの三状態をcanonicalにした。lowercase emit、generated Go physical hiding、external interfaceのmethod set全般はscope外（[decision](docs/decisions/2027-01-02-gom-method-cross-package-call-surface.md)、[検証](docs/sketch/2027-01-02-wave122-lane-d-method-call-surface-verify.md)）
- [x] **GOMETHOD-ONEFIELD-RECEIVER-1 1フィールドrecordの`@method` receiver表現をdecisionする**（依存: なし、wave122 lane Eとして採択）: interface underlyingへ潰れる1フィールドrecordの`@method` receiver制約をrepresentation契約として維持し、named record wrapper化と`@method` receiver用途だけのwrapper化は採用しない。canonical workaroundはmulti-field record wrapperとし、E0420にworkaround message / structured dataを載せた。general record representationやcross-package method call surfaceはscope外（[decision](docs/decisions/2027-01-02-onefield-method-receiver-representation.md)、[検証](docs/sketch/2027-01-02-wave122-lane-e-onefield-method-receiver-verify.md)）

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

- [ ] **GOMETHOD-POINTER-UNDERLYING-1 `@method` receiverのpointer underlyingを前段診断へ寄せる**（依存: なし）: `type P = { x: Ptr Int }`のような1フィールドrecordは`type p *int64`にemitされ、`@method`を付けるとGoの`invalid receiver type`になる。interface-underlying caseと同様にE0420で弾き、必要ならmulti-field record wrapper workaroundを示す（[implementation gap](docs/implementation-gaps.md)、[wave122 round](docs/sketch/2027-01-02-wave122-round.md)）
