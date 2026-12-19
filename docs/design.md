# Gom 設計ドキュメント

本書は Gom コンパイラの実装アーキテクチャと言語設計の根拠を定義する。外部仕様の正は [spec.md](spec.md)、個別設計の決定記録は [decisions/](decisions/) を参照。

---

## 1. 設計目標

**v1 必須要件**

- 第一級の直和型（sum types）およびレコード型
- `match` の網羅性検査（警告ではなくコンパイルエラーとして強制）
- 式指向（全構文要素が値を評価・返却）
- Hindley–Milner（HM）型推論
- デフォルト不変（イミュータブル）
- 生成 Go コードが `go build` / `go vet` を通過し、以下の 2 条件を満たすこと
  - **デバッグ可能性**: 識別子対応・平坦な制御フロー・ソース位置対応により、障害時に生成 Go コード単体で原因追跡が可能
  - **Go からの利用可能性**: Go コードから自然な API として Gom パッケージを呼び出し可能
- 無宣言かつ Go 互換構文での Go パッケージ呼び出し
- AI エージェント消費を第一とした診断出力（既定で JSON Lines）

**v1 非目標**

- 遅延評価（正格評価のみ）
- 型クラス / トレイト、高カインド型（HKT）、GADT
- エフェクトシステム、独自ランタイム、独自 GC
- OCaml 風ファンクタ（モジュールは Go パッケージと 1:1 対応）
- 生成 Go コードの人手保守（生成物は可読なビルド成果物でありソースではない。これにより内部表現と最適化の自由度を留保する）

**初期成功基準**: 多機能化ではなく、最小限の ML 系機能を用いたプログラムと通常の Go プログラムの自然な共存。

**型検査の独立性**: Gom の型検査は Go から独立しつつ、生成コードは常に Go の型検査を通過する。Go の型系で直接表現不能な Gom 型は単相化（具体化）またはラッパー生成で表現する。

### 1.1 他言語からの機能取捨

| 機能 | 由来 | 採否 |
| --- | --- | --- |
| 代数的データ型（ADT）・パターンマッチ・`let` 式 | OCaml / Haskell | 採用 |
| 並置によるカリー化関数適用 `f x y` | Haskell / OCaml | 採用 |
| パイプ `\|>` `<\|`・関数合成 `>>` `<<` | F# | 採用 |
| エラー伝播パイプ `\|?>` | F# `Result.bind` + Go `%w` | 採用（独自演算子。`GoError` を自動ラップ） |
| Go 呼び出しの `_` プレースホルダ `f(_, 10)` | Scheme `cute` (SRFI 26) / Scala | 採用（Go 関数限定。非 `_` 引数はクロージャ生成時に正格評価） |
| ラベル付き引数 `~x` | OCaml | 必須ラベルのみ採用（省略可能引数 `?x` は不採用） |
| インターフェースファイル（`.mli` 相当） | OCaml | 採用（`.gomi`。ライブラリパッケージでは必須） |
| インラインテスト宣言 | Rust | 採用（`test "名前" { ... }`） |
| 無設定の公式フォーマッタ | Go (`gofmt`) / Elm | 採用（`gom fmt`） |
| オフサイドルール | Haskell | 不採用（字下げは構文的意味を持たない） |
| `where` 節・`$`・型クラス | Haskell | 不採用（アドホック多相は明示的辞書渡しで記述 — [decision](decisions/2026-11-19-ad-hoc-poly-dict-passing.md)） |
| `let ... in`・`begin ... end`・`;;` | SML / OCaml | 不採用（波括弧ブロックに統一） |
| 可変参照 `ref` | OCaml | `Ref a` 型として限定採用 |

---

## 2. コンパイラアーキテクチャ

コンパイラは 8 フェーズの直列パイプラインで構成し、5 段階の中間表現（表層 AST → 名前解決済み AST → 型付き AST → Core IR → 生成 Go ソース）を経由する。`go/ast` はフェーズ間 IR ではなく、フェーズ 7 内部で式・型断片を文字列化する補助表現としてのみ用いる。

```
.gom ─► 1 字句解析 ─► 2 構文解析 ─► 3 名前解決 ─► 4 型検査・推論
                                                        │
        go build ◄─ 8 出力 ◄─ 7 Go コード生成 ◄─ 6 脱糖・match コンパイル ◄─ 5 パターン検査
```

