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

- [ ] **GOIMPORT-ALIAS-SPELLING-1 non-generic aliasのpublic spellingをgenerated Goへ保持する**（依存: なし、wave108 lane C残件、wave110 lane A採択）: `style.Attr`のようなnon-generic aliasを関数戻り値へ注釈すると、generated Goがimportできないinternal target名を参照し得る。public alias spellingをgeneric aliasと同じく保持し、外部moduleのgenerated Goがbuildできることをfixtureで固定する（[lane C検証](docs/sketch/2026-12-29-wave108-lane-c-float32-verify.md)）
- [ ] **GOIMPORT-NONMUTATING-BUILDTAGS-1 slice-nonmutating scannerを`go list`の選択fileへ合わせる**（依存: なし、wave108 lane D残件、wave110 lane B採択）: 現行scannerは`go/build.Default.MatchFile`でsource fileを選ぶため、custom build tagsやGOFLAGS由来のfile選択が実際の`go list`とずれるとdirectiveを読めない。`go list`の選択file情報をexport cache metadataへ載せ、選択済みfileだけをscanする（[lane D検証](docs/sketch/2026-12-29-wave108-lane-d-w0501-contract-verify.md)）
- [ ] **SCHEMA-CONCEPT-CONCURRENCY-1 `gom schema`のconcept category enumへ`concurrency`を追加する**（依存: なし、wave110 lane C採択）: `gom explain --concepts`とspec 12.3が返す`concurrency`をJSON Schema enumでも受理し、fixtureを同期する。implementation-gapsのlive項目を閉じる（[implementation-gaps](docs/implementation-gaps.md)）


### examples

### ドキュメント

- [ ] **DOC-BUILD-PACKAGE-COMMENT-1 `internal/build` package commentをcache配置の実装へ合わせる**（依存: なし、wave110 lane D採択）: 永続build cacheはdriver側に置くdecision/実装へpackage commentを合わせ、implementation-gapsのlive項目を閉じる（[implementation-gaps](docs/implementation-gaps.md)）
- [x] **DOC-ABSTRACT-GO-SURFACE-1 abstract typeのGo consumer surface説明をspec/guideへ揃える**（依存: なし、wave109 lane L残件、wave110 lane E採択）: abstractがGom consumer向けrepresentation hidingであって、generated Go ABIのrecord field/exported var/1-field defined typeまで隠す意味ではないことをspec §7/§8.7と`idiomatic-gom`へ明記する。Go側encapsulationが必要な場合はfacade/package layoutへ寄せる（[lane L監査](docs/sketch/2026-12-29-wave109-lane-l-visibility-gaps-audit.md)、[lane E検証](docs/sketch/2026-12-29-wave110-lane-e-abstract-go-surface-verify.md)）
- [ ] **DOC-POSITIVE-ONLY-RELEASE-FLOOR-1 positive-only対応release採番時にtoolchain下限を具体versionへ更新する**（依存: なし、wave109 lane F残件）: 現在の下限は「positive-only regenerationを含む最初のrelease / 両flagを持つsource build」としてspec/guide/W0008へ記録済み。次回release採番時に、そのversionが下限であることをREADME・guide・必要ならW0008 explanationへ明記する（[lane F検証](docs/sketch/2026-12-29-wave109-lane-f-private-claim-migration-verify.md)）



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
