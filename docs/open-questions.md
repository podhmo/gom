# 未決事項と future work

決着したら [decisions/](decisions/) に 1 件 1 ファイルで記録し、[spec.md](spec.md) / [design.md](design.md) を更新してから、この一覧から消す。`[x]` になった項目は [open-questions-archive.md](open-questions-archive.md) へ移し、一部だけ残る論点は `[ ]` の live 項目へ分ける。決まっていて作業するだけのものは [../TODO.md](../TODO.md) に移す。

## 未決事項

### 言語機能

- [ ] `.gomi` private claim の exact representation drift をどう扱うか: wave87 lane Bではname-only durable private claimを見送ったが、goast parser stage3ではimplementation representation変更時にstale claimが残り、`gom check`成功のままdraft public surfaceへinternal typeが出る再現が得られた。warning、name-only/abstract private claim、draft生成時の理由表示の採否を再評価する。**wave90 lane Aとして採択**（[prompts](sketch/2026-12-05-wave90-prompts.md)）（[goast parser stage3 repros](https://github.com/podhmo/gom/blob/71904f86679136839b5402c0aee55d4f9b0ed2a2/docs/sketch/ja/2026-12-05-goast-parser-stage3-repros.md)、wave87 [decision](decisions/2026-12-04-gomi-value-durable-private-claim-deferred.md)）

### 最適化

### ツール

- [ ] 長い関数適用をdirectな`match` scrutineeに置いたときのformatter layoutをどうするか: canonical outputは正しいがapplicationが行をまたぎ読みにくく、stage3では`let`へ手動回避した。formatter layout改善とguide style ruleのどちらにするか未決。**wave90 lane Dとして採択**（[prompts](sketch/2026-12-05-wave90-prompts.md)）（[goast parser stage3 repros](https://github.com/podhmo/gom/blob/71904f86679136839b5402c0aee55d4f9b0ed2a2/docs/sketch/ja/2026-12-05-goast-parser-stage3-repros.md)）
- [ ] generated Goの`//line` pathをinvocation cwd/argumentから独立させるか: rootから`gom test experiments/goast/parser`した場合と`experiments/goast`内から`gom test parser`した場合で`//line` prefixが変わり、committed generated artifactが全行diffになる。module/repo rootからのstable path正規化やwarningの要否を決める。**wave90 lane Cとして採択**（[prompts](sketch/2026-12-05-wave90-prompts.md)）（[goast parser stage3 repros](https://github.com/podhmo/gom/blob/71904f86679136839b5402c0aee55d4f9b0ed2a2/docs/sketch/ja/2026-12-05-goast-parser-stage3-repros.md)）

### 開発基盤（CI / テスト）

CI 高速化の調査（[sketch](sketch/ja/2026-12-05-ci-test-bottlenecks.md)、[problem](problems/2026-11-05-slow-tests.md)）で「これを前提に置けばさらに大胆に削れる」と分かったもの。

- [ ] CI で `go test` の結果キャッシュを使うか: 現状は `-count=1` で毎回全テストを実行し、テストが子プロセスで回す `go test` にも `-count=1` を付けている（再利用するのはビルド成果物だけ）。永続 GOCACHE は入ったので、`-count=1` を外せば入力が変わらないパッケージは `(cached)` で即終了し、小さい PR では test job がほぼビルド時間だけになる。ただし `-count=1` には経緯がある: コンパイラのテストは、Go の test cache から見て入力が変わっていなくても結果が変わりうる。子プロセス（`gom` バイナリ、生成 Go の `go build`/`go run`）が読むファイルや、生成 Go だけが使う runtime/stdlib は追跡されず、実際に stdlib を壊しても tutorial が cached 成功した（[TODO-archive](../TODO-archive.md) の tutorial runtime/stdlib 追跡 bug、[wave81 round](sketch/2026-12-03-wave81-round.md) の「codegen 変更後は `-count=1`」）。外すなら前提として、`tutorial/tutorial_test.go` の `trackGoInputs` のように入力をテストプロセス側で読んで登録する規約を全 E2E に広げ、漏れを検出する仕組み（例: main push だけは `-count=1`）も要る。漏れると古い成功が再生される
- [ ] race 検出器を全パッケージに掛け続けるか: 温まった状態のスイートは CPU 律速で、race 計装はインプロセスのコンパイラ実行を 2〜5 倍遅くする（race なし 38s / あり 43s だがパッケージ単位の CPU は数倍）。「全パッケージ race なし + goroutine を使うパッケージ（cmd/gom の並列 compile、goimport の loader、build の worker 群、fuzzutil の sandbox）だけ race あり」に分ければ CPU 時間は大きく減る。前提は「どのパッケージが並行性を持つか」を機械的に保つ方法（並行コードを足したら race 対象に入れ忘れない仕組み）
- [ ] fuzz (advisory) を PR ごとに回すか: 1 target 1 runner にして壁時計は約 25s + setup になったが、CPU 時間（runner 5 台 × 約 40s）は PR ごとに消費する。advisory であり issue 起票は main push だけなので、main push と定期実行だけにする選択肢がある
- [ ] compile-only の検査を子プロセス `go build` からインプロセスの `go/types` 検査へ寄せるか（[problem](problems/2026-11-05-slow-tests.md) 2026-11-26 節の再掲）。リンクと実行が不要な検査が対象

## Future work（v1 では扱わないと決めたもの）

- `gom eval` / REPL の公開 — v1では公開しない（wave86 lane C、[decision](decisions/2026-12-04-eval-repl-not-public-v1.md)）。再検討するときは、学習用pure expression・debug用式評価・documentation example runnerなどの具体的需要と、Go interop/並行の境界、REPLならsession semantics/incremental front-endの設計を一緒に提示する

- 省略可能引数とデフォルト値 → defaults record + `{base with x = v}` パターンで代替する方針に収束（2026-11-19、[sketch](sketch/2026-11-19-labeled-args.md)）。record→ラベル引数の spread は wave29 lane C で実装済み（`f ~..opts`、[decision](decisions/2026-11-21-record-spread-arg.md)、spec 3 章）
- `|?>` の自動ラップの文言を設定可能にする — 案 C（現状維持 + 回避経路の文書化）を採択（2026-11-23、[decision](decisions/2026-11-23-pipe-try-wording.md)）。文言を変えたい消費側は `*rt.StepError.Step` の読み出し・`rt.StepErr` + `Result.map_err`・`try`+`match` で足りる（spec 9.2 節）。書式指定やステップごとの構文（案 A/B）は需要が出た時点で再検討

- ローカル let 多相 — v1 は単相のまま維持（案 A 現状維持、2026-11-23 採択 — [decision](decisions/2026-11-23-local-let-polymorphism.md)）。障壁は relaxed value restriction ではなく Go 側の emission（ローカル generics が存在しない）
- `List` のハイブリッド表現（chunked / unrolled list、所有権フラグ付きの反転ストレージなど）。先頭追加を償却 O(1) に戻す案。P0-3 でスライス表現（`type List[A] []A`）を採用したが、ユーザーレベルの `x :: acc` 型の逐次構築が支配的なワークロードで再検討する余地がある（[sketch: P0-3](sketch/2026-11-02-p0-3-list-representation.md)）
- vendoring 関連（wave42 lane D/E で解消）: (1) ~~Go 1.22+ の workspace vendoring（`<workroot>/vendor`、`go work vendor`）~~ — wave42 lane E で loader が `<workroot>/vendor` を module vendor より優先して見るように（`vendorDir()`、workspace では `-mod=readonly` リトライ）(2) ~~`gom list` 外部列挙への module 側 `vendor/` walk の追加~~ — wave42 lane D で実装: vendor mode 有効時に `<modRoot>/vendor` 配下の `.gomi` 所在を vendored パスで列挙（dirOf の vendor 優先解決と同じ規則）
- チャネルで送れる値を型で制限する仕組み（Rust の `Send` 相当）
- `Char` ↔ `Int32` の暗黙の橋渡しを許すか: Go の `rune` 引数 API には `Int32` を渡す必要があり `Char` 値は `Go.conv` を通す。両者の Go 表現は同じ `rune` なので機械的に相互変換可能だが、暗黙変換や専用組み込みを足すかは未決 — v1 は `Go.conv` 明示のまま、ユースケースが集まってから再検討（[problem](problems/2026-11-06-rune-char-correspondence.md)、wave20 lane4 で台帳化判定）
- `deriving` 相当の自動生成（辞書渡しの辞書値をコンパイラが合成する方向）— `Ord` 限定導入は見送り決定（[decision](decisions/2026-11-19-deriving-declined.md)）。対象が広がり十分便利になるなら再考の余地あり
- scoped cleanup（[decision](decisions/2026-11-21-scoped-cleanup.md)）の拡張: 案 D 現状維持 + 代替経路の文書化を採択（2026-11-23、[decision](decisions/2026-11-23-scope-cleanup-extension.md)）— `GoError` 以外への合流は `run_result` → `Result.map_err`、取得+登録はユーザー helper で足りる（文書化は wave35 lane B で実施済み）。案 A–C は将来の余地として残す。result-leak 検査の案 B（result-taint flag + `.gomi` export）は wave35 lane E で採択・wave36 lane C/D で実装済み（[decision](decisions/2026-11-23-result-taint-gomi-export.md)）
- `iota` 流の Go 定数セット宣言 — sum type や `let` 定数で代替になるが、Go API の定数群を gom 側から作る面はない（sandbox 探索 — [sketch](sketch/2026-11-23-sandbox-missing-features.md)）。wave47 では見送り（2026-11-25、[prompts](sketch/2026-11-25-wave47-prompts.md)）
- nominal bitflag type: go/ast parser の `type alias Mode = Int` は bit flag を unnamed `Int` として通す。誤ったbitや他の`Int`を型で区別したい需要はあるが、v0.1では既存bit演算で足りるため将来検討（[wave76 lane G1監査](sketch/2026-12-03-wave76-lane-g1-goast-audit.md)）
- platform conditional compilation（build tag / GOOS・GOARCH 条件付き file）: v0.1/v1 は platform independent package を維持し、constraint 付き `.gom` ファイル名は unsupported として拒否する方針（wave78 lane T、[decision](decisions/2026-12-03-platform-constrained-gom-files.md)）。platform dependent `.gomi` を含む全体設計の需要が集まれば再検討
- cgo、`unsafe`、`reflect` の本格的な扱い
- `gom install` — 書き換え後の selfish リポジトリのような gom 製バイナリをリポジトリ指定でインストールする経路（`go install` 相当）。module-local な依存の推移的 emit は wave48 lane C で解消済み。残りは外部 module / install 先 / cache との関係の設計（podhmo 要望、2026-11-24、wave43 lane F）
- セルフホスト（コンパイラを Gom で書き直す）

エフェクトシステム、高度な所有権型、独自 GC は急いで導入しない。型クラスは不採用（明示的辞書渡し — [decision](decisions/2026-11-19-ad-hoc-poly-dict-passing.md)）。