| フェーズ | 処理内容と出力 IR |
| --- | --- |
| 1 字句解析 | ソース → トークン列 |
| 2 構文解析 | 再帰下降 + Pratt 法（エラー回復付き）→ **表層 AST**。全ノードのソース位置、コメント・空行の trivia（`gom fmt` と共用）、字下げ診断用の行・先頭トークン byte 列索引（`Layout`）、糖衣構文を保持 |
| 3 名前解決 | 識別子のスコープ・モジュール束縛、依存 `.gomi`（`internal/gomimport`）と Go パッケージ（`internal/goimport`）の型読み込み → **名前解決済み AST**。全識別子がシンボル（定義位置、Gom/Go 区分、テストスコープ区分）を参照。`Layout` はファイル別 side table として `check` へ渡す |
| 4 型検査・推論 | HM 推論 + 単一化、数値演算子の型確定 → **型付き AST**。全ノードに型を付与し、適用ノードに構造化 `CallInfo`（対象シンボル・型引数・適用引数数・残余引数・Gom/Go 呼び出し規約・直接呼出可否）を記録 |
| 5 パターン検査 | 型付き AST 上で usefulness アルゴリズムにより網羅性・冗長性を判定し、違反時は反例付きエラーを生成 |
| 6 脱糖・match コンパイル | パイプ・`try`・`\|?>` の展開、`match` の決定木変換、arity 解析、テスト分離 → **Core IR**（糖衣なし・ANF） |
| 7 Go コード生成 | 宛先渡し（DPS）による式→文変換。文構造・字下げ・`//gomsrc` sentinel は `bytes.Buffer` へ直接出力し、式・型断片のみ `go/ast` + `go/printer` で描画する hybrid emission |
| 8 出力 | ファイル組立、`format.Source` 整形、`//gomsrc` sentinel の `//line` ディレクティブ置換 → **生成 Go ソース** |

**純粋性とエラー回復**（[decision](decisions/2026-12-04-error-recovery-suppression-matrix.md)）: 各フェーズは純粋関数として実装し、フェーズ別ゴールデンテストを置く。`parse` エラー時は後続へ進めない。`resolve` エラー時は best-effort の名前解決済み AST を `check` へ、`check` エラー時は best-effort の型付き AST を `pattern` へ渡し、単一コンパイルで独立した診断を一括収集してフェーズ 4・5 後に報告する。一次エラーに起因する派生診断は、quiet recovery meta・網羅性行列からの損傷腕除外・完全重複診断の dedup で抑止する。`resolve` / `check` / `pattern` のいずれかにエラーが存在する場合、`lower` 以降へは進まず成果物も出力しない。

**コンパイル単位**（[decision](decisions/2026-11-05-package-compilation-unit.md)）: `resolve` と `check` はディレクトリ（＝パッケージ）内の全 `.gom` ファイルを単一単位（`resolve.Files` / `check.Files`）とし、トップレベルスコープと型同一性をシンボルのポインタ同一性で保証する。`pattern`・`lower`・`codegen` はファイル単位で動作し、兄弟ファイルと依存パッケージの宣言は再解決せずデータ（`pattern.Options.Decls`、`lower.Env.Siblings`、`check.TypeDeclSource`）として受け取る。`import` 宣言はファイルローカル、生成ファイル出力もファイル単位だが、`extern go` のシグネチャ view はパッケージ単位で共有する。ただし `_test.gom` 由来の `extern` overlay は test-only ファイルの import member table にのみ適用し、本体ファイルには生の Go メンバを残す。

**遅延メンバ適用の不動点解決**（[decision](decisions/2026-11-05-deferred-member-application.md)）: メンバ選択 `x.M` のレシーバ型が未解決メタ変数の間、`check` は選択を `pendingSels`、その上の適用 `x.M(args)` を `pendingApplies` に保留し、呼び出し規約未確定のまま引数のみ暫定検査する（`_`・`..e`・ラベル・引数タプルを保持し規約診断を抑止）。`finalize` 内の `revisitSelects` がレシーバ確定済みのメンバを解決し、Go 規約（`replayGoApply`）または Gom 規約（`replayGomApply`）で適用を再評価して `CallInfo` を確定する。ある再評価が別の先行レシーバを束縛し得るため、`revisitSelects` は収束まで不動点反復を行い、`lower` 到達時点で全適用の規約が確定済みである不変条件を保証する。

