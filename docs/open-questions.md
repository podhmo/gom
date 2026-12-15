# 未決事項と future work

決着したら [decisions/](decisions/) に 1 件 1 ファイルで記録し、[spec.md](spec.md) / [design.md](design.md) を更新してから、この一覧から消す。`[x]` になった項目は [open-questions-archive.md](open-questions-archive.md) へ移し、一部だけ残る論点は `[ ]` の live 項目へ分ける。決まっていて作業するだけのものは [../TODO.md](../TODO.md) に移す。

## 未決事項

### 言語機能

- fd / narrow unsigned integer bridgeの公開面 — `os.Stdin.Fd()`は`uintptr`、`syscall.Open`のpermissionは`uint32`でE0501になり、`/dev/tty`中心のterminal UI設計が通常のGoより迂回が多い。`unsafe`を全面公開せず、fd/file-modeだけを橋渡しする狭いintrinsic/helperを設けるかは未決（v0.1.0 clean consumer探索、[観測](sketch/ja/2026-12-16-sandbox-explorer3-log.md)）
- Byte ergonomics — Enter/Backspace/tabwriter padcharのようなASCII byteを作るのに`str.get`または`Go.conv`が必要で、raw terminal inputやbinary protocolでnoiseが大きい。Byte literal、ascii helper、comparison/print経路のどれを許すかは未決（[byte-type decision](decisions/2026-11-17-byte-type.md)、[観測](sketch/ja/2026-12-16-sandbox-explorer3-log.md)）
- application precedence / negative literalのdiagnostic hint — `Err e.Error ()`はE0407/E0401、`assert_eq ... -1`はE0801/E0401になり、必要な括弧へ辿り着きにくい。E0401 provenanceとの重複を避けつつhintを出せるかは未決（[観測](sketch/ja/2026-12-16-sandbox-explorer3-log.md)）
- format/string assemblyの導線 — interpolation済み文字列を`fmt.Fprintf`へ渡すとvet由来E0001になり、初心者は`fmt.Fprint`へ退避する必要がある。言語側のformat機能、guideでのprintf-style注意、vet診断の翻訳のどこで扱うかは未決（[観測](sketch/ja/2026-12-16-sandbox-explorer3-log.md)）
- imported Go named scalarのoperator/conversion ergonomics — `token.Pos`などの大小比較や算術に`Go.conv`が必要で、position-heavyなcodeではnoiseが大きい。underlying scalarが分かる場合にcomparison/arithmetic loweringを許すかは未決。`Char`↔`Int32`のv1明示変換方針とは分けて判断する（post-v0.1.0候補、gom-usecases [gap inventory](https://github.com/podhmo/gom-usecases/blob/main/docs/sketch/ja/2026-12-06-goparser-language-fit-gap-inventory.md)）
- 同じ値のstring literalを異なるescape spellingで書いた場合のpattern normalization — value側とpattern側はwave101 lane Aで同じdecode/requote経路になったが、`"\012"`のような同値literalをduplicate/exhaustiveness解析で同じものとして扱うかは未決。現行のpattern normalizationと独立に判断する（[lane A検証](sketch/2026-12-16-wave101-lane-a-dollar-escape-verify.md)）

### Go 相互運用 / generated Go API

次の項目はいずれも [selfish Gom 移行セッションの情報伝達分析](sketch/ja/2026-12-16-selfish-session-information-transfer.md) を観測入力とする。

- variadic defined function type への暗黙変換 — implicit conversionを入れる方向はwave102で採択済み。variadic parameter 限定か、通常の引数 / 代入 / returnへ一般化するかなどscopeはlane D1で決める。現行 core invariant を利用者向け診断へ変える作業はlane Dで完了済み。採否判断材料は wave101 lane H で evidence matrix 化した。wave102ではD1（implicit conversion実装）を採択し、詳細scopeとdecision recordはlane D1で確定する（[gom#668](https://github.com/podhmo/gom/issues/668)、[prompts](sketch/2026-12-16-wave102-prompts.md)、[evidence matrix](sketch/2026-12-16-wave101-lane-h-go-interop-evidence-matrix.md)）
- 1 フィールド record の `@method` receiver 表現 — interface underlying へ潰れる 1 フィールド record を named record wrapper として emit するか、`@method` receiver 用途だけ wrapper 化するか、現行制約を維持して docs 強化に留めるかは未決。dummy field workaroundのE0420説明はlane Fで追加済み。採否判断材料は wave101 lane H で evidence matrix 化する（[gom#669](https://github.com/podhmo/gom/issues/669)、[prompts](sketch/2026-12-15-wave101-prompts.md)、[evidence matrix](sketch/2026-12-16-wave101-lane-h-go-interop-evidence-matrix.md)）
- 空で非 nil な `Go.Slice` の生成 API — `Go.Slice.make` / `Go.Slice.empty` / empty literal のどれにするか、element type と capacity の書き方、nil slice との意味差をどう教えるかは未決。採否判断材料は wave101 lane H で evidence matrix 化する。PR #685 reviewでは後で直すものへ詳細なworkaround docsを残すことへ懸念があり、wave102ではE1（生成API実装）を採択し、surfaceとdecision recordはlane E1で確定する（[gom#670](https://github.com/podhmo/gom/issues/670)、[prompts](sketch/2026-12-16-wave102-prompts.md)、[evidence matrix](sketch/2026-12-16-wave101-lane-h-go-interop-evidence-matrix.md)、[review](https://github.com/podhmo/gom/pull/685#discussion_r4936793229)）
- 既存 Go 公開 API compatibility の escape hatch — Go interface 宣言、variadic constructor、zero-arg function、package-level multi-return、mixed initialism / unexported field naming を個別に opt-in できるようにするか、移行時の互換需要と言語複雑性のどちらを優先するかは未決。採否判断材料は wave101 lane H で evidence matrix 化する（[gom#672](https://github.com/podhmo/gom/issues/672)、[prompts](sketch/2026-12-15-wave101-prompts.md)、[evidence matrix](sketch/2026-12-16-wave101-lane-h-go-interop-evidence-matrix.md)）
- `@method` 操作の cross-package Gom call — exported Gom function も生成する option、receiver expression に対する method call 構文、`.gomi` で method を公開する仕組みのどれにするかは未決。wrapper function を増やす現行 workaround の管理コストが観測入力。採否判断材料は wave101 lane H で evidence matrix 化する（[gom#673](https://github.com/podhmo/gom/issues/673)、[prompts](sketch/2026-12-15-wave101-prompts.md)、[evidence matrix](sketch/2026-12-16-wave101-lane-h-go-interop-evidence-matrix.md)）
- `extern go` overrideのscope — 同じpackage unitのsibling `.gom`へsignature overrideを共有するか、package-wideな置き場所を用意するか、file-localを仕様として明確化して複写workaroundを案内するかは未決。現行はfile-localに見えるが、spec/guideがscopeを明示していない（[gom#680](https://github.com/podhmo/gom/issues/680)）

### テスト

- `@test` helper 内 assertion — helper 内で `assert` / `assert_eq` を許すなら失敗位置を helper と呼び出し元のどう表示するか、禁止を維持するなら table-driven test の canonical pattern をどこまで仕様化するかは未決。修正候補なのでlane Fでは暫定workaroundをdocs化せず、実装後に残る制約だけを必要に応じてdocs化する。採否判断材料は wave101 lane H で evidence matrix 化する。PR #685 reviewではdocs化より修正対象ではないかというフィードバックがあり、wave102ではF1（helper内assertion実装）を採択し、failure position/calling conventionのdecision recordはlane F1で確定する（[gom#671](https://github.com/podhmo/gom/issues/671)、[分析](sketch/ja/2026-12-16-selfish-session-information-transfer.md)、[prompts](sketch/2026-12-16-wave102-prompts.md)、[evidence matrix](sketch/2026-12-16-wave101-lane-h-go-interop-evidence-matrix.md)、[review](https://github.com/podhmo/gom/pull/685#discussion_r4936774857)）

### ツール

- intrinsic inspection surfaceの均一化 — `gom info Go.Map`などは出るが`gom info Go`や`Go.Func1`は`stat ... no such file or directory`になり、`Go.funcN`/`Go.fnN` adapterのdiscoveryに失敗する。pseudo-packageやgenerated intrinsicをinfo surfaceに載せるかは未決（[観測](sketch/ja/2026-12-16-sandbox-explorer3-log.md)）
- `.gomi` diffのpublic/private noise分離 — public API変更とprivate claim noiseが混ざり、大規模コードのreviewで読み分けが必要。表示/生成を分ける最小方針は未決。internal type追加時のclaim忘れとfn/let exact claim driftは観測入力だが、name-only durable claimの再検討は含めない（post-v0.1.0候補、gom-usecases [gap inventory](https://github.com/podhmo/gom-usecases/blob/main/docs/sketch/ja/2026-12-06-goparser-language-fit-gap-inventory.md)）
- `gom fmt` 成功 summary の attribution / quiet 方針 — machine-readable summary に command / phase を含めるか、`fmt` 成功時を消せる `-q` を付けるか、text format の成功表現を変えるかは未決。chained command で fmt 成功と後続 error が混ざる観測あり（[分析](sketch/ja/2026-12-16-selfish-session-information-transfer.md)）
- concept discovery の `nil` / empty slice coverage — `gom explain --concept nil` が使われた需要実証がある一方、canonical docs と catalog 上限の関係、alias / keyword 追加で足りるか、新規 concept が必要か、zero-hit search を warning にするかは未決。[concept catalog decision](decisions/2026-12-05-concept-discovery-evidence-criteria.md) の基準へ照らして判断する（[分析](sketch/ja/2026-12-16-selfish-session-information-transfer.md)）
- `gom init`のtest dependency取得方針 — clean moduleで最初に`gom test`したときのchecksum diagnosticは改善済みだが、`gom init`が`rt/testutil`を事前取得するか、test生成後に`go mod tidy`以外の自動誘導を持つかは未決。依存解決behaviorを変えるため診断改善とは分ける（[lane B検証](sketch/2026-12-16-wave101-lane-b-test-checksum-diagnostic-verify.md)）
- `gom --version` alias — `gom version`は追加済みだが、Goツール慣習に合わせて`--version` flag aliasを持つか、help divergenceを避けてsubcommandだけにするかは未決。必要ならhelp/spec/testを同時に決める（[lane C検証](sketch/2026-12-16-wave101-lane-c-version-bootstrap-verify.md)）

### 開発基盤（CI / テスト）

CI 高速化の調査（[sketch](sketch/ja/2026-12-05-ci-test-bottlenecks.md)、[problem](problems/2026-11-05-slow-tests.md)）で「これを前提に置けばさらに大胆に削れる」と分かったもの。

- PR test cacheのshard内並行干渉 — deterministic mtime後も`tutorial`、`internal/format`、`internal/testbin`、`skills`がshard内ではmissする。単独repeatではcacheableなので、generated fileの作成・復元やrepo walkがtransient状態を読む並行干渉が疑われる。conditional restore、生成fileのrepo外隔離、repo walk対象の縮小、`-p`調整のbenefitは未評価（wave99 lane C残件、wave100では不採用、[検証](sketch/2026-12-06-wave99-lane-c-test-cache-population-verify.md)）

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
- `gom install` — 書き換え後の selfish リポジトリのような gom 製バイナリをリポジトリ指定でインストールする経路（`go install` 相当）。v1では公開せず、generated `.go`を含むartifact publishと通常の`go install`を優先する（wave92 lane C、[decision](decisions/2026-12-05-gom-install-v1-scope.md)）。再検討するときは同decisionの最小設計契約（remote `MODULE/PACKAGE@VERSION`限定、module cacheへ書かないcopy内compile、external Gom dependencyはgenerated artifact済み、toolchain version mismatchはfail）から始める
- セルフホスト（コンパイラを Gom で書き直す）

エフェクトシステム、高度な所有権型、独自 GC は急いで導入しない。型クラスは不採用（明示的辞書渡し — [decision](decisions/2026-11-19-ad-hoc-poly-dict-passing.md)）。
