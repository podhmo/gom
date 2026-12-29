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

- [ ] **GOIMPORT-TYPEPARAM-UNION-1 type parameterを含むunion constraintの対応範囲をdecision/prototypeする**（依存: なし、wave108 lane Aとして採択）: `ui.For`の`ListValue[T]`のようにtype parameterをunionへ混ぜるconstraintについて、bridge側concrete instantiateを正とするか、slice+callback中心の限定的なconstraint評価をcompilerへ入れるかを決める。type set評価全般やmethod set/交叉/general unionへは広げない（[prompts](docs/sketch/2026-12-29-wave108-prompts.md)、[gom#743](https://github.com/podhmo/gom/issues/743)）
- [ ] **GOIMPORT-RAW-INT-CONSTRAINT-1 raw Go `int`をgeneric constraintのtype argumentへ選べるようにするかdecision/実装する**（依存: なし、wave108 lane Bとして採択）: `Go.Int`相当をユーザーが綴れるようにするか、generic type argument位置だけraw intを選ぶexplicit conversion/annotationを用意するか、現行の出力Go型基準を維持するかを決める。integer literal全体の型推論や`Int`既定表現は変えず、`Gap`相当のfixtureで`int`/`int64`両constraintを固定する（[prompts](docs/sketch/2026-12-29-wave108-prompts.md)、[gom#743](https://github.com/podhmo/gom/issues/743)）
- [ ] **GOIMPORT-FLOAT32-1 `float32`の公開面をdecision/実装する**（依存: なし、wave108 lane Cとして採択）: raw `float32`を第一級型として公開するか、Go境界だけ`Float`からの明示変換を許すか、現行制約を維持するかを決める。`Float`既定幅や算術仕様の再設計は入れず、eval/codegen/表示の幅semanticsをfixtureで固定する（[prompts](docs/sketch/2026-12-29-wave108-prompts.md)、[gom#743](https://github.com/podhmo/gom/issues/743)）
- [ ] **W0501-CALLEE-CONTRACT-1 W0501をcallee側non-mutating contractで絞るかdecision/実装する**（依存: なし、wave108 lane Dとして採択）: calleeまたは`.gomi`側にnon-mutating/ownership transferの契約を宣言できるようにするか、現行のcaller抑制を正とするかを決める。boundary mutation contract一般やslice copy最適化は入れない（[prompts](docs/sketch/2026-12-29-wave108-prompts.md)、[gom#743](https://github.com/podhmo/gom/issues/743)）
- [ ] **GOMI-POSITIVE-ONLY-1 positive-only regenerationをprototypeする**（依存: なし、wave候補）: draft decisionに従い、再生成が公開集合・型の抽象性・method契約を保存し、新規メンバを自動公開もprivate claim生成もしないopt-in実装を作る。stale claim drift時の再公開防止と、公開signatureが非公開型を必要とするときの診断・更新停止（absenceベースの参照解析を含む）も対象。selfish・goparserで公開API同一性・内部変更無差分・冪等を検証する（[decision draft](docs/decisions/2026-12-17-gomi-positive-only-regeneration.md)、[memo](docs/sketch/ja/2026-12-17-absence-private-sufficiency.md)、[gom#734](https://github.com/podhmo/gom/issues/734)）
- [ ] **GOMI-PRIVATE-CLAIM-MIGRATION-1 private claim廃止のexplicit migrationを実装する**（依存: GOMI-POSITIVE-ONLY-1）: `--drop-private-claims`相当の明示的な移行コマンドと、移行前後で公開API（名前集合・signature・抽象性・method契約）が同一であることの検査。旧バージョン`gom info`による大量再公開を防ぐtoolchain version下限の明記も含む（[decision draft](docs/decisions/2026-12-17-gomi-positive-only-regeneration.md)）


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