**推論後静的 lint（可変値共有・境界コピー警告）**（[decision](decisions/2026-11-04-mutable-sharing-lint.md)、[decision](decisions/2026-11-05-go-mutation-warning.md)、[decision](decisions/2026-11-23-user-mutable-structures.md)）: 全メタ変数が既定化またはエラー報告された `finalize` 後に `lintMutableSharing` を実行する（警告は後続フェーズを阻害しない）。解決済み要素型、型宣言本体を展開する `tyCons` 表、綴りではなく宣言同一性で組み込み型を識別する `shadowedBuiltin` を参照し、以下を検査する:

- **W0701 / W0702**（spec 10 章）: `Chan.make` の要素型、および `go { ... }` が字句的に捕捉する変数（本体内の `Var` / `MemberExpr` が `go` 外で束縛された `KindVar` シンボルを参照）の可変性警告。
- **W0501**（spec 8.5）: `Unit` 戻り値の Go 呼び出しで `[]T` パラメータへ `List` 引数を渡す際の境界コピー警告（チェッカが引数に付与した `Slice` 印付き `Ascribe`＝スライス物質化を検出）。

可変性判定 `containsMutable` は以下の規則に従う:
1. 組み込み可変型集合 `Ref` / `Array` / `Ptr` / `Go.Slice` / `Go.Map` を直接可変と判定する。ただし `Ptr T` で `T` が `sync.Mutex`・`sync/atomic.Value` 等の内部同期済み Go 型である場合は `sharedGoTypePtr` により免除する。
2. 型構成子 `Con` は `tyCons` でレコード/直和型のフィールドへ推移的に再帰展開する（再帰型は `seen` 集合で停止）。
3. パッケージ境界越しに実装が隠蔽された不透明型（`extern` 裏付け型および `.gomi` で `kindAbstract` のみ公開する抽象型）は、`.gomi` 内の手書きディレクティブ `//gom:mutable <name>`（名前のみ指定。ツールチェーンは自動生成せず、`gom info` 再生成時に引き継ぐ）で著者が明示する。

### 2.1 Core IR の不変条件

言語意味論はすべて Core IR 上で確定させ、`codegen` に意味判断を行わせない。

1. **評価順序の ANF 正規化**: 全部分式を評価順の束縛列（ANF）へ変換済みとする（ラベル付き引数のソース順評価→宣言順渡し、`_` プレースホルダの先行評価、`select` 腕、パイプ展開を含む）。
2. **Arity と呼び出し規約の分類**: 全適用を「既知関数の飽和呼び出し」「部分適用（生成クロージャ明示）」「未知関数値への残余 arity 呼び出し」「Go 関数呼び出し」に分類済みとする。
3. **Go 境界変換の明示化**: `(T, error)` → `Result`、数値幅変換、`any` ボックス化、スライスコピー、interface 代入をすべて明示ノード化する。Go 戻り値数は、0 個を `GoResultsNone`（discard 文 + 明示 `Unit` 値、[decision](decisions/2026-11-03-void-go-call-results.md)）、3 個以上を `GoResultsNary`（タプル物質化）および `GoResultsTupErr`（末尾 `error` → `Result Tuple GoError`、要素別変換は `ResultFromGo.ElemConv` が保持、[decision](decisions/2026-11-18-nary-go-results.md)）として 1・2 戻り値と明確に区別する。
4. **パターンマッチの決定木化**: 表層パターンを完全消去し、Go 由来不正値に対する `default` panic 分岐も明示する。
5. **脱出境界の明示**: `try` は最内の利用者関数境界、`|?>` は `lower` が導入するパイプ局所クロージャ境界への脱出ノードとする（unguarded `try` を含むパイプの区間分割融合は §4.6）。
6. **多相定義の単相化と関数値分離**: 多相定義と実行時関数値を区別し、値参照箇所では型引数具体化とアダプタ生成を確定する（[function-value-representation](decisions/2026-11-02-function-value-representation.md)、[function-representation](decisions/2026-11-01-function-representation.md)）。ADT コンストラクタの具体化型引数はノード結果型 `Typ` の終端 `Con.Args` を唯一の正とし、別個の `TypeArgs` フィールドは持たない（[ctor-typeargs-removed](decisions/2026-11-19-ctor-typeargs-removed.md)）。
7. **エントリポイントの確定**: `package main` の `fn main () -> Unit` を `FuncDecl.IsEntry` フラグに確定し、`codegen` は識別子を見ず同フラグのみで `func main()` を出力する（[fn-main-entrypoint](decisions/2026-11-04-fn-main-entrypoint.md)）。
8. **等価比較プランの確定**: `==` / `!=` / `assert_eq` の比較方式を `core.Equal` / `CallBuiltin.Eq` の `EqPlan` として確定する（§4.9）。
9. **整数の符号・ビット幅**: `Int`/`Int64` は `int64`、`Uint`/`Uint64` は `uint64` を正規値表現とし、生の `int`/`uint` は Go 境界 view（内部型 `Go.Int`/`Go.Uint`）として変換する。`@method` 生シグネチャで厳密に 64bit 幅を要求する場合は `Int64`/`Uint64`、生 `uint` には `Uint` を用いる（[decision](decisions/2026-11-25-uint-first-class.md)）。
10. **定数畳み込みの抑止**: `Float` の `+ - * / < <= > >= == !=` および整数系の `+ - * /` で両被演算子が数値リテラルの場合、Go コンパイラの任意精度定数畳み込みを回避して演算単位の機械幅評価（spec 3.3）を強制するため、左被演算子を一時変数に束縛する（[decision](decisions/2026-11-05-numeric-arithmetic-per-operation.md)）。
11. **ソース位置の保持**: 全ノードが元 `.gom` ソースの span を保持する。
12. **短絡論理演算の分岐化**: `&&` / `||` は右辺が atom のみなら `core.Binary` とし、複合式の場合は右辺の束縛列を選択枝内に閉じ込めた `ShortCircuit` 印付き合成 `core.If` へ降ろす（外側の ANF 列への漏出による先行評価を防止）。`@tailrec` はこの合成分岐をソース上の末尾位置に算入しない。

