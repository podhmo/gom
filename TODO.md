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

- [x] **R3-1 文字列中の`\$` escapeをgenerated Goで正しく扱う** — 依存: なし。`gom check`は受理するがgenerated Goが`unknown escape sequence`になる。spec fixture/goldenを追加し、escape/scanning/loweringのどこで落とすかを固定する（[implementation gap](docs/implementation-gaps.md)、[観測](docs/sketch/ja/2026-12-16-sandbox-explorer3-recheck.md)）
- [x] **R3-2 clean module初回`gom test`のgo-cmp checksum diagnosticを改善する** — 依存: なし。`gom init`直後にtestを書いたconsumerがE0001で止まる。missing `go.sum` entryを検出して`go get github.com/podhmo/gom/rt/testutil@<version>`や`go mod tidy`への誘導を出す（[観測](docs/sketch/ja/2026-12-16-sandbox-explorer3-log.md)）
- [x] **R3-3 `gom version`を追加する** — 依存: なし。release後のbug report、CI cache、guide同期でcompiler versionを確認できるようにする。runtime build infoのmodule versionを出す最小形から始める（[観測](docs/sketch/ja/2026-12-16-sandbox-explorer3-log.md)）
- [x] **DIAG-E0901-1 variadic defined function type 変換失敗を core invariant から改善する**（依存: なし）: `gom check` が通り `gom build` で `E0901 invalid conversion kind 0` になる再現について、少なくとも expected/actual type と `Go.conv` 回避策を持つ利用者向け診断へ変える。variadic parameter での暗黙変換自体は open question で決める（[gom#668](https://github.com/podhmo/gom/issues/668)、[分析](docs/sketch/ja/2026-12-16-selfish-session-information-transfer.md)）
- [x] **DIAG-E0203-1 Go import 未解決診断へ module context と次アクションを出す**（依存: なし）: module root、require / go.sum の状態、`go list` underlying error を structured data / text へ載せる。scratch reproduction では `go get <imported-package>@<version>` を先に実行し、generated Go ができるまで `go mod tidy` しないことを案内する。migration guide の該当節も同期する。R3-2 は clean module 初回 test の go-cmp checksum 限定、こちらは `import go` 未解決全般を扱う（[分析](docs/sketch/ja/2026-12-16-selfish-session-information-transfer.md)）
- [ ] **DIAG-E0203-2 Gom package import未解決診断へloader contextを出す**（依存: なし）: `import "path"` 側のE0203も `.gomi` missing/unreadable、`go list -m` failure、module graph不在を区別できるようにする。lane Eは`import go`側だけを対象にした（[lane E検証](docs/sketch/2026-12-16-wave101-lane-e-e0203-import-context-verify.md)）


### examples

### ドキュメント

- [x] **DOC-MIG-BOOT-1 migration guide の gom install 確認を PATH 明示に直す**（依存: なし）: `export PATH="$(go env GOPATH)/bin:$PATH"` または `GOMBIN` 経由で `command -v gom` が空になる失敗を防ぎ、release binary の版確認には `go version -m` を使う手順へ揃える（[分析](docs/sketch/ja/2026-12-16-selfish-session-information-transfer.md)）
- [x] **DOC-SKILL-SHELL-1 `gom-agent-guide` に pipeline exit status と log 保存 playbook を追加する**（依存: なし）: `| head` が compiler exit status を隠すこと、`set -o pipefail` / `PIPESTATUS`、診断を `/dev/null` へ捨てないこと、package ごとの log 保存、fmt と check/test の出力分離を書く（[分析](docs/sketch/ja/2026-12-16-selfish-session-information-transfer.md)）
- [-] **DOC-DIAG-WORKAROUND-1 E0420 / E0803 の回避 pattern を explanation / reference へ同期する**（依存: なし）: E0420 には one-field interface underlying case と multi-field wrapper workaroundを追加した。E0803はhelper assertion自体を修正候補にするため現行workaroundはdocs化せず、実装後にも残る制約だけを必要に応じて書く（[gom#669](https://github.com/podhmo/gom/issues/669)、[gom#671](https://github.com/podhmo/gom/issues/671)、[分析](docs/sketch/ja/2026-12-16-selfish-session-information-transfer.md)）
- [-] **DOC-GO-BOUNDARY-1 Go interop boundary の migration workaround を guide へ追加する**（依存: なし）: cross-package `@method` の現行 call patternは追加した。variadic defined function typeとempty non-nil sliceは修正候補なので暫定workaroundはdocs化せず、実装後にも残る制約だけを必要に応じて書く（[gom#668](https://github.com/podhmo/gom/issues/668)、[gom#670](https://github.com/podhmo/gom/issues/670)、[gom#673](https://github.com/podhmo/gom/issues/673)、[分析](docs/sketch/ja/2026-12-16-selfish-session-information-transfer.md)）
- [x] **DOC-SKILL-NAV-1 `gom-agent-guide` と `idiomatic-gom` の併用方法を明記する**（依存: なし）: skill activation が 1 つだけでも file path / `gom guide` 経由で両方を読む運用、syntax lookup と design judgment の使い分けを両 skill へ書く（[分析](docs/sketch/ja/2026-12-16-selfish-session-information-transfer.md)）
- [x] **DOC-MIG-REPORT-1 移行完了報告の checkpoint 語彙を migration guide へ追加する**（依存: なし）: `忠実移植` / `idiomatic 化` / `広域リファクタ` / `oracle 検証` / `残存リスク` を分けて報告し、安全性に関わる未完了は 1 行で明示する雛形を書く（[分析](docs/sketch/ja/2026-12-16-selfish-session-information-transfer.md)）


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

- [ ] **LINEPATH-1 generated //line pathの直接実行binaryでの二重解決を直す**（依存: なし）: subdirectory packageを直接実行するとstack traceが`cmd/app/cmd/app/main.gom`のような不存在pathになる。generated file directory基準のrelative pathとartifact reproducibility/cwd非依存を両立させ、nested packageと`-o`出力をfixture化する（[gom#679](https://github.com/podhmo/gom/issues/679)）
