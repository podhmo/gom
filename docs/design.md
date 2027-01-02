# Gom 設計ドキュメント

本書は Gom コンパイラの実装アーキテクチャと言語設計の根拠を定義する。外部仕様の正は [spec.md](spec.md)、個別設計の決定記録は [decisions/](decisions/) を参照。

---

## 1. 設計目標

v1 必須要件

- 第一級の直和型（sum types）およびレコード型
- `match` の網羅性検査（警告ではなくコンパイルエラーとして強制）
- 式指向（全構文要素が値を評価・返却）
- Hindley–Milner（HM）型推論
- デフォルト不変（イミュータブル）
- 生成 Go コードが `go build` / `go vet` を通過し、以下の 2 条件を満たすこと
  - デバッグ可能性: 識別子対応・平坦な制御フロー・ソース位置対応により、障害時に生成 Go コード単体で原因追跡が可能
  - Go からの利用可能性: Go コードから自然な API として Gom パッケージを呼び出し可能
- 無宣言かつ Go 互換構文での Go パッケージ呼び出し
- AI エージェント消費を第一とした診断出力（既定で JSON Lines）

v1 非目標

- 遅延評価（正格評価のみ）
- 型クラス / トレイト、高カインド型（HKT）、GADT
- エフェクトシステム、独自ランタイム、独自 GC
- OCaml 風ファンクタ（モジュールは Go パッケージと 1:1 対応）
- 生成 Go コードの人手保守（生成物は可読なビルド成果物でありソースではない。これにより内部表現と最適化の自由度を留保する）

初期成功基準: 多機能化ではなく、最小限の ML 系機能を用いたプログラムと通常の Go プログラムの自然な共存。

型検査の独立性: Gom の型検査は Go から独立しつつ、生成コードは常に Go の型検査を通過する。Go の型系で直接表現不能な Gom 型は単相化（具体化）またはラッパー生成で表現する。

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
| 2 構文解析 | 再帰下降 + Pratt 法（エラー回復付き）→ 表層 AST。全ノードのソース位置、コメント・空行の trivia（`gom fmt` と共用）、字下げ診断用の行・先頭トークン byte 列索引（`Layout`）、糖衣構文を保持 |
| 3 名前解決 | 識別子のスコープ・モジュール束縛、依存 `.gomi`（`internal/gomimport`）と Go パッケージ（`internal/goimport`）の型読み込み → 名前解決済み AST。全識別子がシンボル（定義位置、Gom/Go 区分、テストスコープ区分）を参照。`Layout` はファイル別 side table として `check` へ渡す |
| 4 型検査・推論 | HM 推論 + 単一化、数値演算子の型確定 → 型付き AST。全ノードに型を付与し、適用ノードに構造化 `CallInfo`（対象シンボル・型引数・適用引数数・残余引数・Gom/Go 呼び出し規約・直接呼出可否）を記録 |
| 5 パターン検査 | 型付き AST 上で usefulness アルゴリズムにより網羅性・冗長性を判定し、違反時は反例付きエラーを生成 |
| 6 脱糖・match コンパイル | パイプ・`try`・`\|?>` の展開、`match` の決定木変換、arity 解析、テスト分離 → Core IR（糖衣なし・ANF） |
| 7 Go コード生成 | 宛先渡し（DPS）による式→文変換。文構造・字下げ・`//gomsrc` sentinel は `bytes.Buffer` へ直接出力し、式・型断片のみ `go/ast` + `go/printer` で描画する hybrid emission |
| 8 出力 | ファイル組立、`format.Source` 整形、`//gomsrc` sentinel の `//line` ディレクティブ置換 → 生成 Go ソース |

純粋性とエラー回復（[decision](decisions/2026-12-04-error-recovery-suppression-matrix.md)）: 各フェーズは純粋関数として実装し、フェーズ別ゴールデンテストを置く。`parse` エラー時は後続へ進めない。`resolve` エラー時は best-effort の名前解決済み AST を `check` へ、`check` エラー時は best-effort の型付き AST を `pattern` へ渡し、単一コンパイルで独立した診断を一括収集してフェーズ 4・5 後に報告する。一次エラーに起因する派生診断は、quiet recovery meta・網羅性行列からの損傷腕除外・完全重複診断の dedup で抑止する。importのmember tableが得られない場合は、`resolve`がunavailable moduleを`Resolved`のside tableで公開し、`check`のimport-unavailable provenanceがsignature依存のE0407 / E0510だけを抑止する（[decision](decisions/2027-01-02-import-unavailable-inference-suppression.md)）。`resolve` / `check` / `pattern` のいずれかにエラーが存在する場合、`lower` 以降へは進まず成果物も出力しない。

コンパイル単位（[decision](decisions/2026-11-05-package-compilation-unit.md)）: `resolve` と `check` はディレクトリ（＝パッケージ）内の全 `.gom` ファイルを単一単位（`resolve.Files` / `check.Files`）とし、トップレベルスコープと型同一性をシンボルのポインタ同一性で保証する。`pattern`・`lower`・`codegen` はファイル単位で動作し、兄弟ファイルと依存パッケージの宣言は再解決せずデータ（`pattern.Options.Decls`、`lower.Env.Siblings`、`check.TypeDeclSource`）として受け取る。`import` 宣言はファイルローカル、生成ファイル出力もファイル単位だが、`extern go` のシグネチャ view はパッケージ単位で共有する。ただし `_test.gom` 由来の `extern` overlay は test-only ファイルの import member table にのみ適用し、本体ファイルには生の Go メンバを残す。

遅延メンバ適用の不動点解決（[decision](decisions/2026-11-05-deferred-member-application.md)）: メンバ選択 `x.M` のレシーバ型が未解決メタ変数の間、`check` は選択を `pendingSels`、その上の適用 `x.M(args)` を `pendingApplies` に保留し、呼び出し規約未確定のまま引数のみ暫定検査する（`_`・`..e`・ラベル・引数タプルを保持し規約診断を抑止）。ただし直接の`Go.funcN` inline lambda conversionはmember確定前の期待型では検査できないため、surface syntaxとlexical contextを保持したplaceholderへ置き、replay時のsettled parameter typeでcheckし直す（[decision](decisions/2027-01-01-deferred-gofunc-seed.md)）。`finalize` 内の `revisitSelects` がレシーバ確定済みのメンバを解決し、Go 規約（`replayGoApply`）または Gom 規約（`replayGomApply`）で適用を再評価して `CallInfo` を確定する。ある再評価が別の先行レシーバを束縛し得るため、`revisitSelects` は収束まで不動点反復を行い、`lower` 到達時点で全適用の規約が確定済みである不変条件を保証する。

推論後静的 lint（可変値共有・境界コピー警告）（[decision](decisions/2026-11-04-mutable-sharing-lint.md)、[decision](decisions/2026-11-05-go-mutation-warning.md)、[decision](decisions/2026-11-23-user-mutable-structures.md)）: 全メタ変数が既定化またはエラー報告された `finalize` 後に `lintMutableSharing` を実行する（警告は後続フェーズを阻害しない）。解決済み要素型、型宣言本体を展開する `tyCons` 表、綴りではなく宣言同一性で組み込み型を識別する `shadowedBuiltin` を参照し、以下を検査する:

- W0701 / W0702（spec 10 章）: `Chan.make` の要素型、および `go { ... }` が字句的に捕捉する変数（本体内の `Var` / `MemberExpr` が `go` 外で束縛された `KindVar` シンボルを参照）の可変性警告。
- W0501（spec 8.5）: `Unit` 戻り値の Go 呼び出しで `[]T` パラメータへ `List` 引数を渡す際の境界コピー警告（チェッカが引数に付与した `Slice` 印付き `Ascribe`＝スライス物質化を検出）。goimport loaderはexport dataに残らないcallee doc commentの`//gom:slice-nonmutating`を、`go list`が選択した非test Go file（`GoFiles` + `CgoFiles`）だけから読み、parameter-alignedな契約を`resolve.Symbol`へ載せる。選択fileはexport cache entryにも保持し、custom build tagsやGOFLAGSを`go/build`で再評価しない。checkerはそのprecision hintだけを参照し、copyの意味や生成コードは変えない。
- W0503（spec 8.1）: `Unit` resultのpointer receiver methodを`Ptr`でないtemporary receiverへ呼ぶ警告。direct method selectionに加え、method value bindingをwhole-symbol alias chainまで追跡する。receiver capture元は同じなので、同一method value経由の警告は1回へdedupする（[decision](decisions/2027-01-01-w0503-indirect-coverage.md)）。

可変性判定 `containsMutable` は以下の規則に従う:
1. 組み込み可変型集合 `Ref` / `Array` / `Ptr` / `Go.Slice` / `Go.Map` を直接可変と判定する。ただし `Ptr T` で `T` が `sync.Mutex`・`sync/atomic.Value` 等の内部同期済み Go 型である場合は `sharedGoTypePtr` により免除する。
2. 型構成子 `Con` は `tyCons` でレコード/直和型のフィールドへ推移的に再帰展開する（再帰型は `seen` 集合で停止）。
3. パッケージ境界越しに実装が隠蔽された不透明型（`extern` 裏付け型および `.gomi` で `kindAbstract` のみ公開する抽象型）は、`.gomi` 内の手書きディレクティブ `//gom:mutable <name>`（名前のみ指定。ツールチェーンは自動生成せず、`gom info` 再生成時に引き継ぐ）で著者が明示する。

### 2.1 Core IR の不変条件

言語意味論はすべて Core IR 上で確定させ、`codegen` に意味判断を行わせない。

1. 評価順序の ANF 正規化: 全部分式を評価順の束縛列（ANF）へ変換済みとする（ラベル付き引数のソース順評価→宣言順渡し、`_` プレースホルダの先行評価、`select` 腕、パイプ展開を含む）。
2. Arity と呼び出し規約の分類: 全適用を「既知関数の飽和呼び出し」「部分適用（生成クロージャ明示）」「未知関数値への残余 arity 呼び出し」「Go 関数呼び出し」に分類済みとする。
3. Go 境界変換の明示化: `(T, error)` → `Result`、数値幅変換、`any` ボックス化、スライスコピー、interface 代入をすべて明示ノード化する。Go 戻り値数は、0 個を `GoResultsNone`（discard 文 + 明示 `Unit` 値、[decision](decisions/2026-11-03-void-go-call-results.md)）、3 個以上を `GoResultsNary`（タプル物質化）および `GoResultsTupErr`（末尾 `error` → `Result (T, U, ...) GoError`、要素別変換は `ResultFromGo.ElemConv` が保持、[decision](decisions/2026-11-18-nary-go-results.md)）として 1・2 戻り値と明確に区別する。
4. パターンマッチの決定木化: 表層パターンを完全消去し、Go 由来不正値に対する `default` panic 分岐も明示する。
5. 脱出境界の明示: `try` は最内の利用者関数境界、`|?>` は `lower` が導入するパイプ局所クロージャ境界への脱出ノードとする（unguarded `try` を含むパイプの区間分割融合は §4.6）。
6. 多相定義の単相化と関数値分離: 多相定義と実行時関数値を区別し、値参照箇所では型引数具体化とアダプタ生成を確定する（[function-value-representation](decisions/2026-11-02-function-value-representation.md)、[function-representation](decisions/2026-11-01-function-representation.md)）。ADT コンストラクタの具体化型引数はノード結果型 `Typ` の終端 `Con.Args` を唯一の正とし、別個の `TypeArgs` フィールドは持たない（[ctor-typeargs-removed](decisions/2026-11-19-ctor-typeargs-removed.md)）。
7. エントリポイントの確定: `package main` の `fn main () -> Unit` を `FuncDecl.IsEntry` フラグに確定し、`codegen` は識別子を見ず同フラグのみで `func main()` を出力する（[fn-main-entrypoint](decisions/2026-11-04-fn-main-entrypoint.md)）。
8. 等価比較プランの確定: `==` / `!=` / `assert_eq` の比較方式を `core.Equal` / `CallBuiltin.Eq` の `EqPlan` として確定する（§4.9）。
9. 数値の符号・ビット幅: `Int`/`Int64` は `int64`、`Uint`/`Uint64` は `uint64` を正規値表現とし、生の `int`/`uint` は Go 境界 view（`Go.Int`/`Go.Uint`）として変換する。浮動小数点は `Float` を `float64`、`Float32` を `float32` とし、混在は明示変換を要する（[decision](decisions/2026-12-29-float32-first-class.md)）。`Go.Int`はboundary-only scalarとしてユーザーが型位置へ綴れるが、integer literal既定・算術・orderingには含めず値生成は`Go.conv`に限る（[decision](decisions/2026-12-29-go-int-boundary-type.md)）。`Go.Uint`は内部viewのまま公開しない。`@method` 生シグネチャで厳密に 64bit 幅を要求する場合は `Int64`/`Uint64`、生 `uint` には `Uint` を用いる（[decision](decisions/2026-11-25-uint-first-class.md)）。
10. 定数畳み込みの抑止: `Float` / `Float32` の `+ - * / < <= > >= == !=` および整数系の `+ - * /` で両被演算子が数値リテラルの場合、Go コンパイラの任意精度定数畳み込みを回避して演算単位の機械幅評価（spec 3.3）を強制するため、左被演算子を一時変数に束縛する（[decision](decisions/2026-11-05-numeric-arithmetic-per-operation.md)）。
11. ソース位置の保持: 全ノードが元 `.gom` ソースの span を保持する。
12. 短絡論理演算の分岐化: `&&` / `||` は右辺が atom のみなら `core.Binary` とし、複合式の場合は右辺の束縛列を選択枝内に閉じ込めた `ShortCircuit` 印付き合成 `core.If` へ降ろす（外側の ANF 列への漏出による先行評価を防止）。`@tailrec` はこの合成分岐をソース上の末尾位置に算入しない。