```
// Gom: ラベル付き引数の並べ替え
transfer ~amount: (expensive_a ()) alice ~to: (expensive_b ())

// Core IR: 評価はソース順、呼び出しは宣言順
let t1 = expensive_a ()
let t2 = alice
let t3 = expensive_b ()
call transfer(t2, t3, t1)
```

**トップレベル静的関数エイリアスと分解束縛**:
ローカルの非 thunk 関数への純粋参照（エイリアス連鎖を含む）であるトップレベル `let` 束縛は、Go パッケージ初期化子を持たない正規 arity 1 の名前付きラッパー関数（`core.FuncDecl.ValueAlias`）へ降ろし、変数シンボルおよび `Var`/`CallFunc` 参照を維持する。計算を伴う初期化子は正格な `VarDecl` に留める。この対象分類は `internal/staticalias` に置き、`eval` のパッケージ初期化グラフと共有する（[shared-static-alias-classification](decisions/2026-11-06-shared-static-alias-classification.md)、[static-function-alias-declarations](decisions/2026-11-03-static-function-alias-declarations.md)）。

同じラッパー規則は分解束縛（例: `let (again, _) = (count, 0)`）内の関数型変数にも適用する。隠れ集約値自体は正格な `VarDecl` として初期化子・副作用・評価順を維持しつつ、束縛シンボルは要素の基底関数を直接呼ぶ `ValueAlias` `FuncDecl` となる。要素追跡は静的に形状が確定する構造（パターンと整合するタプル/レコード/リスト/コンストラクタリテラル、透過的型注釈、ブロック末尾式）のみを透過し、呼び出し・条件分岐・変数を介する集約は正格射影を保つ。ブロック末尾を透過した単純束縛 `let g = e` でも、ブロック内文の副作用を保持するため `e` を隠れ正格 `VarDecl` として残す。ラッパー化後に残存する変数間の初期化依存サイクルは Go の初期化モデルで順序付け不能なため、Core IR 上で `.gom` 束縛に対する **E0907** として拒否する（[aggregate-function-bindings](decisions/2026-11-05-aggregate-function-bindings.md)）。

### 2.2 ソース位置の対応

位置の正は UTF-8 バイトオフセットとし、行・列・UTF-16 オフセットは出力時に算出する。内部では `.gom` span ↔ Core IR ↔ 生成 Go 行の対応表 `diag.SourceMap`（`Anchor` 列）を保持する。

**行単位再固定（per-line re-pin）と構築**: `codegen` は行頭出力（`pad()`）ごとに現在ノードの `curSpan`（`}` 系は括り構文全体の span）を `//gomsrc` sentinel として出力し、`//line` 置換と同一操作で `SourceMap` を構築する。これによりディレクティブと対応表の不一致および継続行の drift は構造上発生しない（[source-location-correspondence](decisions/2026-11-03-source-location-correspondence.md)、[sourcemap-repin](decisions/2026-11-17-sourcemap-repin.md)）。`SourceMap` / `TestSourceMap` は `build.Result` に格納され、`SpanAt`（生成行→span）・`LineAt`（offset→生成行）を提供する。

