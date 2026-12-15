# 未決事項と future work

決着したら [decisions/](decisions/) に 1 件 1 ファイルで記録し、[spec.md](spec.md) / [design.md](design.md) を更新してから、この一覧から消す。`[x]` になった項目は [open-questions-archive.md](open-questions-archive.md) へ移し、一部だけ残る論点は `[ ]` の live 項目へ分ける。決まっていて作業するだけのものは [../TODO.md](../TODO.md) に移す。

## 未決事項

### 言語機能

- fd / narrow unsigned integer bridgeの公開面 — `os.Stdin.Fd()`は`uintptr`、`syscall.Open`のpermissionは`uint32`でE0501になり、`/dev/tty`中心のterminal UI設計が通常のGoより迂回が多い。`unsafe`を全面公開せず、fd/file-modeだけを橋渡しする狭いintrinsic/helperを設けるかは未決（v0.1.0 clean consumer探索、[観測](sketch/ja/2026-12-16-sandbox-explorer3-log.md)）
- Byte ergonomics — Enter/Backspace/tabwriter padcharのようなASCII byteを作るのに`str.get`または`Go.conv`が必要で、raw terminal inputやbinary protocolでnoiseが大きい。Byte literal、ascii helper、comparison/print経路のどれを許すかは未決（[byte-type decision](decisions/2026-11-17-byte-type.md)、[観測](sketch/ja/2026-12-16-sandbox-explorer3-log.md)）
- application precedence / negative literalのdiagnostic hint — `Err e.Error ()`はE0407/E0401、`assert_eq ... -1`はE0801/E0401になり、必要な括弧へ辿り着きにくい。E0401 provenanceとの重複を避けつつhintを出せるかは未決（[観測](sketch/ja/2026-12-16-sandbox-explorer3-log.md)）
- format/string assemblyの導線 — interpolation済み文字列を`fmt.Fprintf`へ渡すとvet由来E0001になり、初心者は`fmt.Fprint`へ退避する必要がある。言語側のformat機能、guideでのprintf-style注意、vet診断の翻訳のどこで扱うかは未決（[観測](sketch/ja/2026-12-16-sandbox-explorer3-log.md)）
- imported Go named scalarのoperator/conversion ergonomics — `token.Pos`などの大小比較や算術に`Go.conv`が必要で、position-heavyなcodeではnoiseが大きい。underlying scalarが分かる場合にcomparison/arithmetic loweringを許すかは未決。`Char`↔`Int32`のv1明示変換方針とは分けて判断する（post-v0.1.0候補、gom-usecases [gap inventory](https://github.com/podhmo/gom-usecases/blob/main/docs/sketch/ja/2026-12-06-goparser-language-fit-gap-inventory.md)）

### ツール

- intrinsic inspection surfaceの均一化 — `gom info Go.Map`などは出るが`gom info Go`や`Go.Func1`は`stat ... no such file or directory`になり、`Go.funcN`/`Go.fnN` adapterのdiscoveryに失敗する。pseudo-packageやgenerated intrinsicをinfo surfaceに載せるかは未決（[観測](sketch/ja/2026-12-16-sandbox-explorer3-log.md)）
- `.gomi` diffのpublic/private noise分離 — public API変更とprivate claim noiseが混ざり、大規模コードのreviewで読み分けが必要。表示/生成を分ける最小方針は未決。internal type追加時のclaim忘れとfn/let exact claim driftは観測入力だが、name-only durable claimの再検討は含めない（post-v0.1.0候補、gom-usecases [gap inventory](https://github.com/podhmo/gom-usecases/blob/main/docs/sketch/ja/2026-12-06-goparser-language-fit-gap-inventory.md)）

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