```
// Gom: ラベル付き引数の並べ替え
transfer ~amount: (expensive_a ()) alice ~to: (expensive_b ())

// Core IR: 評価はソース順、呼び出しは宣言順
let t1 = expensive_a ()
let t2 = alice
let t3 = expensive_b ()
call transfer(t2, t3, t1)
```

トップレベル静的関数エイリアスと分解束縛:
ローカルの非 thunk 関数への純粋参照（エイリアス連鎖を含む）であるトップレベル `let` 束縛は、Go パッケージ初期化子を持たない正規 arity 1 の名前付きラッパー関数（`core.FuncDecl.ValueAlias`）へ降ろし、変数シンボルおよび `Var`/`CallFunc` 参照を維持する。計算を伴う初期化子は正格な `VarDecl` に留める。この対象分類は `internal/staticalias` に置き、`eval` のパッケージ初期化グラフと共有する（[shared-static-alias-classification](decisions/2026-11-06-shared-static-alias-classification.md)、[static-function-alias-declarations](decisions/2026-11-03-static-function-alias-declarations.md)）。

同じラッパー規則は分解束縛（例: `let (again, _) = (count, 0)`）内の関数型変数にも適用する。隠れ集約値自体は正格な `VarDecl` として初期化子・副作用・評価順を維持しつつ、束縛シンボルは要素の基底関数を直接呼ぶ `ValueAlias` `FuncDecl` となる。要素追跡は静的に形状が確定する構造（パターンと整合するタプル/レコード/リスト/コンストラクタリテラル、透過的型注釈、ブロック末尾式）のみを透過し、呼び出し・条件分岐・変数を介する集約は正格射影を保つ。ブロック末尾を透過した単純束縛 `let g = e` でも、ブロック内文の副作用を保持するため `e` を隠れ正格 `VarDecl` として残す。ラッパー化後に残存する変数間の初期化依存サイクルは Go の初期化モデルで順序付け不能なため、Core IR 上で `.gom` 束縛に対する E0907 として拒否する（[aggregate-function-bindings](decisions/2026-11-05-aggregate-function-bindings.md)）。

### 2.2 ソース位置の対応

位置の正は UTF-8 バイトオフセットとし、行・列・UTF-16 オフセットは出力時に算出する。内部では `.gom` span ↔ Core IR ↔ 生成 Go 行の対応表 `diag.SourceMap`（`Anchor` 列）を保持する。

行単位再固定（per-line re-pin）と構築: `codegen` は行頭出力（`pad()`）ごとに現在ノードの `curSpan`（`}` 系は括り構文全体の span）を `//gomsrc` sentinel として出力し、`//line` 置換と同一操作で `SourceMap` を構築する。これによりディレクティブと対応表の不一致および継続行の drift は構造上発生しない（[source-location-correspondence](decisions/2026-11-03-source-location-correspondence.md)、[sourcemap-repin](decisions/2026-11-17-sourcemap-repin.md)）。`SourceMap` / `TestSourceMap` は `build.Result` に格納され、`SpanAt`（生成行→span）・`LineAt`（offset→生成行）を提供する。

診断パスと `//line` 相対パスの分離（[decision](decisions/2026-12-16-output-relative-line-path.md)、[decision](decisions/2026-11-28-dependency-gomi-diagnostic-path.md)）:
- コンパイラ診断の `span.file` は入力ソース識別子（依存 `.gomi` もモジュール相対へ正規化せず実際に読んだホストパス）を保持する。
- 生成 `.go` の `//line` ファイルオペランドは起動 cwd 非依存の成果物相対スラッシュ区切りパス（`build.Input.LinePath`）とする。ソース（symlink 解決後）と出力ディレクトリを絶対パス化した上で相対パスを算出し、算出不能時のみ絶対パスとする。anchor span は入力識別子のまま保持し、CLI が `GoPosIndex` へ成果物パス alias を登録して逆引きする。

Go ツール出力とスタックの逆写像:
- `internal/build.GoPosIndex`: ファイル名をコンパイル入力へ解決し `line:col` をクランプ済み point span へ写像する。`AddSourceMap` 登録時は `ResolveMatch` が `SourceMap.Candidates` で報告行を出力し得る全生成行（空行・コメント・ディレクティブ行を除外）を列挙し、単一構文ならその span（列範囲外は構文全体）、同一 `.gom` 行に複数構文が対応する真の曖昧性のみ union を ambiguous として返す（[gotool-position-inverse](decisions/2026-11-06-gotool-position-inverse.md)）。手書き Go やツールチェーンのパスは位置なしで残す。
- `GoToolDiagnostics`: `file:line:col:` 行を E0001（`source: "go"`）へ畳み込み、字下げ継続行を直前診断の `details` へ集約する。`go vet` の exact message `non-constant format string in call to fmt.Fprintf` に限り、書式文字列 API と Gom 文字列補間の混同を示す note を付加する。
- スタックトレース: `diag.ParseStack` でフレームを分解し `GoPosIndex.ResolveStack` で span に逆写像する。`RenderStack` は対応フレームを `file:line:col` で描画し、`gom run` 用の `RenderStackInPlace` は PC offset trailer を保持したまま列補正を行う。ゴルーチン panic observer（§4.7.2）も同一基盤を用い、Gom 生成の `go {}` / `Task.spawn` ルートのみを対象とする（[decision](decisions/2026-11-28-goroutine-panic-reporting-policy.md)）。

外部 `go` ツール起動規約:
- `gom build`: 外部起動は opt-in とし、`-go` で出力ディレクトリ単位の `go build`、`-vet` で `go vet` を実行（併用可）して出力を上記 fold で逆写像する（[cli-gotool-invocation](decisions/2026-11-17-cli-gotool-invocation.md)、[build-vet-flag](decisions/2026-11-18-build-vet-flag.md)）。
- `gom test`: `go test -json` のビルドエラーおよび panic スタックを同経路で畳み込む。
- `gom run`: 子プロセスの終了コードを透過返却するため `go run` は使わず、一時バイナリへ `go build`（リンク失敗のみ同 fold を適用）して直接起動する（[gom-run](decisions/2026-11-18-gom-run.md)）。file input時は`completeRunPackageInputs`でrun package directory直下の`.gom` siblingをdriver-added inputとしてcompile unitへ補完し、compile unitとdirectory link unitを揃える（[decision](decisions/2027-01-02-gom-run-file-input-package-unit.md)）。stderr は通常どおりストリーミングし、終了時に panic / fatal 塊のみ `RenderStackInPlace` で `.gom` 位置へ補正する（[decision](decisions/2026-12-03-runtime-panic-position-display.md)）。`go.mod` 非存在ディレクトリでは `GOWORK=off` で workspace 解決を無効化し、`gom.local/scratch` を module path とする起動スコープの一時 `go.mod` を `O_EXCL` で作成・終了時削除する（同ディレクトリに利用者所有の `go.work` がある場合は拒否）。ツールチェーン依存は release build info / ソース checkout / `GOM_TOOLCHAIN_ROOT` から解決する（専用キャッシュなし、[module-external-run-init](decisions/2026-11-27-module-external-run-init.md)）。

### 2.3 診断の内部表現

データモデルとサニタイズ: 診断は `internal/diag` のデータ型を唯一の正とし、JSON Lines・text（将来の SARIF 等も同様）はそこからの純粋変換とする（LSP は提供しない、[decision](decisions/2026-11-19-lsp-withdrawn.md)）。`data` は機械可読用の正であり、text レンダラは `data` キーを個別解釈しない（人間向け一覧・表は診断生成フェーズが `details` / `labels` / `notes` へ整形格納する）。text レンダラはソース抜粋と人間向け自由文字列（`message` / `details` / `notes` / fix title / `labels[].message`）内の端末制御文字を可視代替文字へ置換し、タブを 4 空白、自由文字列内改行を `␊` へ変換する。JSON payload・`data`・fix edit text・テスト出力はサニタイズしない。

回復時の重複診断抑止: 同一の型不適合を複数 span で重複報告しない。例えばレコード文脈推論付きのパイプ被演算子で末尾適合が失敗した場合、`pipeCall` へ失敗済みフラグを渡して仮引数適合の再診断と回復用 E0407 を抑止し、結果型の確定処理のみ行う（[decision](decisions/2026-11-27-record-contextual-inference.md)）。

E0401 期待型由来（provenance）ラベル:
最終適合不一致にのみ `expected type declared here` ラベルを付与し、独立した型制約不一致・数値リテラル制約失敗・分岐内部 join で切り離された腕・生の `Go.Any` 境界・ラムダ本体・演算子内部へは伝播させない。
- *式・フィールド注釈*: `checkExprAt` の型注釈 span を同一期待型が渡る `if`/`match` 腕およびブロック末尾式へ明示伝播する（[decision](decisions/2026-11-27-diagnostic-ux-next-step.md)）。レコードリテラルでは、フィールド宣言型が宣言型の型パラメータを含まない単相フィールド（ジェネリックレコード内の単相フィールドを含む）に限り `checkRecordLit` が `fieldInfo.sp` を渡す（[decision](decisions/2026-11-28-e0401-provenance-expansion.md)）。
- *関数・コンストラクタ引数*: `types.FuncParam` は拡張せず、被呼出シンボルの宣言構文から平坦化仮引数インデックス `pi`（`checkGomApply` 算出）用の由来表を構築する。明示単相注釈を持つ Gom `fn`・コンストラクタのみを対象とし（エイリアス展開前の表層型が宣言型パラメータに言及しないかで判定し、`.gomi` 経由のインポート宣言にも保持）、遅延メンバ再評価は v1 対象外とする（[decision](decisions/2026-11-28-e0401-call-argument-provenance.md)）。