**診断パスと `//line` 相対パスの分離**（[decision](decisions/2026-12-16-output-relative-line-path.md)、[decision](decisions/2026-11-28-dependency-gomi-diagnostic-path.md)）:
- コンパイラ診断の `span.file` は入力ソース識別子（依存 `.gomi` もモジュール相対へ正規化せず実際に読んだホストパス）を保持する。
- 生成 `.go` の `//line` ファイルオペランドは起動 cwd 非依存の成果物相対スラッシュ区切りパス（`build.Input.LinePath`）とする。ソース（symlink 解決後）と出力ディレクトリを絶対パス化した上で相対パスを算出し、算出不能時のみ絶対パスとする。anchor span は入力識別子のまま保持し、CLI が `GoPosIndex` へ成果物パス alias を登録して逆引きする。

**Go ツール出力とスタックの逆写像**:
- `internal/build.GoPosIndex`: ファイル名をコンパイル入力へ解決し `line:col` をクランプ済み point span へ写像する。`AddSourceMap` 登録時は `ResolveMatch` が `SourceMap.Candidates` で報告行を出力し得る全生成行（空行・コメント・ディレクティブ行を除外）を列挙し、単一構文ならその span（列範囲外は構文全体）、同一 `.gom` 行に複数構文が対応する真の曖昧性のみ union を ambiguous として返す（[gotool-position-inverse](decisions/2026-11-06-gotool-position-inverse.md)）。手書き Go やツールチェーンのパスは位置なしで残す。
- `GoToolDiagnostics`: `file:line:col:` 行を **E0001**（`source: "go"`）へ畳み込み、字下げ継続行を直前診断の `details` へ集約する。`go vet` の exact message `non-constant format string in call to fmt.Fprintf` に限り、書式文字列 API と Gom 文字列補間の混同を示す note を付加する。
- スタックトレース: `diag.ParseStack` でフレームを分解し `GoPosIndex.ResolveStack` で span に逆写像する。`RenderStack` は対応フレームを `file:line:col` で描画し、`gom run` 用の `RenderStackInPlace` は PC offset trailer を保持したまま列補正を行う。ゴルーチン panic observer（§4.7.2）も同一基盤を用い、Gom 生成の `go {}` / `Task.spawn` ルートのみを対象とする（[decision](decisions/2026-11-28-goroutine-panic-reporting-policy.md)）。

**外部 `go` ツール起動規約**:
- `gom build`: 外部起動は opt-in とし、`-go` で出力ディレクトリ単位の `go build`、`-vet` で `go vet` を実行（併用可）して出力を上記 fold で逆写像する（[cli-gotool-invocation](decisions/2026-11-17-cli-gotool-invocation.md)、[build-vet-flag](decisions/2026-11-18-build-vet-flag.md)）。
- `gom test`: `go test -json` のビルドエラーおよび panic スタックを同経路で畳み込む。
- `gom run`: 子プロセスの終了コードを透過返却するため `go run` は使わず、一時バイナリへ `go build`（リンク失敗のみ同 fold を適用）して直接起動する（[gom-run](decisions/2026-11-18-gom-run.md)）。stderr は通常どおりストリーミングし、終了時に panic / fatal 塊のみ `RenderStackInPlace` で `.gom` 位置へ補正する（[decision](decisions/2026-12-03-runtime-panic-position-display.md)）。`go.mod` 非存在ディレクトリでは `gom.local/scratch` を module path とする起動スコープの一時 `go.mod` を `O_EXCL` で作成・終了時削除し、ツールチェーン依存は release build info / ソース checkout / `GOM_TOOLCHAIN_ROOT` から解決する（専用キャッシュなし、[module-external-run-init](decisions/2026-11-27-module-external-run-init.md)）。

### 2.3 診断の内部表現

**データモデルとサニタイズ**: 診断は `internal/diag` のデータ型を唯一の正とし、JSON Lines・text（将来の SARIF 等も同様）はそこからの純粋変換とする（LSP は提供しない、[decision](decisions/2026-11-19-lsp-withdrawn.md)）。`data` は機械可読用の正であり、text レンダラは `data` キーを個別解釈しない（人間向け一覧・表は診断生成フェーズが `details` / `labels` / `notes` へ整形格納する）。text レンダラはソース抜粋と人間向け自由文字列（`message` / `details` / `notes` / fix title / `labels[].message`）内の端末制御文字を可視代替文字へ置換し、タブを 4 空白、自由文字列内改行を `␊` へ変換する。JSON payload・`data`・fix edit text・テスト出力はサニタイズしない。

