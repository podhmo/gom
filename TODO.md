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

- [x] **GOAST-2 `Go.conv` の浅い `List T` ↔ `Go.Slice T` で Gom宣言要素を許す**: 要素型が同じ Gom 型なら `Ptr <Gom type>` や宣言型でもcopy変換できるようにする。nested conversionや要素 coercionは対象外。spec fixtureとGo→Gom/Gom→Go双方のtestを足す（依存: なし）。修正・検証は [wave77 lane P2検証](docs/sketch/2026-12-03-wave77-lane-p2-goast2-verify.md)
- [x] **GOAST-3 `Go.Slice.append` / `Go.Map.entries` の操作面を追加する**: 設計は [go-primitive-surface-ownership](docs/decisions/2026-12-03-go-primitive-surface-ownership.md)。entries順序は unspecified としてspecとguideへ明記する（依存: なし）。修正・検証は [wave77 lane P3検証](docs/sketch/2026-12-03-wave77-lane-p3-goast3-verify.md)

### examples


### ドキュメント





### 計測



### P0 Go 出力の実現可能性の検証

完成したコンパイラを作る工程ではない。Gom 構文からの自動変換はなくてよく、各案の Go 実装を手書きし、ビルド・ベンチマーク・Go からの使いやすさを比べる。実験コードは `experiments/p0/<topic>/` に置き、結果は [docs/sketch/](docs/sketch/) にレポートとして書いてから decisions を更新する。各タスクは独立で、すべて並列に進められる。

### P1 最小の型付き言語

中間表現の型（P1-1, P1-2）を先に固めれば、以降の各フェーズは手書きの入力（AST や IR のリテラル）でテストしながら並列に実装できる。フェーズ間の依存は一方向（`syntax` → `resolve` → `check` → `pattern` → `lower` → `codegen`）。

### P3 Go 相互運用の本格実装

Go 相互運用を変えたら両方向（Gom → Go、Go → Gom）のテストを足す。`nil`、スライス、named type、interface を忘れない。


## Bugs

（見つけたバグはここに `- [ ]` で足す）

- [x] **GOMI-PTR-PAYLOAD `gom info` が sum variant payload `(Ptr T)` の括弧を落とす**: `type X = | A (Ptr Y)` を持つ package で `gom info -o -` が `| A Ptr Y` を出力し、再読み込みすると `Ptr takes 1 type argument(s), got 0` になる。`gom info` の出力は compile 可能な interface draft でなければならない。再現と分類は [wave76 lane G1監査](docs/sketch/2026-12-03-wave76-lane-g1-goast-audit.md)、修正・検証は [wave77 lane B1検証](docs/sketch/2026-12-03-wave77-lane-b1-gomi-ptr-payload-verify.md)（依存: なし）
