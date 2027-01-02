# 未決事項と future work

決着したら [decisions/](decisions/) に 1 件 1 ファイルで記録し、[spec.md](spec.md) / [design.md](design.md) を更新してから、この一覧から消す。`[x]` になった項目は [open-questions-archive.md](open-questions-archive.md) へ移し、一部だけ残る論点は `[ ]` の live 項目へ分ける。決まっていて作業するだけのものは [../TODO.md](../TODO.md) に移す。

## 未決事項

### 言語機能

- imported Go named scalarとbuiltin numericの混在conversion ergonomics — `token.Pos`どうしの比較・算術、untyped literalとの演算、`Go.conv`双方向はcurrent compilerで通るため、従来記述の「大小比較や算術に`Go.conv`が必要」は古い。残る論点は`token.Pos + Int`のような別numeric typeとの混在でimplicit conversionやoperator loweringを許すかだけであり、position-heavy codeでの実頻度は未計測（[evidence matrix](sketch/2026-12-16-wave104-lane-c-sandbox-ergonomics-evidence-matrix.md)）
- Scope capture closureのconstructor格納禁止 — capture closureをconstructorへ入れた時点でescape扱いになるため、calleeが保持しない`run_all`のようなbatch patternでもE0419になる。through-constructor escape analysisを設計する価値があるか、現行制限を仕様として明確化するだけでよいかは未決。`result-notaint` output正規化で表現できる範囲も併せて評価する必要がある（[検証](sketch/2026-12-31-wave116-lane-e-stdlib-noescape-verify.md)）

### stdlib


### Go 相互運用 / generated Go API

次の項目の多くは [selfish Gom 移行セッションの情報伝達分析](sketch/ja/2026-12-16-selfish-session-information-transfer.md) を観測入力とする。