**回復時の重複診断抑止**: 同一の型不適合を複数 span で重複報告しない。例えばレコード文脈推論付きのパイプ被演算子で末尾適合が失敗した場合、`pipeCall` へ失敗済みフラグを渡して仮引数適合の再診断と回復用 **E0407** を抑止し、結果型の確定処理のみ行う（[decision](decisions/2026-11-27-record-contextual-inference.md)）。

**E0401 期待型由来（provenance）ラベル**:
最終適合不一致にのみ `expected type declared here` ラベルを付与し、独立した型制約不一致・数値リテラル制約失敗・分岐内部 join で切り離された腕・生の `Go.Any` 境界・ラムダ本体・演算子内部へは伝播させない。
- *式・フィールド注釈*: `checkExprAt` の型注釈 span を同一期待型が渡る `if`/`match` 腕およびブロック末尾式へ明示伝播する（[decision](decisions/2026-11-27-diagnostic-ux-next-step.md)）。レコードリテラルでは、フィールド宣言型が宣言型の型パラメータを含まない単相フィールド（ジェネリックレコード内の単相フィールドを含む）に限り `checkRecordLit` が `fieldInfo.sp` を渡す（[decision](decisions/2026-11-28-e0401-provenance-expansion.md)）。
- *関数・コンストラクタ引数*: `types.FuncParam` は拡張せず、被呼出シンボルの宣言構文から平坦化仮引数インデックス `pi`（`checkGomApply` 算出）用の由来表を構築する。明示単相注釈を持つ Gom `fn`・コンストラクタのみを対象とし（エイリアス展開前の表層型が宣言型パラメータに言及しないかで判定し、`.gomi` 経由のインポート宣言にも保持）、遅延メンバ再評価は v1 対象外とする（[decision](decisions/2026-11-28-e0401-call-argument-provenance.md)）。

**優先順位・負数リテラルの括弧補足 note**（型判定非介入、[decision](decisions/2026-12-16-application-selector-negative-literal-paren-hints.md)）:
- *関数適用と選択子の結合*: 適用検査時に該当表層形状をキューに積み、推論後に選択子引数の型と残余結果型を再判定して同一 span に残った過飽和適用不一致にのみ note を付与する。レコード spread 展開による引数数変化に対応するため、余剰 `Unit` 引数と直前選択子を値 span で照合して表層上の隣接性を確認する。遅延メンバではメタ変数が先行束縛され得るため、メンバ解決時の実シグネチャを別途記録して判定に用いる。
- *負数リテラルと二項減算*: パーサが保持する演算子 span で `-` 前後の空白を区別し、左被演算子が未解決メタの間は制約レコードに候補フラグを残し、最終型が関数型で制約失敗した場合のみ note へ昇格する（**E0801** でも構文形状と型付き本体形状の双方から同 note を付与）。