優先順位・負数リテラルの括弧補足 note（型判定非介入、[decision](decisions/2026-12-16-application-selector-negative-literal-paren-hints.md)）:
- *関数適用と選択子の結合*: 適用検査時に該当表層形状をキューに積み、推論後に選択子引数の型と残余結果型を再判定して同一 span に残った過飽和適用不一致にのみ note を付与する。レコード spread 展開による引数数変化に対応するため、余剰 `Unit` 引数と直前選択子を値 span で照合して表層上の隣接性を確認する。遅延メンバではメタ変数が先行束縛され得るため、メンバ解決時の実シグネチャを別途記録して判定に用いる。
- *負数リテラルと二項減算*: パーサが保持する演算子 span で `-` 前後の空白を区別し、左被演算子が未解決メタの間は制約レコードに候補フラグを残し、最終型が関数型で制約失敗した場合のみ note へ昇格する（E0801 でも構文形状と型付き本体形状の双方から同 note を付与）。

E0201 未定義識別子の Typo 候補と自動修正:
3 文字未満の入力、`TestOnly`、`Hidden`、テスト専用 builtin は全経路で候補から除外する。
- *`namespace: "member"`*: 参照メンバ表が存在する診断（通常モジュールメンバに加え、コンストラクタ fallback 経路の `Go.Map`/`Go.Slice` 操作メンバ不一致を含む）に対し、同表内の編集距離 1 候補を note と `data.candidates` に付与する。候補 kind は参照文脈で絞る（値: var/func/constructor/builtin［`pkg.Type.Ctor` の修飾子段は type も可］、型: type、コンストラクタパターン: constructor）（[decision](decisions/2026-11-28-e0201-member-typo-candidates.md)、[member-kind-policy](decisions/2026-11-28-e0201-member-typo-kind-policy.md)）。
- *コンストラクタ fallback*: モジュールメンバ不一致後の同名型 fallback と型修飾コンストラクタ不一致に限り、所有型のコンストラクタ表を候補源に追加する。同名候補ではモジュールメンバ表を優先し重複コンストラクタ候補を抑止する。型修飾形ではシャドーイング解決後の型シンボル/表をそのまま用いる（[decision](decisions/2026-11-28-e0201-ctor-fallback-candidates.md)）。
- *`namespace: "value"`（裸の未定義名）*: `undefinedTerm` が字句スコープ鎖を最内から走査し、シャドーイング dedup を kind フィルタより先に適用した上で var/func/constructor/builtin を候補化する。コンストラクタ候補は所有型シンボルが参照位置の型名前空間で可視なものに限定する（所有メタデータなしは後方互換のため絞らない）。`fixes` は付与しない（[decision](decisions/2026-11-28-e0201-bare-name-typo-candidates.md)、[decision](decisions/2026-11-28-bare-constructor-shadowing.md)）。
- *未 import の Gom stdlib 修飾子*: 未解決モジュール修飾子に限り、`gomimport` 由来の stdlib 短縮名索引（`build.Options` → `resolve.Config` 注入）から完全一致（import 漏れ）および OSA 距離 1（typo 候補、完全一致と排他）を `data.candidates` と note に出す。候補名が別パッケージや非モジュール名に束縛済みの場合は除外し、同一 stdlib パッケージが import 済みなら typo 指摘のみ残して重複 import を案内しない（alias 提案・Go パッケージ探索は行わない）。未 import 候補には先頭候補の既定短縮名 `import` を挿入する safe fix を付与する（`syntax.File` の import 列・コメント・layout から `gom fmt` の path / Go フラグ / 名前順を保てる場合のみ生成し、連続行コメントの所有権を維持、ブロックコメント境界や非正規順の既存 import 列では抑止）。`gom fix` は `diag.ImportEdit` メタデータで同一 import を dedup し、同一点挿入を正規順で連結する（[decision](decisions/2026-11-28-e0201-unimported-stdlib-candidates.md)、[decision](decisions/2026-11-28-import-addition-safe-fix.md)）。

診断カバレッジ meta-test（[decision](decisions/2026-11-27-diagnostic-coverage-positive-assertions.md)）: 現役診断コードの既定検証先をフェーズ別に `testdata/spec/` へ固定し、例外を `unit integration` / `checker recovery` / `compiler-internal`（利用者ソースから到達しない `lower`/`core` 不変条件診断、カバレッジ対象外）/ `reserved`（本番 emitter 未実装）/ `retired`（E0503 等。E0204・E0704 は spec fixture 管理）に分類する。`unit` / `recovery` 例外は、例外表が指名したテスト関数本体内で承認済み肯定アサーション（`requireCodes(t, diags, "E0502")` 形式）の直接引数として検証されていることを要求する。

### 2.4 実装言語

コンパイラは Go で単一バイナリとして実装する。パッケージ読み込みに `go/types`・`go/importer`、式・型断片描画に `go/ast`・`go/printer` を直接利用する。内部 AST・IR の直和型は sealed interface + type switch で表現し、網羅性を静的検査ツール（§8）で強制する。バリアント追加時の漏れ検出を保証するカナリアテスト（`testdata/sumtype/`、Go バージョン・ジェネリクス対応を含む）を CI に常設する。

### 2.5 Go パッケージの読み込みと境界型強制

Export data ローダ（[decision](decisions/2026-11-03-import-go-loading-mechanics.md)）:
- `internal/goimport.Loader` は `go/packages` に依存せず、`go list -export` で得た export data を `go/importer.ForCompiler` で読み込み、`go/types` から Gom 型を自動導出する（`Config.Dir` で対象モジュール、`Config.GoBin` で Go コマンドを指定し、stdlib と `replace` 含むモジュール依存を統一処理）。
- `types.Identical` が要求するオブジェクト同一性を保つため、単一コンパイル（同一モジュール文脈）内では 1 つの `Loader`（`token.FileSet` と importer）を共有する。プロセス横断・モジュール横断のデコード済みデータ共有は行わず、同一モジュール文脈内のみ CLI スケジューラの loader pool で dedup する（[decision](decisions/2026-12-03-goimport-decode-sharing.md)）。
- Gom 側の名前付き Go 型はcanonical identityとしてtargetの `(package path, declaration name)` 参照で表し、instantiated generic named typeでは型引数もidentityへ含める。`Loader` が対応する `*go/types.Named` を保持してメソッド解決に使う。Go型エイリアスはidentity上targetへ透過的で、`error` エイリアスも単一/末尾 `error` の戻り値規約を継承する（[decision](decisions/2026-11-03-go-error-alias-results.md)）。generated Go・診断・`.gomi` draftのために、type handleはcanonical refとは別にoptionalなpublic alias spellingを持つ。directに使われたexported aliasはそのspellingを保持し、unexported/internal target occurrenceだけ最初に見たpublic alias spellingへ寄せる。target handleはsessionのcopy-on-write alias snapshotを読むimmutableなlookupを持ち、alias packageを後から読んでもemission時に同じspellingへ解決する。method/boundary解決と型同一性はcanonical targetを使う（[decision](decisions/2026-12-29-go-alias-emission-spelling.md) / [late resolution](decisions/2026-12-30-go-alias-spelling-late-resolution.md)）。
- プロセス間の `go list` 反復はファイルキャッシュ `exportCache` で吸収する（キー: パッケージパス・`Config.Dir`・Go バイナリ識別子・`GOOS`/`GOARCH`/`GOFLAGS`/`GOWORK`・最寄り `go.mod`/`go.sum` の mtime。ヒット時は export file の stat とソース dir 最大 mtime で検証。entryは選択済み非test Go file一覧も持ち、それを欠く旧entryはcache missとして再取得する。`GOM_GOIMPORT_CACHE_DIR` / `GOM_GOIMPORT_NOCACHE` で制御し、失敗時は素通り、[decision](decisions/2026-11-18-golist-export-cache.md)）。コールドキャッシュ時の Go 依存ビルドコストはツールチェーンの責務として許容する（[decision](decisions/2026-12-01-goimport-cold-export-data-cost.md)）。
- 表現不能な型を含むシンボルも理由付きで名前解決表に残し、参照時のみ E0501 を報告する。`extern` 宣言は自動導出束縛を上書きし、シグネチャ照合ではローダの oracle によりメソッドなし defined 関数型の `Go.FuncN` 展開および underlying 一致の名前付きコレクション ↔ 生 `Go.Slice`/`Go.Map` 対を許容する（`lower` は `core.ConvNamed` で必要な Go 型変換のみ出力、[decision](decisions/2026-12-16-extern-named-collection-views.md)）。
- `os.File.Fd`のnarrow bridgeはmethod interning後の例外写像として実装する。exact shape（`os` package、`File` receiver、引数なし、結果ちょうど1個の`uintptr`、hidden理由が`uintptr`非対応）だけを検査し、Gom signatureを` -> Int`、raw `GoSig` resultをcompiler-internalな`Go.Uintptr`へ置き直す。`Go.Uintptr`は`goTypeArity`や`builtinGoMembers`へ登録せずsourceから綴れない。lowerは`Uintptr`をraw numeric conversionの入力としてだけ認め、general `uintptr` importはhiddenのままにする（[decision](decisions/2027-01-01-fd-narrow-bridge.md)）。
- 依存 Gom パッケージは `internal/gomimport` が `.gomi` のみを読み込み、自パッケージ型名を import path 修飾の `types.Con` に書き換え、コンストラクタのフィールド名と宣言 arity を公開する。通常loadはdisk上のinterfaceを読むが、repo-internal impact analysis prototypeだけは`Config.OverlayGomi`で指定import pathのbytesをread-onlyに差し替え、baseline / hypotheticalを別loaderでcompileする。consumer列挙はexplicit inputに加えてsingle module scan rootを選べ、target推論は一意な場合だけ行う（[decision](decisions/2027-01-02-impact-analysis-readonly-prototype.md)、[decision](decisions/2027-01-02-impact-scan-root-discovery.md)）。