- imported Go alias emission spellingのglobal discovery — compile unitがimportするaliasについては、type handle作成後でもsession snapshotからemission spellingを解決できる。一方でcompile unitがimportしないaliasを、同じmodule/session内の他package importやdependency metadataから発見するかは未決。global scanの成本とimport順非依存性のどちらを取るかは需要を見て決める（[decision](decisions/2026-12-30-go-alias-spelling-late-resolution.md)、[検証](sketch/2026-12-30-wave111-lane-b-alias-determinism-verify.md)）
- 既存 Go 公開 API compatibility の escape hatch — Go interface 宣言、variadic constructor、zero-arg function、package-level multi-return、mixed initialism / unexported field naming を個別に opt-in できるようにするか、移行時の互換需要と言語複雑性のどちらを優先するかは未決。採否判断材料は evidence matrix 化済み（[gom#672](https://github.com/podhmo/gom/issues/672)、[evidence matrix](sketch/2026-12-16-wave101-lane-h-go-interop-evidence-matrix.md)）
- [ ] extern callback metadata解析の残り — join済みgoroutineのlifetime contract、`result-notaint` value-flow解析、multi-GOOS / custom build tagの全variant監査は未実装。現行scannerはcurrent build contextのAST tripwireであり、安全性証明ではない（[wave126 lane C検証](sketch/2027-01-02-wave126-lane-c-extern-audit-verify.md)、[decision](decisions/2027-01-02-extern-callback-audit-scanner.md)、[wave125 lane B検証](sketch/2027-01-02-wave125-lane-b-extern-callback-audit-verify.md)）

### ツール

- `gom fmt` 成功 summary の attribution / quiet 方針 — machine-readable summary に command / phase を含めるか、`fmt` 成功時を消せる `-q` を付けるか、text format の成功表現を変えるかは未決。chained command で fmt 成功と後続 error が混ざる観測あり（[分析](sketch/ja/2026-12-16-selfish-session-information-transfer.md)）
- `gom --version` alias — `gom version`は追加済みだが、Goツール慣習に合わせて`--version` flag aliasを持つか、help divergenceを避けてsubcommandだけにするかは未決。必要ならhelp/spec/testを同時に決める（[version bootstrap検証](sketch/2026-12-16-wave101-lane-c-version-bootstrap-verify.md)）

- [ ] impact analysisのproductization — wave127 lane Bでsingle module scan root discoveryとtarget推論をprototypeへ入れ、lane Cでmutation DSL / batch simulationのdecision候補を整理した。mutation DSL実装はwave128 lane A、batch simulation実装はwave128 lane Bでprototypeへ入り、interface satisfaction loss分類auditはwave128 lane Cで完了した。現行E0401は`MarshalText`型direct caseを`representation-use`へ誤分類し、`Ptr`経由の`UnmarshalText`型は`unclassified`へ残る。最小案はE0401へinterface conformance失敗の`cause` / canonical identity / visible method failure dataを足し、impact classifierで`interface-satisfaction-loss / high`を先に判定することである（[wave128 lane C audit](sketch/2027-01-02-wave128-lane-c-interface-satisfaction-audit.md)、[wave128 prompts](sketch/2027-01-02-wave128-prompts.md)、[wave127 lane B検証](sketch/2027-01-02-wave127-lane-b-impact-scan-root-verify.md)、[wave127 lane C audit](sketch/2027-01-02-wave127-lane-c-impact-mutation-audit.md)）。残りは公開command surface、report schema安定化、interface satisfaction診断dataとclassifier実装、batch出力のartifact化、@method dual visibilityのmetadata、hand-edited hypothetical合成の要否、採用候補セットからcombined mutationを生成するUX、nested module / go.work / vendor横断、test-only consumer分類、scan並列化である。module proxy外部consumer、handwritten Go / reflection / runtime behaviorは引き続きscope外で、`gom surface diff`はimpact oracleではない（[gom#734](https://github.com/podhmo/gom/issues/734)、[decision](decisions/2027-01-02-impact-analysis-readonly-prototype.md)、[decision](decisions/2027-01-02-impact-scan-root-discovery.md)、[decision](decisions/2027-01-02-impact-mutation-dsl.md)、[decision](decisions/2027-01-02-impact-batch-simulation.md)、[wave128 lane A検証](sketch/2027-01-02-wave128-lane-a-impact-mutation-verify.md)、[wave128 lane B検証](sketch/2027-01-02-wave128-lane-b-impact-batch-verify.md)、[wave125 lane C検証](sketch/2027-01-02-wave125-lane-c-impact-analysis-verify.md)、[wave124 lane C audit](sketch/2027-01-02-wave124-lane-c-impact-analysis-audit.md)、[visibility exploration](sketch/ja/2026-12-17-absence-private-sufficiency.md)）
- [ ] handwritten-only Go packageのsurface inventory — wave125 lane AではGom package隣接のhandwritten additive Goについて、exported methodとtype/callable shape captureを実装した。一方で`.gom` packageを持たないhandwritten-only adapter / facade packageは現行`gom surface`のpackage unit入力modelに乗らず、入力package discovery、generated inventoryとのowner join、`.gomi` visibility factがない場合のrow意味が未決。unexported wholesale scanとmulti-build configuration coverageはscope外のまま（[decision](decisions/2027-01-02-handwritten-surface-capture.md)、[wave125 lane A検証](sketch/2027-01-02-wave125-lane-a-handwritten-surface-verify.md)、[wave124 lane A audit](sketch/2027-01-02-wave124-lane-a-handwritten-surface-audit.md)、[検証](sketch/2026-12-30-wave115-lane-b-reparse-oracle-verify.md)）

### 開発基盤（CI / テスト）

CI 高速化の調査（[sketch](sketch/ja/2026-12-05-ci-test-bottlenecks.md)、[problem](problems/2026-11-05-slow-tests.md)）で「これを前提に置けばさらに大胆に削れる」と分かったもの。

- PR test cacheのshard内並行干渉 — deterministic mtime後も`tutorial`、`internal/format`、`internal/testbin`、`skills`がshard内ではmissする。単独repeatではcacheableなので、generated fileの作成・復元やrepo walkがtransient状態を読む並行干渉が疑われる。conditional restore、生成fileのrepo外隔離、repo walk対象の縮小、`-p`調整のbenefitは未評価（[検証](sketch/2026-12-06-wave99-lane-c-test-cache-population-verify.md)）

## Future work（v1 では扱わないと決めたもの）

- `gom eval` / REPL の公開 — v1では公開しない（[decision](decisions/2026-12-04-eval-repl-not-public-v1.md)）。再検討するときは、学習用pure expression・debug用式評価・documentation example runnerなどの具体的需要と、Go interop/並行の境界、REPLならsession semantics/incremental front-endの設計を一緒に提示する

- 省略可能引数とデフォルト値 → defaults record + `{base with x = v}` パターンで代替する方針に収束（2026-11-19、[sketch](sketch/2026-11-19-labeled-args.md)）。record→ラベル引数の spread は実装済み（`f ~..opts`、[decision](decisions/2026-11-21-record-spread-arg.md)、spec 3 章）
- `|?>` の自動ラップの文言を設定可能にする — 案 C（現状維持 + 回避経路の文書化）を採択（2026-11-23、[decision](decisions/2026-11-23-pipe-try-wording.md)）。文言を変えたい消費側は `*rt.StepError.Step` の読み出し・`rt.StepErr` + `Result.map_err`・`try`+`match` で足りる（spec 9.2 節）。書式指定やステップごとの構文（案 A/B）は需要が出た時点で再検討

- ローカル let 多相 — v1 は単相のまま維持（案 A 現状維持、2026-11-23 採択 — [decision](decisions/2026-11-23-local-let-polymorphism.md)）。障壁は relaxed value restriction ではなく Go 側の emission（ローカル generics が存在しない）
- `List` のハイブリッド表現（chunked / unrolled list、所有権フラグ付きの反転ストレージなど）。先頭追加を償却 O(1) に戻す案。P0-3 でスライス表現（`type List[A] []A`）を採用したが、ユーザーレベルの `x :: acc` 型の逐次構築が支配的なワークロードで再検討する余地がある（[sketch: P0-3](sketch/2026-11-02-p0-3-list-representation.md)）
- vendoring 関連（解消済み）: (1) ~~Go 1.22+ の workspace vendoring（`<workroot>/vendor`、`go work vendor`）~~ — loader が `<workroot>/vendor` を module vendor より優先して見る（`vendorDir()`、workspace では `-mod=readonly` リトライ）(2) ~~`gom list` 外部列挙への module 側 `vendor/` walk の追加~~ — vendor mode 有効時に `<modRoot>/vendor` 配下の `.gomi` 所在を vendored パスで列挙（dirOf の vendor 優先解決と同じ規則）
- チャネルで送れる値を型で制限する仕組み（Rust の `Send` 相当）
- `Char` ↔ `Int32` の暗黙の橋渡しを許すか: Go の `rune` 引数 API には `Int32` を渡す必要があり `Char` 値は `Go.conv` を通す。両者の Go 表現は同じ `rune` なので機械的に相互変換可能だが、暗黙変換や専用組み込みを足すかは未決 — v1 は `Go.conv` 明示のまま、ユースケースが集まってから再検討（[problem](problems/2026-11-06-rune-char-correspondence.md)）
- `deriving` 相当の自動生成（辞書渡しの辞書値をコンパイラが合成する方向）— `Ord` 限定導入は見送り決定（[decision](decisions/2026-11-19-deriving-declined.md)）。対象が広がり十分便利になるなら再考の余地あり
- scoped cleanup（[decision](decisions/2026-11-21-scoped-cleanup.md)）の拡張: 案 D 現状維持 + 代替経路の文書化を採択（2026-11-23、[decision](decisions/2026-11-23-scope-cleanup-extension.md)）— `GoError` 以外への合流は `run_result` → `Result.map_err`、取得+登録はユーザー helper で足りる（文書化は実施済み）。案 A–C は将来の余地として残す。result-leak 検査の案 B（result-taint flag + `.gomi` export）は実装済み（[decision](decisions/2026-11-23-result-taint-gomi-export.md)）
- `iota` 流の Go 定数セット宣言 — sum type や `let` 定数で代替になるが、Go API の定数群を gom 側から作る面はない（sandbox 探索 — [sketch](sketch/2026-11-23-sandbox-missing-features.md)）
- nominal bitflag type: go/ast parser の `type alias Mode = Int` は bit flag を unnamed `Int` として通す。誤ったbitや他の`Int`を型で区別したい需要はあるが、v0.1では既存bit演算で足りるため将来検討（[go/ast監査](sketch/2026-12-03-wave76-lane-g1-goast-audit.md)）
- platform conditional compilation（build tag / GOOS・GOARCH 条件付き file）: v0.1/v1 は platform independent package を維持し、constraint 付き `.gom` ファイル名は unsupported として拒否する方針（[decision](decisions/2026-12-03-platform-constrained-gom-files.md)）。platform dependent `.gomi` を含む全体設計の需要が集まれば再検討
- cgo、`unsafe`、`reflect` の本格的な扱い
- `gom install` — 書き換え後の selfish リポジトリのような gom 製バイナリをリポジトリ指定でインストールする経路（`go install` 相当）。v1では公開せず、generated `.go`を含むartifact publishと通常の`go install`を優先する（[decision](decisions/2026-12-05-gom-install-v1-scope.md)）。再検討するときは同decisionの最小設計契約（remote `MODULE/PACKAGE@VERSION`限定、module cacheへ書かないcopy内compile、external Gom dependencyはgenerated artifact済み、toolchain version mismatchはfail）から始める
- セルフホスト（コンパイラを Gom で書き直す）

エフェクトシステム、高度な所有権型、独自 GC は急いで導入しない。型クラスは不採用（明示的辞書渡し — [decision](decisions/2026-11-19-ad-hoc-poly-dict-passing.md)）。