**E0201 未定義識別子の Typo 候補と自動修正**:
3 文字未満の入力、`TestOnly`、`Hidden`、テスト専用 builtin は全経路で候補から除外する。
- *`namespace: "member"`*: 参照メンバ表が存在する診断（通常モジュールメンバに加え、コンストラクタ fallback 経路の `Go.Map`/`Go.Slice` 操作メンバ不一致を含む）に対し、同表内の編集距離 1 候補を note と `data.candidates` に付与する。候補 kind は参照文脈で絞る（値: var/func/constructor/builtin［`pkg.Type.Ctor` の修飾子段は type も可］、型: type、コンストラクタパターン: constructor）（[decision](decisions/2026-11-28-e0201-member-typo-candidates.md)、[member-kind-policy](decisions/2026-11-28-e0201-member-typo-kind-policy.md)）。
- *コンストラクタ fallback*: モジュールメンバ不一致後の同名型 fallback と型修飾コンストラクタ不一致に限り、所有型のコンストラクタ表を候補源に追加する。同名候補ではモジュールメンバ表を優先し重複コンストラクタ候補を抑止する。型修飾形ではシャドーイング解決後の型シンボル/表をそのまま用いる（[decision](decisions/2026-11-28-e0201-ctor-fallback-candidates.md)）。
- *`namespace: "value"`（裸の未定義名）*: `undefinedTerm` が字句スコープ鎖を最内から走査し、シャドーイング dedup を kind フィルタより先に適用した上で var/func/constructor/builtin を候補化する。コンストラクタ候補は所有型シンボルが参照位置の型名前空間で可視なものに限定する（所有メタデータなしは後方互換のため絞らない）。`fixes` は付与しない（[decision](decisions/2026-11-28-e0201-bare-name-typo-candidates.md)、[decision](decisions/2026-11-28-bare-constructor-shadowing.md)）。
- *未 import の Gom stdlib 修飾子*: 未解決モジュール修飾子に限り、`gomimport` 由来の stdlib 短縮名索引（`build.Options` → `resolve.Config` 注入）から完全一致（import 漏れ）および OSA 距離 1（typo 候補、完全一致と排他）を `data.candidates` と note に出す。候補名が別パッケージや非モジュール名に束縛済みの場合は除外し、同一 stdlib パッケージが import 済みなら typo 指摘のみ残して重複 import を案内しない（alias 提案・Go パッケージ探索は行わない）。未 import 候補には先頭候補の既定短縮名 `import` を挿入する safe fix を付与する（`syntax.File` の import 列・コメント・layout から `gom fmt` の path / Go フラグ / 名前順を保てる場合のみ生成し、連続行コメントの所有権を維持、ブロックコメント境界や非正規順の既存 import 列では抑止）。`gom fix` は `diag.ImportEdit` メタデータで同一 import を dedup し、同一点挿入を正規順で連結する（[decision](decisions/2026-11-28-e0201-unimported-stdlib-candidates.md)、[decision](decisions/2026-11-28-import-addition-safe-fix.md)）。

**診断カバレッジ meta-test**（[decision](decisions/2026-11-27-diagnostic-coverage-positive-assertions.md)）: 現役診断コードの既定検証先をフェーズ別に `testdata/spec/` へ固定し、例外を `unit integration` / `checker recovery` / `compiler-internal`（利用者ソースから到達しない `lower`/`core` 不変条件診断、カバレッジ対象外）/ `reserved`（本番 emitter 未実装）/ `retired`（**E0503** 等。**E0204**・**E0704** は spec fixture 管理）に分類する。`unit` / `recovery` 例外は、例外表が指名したテスト関数本体内で承認済み肯定アサーション（`requireCodes(t, diags, "E0502")` 形式）の直接引数として検証されていることを要求する。

### 2.4 実装言語

コンパイラは Go で単一バイナリとして実装する。パッケージ読み込みに `go/types`・`go/importer`、式・型断片描画に `go/ast`・`go/printer` を直接利用する。内部 AST・IR の直和型は sealed interface + type switch で表現し、網羅性を静的検査ツール（§8）で強制する。バリアント追加時の漏れ検出を保証するカナリアテスト（`testdata/sumtype/`、Go バージョン・ジェネリクス対応を含む）を CI に常設する。

### 2.5 Go パッケージの読み込みと境界型強制

**Export data ローダ**（[decision](decisions/2026-11-03-import-go-loading-mechanics.md)）:
- `internal/goimport.Loader` は `go/packages` に依存せず、`go list -export` で得た export data を `go/importer.ForCompiler` で読み込み、`go/types` から Gom 型を自動導出する（`Config.Dir` で対象モジュール、`Config.GoBin` で Go コマンドを指定し、stdlib と `replace` 含むモジュール依存を統一処理）。
- `types.Identical` が要求するオブジェクト同一性を保つため、単一コンパイル（同一モジュール文脈）内では 1 つの `Loader`（`token.FileSet` と importer）を共有する。プロセス横断・モジュール横断のデコード済みデータ共有は行わず、同一モジュール文脈内のみ CLI スケジューラの loader pool で dedup する（[decision](decisions/2026-12-03-goimport-decode-sharing.md)）。
- Gom 側の名前付き Go 型は `(package path, declaration name)` 参照で表し、`Loader` が対応する `*go/types.Named` を保持してメソッド解決に使う。Go 型エイリアスは基底型へ正規化し、`error` エイリアスも単一/末尾 `error` の戻り値規約を継承する（[decision](decisions/2026-11-03-go-error-alias-results.md)）。
- プロセス間の `go list` 反復はファイルキャッシュ `exportCache` で吸収する（キー: パッケージパス・`Config.Dir`・Go バイナリ識別子・`GOOS`/`GOARCH`/`GOFLAGS`/`GOWORK`・最寄り `go.mod`/`go.sum` の mtime。ヒット時は export file の stat とソース dir 最大 mtime で検証。`GOM_GOIMPORT_CACHE_DIR` / `GOM_GOIMPORT_NOCACHE` で制御し、失敗時は素通り、[decision](decisions/2026-11-18-golist-export-cache.md)）。コールドキャッシュ時の Go 依存ビルドコストはツールチェーンの責務として許容する（[decision](decisions/2026-12-01-goimport-cold-export-data-cost.md)）。
- 表現不能な型を含むシンボルも理由付きで名前解決表に残し、参照時のみ **E0501** を報告する。`extern` 宣言は自動導出束縛を上書きし、シグネチャ照合ではローダの oracle によりメソッドなし defined 関数型の `Go.FuncN` 展開および underlying 一致の名前付きコレクション ↔ 生 `Go.Slice`/`Go.Map` 対を許容する（`lower` は `core.ConvNamed` で必要な Go 型変換のみ出力、[decision](decisions/2026-12-16-extern-named-collection-views.md)）。
- 依存 Gom パッケージは `internal/gomimport` が `.gomi` のみを読み込み、自パッケージ型名を import path 修飾の `types.Con` に書き換え、コンストラクタのフィールド名と宣言 arity を公開する。

