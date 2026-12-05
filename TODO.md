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


### examples

### ドキュメント

- [x] **`.gomi` private claim運用の修復手順をguideへ追加する** — internal type追加前のdurable `//gom:private type T`、W0005 structured dataのcanonical replacement、public declaration block除去、W0006矛盾解消をgom-agent-guideへ整理する。gom-usecases PR #30で管理負荷が再観測された


### 計測



### 開発基盤

- [x] **fuzz advisoryをmain push + 週次scheduleへ絞るworkflow変更を入れる** — PR既定実行をやめ、issue起票条件をscheduleへ広げる。`FUZZTIME=25s`は維持。wave94 lane D decision実装（[decision](docs/decisions/2026-12-05-fuzz-advisory-frequency.md)）

### P0 Go 出力の実現可能性の検証

完成したコンパイラを作る工程ではない。Gom 構文からの自動変換はなくてよく、各案の Go 実装を手書きし、ビルド・ベンチマーク・Go からの使いやすさを比べる。実験コードは `experiments/p0/<topic>/` に置き、結果は [docs/sketch/](docs/sketch/) にレポートとして書いてから decisions を更新する。各タスクは独立で、すべて並列に進められる。

### P1 最小の型付き言語

中間表現の型（P1-1, P1-2）を先に固めれば、以降の各フェーズは手書きの入力（AST や IR のリテラル）でテストしながら並列に実装できる。フェーズ間の依存は一方向（`syntax` → `resolve` → `check` → `pattern` → `lower` → `codegen`）。

### P3 Go 相互運用の本格実装

Go 相互運用を変えたら両方向（Gom → Go、Go → Gom）のテストを足す。`nil`、スライス、named type、interface を忘れない。

## Bugs

（見つけたバグはここに `- [ ]` で足す）

- [x] **[bug] incremental cacheがposition-only editでgenerated `//line`を更新しない** — comment/blank追加だけではcanonical token hashが変わらずcache hitするため、generated artifactの`//line file:N`とdebug位置がsemantic regenerationまで古いままになる。cache keyへposition-relevant inputを載せるか、position-only regeneration境界をdecisionして修正する（wave95 lane B、[gap](docs/implementation-gaps.md)、[検証](docs/sketch/2026-12-05-wave94-lane-h-artifact-review-noise-verify.md)）
- [ ] **private memberを参照するpublic draftの抑止を実装する** — `gom info`が同packageのprivate/未公開typeを参照する新規public type declarationを出すとき、invalidな`.gomi`を書かずwarningして明示修復を要求する。typed surfaceで参照を判定し、warning code・structured data・specを整備する（wave95 lane G調査、[decision](docs/decisions/2026-12-06-gomi-private-reference-draft-suppression.md)）
- [ ] **exact private claimの`--repair-private` assistantを実装する** — explicit flag付き`gom info`だけ、prior exact claimをcanonical replacementへ更新してpublic draft復帰を抑える。W0006・新規member・durable claimには触れず、repairをreportする。CLI/report/spec surfaceから整備する（wave95 lane G調査、[decision](docs/decisions/2026-12-06-gomi-private-claim-repair-assistant.md)）