Go 境界の型強制と物質化（[HTTP boundary](sketch/2026-11-03-go-http-boundary-verification.md)、[decision](decisions/2026-11-03-go-interface-assignment-and-fields.md)）:
- *Interface 代入と struct フィールド*: 単一化には代入互換性（assignability）を混ぜず、式の期待型境界でのみ `check.InterfaceSource` が共有 `go/types` セッションを照会して `Ascribe.Iface` を記録する（未解決フィールド型は解決後まで遅延）。`lower` は `ConvNum` で数値具体型を確定後に `core.ConvIface` を生成する。`check.FieldSource` は公開フィールドの Gom 型と生 Go 型を返し（差分は `MemberExpr.GoFieldType` が保持）、`lower` は後続式の副作用より前の読み取り順序と nil panic を保存するため選択子を即座に一時変数へ束縛してから数値変換を行う。
- *具体化ジェネリック Go 型のメソッド集合照会*: 型テストの実装可能性判定など「反証」と「判定不能」を区別する位置では `check.InterfaceAssignabilitySource` を使う。ローダが保持する `go/types.Named.Origin()` に対し全型引数が境界型へ写像できた場合のみ `types.Instantiate` で再構成して判定し、写像不能または不正な具体化は undecided（型テストは possible 維持）とする（[decision](decisions/2026-12-01-instantiated-go-methodset-oracle.md)）。method lookupも同じ再構成を使い、instantiation後のmethod set/field typeを見る。generic methodの呼び出しはresult-only type parameterをGoが推論できないためselectorへ明示type argumentを出す。再構成できないreceiverのmethod参照は「methodがない」E0401ではなく`method set is unavailable`のE0501とする（公開範囲は[decision](decisions/2026-12-29-go-generic-named-use.md)）。
- *type parameter混合union constraint*: loaderは公開時にexact slice/pointer/non-variadic func/instantiated named type/generic aliasの組み合わせだけを`GoConstraintUnion`へ残し、term内type parameterのdeclared indexを`TypeParamRefs`へ記録する。全term parameterizedなexact unionでは、`check`がcall引数のcheck順にconstraint対象argumentの確定を見て、loaderの`GoConstraintTermType`が写したGom型空間termとの一意なstructural matchから参照先argumentへforward inferenceする。concrete term混在、approximate term、ambiguous match、unmapped termでは推論しない。validationは従来どおり`GoSatisfies`がconstraint termへ確定argumentを代入してgo/types identityで判定する。Gom宣言型を含む引数では同じargumentをtype parameterへ仮置きしてtermをGom型空間へ写し、同一Gom型一致だけをsound fallbackとする。type argument位置では`List`はnamed `list.List`として扱い、匿名`[]T` exact termとは区別する（[decision](decisions/2026-12-29-go-typeparam-union-constraint.md)、[forward inference decision](decisions/2026-12-30-go-union-forward-inference.md)）。
- *`Go.Any`（`any`）境界*: 値位置の `Go.Any` 期待型適合は `conformExpr` が `Ascribe{Conv: true}` で包み、`lower` が `ConvBoxAny`（数値は `convBoxSrc` で Gom 正規表現へ物質化後に `any(x)`）を出力する。Core 型として `Go.Any` が残るため、`-> Go.Any` 宣言結果や `.gomi` の `let x : Go.Any` は `d.Body.Tail.Type()` から `any` を得る。型引数位置は不変（invariant）であり、値スロット用の `unify` と構造比較用の `unifySub` を分離することで、`Option Go.Any` 期待下の未解決メタは `Go.Any` に束縛（`Option[any]`）しつつ具体型 `Option Int` は拒否する（[decision](decisions/2026-11-06-go-any-conformance-materialize.md)）。
- *メソッドなし defined 関数型*: 値位置に限り（コンテナ型引数は不変）生の `Go.FuncN` ↔ nominal ハンドルの暗黙変換を認める。`Go.FuncN` → nominal は非変換 `Ascribe`（Go 呼び出し引数は `goConvKindOf`）から `core.ConvNamed`（`pkg.F(x)`）へ降ろす。逆方向（nominal → `Go.FuncN`）は明示期待型では Core 静的型整合のため `(func(...))(x)` を出力し、Go 呼び出し引数では assignability で足りるため変換ノードを省く（[decision](decisions/2026-12-16-defined-func-implicit-conversion.md)）。
- *名前付き Go コレクション型（`type S []T` / `type M map[K]V`）*: `sort.Float64Slice` や `net/http.Header` に対する空コレクション直接推論を成立させるため、メソッド有無を問わず値位置に限り生 `Go.Slice`/`Go.Map` ↔ nominal 対を単一化する（要素・キー・値は不変、interface 期待型への連鎖なし）。`lower` は raw → named で `pkg.S(x)` / `pkg.M(x)`、明示期待型の named → raw で `[]T(x)` / `map[K]V(x)`（`core.ConvNamed`）を出力し、Go 呼び出し引数の named → raw は無変換通過とする。構造比較で内部要素型が不一致となった場合、元のコレクション型対を一時診断文脈から E0401 の `data.expected_collection` / `data.actual_collection` と note へ記録する（主メッセージと `data.expected` / `data.actual` は失敗した内部型対を維持、[decision](decisions/2026-12-16-named-collection-implicit-conversion.md)）。
- *`List T` → 名前付き Go スライスの連鎖変換*: 要素型一致時（不一致時は事前単一化せず外側コレクション対の E0401 とする）、内側に `Ascribe{Conv: true, Slice: true}`（型 `Go.Slice T` → `core.ConvSliceToGo`）、外側に通常 `Ascribe`（型 `pkg.S` → `core.ConvNamed`）を入れ子生成し、`pkg.S(xs.ToSlice())` を出力する（単方向のみ）。W0501 lint も入れ子 `Ascribe` を剥がして基底スライス引数と同様に扱う（[decision](decisions/2026-12-16-list-named-collection-chain-conversion.md)）。

### 2.6 組み込み型の同一性とシャドーイング

非修飾の `types.Con{Qual: "", Name: "Result"}` 等は名前のみでは組み込み型とパッケージローカル宣言を区別できない。コンパイル単位内のいずれかのファイルが組み込み型名と同名の `type` を宣言した場合、非修飾名は単位全体でローカル宣言のみを指す（[builtin-type-identity](decisions/2026-11-02-builtin-type-identity.md)）。全フェーズは名前照合より先に自身のローカル型宣言索引を参照する:

- `check`: `tyCons` 上の `typeInfo.sym != nil` → `shadowedBuiltin` / `isBuiltinCon`
- `lower`: `typeD` → `declaredT` / `builtinName` / `isResultCon` / `isOptionCon`（`variantsOf` および等価プラン `eqKindOf` もローカル宣言を優先）
- `core.Validate`: 単位内 `TypeDecl` 名集合 `localT` → `conIs` / `resultType`
- `codegen`: `g.localT`（意味判断は Core IR で確定済みのため表現選択のみに使用）
- `eval`: `interp.localT` → `VVariant.IsResult` / `resultTag` / `errIsGoError` / `intOperandWidth`

シャドーイングされた組み込み型を前提とする構文（`try` / `|?>`、組み込みコンストラクタ、リストリテラル、`for` / `select`、該当名を含む外部シグネチャ等）は `check` が E0415 で拒否し、`core.Validate` も手書き IR 上の同違反を拒否する。

---

## 3. ディレクトリ構成

コンパイラ本体・生成物・検証基盤に関わる構成を次に示す（README、TODO archive、CI / エージェント設定等のリポジトリメタデータは対象外）。

```
gom/
├── go.mod
├── AGENTS.md / CLAUDE.md
├── TODO.md
├── cmd/gom/          CLI driver（build, check, dump, test, run, fmt, fix, info, guide, init, list, explain, schema, inspect, surface, extern, version。`gomi` は `info` への rename 通知のみ）。module-local 依存展開・並列スケジュール・永続 build cache・`.gomi` 再生成オーケストレーションを持つ
├── internal/
│   ├── syntax/       字句解析・構文解析・表層 AST（trivia・Layout 保持）
│   ├── format/       gom fmt（Wadler 流プリティプリンタ）
│   ├── gomdirective/ `//gom:` directive metadata検査（buildのwarning生成とifaceのmalformed保存判定で共用）
│   ├── resolve/      名前解決、.gomi と Go パッケージ読み込みの統括
│   ├── gomimport/    依存 Gom パッケージの .gomi 読み込み（`import "path"` の公開面構築）
│   ├── goimport/     export data / go/types からの Gom 型導出、extern 上書き
│   ├── types/        型表現、単一化、HM 推論、ラベル付き引数
│   ├── check/        型検査・推論後 lint（型付き AST 構築）
│   ├── pattern/      usefulness による網羅性・冗長性判定と反例生成（match / let / 仮引数で共用）
│   ├── iface/        .gomi 検査・意味ハッシュ、gom info 下書き生成（ディレクティブ付着走査、retired directive tombstoneのdrop、既存 interface の positive-only regeneration、既存型付き表面に基づく同一パッケージ透過エイリアス表記引き継ぎ、正規整形）
│   ├── core/         Core IR 定義・バリデータ
│   ├── staticalias/  パッケージ初期化の静的関数エイリアス分類（lower / eval 共用、§2.1）
│   ├── lower/        脱糖、決定木コンパイル、arity 解析、末尾再帰変換、テスト分離
│   ├── codegen/      Core IR → 生成 Go ソース（DPS、ADT、_test.go、hybrid emission）
│   ├── diag/         診断型、JSON / text レンダラ、エラーコード表、JSON Schema
│   ├── migration/    opt-in finite source migration metadata（`migrate`のrewrite合成と`check`のrecovery noteで共用する対象表）
│   ├── migrate/      opt-in finite source migrationのtyped-AST走査とsafe fix合成（現在は`gom fix -migration=stdlib-labels`）
│   ├── build/        単一パッケージ単位のコンパイルパイプライン、SourceMap / Go 位置逆引き、go build / go vet / go test 起動プリミティブ
│   ├── eval/         意味論オラクルの tree-walking 評価器（§7。v1 では `gom eval` / REPL 非公開 — [decision](decisions/2026-12-04-eval-repl-not-public-v1.md)）
│   ├── gomtest/      testdata 配下のファイルベーステストハーネス
│   ├── gomgen/       grammar.ebnf からのランダム .gom 生成器（fuzz シード・プロパティテスト用）
│   ├── fuzzutil/     Go fuzz ターゲット共通部品（シード・watchdog・knownBugs）
│   ├── testbin/      テスト用ネイティブバイナリ構築（GOM_TEST_BIN_CACHE、§7）
│   ├── treedump/     `gom dump` 各フェーズ IR 表示
│   ├── externaudit/  `gom extern audit`とrepo-internal CI wrapperで共用するextern callback AST scanner / registry validator / `gom.externaudit.v1` artifact合成
│   ├── surface/      `gom surface` の compiler-owned generated-Go surface inventoryと`gom surface diff`。Core declaration・codegen emit ledger・`.gomi` visibility factをjoinし、`-check-generated`ではin-memory generated Go再解析によるintegration oracleと、method・type/callable shapeを含むexported handwritten additive検出を行う。diffはsnapshot file同士をsemantic owner/name keyで比較し、logical/visibility/physical facetを分けた`gom.surface.diff.v1`を出す
│   ├── stdlib/       埋め込み .gomi からの組み込みモジュール表配線（gomstd.Apply）＋手書き builtin 表（`Chan`/`Task` — [decision](decisions/2026-11-04-builtin-chan-task-rt.md)）
│   └── tool/         リポジトリ保守ツール（同期ジェネレータ、tutorialsite、raceaudit、extern callback audit wrapper、impact analysis prototype 等）
├── rt/               生成コードが import するランタイム補助（Tuple、Task、Scope、panic reporting、Shape、アサーション等）。生成コードから import するため `internal/` の外に置く stdlib 非依存の葉パッケージ（Go 標準 `runtime` との衝突を避ける命名）
├── spec/             ツールチェーンの暗黙状態機械を写した Quint モデル（`buildcache.qnt`）
├── bench/            生成コード対手書き Go のローカル比較ベンチマーク（`scripts/bench-generated.sh` で再生成計測、`scripts/bench-ratio.py` で比率算出。CI 閾値判定なし — [decision](decisions/2026-11-29-generated-code-bench-pairs.md)）
├── stdlib/           Gom 実装の標準ライブラリ（ascii, cmp, list, option, result, str）。各パッケージは公開面 .gomi・Gom 実装 .gom・コミット済み生成物 .go を持ち、テスト宣言があるパッケージは生成物の internal test ファイルもコミットする。`.gomi`へ載せない実装helperはgenerated Goでもunexportedになり、公開surface migrationは個別decisionへ記録する（[stdlib surface labels](decisions/2027-01-01-stdlib-surface-labels.md)）。手書きの Go 表現・裏付け・bench/boundary test も対象パッケージ内に置く（[decision](decisions/2026-11-05-generated-code-benchmark-harness.md)）
├── editor/           エディタ連携（Emacs モード、tree-sitter HTML 出力。Emacs側は`gom check` Flymakeと`gom surface` read-only browserを持つ）
├── tree-sitter-gom/  tree-sitter 文法と共有 highlight query
├── examples/         実用ユースケース（gist-cli / linkcheck / rgrep — §7）および公開ライブラリ/利用側/生成物配置の参照構成 `module-layout`（[decision](decisions/2026-12-02-v010-project-template-and-module-layout.md)）
├── tutorial/         実行可能チュートリアル（§7）。`tutorial/_site/` は非コミット、公開 Pages は main 由来の latest-only 構成（[decision](decisions/2026-12-02-public-docs-latest-only.md)）
├── experiments/      設計検証用スクラッチ
├── skills/           エージェント向けスキル（gom-agent-guide 等。規範と落とし穴のみ記述し、API 一覧は `gom list` / `gom info` 照会を正とする — [decision](decisions/2026-11-27-agent-skill-tool-inventory.md)）
├── scripts/          開発用検査スクリプト（check-sumtype / check-staticcheck / check-race-targets / check-extern-callbacks 等）
├── testdata/
│   ├── spec/         仕様規則別 .gom と期待診断 JSON。パッケージ単位ケースは `<name>/` 配下に裸の side file（expected.json / golden.go / case.json）を置く（[decision](decisions/2026-11-05-gomtest-multifile-cases.md)。スイート直下の裸 side file は load error — [decision](decisions/2026-11-06-spec-suite-root-bare-side-files.md)）
│   ├── golden/       生成 Go ゴールデン（ディレクトリケースは `<name>/<member>.golden.go` — [decision](decisions/2026-11-06-gomtest-golden-dir-cases.md)）
│   ├── dump/         `gom dump` IR ゴールデン
│   ├── fmt/          フォーマッタ入出力テスト
│   ├── gocall/       Go から Gom 生成 API を呼ぶ E2E フィクスチャ
│   ├── goiface/      goimport・境界テストの Go 側フィクスチャ
│   ├── multifile/    複数 .gom パッケージ + .gomi import の E2E フィクスチャ
│   ├── collide/      同名 Go package/type の import path 同一性フィクスチャ
│   ├── mutiface/     `//gom:mutable` 付き抽象型を公開する `.gomi` フィクスチャ
│   ├── realworld/    実用規模 package main 群（check → build → go build → run）
│   ├── sumtype/      go-check-sumtype カナリア（nonexhaustive の継続的失敗を検証）
│   └── voidhost/     0 戻り値 Go 呼び出しのホスト側フィクスチャ
└── docs/             spec.md, design.md, why.md, open-questions.md / open-questions-archive.md, implementation-gaps.md / implementation-gaps-archive.md, error-codes.md, grammar.ebnf, ja/, decisions/, problems/, sketch/
```

依存制約:
- コンパイラ内部はパイプライン順の単方向依存（`syntax` → `resolve` → `check` → `pattern` → `lower` → `codegen`）とし、`diag`・`types` を共通基盤とする。`internal/build` は単一パッケージのパイプライン実行と外部 Go ツール起動プリミティブを担い、複数パッケージの依存グラフ・並列スケジュール・永続キャッシュは driver 責務として `cmd/gom` に置く（[decision](decisions/2026-11-18-incremental-build-cache.md)）。
- Go 境界ヘルパ（`result.FromGo` / `result.FromErr` / `result.AssertOk` / `option.FromGo`）は対象 `stdlib` パッケージ側に置き、`rt` は `stdlib` 非依存の葉に保つ（生成 `stdlib` 自身が `rt` を import 可能）。
- `stdlib` パッケージ間依存は DAG に固定する（import 辺は `option`→`result`、`list`→`option`/`result`、`cmp`→`list`/`option`/`result`、`str`→`list`/`option`、`ascii`→なし。`str` の byte 操作面はコンパイラ組み込みにせず `@extern` の薄い Go 実装で供給、[decision](decisions/2026-11-26-string-byte-surface.md)）。組み込みモジュール参照（`List.map` 等）は `internal/stdlib` が `.gomi` を単回コンパイルして構築したメンバ表で解決し、公開名を `build.Options.Exports` → `core.Decl.Exported` へ渡す（[stdlib-packaging](decisions/2026-11-03-stdlib-packaging.md)）。DAG 逆方向の層変換メンバ（`Result.to_option`・`Result.sequence`・`Option.to_list`）は下層 `.gomi` に置けないため、`internal/stdlib` の `conversionModules` で下層モジュールのメンバ表へ手組み追記し、`builtinMember.pkg` 上書きで上層の手書き Go 実装（`option.ResultToOption` / `list.ResultSequence` / `list.OptionToList`、`Array.to_list` → `list.ArrayFreeze` と同型）へ転送する（[stdlib-conv-placement](decisions/2026-11-18-stdlib-conv-placement.md)）。

---

## 4. Go コード生成

### 4.1 データ型の値表現

直和型（sealed interface + 値 struct）:
非公開マーカーメソッドで外部パッケージからのバリアント追加を封じる。バリアントはポインタではなく値 struct とし（無引数バリアントは 0 サイズ struct で割り当てなし）、Go 側からゼロ値 `nil` や typed nil が渡された場合も type switch の `default` で契約違反 `panic(rt.InvalidVariant("pkg.Type", s))` に落とす。`rt.InvalidVariant` は生成 `match` のインライン展開予算を消費しないよう、型名と値のみを保持して文字列整形を表示時まで遅延する（[decision](decisions/2026-11-30-invalid-variant-lazy-error.md)）。

ジェネリック直和型では、マーカーメソッドのシグネチャに全型パラメータを含める。型パラメータがシグネチャに現れない phantom 型になると、Go 側で `Option[int64]` が `Option[int]` へ構造的適合してコンパイルを通過し、実行時に `default` 分岐へ落ちる誤推論が生じるためである。

```go
// type Option a = | Some a | None
type Option[A any] interface{ isOption() A }
type Option_Some[A any] struct{ V0 A }
type Option_None[A any] struct{}