**Go 境界の型強制と物質化**（[HTTP boundary](sketch/2026-11-03-go-http-boundary-verification.md)、[decision](decisions/2026-11-03-go-interface-assignment-and-fields.md)）:
- *Interface 代入と struct フィールド*: 単一化には代入互換性（assignability）を混ぜず、式の期待型境界でのみ `check.InterfaceSource` が共有 `go/types` セッションを照会して `Ascribe.Iface` を記録する（未解決フィールド型は解決後まで遅延）。`lower` は `ConvNum` で数値具体型を確定後に `core.ConvIface` を生成する。`check.FieldSource` は公開フィールドの Gom 型と生 Go 型を返し（差分は `MemberExpr.GoFieldType` が保持）、`lower` は後続式の副作用より前の読み取り順序と nil panic を保存するため選択子を即座に一時変数へ束縛してから数値変換を行う。
- *具体化ジェネリック Go 型のメソッド集合照会*: 型テストの実装可能性判定など「反証」と「判定不能」を区別する位置では `check.InterfaceAssignabilitySource` を使う。ローダが保持する `go/types.Named.Origin()` に対し全型引数が境界型へ写像できた場合のみ `types.Instantiate` で再構成して判定し、写像不能または不正な具体化は undecided（型テストは possible 維持）とする（ジェネリック Go 型自体の公開許容範囲は不変、[decision](decisions/2026-12-01-instantiated-go-methodset-oracle.md)）。
- *`Go.Any`（`any`）境界*: 値位置の `Go.Any` 期待型適合は `conformExpr` が `Ascribe{Conv: true}` で包み、`lower` が `ConvBoxAny`（数値は `convBoxSrc` で Gom 正規表現へ物質化後に `any(x)`）を出力する。Core 型として `Go.Any` が残るため、`-> Go.Any` 宣言結果や `.gomi` の `let x : Go.Any` は `d.Body.Tail.Type()` から `any` を得る。型引数位置は不変（invariant）であり、値スロット用の `unify` と構造比較用の `unifySub` を分離することで、`Option Go.Any` 期待下の未解決メタは `Go.Any` に束縛（`Option[any]`）しつつ具体型 `Option Int` は拒否する（[decision](decisions/2026-11-06-go-any-conformance-materialize.md)）。
- *メソッドなし defined 関数型*: 値位置に限り（コンテナ型引数は不変）生の `Go.FuncN` ↔ nominal ハンドルの暗黙変換を認める。`Go.FuncN` → nominal は非変換 `Ascribe`（Go 呼び出し引数は `goConvKindOf`）から `core.ConvNamed`（`pkg.F(x)`）へ降ろす。逆方向（nominal → `Go.FuncN`）は明示期待型では Core 静的型整合のため `(func(...))(x)` を出力し、Go 呼び出し引数では assignability で足りるため変換ノードを省く（[decision](decisions/2026-12-16-defined-func-implicit-conversion.md)）。
- *名前付き Go コレクション型（`type S []T` / `type M map[K]V`）*: `sort.Float64Slice` や `net/http.Header` に対する空コレクション直接推論を成立させるため、メソッド有無を問わず値位置に限り生 `Go.Slice`/`Go.Map` ↔ nominal 対を単一化する（要素・キー・値は不変、interface 期待型への連