func (o Option_Some[A]) isOption() A { return o.V0 }
func (Option_None[A]) isOption() A   { var z A; return z }
```

組み込み `List`・`Result`: sealed interface ではなく専用表現を用いる。`List a` はスライス `type List[A] []A`、`Result a e` は言語上は stdlib の sum type だが、Go 側では失敗し得る呼び出し規約のコスト最小化のため非公開 3 状態タグ付き `struct { state ResultTag; Value T; Error E }`（§4.6）とする（[value-representation](decisions/2026-11-01-value-representation.md)）。

タプル: 要素数 ≤ 8 は `rt.TupleN[A, ...]`（フィールド `V0..Vn`）、9 要素以上は同一フィールド命名の匿名 `struct{ V0 A; ... }` とする（[decision](decisions/2026-11-24-wide-tuple-anon-struct.md)）。

レコードと単一フィールド newtype 表現: 通常レコードは `type X struct{ F T; ... }` とするが、単一フィールドかつそのフィールド型が裸の型パラメータでないレコードは Go の defined type `type X F`（newtype 相当）とする（`type Box a = { item: a }` は Go が `type Box[A any] A` を拒否するため struct へフォールバック）。表現選択は `lower` の `singleField` が `check.DefinedField`（ローカル）と `TypeOracle.DefinedField`（インポート）から一元決定し、Core IR 上で射影を `core.FieldGet{Unwrap: true}`（`F(r)`）、構築・更新を `core.Conv{ConvNamed}`（`X(v)`）、等価/表示射影を `EqField`/`ShowField.Unwrap`（`F(v)`）に確定する（[decision](decisions/2026-11-21-record-single-field-defined-type.md)）。

### 4.2 パターン検査と決定木コンパイル

網羅性・冗長性検査: 型付き AST に対し Maranget (2007) の usefulness アルゴリズム U(P, q) を適用する。
1. 網羅性: U(P, _) が真なら非網羅（E0301）とし、同一再帰で反例パターンを最大 5 件構築する。
2. 冗長性: 各腕 i について U(P[0..i), p_i) が偽なら到達不能（E0302）とする。
3. `Int` / `String` 等の無限コンストラクタ型は不完全シグネチャとしてデフォルト行列へ進める。
4. ガード付き腕は恒真保証がないため、後続腕を被覆する行列 P から除外して判定する。
5. 安定なソース定義変数（`@extern let`・Go 変数を除く）に対する `match` 腕本体へ入る際、ルートコンストラクタの残余ドメインを字句スコープとして追跡し、入れ子 `match` の E0301 に限りルート列のシグネチャのみをその残余ドメインへ絞り込む（ペイロード以降の再帰列と E0302 は通常シグネチャを維持、[decision](decisions/2026-11-27-match-nested-narrowing.md)）。

決定木変換とコピー省略: パターン行列を Maranget (2008) により決定木へコンパイルし、各分岐を `switch s := v.(type)` または値 `switch` として出力する（`default` は `rt.InvalidVariant` panic）。`codegen` は type switch の guard 変数を再代入せず直接参照し、単一参照の直接ペイロード射影を使用箇所へインライン展開する（複数参照されるペイロードは一時変数へ束縛し、評価順と参照回数を保存する）。

### 4.3 宛先渡し（Destination-Passing Style）による文変換

即時実行クロージャ（IIFE）は可読性とエスケープ解析を悪化させるため使用せず、Core IR の各式を宛先 `Return`（関数末尾）/ `Assign(tmp)`（一時変数代入）/ `Discard`（`Unit` 破棄）付きで Go 文へ落とす。値位置の分岐は `var tmp T` を先行宣言し、各枝を `Assign(tmp)` で生成する。

### 4.4 カリー化と Arity 別呼び出し規約

トップレベル関数宣言は宣言 arity どおりの多引数 Go 関数として出力する（他パッケージ関数の宣言 arity は `.gomi` の仮引数リスト構文から取得）。

| 呼び出し形態 | 生成 Go コード |
| --- | --- |
| 既知関数への飽和適用 | 直接呼び出し `transfer(alice, bob, m)` |
| 既知関数への部分適用 | 残余引数を 1 引数ずつ受ける入れ子クロージャ `func(p) ... { return transfer(alice, bob, p, ...) }` |
| 既知関数への過飽和適用 | 直接呼び出しの結果関数値へ残余引数を 1 引数ずつ逐次適用 |
| 未知の関数値への適用 | カリー化呼び出し `f(x)(y)` |

正規関数値表現: `types.Equal` が矢印鎖を平坦化して同一視（`Int -> Int -> Int` ≡ `Int -> (Int -> Int)`）するため、実行時関数値は平坦化済み矢印鎖ごとに 1 引数関数をネストした完全カリー化型 `func(T1) func(T2) ... R` に統一する（[function-value-representation](decisions/2026-11-02-function-value-representation.md)）。直接値参照できるのは宣言 arity 1 の関数のみであり、宣言 arity ≥ 2 の関数を値参照する箇所では最内矢印で宣言関数全体を起動する η アダプタを生成する（本体副作用の発火順序は不変）。

高階関数仮引数の平坦化例外（[flat-fn-params](decisions/2026-11-18-flat-fn-params.md)）: `Fold` 等の反復ごとのクロージャ確保を排除するため、宣言 `FuncDecl` の仮引数のうち矢印数 k ≥ 2 の関数型は多引数型 `func(T1, ..., Tk) R` として出力する。飽和呼び出しは `CallFunc{FlatArity: k}`、正規カリー化値からの変換は `Uncurry`、値参照時の正規形復元は `curryEta` としてすべて Core IR で確定する（平坦仮引数への部分適用は残余引数到達まで呼び出し全体を遅延する）。

### 4.5 制御構造・再帰最適化・多相出力

- Go 呼び出し・プレースホルダ・ラベル・パイプ: Go 呼び出しはタプルを介さず境界変換を伴う `pkg.F(a, b)` へ直接変換する。`_` プレースホルダは非 `_` 引数を一時変数へ正格評価したのち捕捉クロージャを生成する。ラベルは消去し一時変数で評価順を保って宣言順へ並べ替える。パイプ・関数合成は通常適用へ脱糖する（`>>` の値渡しのみクロージャ化）。
- `try e`: `r := e` の `r.Tag()` で分岐し、`result.ResultTagOk` は `r.Value` 継続、`result.ResultTagErr` は最内関数からの `return result.Err[...](r.Error)`、`default`（不正タグ 0 を含む）は `rt.InvalidVariant` panic とする。
- 自己末尾再帰のループ化: 型パラメータが恒等具体化（`TypeArgs` が宣言 `TypeParams` と位置ごとに一致）の自己末尾 `CallDirect` を、引数再代入 + `for` ループへ変換する（型引数置換を伴う呼び出しや相互再帰は通常再帰として出力）。入れ子の `Closure` または `Spawn` が捕捉し得る仮引数は、最終反復値の誤参照を防ぐためループ本体先頭でイテレーション別束縛へスナップショットコピーして参照を張り替える（`internal/lower/tail.go` `snapshotCapturedParams`、[problem](problems/2026-11-02-tailloop-param-capture.md)）。
- Modulo-cons 再帰の特殊化（`internal/lower/consrec.go`、[decision](decisions/2026-11-18-cons-recursion-specialization.md)）: 分岐葉の末尾が `ListNew`（`[h..., ..rest]`）であり、(1) `rest` が同葉末尾の `let` で束縛された `Var`、(2) その右辺が宣言 arity・恒等具体化・非 `Adapter` の自己 `CallDirect`、(3) 葉内の同 `Var` 参照がその `..rest` の 1 箇所のみ、(4) 全先頭要素 atom が読み出し時点非依存（Go パッケージ変数等の再代入可能な読み出しを含まない）の 4 条件をすべて満たす場合、当該 `let` を除去して末尾を `TailCall{Prepend: heads}` に置換し `Func.ConsLoop` を立てる（不充足時は無診断で通常再帰に留まる）。`codegen` はループ前に蓄積スライス `var consN List` を宣言し、`Prepend` 付き `TailCall` では引数再代入前に `consN = append(consN, h...)`、基底葉では `consN = append(consN, tail...)` を出力する（素の `TailCall` との混在可。ANF が先頭要素の先行評価を固定するため構築順は再帰版と等価）。`@tailrec` 検査でもスタック非消費の `TailCall` に算入する。
- `@tailrec` 静的検査（`internal/lower/tailrec.go`）: ファイル全体の `lower` と `markTailCalls` 実行後に検証する（ANF で `let` に落ちた非末尾呼び出しは自動的に除外。`Spawn` 内自己呼び出しは別スタック実行のため R2/R4 の違反にも R1 の根拠にも算入しない）。
  - E0905 (R1, ファイル単位): ループ変換可能な自己末尾呼び出しが存在しない。
  - E0902 (R2, ファイル単位): 未変換の自己 `CallDirect`（非 `Adapter`）が残存。
  - E0903 (R3, ファイル単位): `FuncRef` または宣言 arity ≥ 2 の η アダプタ末端 `CallDirect{Adapter: true}` による関数値参照が存在（ゴルーチン外へ漏出し得るため `go` 内も免除なし）。
  - E0904 (R4, 単位全体の `CheckTailRecMutual`): 全ファイルの `FuncDecl`・`VarDecl` を頂点とする直接参照グラフの強連結成分（SCC）に自身以外の頂点が存在。辺は `CallDirect`・`FuncRef`・`VarDecl` 参照 `Var`（`CallFunc` 被呼出を含む）とするが、`VarDecl` 本体トップレベルの `CallDirect` はパッケージ初期化時の単発実行にすぎないため除外し、`VarDecl` 内の `Closure` 内呼び出しのみを辺とする（`FuncRef` と `Var` は位置を問わず辺とする）。
- ラムダ: 不変変数を捕捉する Go 関数リテラルへ変換する（唯一の再束縛レジスタである末尾再帰ループ変数は上記スナップショットで保護）。
- 多相宣言・多相 `let`・具体化サイクル・型変数漏出:
  - トップレベル多相関数は `[A any]`、一般化された非関数トップレベル `let`（例: `let e = []`）は niladic ジェネリック関数（thunk）`func e[A any]() ...` として出力し、参照箇所を `e[T]()` に展開する（使用箇所の型引数は `check` が `TypeArgs` に記録し `CallDirect`/`FuncRef` へ転写、[let-polymorphism-emission](decisions/2026-11-02-let-polymorphism-emission.md)）。`.gomi` の多相 `let` もシンボルの `Thunk` フラグと `() -> T` シグネチャで同一規約を運び、`check`（`valOf`）と `lower`（`funcRefOrFlatten`）はローカル `thunks` マップと同フラグの双方を参照する（[gomi-poly-let](decisions/2026-11-18-gomi-poly-let.md)）。
  - Go コンパイラのジェネリック具体化サイクルを防ぐため、`check`（`internal/check/instant.go`）は型パラメータフローグラフで型構成子下に型変数を拡大する再帰辺（例: `W a` → `W (List a)`）の循環を検出し E0416 で拒否する（[generic-instantiation-cycles](decisions/2026-11-03-generic-instantiation-cycles.md)）。
  - 非一般化トップレベル `let` は型パラメータスコープを持たないため、全宣言の推論・最終化完了後に束縛型を検査し、他宣言の型変数が残存していれば E0412 で拒否する（[top-level-let-type-variable-scope](decisions/2026-11-03-top-level-let-type-variable-scope.md)）。
- `//line` 出力: §2.2 の成果物相対パス規約（同一ディレクトリ出力は basename、`-o` 出力は `..` を含み得る相対パス）で埋め込む（[decision](decisions/2026-12-16-output-relative-line-path.md)）。

### 4.6 エラー伝播パイプ `|?>`

`|?>` はパイプ外の後続処理を中断せず `Result` 値を返す式である（spec 9.2）。`lower` は連続チェーンを即時適用される `Unit` 引数の局所クロージャへ変換し、各段の失敗を局所クロージャ境界からの早期リターンへ展開する。エラー型が組み込み `GoError` のときだけ、失敗したステップで 1 回だけ `rt.StepErr(step, err)`（`*rt.StepError{Step, Err}`：`Error()` は `"<step>: <message>"`、`Unwrap()` と `errors.As` に対応、[decision](decisions/2026-11-05-result-pipe-wrap-frame.md)）による自動ラップを挿入する。後続ステップは既存の `Err` を素通しし、最初の `|?>` より前の Go 呼び出しの失敗は包まない。

既知の単項 Go `(T, error)` ステップと直接呼び出しは `EscapeCall` に融合し、中間の `Result` 構築を省く。任意の Gom 関数・関数値が返す `Result`（`stdlib/result` の `struct { state ResultTag; Value T; Error E }`、0=invalid / 1=Ok / 2=Err、構築は `result.Ok`/`result.Err`、判定は `r.Tag()`）は、不正タグ 0 を Ok 側へ素通りさせないよう必ず `default` panic を含む 3 分岐 `switch` で検査する。

ラムダに遮蔽されない明示 `try`（unguarded `try`）を含むチェーンは当該ステップを境界として区間分割する。`try` を含むステップは利用者関数側の列で評価して脱出先を保存し、前後の `try` 非含有区間をそれぞれ局所クロージャとして融合、区間境界は `Ok`/`Err` 決定木で接続する。unguarded ステップ自体が Go `(T, error)` 呼び出しの場合は、引数評価のみ利用者関数側に残し呼び出し本体を次区間の `EscapeCall` に融合する（ラムダ内 `try` はラムダ自身が境界となるため分割せず、ラムダのみのチェーンは単一区間とする。[result-pipe-local-boundary](decisions/2026-11-03-result-pipe-local-boundary.md)、[pipe-try-segmented-fusion](decisions/2026-11-03-pipe-try-segmented-fusion.md)）。

```go
b, err := os.ReadFile(path)
if err != nil {
	return result.Err[Config, error](rt.StepErr("os.ReadFile", err))
}
r := parseToml(b)
switch r.Tag() {
case result.ResultTagOk:
	// r.Value で次段へ継続
case result.ResultTagErr:
	return result.Err[Config, error](rt.StepErr("parse_toml", r.Error))
default:
	panic(rt.InvalidVariant("result.Result", r))
}
```

### 4.7 並行処理・外部裏付け検証・スコープ・Panic 観測

ゴルーチン・チャネル・`select`: `go { e }` は `go func() { ... }()`、`Chan a` / `RecvChan a` / `SendChan a` は `chan A` / `<-chan A` / `chan<- A`、`Chan.recv` は `v, ok := <-ch` + `Option` 構築へ変換する。`select` 式は Core IR でチャネル式・送信値を評価順に束縛した上で宛先渡しの Go `select` 文へ 1:1 変換し、束縛を使う receive arm では `case v, ok := <-ch:` から `option.FromGo(v, ok)` で腕の `Option` 束縛を作る。

#### 4.7.0 `@extern` 裏付け検証 witness

`@extern fn` および非 embed の `@extern let`（コンパイラ自身が裏付けを生成する `//gom:embed` は対象外）に対し、未使用宣言でも裏付け欠落やシグネチャ乖離を Go コンパイラに検出させるため、本体側出力へ型代入専用の空変数 witness（単相宣言はパッケージスコープの `var _ = ...`、多相宣言は生成ジェネリック関数内の `var _ = ...`）を出力する。witness 型は `fn` では宣言 arity + k ≥ 2 矢印仮引数平坦表現、`let` では正規値表現を用いる（[decision](decisions/2026-11-29-extern-backing-validation-boundary.md)）。

`internal/externaudit`は`//gom:noescape`を持つextern backingのhandwritten Go ASTからcallback retention signalを検出し、`target` / `allow` registryと突合する。repo-internal CI gateの`internal/tool/externaudit`はstdlibを従来registryで監査し、user-facingの`gom extern audit`はscan root基準のproject-local registryと`gom.externaudit.v1` JSONを使う。compiler同梱のnon-retaining helperは`slices.SortFunc`だけで、import aliasはcanonical spellingへ解決する。これは安全性証明ではなく、directiveをstaleにしうるimplementation diffをreview surfaceへ出すtripwireである（[decision](decisions/2027-01-02-extern-callback-audit-scanner.md)、[decision](decisions/2027-01-02-extern-audit-user-integration.md)）。

#### 4.7.1 `Scope`

`Scope` はクリーンアップスタック `*rt.Scope`（終了時に逆順の個別 `defer` を登録実行しエラーを `errors.Join` で集約）に写像する。`run` / `defer` / `on_err` はそれぞれ `rt.ScopeRun` / `rt.ScopeDefer` / `rt.ScopeOnErr`、`Result` を扱う `run_result` / `defer_err` は `result.ScopeRunResult` / `result.ScopeDeferErr` を呼ぶ。本体終了・`try` 脱出・panic の区別は Go の関数境界と `defer` に任せる。

ネイティブ `defer` 最適化（SC-3）（`internal/lower/scopedefer.go`、[decision](decisions/2026-11-22-sc3-native-defer.md)）: 本体関数が scope ハンドルを登録呼び出しの引数以外に逃がさない（クロージャ捕捉や他関数渡しがない）場合、`lower` で登録点を `core.Defer` ノードへ書き換え、呼び出し側を `f(rt.NewScope())` に置換する。`run_result` で `defer_err` / `on_err` を伴う場合は `Body.ResBind` で結果を変数束縛し、本体先頭にエラー集約用 `DeferErrFold` を配置する。

#### 4.7.2 Panic 観測ポリシー

`Panic.install`（`rt.InstallPanicPolicyGom`、内部 Go API は `rt.InstallPanicPolicy` / `rt.PanicReport`、JSONL 補助 `rt.PanicReportJSONL`）はプロセス全体の atomic ポインタへ観測コールバック `func(rt.Tuple6[any, string, string, string, string, string]) struct{}`（`(payload, message, payload_type, stack, goroutine, spawn)`、Gom 側で `payload` は不透明）を登録する。コールバックは直列化せず並行進入を許容し、観測後は必ず再 panic する（回復継続は行わない、[decision](decisions/2026-11-28-goroutine-panic-reporting-policy.md)）。

- 計装と二重報告防止: `go { ... }` 先頭に `if rt.PanicPolicyInstalled() { defer rt.ObservePanic("<file>:<line>:<col>") }` を出力する（未登録時は `defer` 自体を実行しない）。`Task.spawn` は捕捉境界で `reportPanic` を直接呼び、policy 登録時は `Error()` を元 payload 表示へ委譲する内部 `propagatedPanic` で包んで `Task.await` へ伝播させ、外側 `go {}` / `Task` ルートでの二重報告を抑止する。
- 安全境界: `message` 生成は `error` / `fmt.Stringer` を panic 隔離付きで試行し、複合値リフレクションは深さ 6・各コンテナ 4 要素・各文字列 128 rune・エスケープ後全体 512 rune 上限に制限する（`map` は並行書込 fatal 回避のため走査せず型名のみ出力）。コールバックは子ゴルーチンで実行・待機して `runtime.Goexit` やコールバック自身の panic（stderr fallback 出力）から元 panic を保護する（コールバックのデッドロックは契約違反）。

### 4.8 テストと値表示機構

ビルド分離とファイル出力:
- `gom build`: `lower`（`Env.Tests=false`）で `test` 宣言および `Sym.TestOnly` 印を持つ `@test` 定義（分解束縛の隠れ一時変数を含む）を除去する。
- `gom test`: 通常ファイル `area.gom` から `area.go`（本体）と `area__internal_test.go`（同一 Go パッケージの内部テスト側）を生成し、`<base>_test.gom` はファイル全体を test-only として `<base>_test.go` に出力する。テスト消滅時や旧 `<base>_test_test.go` 等の陳腐化生成物は、`// Code generated by gom.` マーカーを持つファイルに限り自動削除する（[decision](decisions/2026-12-04-stale-test-gom-artifact-cleanup.md)）。
- `test "rect area"` は `func TestRectArea(t *testing.T)`（衝突時連番付与）とし、`codegen.Output.Tests` の対応表と `//line` により結果 JSON の `name`・`span` および失敗位置を `.gom` に紐付ける。

アサーションとテストコンテキスト伝播:
- `assert` / `assert_eq` はテストオラクル専用とし、通常コードでの呼び出し・値参照は E0803 で拒否する（入力検証は `Result`、契約違反は `todo` または Go 境界 panic を用いる、[decision](decisions/2026-12-16-ordinary-assertions-test-only.md)）。
- `@test fn` および `_test.gom` 内のテストヘルパ関数が `assert` / `assert_eq` を直接または推移的に使用する場合、`check` が参照グラフの不動点計算で `Symbol.TestContext` を記録し、`codegen` が利用者仮引数の先頭に予約名 `gomTestT *testing.T` を隠れ追加する。飽和直接呼び出しでは現在のコンテキスト（`t` または `gomTestT`）を先頭挿入し、関数値参照・部分適用では字句的に捕捉する正規クロージャへ適合させるため Gom 側の型は不変に保たれる。`gomTestT` は Core binder ではないため、`codegen` の宣言索引で予約し利用者 binder との衝突を防ぐ。関数宣言化されないトップレベル `@test let` 初期化子でのコンテキスト捕捉は E0804 で拒否する。`snapshot` はテスト名を名前空間とするため `test` ブロック直下専用とする（[decision](decisions/2026-12-16-test-helper-assertions.md)）。
- `rt.Assert` および `testutil.AssertEq(t, eq, actualStr, expectedStr, rawActual, rawExpected) struct{}` は `Unit`（`struct{}`）を返す。`assert_eq` は §4.9 の等価判定 `eq` と描画済み文字列に加え、失敗時の `go-cmp` 差分出力用に生オペランドも渡す。ヘルパ内失敗時はアサーション行を主位置とし、ランタイムがスタックから呼び出し元 `.gom` 位置を辿って `called from:` に付記する。`snapshot value key` はテストバイナリ起動時のパッケージ cwd 基準で `__snapshot__/` を読み書きする `testutil.Snapshot` に降ろす（`eval` オラクルは `key` 型確認と `Unit` 返却のみ行う、[decision](decisions/2026-11-25-test-snapshots-go-cmp.md)）。

`gom test` ランナ連携:
ディレクトリ（Go パッケージ）単位で `go test -json` を実行し（`--` 以降は `go test` へ透過渡し、[decision](decisions/2026-11-05-gom-test-go-test-flags.md)；`--update` は子プロセス環境にのみ `GOM_TEST_UPDATE_SNAPSHOTS=1` を設定）、手書きテスト（`span` なし）を含め `kind: "test"` JSON（spec 12 節）へ変換する。ビルド失敗・起動不能は `source: "go"` の E0001 とし、panic / goroutine dump を含む `output` は `.gom` 位置変換済みトレースと生 Go トレースの 2 部構成で出力する（`-q`/`--quiet` は生側のみ抑止、1 行も解決不能なら生出力のみ、[decision](decisions/2026-11-05-gom-test-panic-stack.md)）。

値表示関数（`ShowPlan` / `rt.Shape`）と ADT メタデータ:
- *`gomShowN` 生成と文字列補間共用*: `assert_eq`・`snapshot`・本番文字列補間 `"${v}"`（`CallBuiltin{display}`）は同一の `ShowPlan` / `core.ShowDecl` 機構を共用する。`lower` がオペランド静的型ごとに最大 128 個の `func gomShowN(v T) string` を発行し（上限超過時は無診断で runtime renderer にフォールバック）、本番参照がある宣言は `ShowDecl.Prod=true` で本体 `.go` へ昇格、テスト専用宣言はテスト側に出力する（`Unit` は未使用変数回避のため `rt.ShowUnit` 経由、[decision](decisions/2026-11-24-display-composite-gomshow.md)）。
- *表示レイアウトと括弧規則*: レイアウトの正は compiled / `eval` 共通の `rt.Shape` / `rt.ShowShape`（`(1, 2)`、`[1, 2]`、`{ name = "n" }`、`Ctor ~name: v`、`Ok 42`）とし、`eval` のスカラー整形・整数幅切り詰め・`float32` 丸め・構造的等価も `rt.Format*` / `rt.WrapInt` / `rt.RoundFloat*` / `rt.EqualShape` を共用する（[decision](decisions/2026-11-29-runtime-value-shape.md)）。入れ子オペランドの括弧付与は静的型で決定する: 組み込みスカラーは裸、タプル・`List`・`Array` は固有括弧、レコード・バリアント・エラー・関数値・不透明 Go 値・named Go スカラー・型消去オペランドは丸括弧を付ける（[decision](decisions/2026-11-25-writeoperand-type-driven.md)）。不透明 Go 値は `%v`、基底が numeric/bool/string の named Go スカラーは `fmt.Stringer` を通さず `ShowGoScalar` で基底型変換後に `strconv` 表示する。
- *型消去実行時表示登録*: 型消去経路（比較表示は `rt.ShowRuntime`、本番補間ルートはスカラー裸表示を保つ `rt.ShowDisplay`）のため、各レコード・直和型宣言ごとにパッケージ変数非依存の `gomShowInit_<Type>()`（`rt.RegisterShowRecord` / `rt.RegisterShowVariant`）を生成し、パッケージ `init` および runtime display を持つジェネリック関数の描画直前に呼び出す（パッケージ初期化順序への干渉なし、[decision](decisions/2026-11-25-type-erased-runtime-display.md)）。
- *ADT コンストラクタメタデータと具体化 overlay*（[decision](decisions/2026-12-03-adt-constructor-metadata-overlay.md)、[unit-emission](decisions/2026-12-03-adt-metadata-unit-emission.md)、[imported-type-only](decisions/2026-12-03-imported-adt-type-only-overlay.md)）: 表示メタデータとは独立に、直和型の `gomShowInit_<Type>()` は `rt.RegisterADT` へスキーマ（単相型は型付きコンストラクタクロージャ付き、ジェネリック型は `[any]` スキーマのみ。組み込み `Option` は stdlib 側で手書き登録、フラット表現の `Result` は対象外）を登録する。Go リフレクションはジェネリック具体化を動的生成できないため、本番出力の型宣言本体およびコンストラクタ適用/参照から確定する具体化型（組み込み `Option T` や `.gomi` で表現を公開する外部ジェネリック ADT の型単独利用を含む。抽象型・式推論型全件・テスト専用宣言は除外）に対し、`rt.RegisterADTConstructors` でコンストラクタ overlay を登録し `rt.LookupADT` で合成する。兄弟ファイル・外部パッケージの形状は `core.UnitScope.Sums` / `ForeignSums` で伝達し、単位全体でマージして最初の本番ファイルへ 1 回だけ（`_test.gom` のテスト側 overlay はファイルローカルに）gofmt 安定な複数行形式で出力する。

### 4.9 構造的等価の生成

型検査（`eqWalk`）: `W (W a)` 等の拡大再帰型でも有限ステップで停止するよう、実型引数を検査したのちローカル型宣言本体を型パラメータ置換なしで宣言ごとに 1 回のみ走査する（未解決メタ変数の制約は各適用箇所の実引数から収集、[decision](decisions/2026-11-05-test-performance.md)）。

比較プラン（`EqPlan`）: `x == y` / `x != y` / `assert_eq` は `lower`（具体化上限超過時は E0906）が被演算子静的型から `core.Equal` / `CallBuiltin.Eq` のプランを確定する（[decision](decisions/2026-11-05-generated-equality-comparators.md)）:
1. `EqNative`: スカラー、全フィールドがネイティブ比較可能な複合型、および基底が basic 型と判明している名前付き Go 型（[decision](decisions/2026-12-06-go-named-basic-equality-native.md)）→ Go の `==`。
2. `EqError`: `GoError` → `nil` 安全なメッセージ文字列比較。
3. `EqRuntime`: Gom が内部表現を持たない型（非 basic / 不明基底の名前付き Go 型、`Task`、`Go.Any`）→ `rt.Equal`。
4. `EqCall`: 上記以外の複合型（非アクティブ payload フィールドを保持する組み込み `Result` は payload がすべて native でも常にここへ分類、[decision](decisions/2026-12-06-result-equality-active-payload.md)）→ 型別比較関数 `gomEq<N>_<filetag>`（`filetag` は `//line` と同一の成果物相対パスの FNV-32a ハッシュ、`File.EqDecls` に集約出力。再帰型は関数間の相互再帰呼び出しで表現）。

`assert_eq` は常に `==` と同じ判定を報告する。`eval` オラクルは生成比較関数を実行せず、値を representation-independent な `rt.Shape` へ変換して `rt.EqualShape` で同一の構造的等価を評価する（[decision](decisions/2026-11-29-runtime-value-shape.md)）。

### 4.10 生成名の台帳と衝突検査

`indexDecls`（`internal/codegen/names.go`）はパッケージスコープの全生成名を `gen.emitLog` / `emitOwner` に記録し、`Output.EmitNames`（`gom dump -phase=emit` で `kind・Gom 名・emit 名` を印字）へ格納する（`gom check` は `codegen` 未到達のため対象外、[decision](decisions/2026-11-23-emit-name-collision-check.md)）。

- 可視性規則（[decision](decisions/2026-11-30-gomi-type-export-visibility.md)）: `.gomi` 記載の公開型および公開透明直和型のバリアント struct は exported spelling、`.gomi` 未記載の実装型および抽象直和型のバリアント struct は先頭小文字の package-private spelling とする。
- E0608: 公開型名または公開透明バリアント struct 名の二重請求（リネーム不能な Go 再宣言衝突。ローカル側宣言の span に付与）。
- W0602: 非公開型・非公開バリアント・`fn`・`let`・`test` が衝突回避の連番サフィックス付与により予測名から退避した場合の警告（`gomEqN` 等の内部補助名、同名 `test` 間の dedup、Go 予約語・`safeIdent` の `_` マングルは警告対象外）。

---

## 5. インクリメンタルビルドと並列コンパイル

増分ビルドキャッシュ（[decision](decisions/2026-11-18-incremental-build-cache.md)）:
パッケージ（ディレクトリ）単位の manifest を `os.UserCacheDir()/gom/build/` に保持する（`GOM_BUILD_NOCACHE` で無効化、`GOM_BUILD_CACHE_DIR` で格納先変更、失敗時は素通り）。生成 `.go` が既存内容と同一なら書き込みを省き、`go build` キャッシュを温存する。依存検査は実装ではなく `.gomi` のみを参照する。

キャッシュキーは以下の合成ハッシュとする:
1. 自パッケージ `.gom` の正規化意味トークン列ハッシュ（コメント・書式・`test`/`@test` 定義を除外）＋実トークン開始/終了行のみの line-layout fingerprint（行内書式編集はヒットを維持し、行移動時のみ `//line` 更新のためミスさせる、[decision](decisions/2026-12-06-build-cache-line-layout-fingerprint.md)）
2. 依存 `.gomi` の正規化 AST 意味ハッシュ（sum type へのコンストラクタ追加時も依存側を再コンパイルし網羅性を再検査）
3. 解決済み Go 依存パッケージのソースディレクトリ統計情報（`go list -export` の依存 dir を含む）
4. 最寄り `go.mod`/`go.sum` および `go.work` の stat
5. コード生成規約バージョン（`genVersion` + `runtime.Version()` + バイナリ識別子）、`rt`/stdlib ABI、相互運用規則、対象 Go 環境（`go env GOOS GOARCH GOFLAGS GOWORK`）。`rt`/stdlib ABI と Go 環境は呼び出し cwd ではなく対象 package dir を `cmd.Dir` として解決し、`(go.mod dir, go.work)` の Go loader pool 単位で memoize する。resolution failure は空入力として扱わず key へ明示的に畳み込む。effective `GOFLAGS`の最終`-mod`値が`mod`の場合、ABI probeとcompile-time Go package resolutionはmodule file更新を避けるため`-mod=readonly`へ切り替える（module graphのnon-vendor解決は維持、[decision](decisions/2027-01-01-build-cache-trust-model.md)）

TOCTOU 防止のため、依存 fingerprint はコンパイル時観測値（`.gomi` 読込バイト列、Go dep dir 解決時 stat、モジュールファイル開始前 stat）を記録し、コミット直前の現在値と一致しない場合は manifest を書き込まない。

cache hitの信任model（[decision](decisions/2027-01-01-build-cache-trust-model.md)）: hitはcompileの再実行ではなく、provenanceに一致するgenerated artifactの再利用である。manifestはgenerated outputのbyte hashを保持し、hit時は存在だけでなく全outputの内容一致を検査する。不一致はplain missで再生成し、compileしていないhitではwarning diagnosticsをreplayしない。warning監査は`gom check`、常にcompileする`gom test`、またはcacheを使わない`gom build --strict`が担う。

モジュール内推移展開・並列スケジュール・`.gomi` 再生成:
- `gom build` / `gom run` はコンパイル前に `expandModuleLocalDeps` で同一 main module 内の依存ディレクトリ直下の `.gom` を自動収集する（外部モジュールは除外。自動収集分は `-o` を適用せずソース隣接出力、[decision](decisions/2026-11-26-module-local-transitive-emit.md)）。
- `gom run` では依存収集に先立ち、run package directory直下の未指定 `.gom` siblingをdriver-added inputとしてcompile unitへ補完する。補完入力はpackage memberとしてcompile/emitする。`package main` gateは従来どおり利用者明示inputのproduction outputへ適用し、`_test.gom`だけの明示入力をdriver-added siblingで実行可能へ格上げしない（[decision](decisions/2027-01-02-gom-run-file-input-package-unit.md)）。
- `compileInputs` が `import` 宣言（短縮名は正規パスへ展開）から Kahn 法でトポロジカル層を構築し、同一層内を最大 `GOMAXPROCS` ワーカーで並列 `CompileFiles` する（循環残存分は引数順直列にフォールバックし各単位が E0606 を報告）。
- 同期境界: トポロジカル層は読み取り順序を安定させる保守的スケジュールであり、並列実行の正しさは共有ローダとキャッシュの同期が担う。`goimport.Loader` は `(go.mod dir, go.work)` 単位で共有し内部 mutex で全公開メソッドを直列化する（Go dep 無効化集合も同単位で集約）。`gomimport.Loader` は自己 import と E0606 判定の起点 `cfg.Dir` を担うためディレクトリ別に分離する。`buildCache` は専用 mutex で直列化する。
- `.gomi` はコンパイル中は読み取り専用とし、再生成は `gom info`（全コンパイル完了後の `runInfo`）のみが行う。`gomimport` はinterface compile後のmember extractionで`//gom:role-method`を読み、`@method` memberだけをpackage tableから外しつつreceiver method contract tableへは登録する。abstract receiverにmethod contractがある場合、check側のmethod-set oracleはそのtypeをGo interface satisfactionではconcrete record implementorとして扱い、contractのないabstract typeは従来どおり表現不明としてinterface適合を推測しない。このcontractはvisible lower boundなので、type-test impossibilityではexact method setへ使わず、abstract typeとimported Gom typeはunprovenとしてpossible側へ残す。`iface`のpositive-only drafterはauthor-written directiveを同名methodへ保持し、migration比較はdirective presence差分をmetadata差分として扱い、人間向けnote差分は除外する（[decision](decisions/2026-12-30-gomi-role-method.md)）。本体付き宣言の `//gom:noescape` / `//gom:result-notaint` は現本体から再推論し、`@extern fn` と関数型 `@extern let` は同一ディレクトリ内で正規シグネチャ不変の同名メンバに限り既存ディレクティブを引き継ぐ（[decision](decisions/2026-11-25-gomi-extern-directive-carry.md)）。payload / guard / 付着 / 対象宣言が壊れた登録済みinterface directiveは、`gomdirective`のmetadata検査で出たwarningをoracleにverbatim保持する。file kind不一致のdirectiveはinterface metadataではないので保持しない（[decision](decisions/2027-01-01-gomi-malformed-directive-preserve.md)）。malformed directiveはimporter semanticsとcanonical carryのどちらにもscanner入力として供給しないため、verbatim保存とcanonical再生成は重複しない（[decision](decisions/2027-01-01-malformed-directive-scanner-semantics.md)）。既存 `.gomi` がインターフェースとしてコンパイル可能な場合、positive-only interface drafting は同一パッケージの透過型エイリアス（型パラメータ付きおよび `@method` 付き `fn` を含む、外部 import エイリアスは対象外）を用いた公開宣言が実装と同一の型契約を示す限り、既存の宣言表記と属性行を保持する（Core へエイリアス由来を持ち込まず `iface` 層で完結、[decision](decisions/2026-12-04-gomi-prior-alias-spelling-carry.md)、[decision](decisions/2026-12-04-gomi-alias-carry-parameterized-method.md)）。生成 Go ABI の安定性方針は [open-questions.md](open-questions.md) で扱う。

---

## 6. フォーマッタ

`gom fmt` は構文解析器と表層 AST の trivia（コメント・空行）を共有し、行幅超過式のみを Wadler 流プリティプリンタで折り返す。ランダム生成構文木に対するプロパティテストで冪等性と構文木往復一致（`parse(fmt(x)) = parse(x)`）を検証し、改行区切り境界・コメント保持・構文エラー回復も検査する。

---

## 7. 検証方針

並列実行制御とバイナリキャッシュ（[decision](decisions/2026-11-05-test-performance.md)）:
外部 `go` ツールを呼ぶ独立ケースは最大 4 並列とし、differential テストのコンパイラ/評価器セッションは直列、ネイティブ build/run のみを並列化する。`make test` は既定で `GOMAXPROCS=2`・`-p=4` に制限し、ケース数・`-race`・タイムアウト上限を維持する。`GOM_TEST_BIN_CACHE=on`（試験機能、位置復元 E2E は適用外）指定時は `go run -trimpath -exec cp` にバイナリキャッシュを委ね、各ケースの一時ディレクトリへコピーして毎回実行する（実行結果と判定はキャッシュしない）。

- Differential 意味論テスト: tree-walking 評価器 `eval` と生成 Go コードの実行結果を照合し、評価順序・パターンマッチ・部分適用・機械幅数値演算を検証する。`eval` の整数はビット幅に応じた符号/ゼロ拡張と unsigned 解釈を保持し（[decision](decisions/2026-11-05-eval-int-width-aware-ops.md)）、浮動小数点は builtin `Float32` および `Evaluator.SetFloatWidthOracle` で注入された named Go 型の `float32` 基底情報を反映する（未注入時は 64bit フォールバック、[decision](decisions/2026-11-25-eval-float32-width-aware.md) / [decision](decisions/2026-12-29-float32-first-class.md)）。
- Go 相互運用テスト: 双方向呼び出し（`nil`、スライス、named type、interface、ジェネリクス）。
- 実用ユースケース（`examples/`）:
  - `gist-cli`: 引数解析・ファイル走査・byte I/O・JSON 生成・HTTP 通信・診断を Gom で実装し fake server へ E2E 実行する。未対応の Go 側宛先 decode・struct 構築/callback のみ汎用ローカルアダプタに隔離する（[decision](decisions/2026-11-03-gist-cli-host-boundary.md)、[sketch](sketch/2026-11-03-gist-cli-prototype.md)）。
  - `linkcheck`: `go`・channel・`select`・`Task` による fan-in を検証する。
  - `rgrep`: 固定 worker pool の多段 pipeline・send arm・`default` arm・cancellation を検証する。
- 実行可能チュートリアル（`tutorial/`）: 各章をコンパイラ API と CLI の双方で変換し生成 Go 一致と実行出力を検証する。`go list -deps` で得た生成 Go・`rt`・`stdlib` 入力を直接読み込み、変更時に Go テストキャッシュを確実に無効化する（[sketch](sketch/2026-11-03-tutorial-iteration.md)）。
- 生成コード品質検査: `go build`、`go vet`、`go test -race`、ベンチマーク、エスケープ解析。リンク・実行・診断逆写像を要しない単一パッケージの compile-only 検査には、compiled export data を importer とするインプロセス `go/types` を用いてよい（[decision](decisions/2026-12-05-compile-only-go-types-boundary.md)）。
- Fuzzing:
  - CI 運用: `main` push と週次スケジュールのみ実行（`FUZZTIME=25s`、issue 起票対象）し、PR では既定実行しない（高リスク変更時はローカル `make check-fuzz`、[decision](decisions/2026-12-05-fuzz-advisory-frequency.md)）。
  - `FuzzCompile`: 単一ファイル canary。ファイル枠組み・依存実装・`extern` シグネチャ/裏付けは変異させず、`@extern` や `tutorial` import を含む入力は初期シード・変異後ともにコンパイル前に skip する（[decision](decisions/2026-11-29-compile-fuzz-oracle-boundary.md)）。
  - `FuzzCompilePackageContext`: 先頭バイトで (1) 同一パッケージ兄弟ファイル / (2) 固定依存 import / (3) 固定 `extern` 裏付け の 3 モードを選択し、不変フィクスチャと可変呼び出し側ソース（`@extern` 含有時は skip）を `CompileFiles` でコンパイルし、成功時は固定裏付け込みで Go 構文・型・vet 相当検査を通す（[decision](decisions/2026-12-04-compile-fuzz-package-context-target.md)）。
- Race 対象レジストリ: Go AST 走査で `go` 文・チャネル送受信・`sync` import を持つ全パッケージが `scripts/race-targets.txt` に `target` または `exempt` で登録されていることを CI で強制する（[decision](decisions/2026-12-05-race-target-ast-registry.md)）。
- 回帰・仕様スイート: ゴールデンテスト（`testdata/golden/`、`testdata/dump/`）、仕様テスト（`testdata/spec/`）、フォーマッタテスト（`testdata/fmt/`）。

---

## 8. 参考文献・静的検査基盤

パターンマッチ（§4.2）（[reference-verification](sketch/2026-11-02-reference-verification.md)）:
- Luc Maranget. "Warnings for pattern matching". *Journal of Functional Programming* 17(3), May 2007, pp. 387–421. doi:10.1017/S0956796807006223 — usefulness アルゴリズムによる網羅性・冗長性判定と反例生成。
- Luc Maranget. "Compiling pattern matching to good decision trees". *Proceedings of the ACM SIGPLAN Workshop on ML* (ML '08), September 2008, pp. 35–46. doi:10.1145/1411304.1411311 — パターン行列から決定木へのコンパイルと列選択ヒューリスティクス（バックトラッキングオートマトンを扱う Le Fessant & Maranget, ICFP 2001 とは別手法）。

内部 AST の網羅性検査（§2.4）（[sumtype-check-selection](sketch/2026-11-02-sumtype-check-selection.md)）:
- `alecthomas/go-check-sumtype` フォークを `//sumtype:decl` 注釈付きで採用（`scripts/check-sumtype.sh`）。ジェネリクスに対応し、かつ `default` 節が単一文の `panic(...)` であれば網羅性検査が維持されるため内部 AST の type switch 規約と整合する（`BurntSushi/go-sumtype` は保守停滞かつジェネリクス非対応のため不採用）。