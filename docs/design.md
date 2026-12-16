# Gom 設計ドキュメント

この文書はコンパイラの実装方針と、言語設計の理由を書く。利用者から見える振る舞いの正は [spec.md](spec.md)。個々の決定の経緯は [decisions/](decisions/) にある。

---

## 1. 設計目標

**v1 で必須**

- sum types とレコードを第一級で持つ
- `match` の網羅性チェックをコンパイルエラーとして強制する（警告ではない）
- すべての構文要素が値を返す式指向
- Hindley–Milner ベースの型推論
- イミュータブルがデフォルト
- 生成される Go コードは `go build` / `go vet` を通り、次の 2 つを満たす
  - **デバッグ可能**: 障害時に Go コードを読めば何が起きたか分かる（名前付け、素直な制御フロー、ソース対応）
  - **Go から使える**: Go のコードから自然な API で Gom のパッケージを使える
- Go パッケージを宣言なしで、Go と同じ書き方で呼び出せる
- コンパイラのメッセージは AI エージェントが読むことを第一に想定する（既定で JSON）

**非目標（v1 では扱わない）**

- 遅延評価（正格評価のみ）
- 型クラス / トレイト、高カインド型、GADTs
- エフェクトシステム、独自ランタイム、独自 GC
- OCaml 流ファンクタ（モジュールは Go パッケージに 1:1 で対応させる）
- 生成された Go コードを人が直接書き換えて保守すること（生成コードは読める成果物であり、ソースではない。これにより表現方式や最適化の自由度を確保する）

**最初の成功条件**: 多くの言語機能を持つことではなく、少数の ML 的な機能を使ったプログラムが、普通の Go プログラムと無理なく共存すること。

**型検査の位置づけ**: Gom の型検査は Go から独立している。Go が Gom と同じ型規則を再検査できる必要はないが、生成コードは必ず Go の型検査を通る。Gom の型を Go で直接表現できない場合は、具体化やラッパー生成で表現する。

### 1.1 他言語からの取捨

| 機能 | 由来 | 採否 |
| --- | --- | --- |
| ADT・パターンマッチ・let 式 | OCaml / Haskell 共通 | 採用 |
| 並置による関数適用 `f x y`（カリー化） | Haskell / OCaml | 採用 |
| パイプ `\|>` `<\|` と関数合成 `>>` `<<` | F# | 採用 |
| 失敗し得る処理のパイプ `\|?>` | F# の `Result.bind`＋Go の `%w` | 採用（独自の演算子。`GoError` は自動でラップ） |
| Go 呼び出しの `_` プレースホルダ `f(_, 10)` | Scheme の `cute`（SRFI 26）/ Scala | 採用（Go 関数のみ。`_` 以外の引数は作成時に評価） |
| ラベル付き引数 `~x` | OCaml | 必須ラベルのみ採用（省略可能引数 `?x` は不採用） |
| `.mli` 相当のインターフェースファイル | OCaml | 採用（`.gomi`。ライブラリパッケージでは必須） |
| ファイル内テスト | Rust | 採用（`test "名前" { ... }`） |
| 設定項目のない公式フォーマッタ | Go（gofmt）/ Elm | 採用（`gom fmt`） |
| オフサイドルール | Haskell | 不採用（インデントは意味を持たない） |
| `where` 節・`$`・型クラス | Haskell | 不採用（型クラス相当は明示的辞書渡しで書く — [decision](decisions/2026-11-19-ad-hoc-poly-dict-passing.md)） |
| `let ... in`・`begin ... end`・`;;` | SML / OCaml | 不採用（波括弧ブロックに一本化） |
| ミュータブル参照 `ref` | OCaml | `Ref a` 型として限定採用 |

---

## 2. コンパイラアーキテクチャ

コンパイラは 8 フェーズの一直線のパイプラインで、中間表現は「表層 AST → 名前解決済み AST → 型付き AST → Core IR → 生成 Go ソース」の 5 段階。`go/ast` はフェーズをまたぐ中間表現ではなく、Go コード生成の内部で式・型 fragment を組み立てる補助表現として使う。パターン検査は型情報が必要なので型検査の直後、脱糖の前に置く。

```
.gom ─► 1 字句解析 ─► 2 構文解析 ─► 3 名前解決 ─► 4 型検査・推論
                                                        │
        go build ◄─ 8 出力 ◄─ 7 Go コード生成 ◄─ 6 脱糖・match コンパイル ◄─ 5 パターン検査
```

| フェーズ | 内容 |
| --- | --- |
| 1 字句解析 | ソース → トークン列 |
| 2 構文解析 | 再帰下降＋Pratt 法で表層 AST。エラー回復付き |
| 3 名前解決 | 識別子をスコープとモジュールに束縛。依存パッケージの `.gomi` と Go パッケージの型を読み込む |
| 4 型検査・推論 | HM＋単一化で型付き AST。数値演算子の型をここで確定 |
| 5 パターン検査 | 網羅性・冗長性を usefulness で判定。失敗したら反例付きでエラー |
| 6 脱糖・match コンパイル | パイプ・`try`・`\|?>` を展開し、match を決定木へ。Core IR（ANF 風）を作る。テストを分離 |
| 7 Go コード生成 | 宛先渡しで式を文へ変換。Core IR から文構造・インデント・`//gomsrc` sentinel を `bytes.Buffer` へ直接書き、式・型 fragment は `go/ast` を組み立てて `go/printer` で文字列化する hybrid emission |
| 8 出力 | 生成ファイルを組み立てて `format.Source` で整形し、sentinel を `//line` へ置換 |

| 中間表現 | 生成フェーズ | 主な特徴 |
| --- | --- | --- |
| 表層 AST | 2 構文解析 | ソース位置をすべて保持。コメントと空行を trivia として持ち、`gom fmt` と共用する。診断が字下げを比較できるよう parser 由来の行・最初の token の byte 列索引（`Layout`）も持つ。糖衣構文を残す |
| 名前解決済み AST | 3 名前解決 | すべての識別子がシンボル（定義位置、Gom か Go か、テスト用スコープか）を指す。診断用の `Layout` は file ごとの side table として checker へ渡す |
| 型付き AST | 4 型検査 | 全ノードに型を付与。適用ノードには呼び出し情報（呼び出し対象のシンボル、型引数、適用された引数の数、未適用の引数、Gom / Go の呼び出し規約、直接呼び出しできるか）を構造化して持つ。パターン検査とエラー表示はこの段階で行う |
| Core IR | 6 脱糖 | 糖衣なし・ANF 風。match は決定木、適用は arity 情報付き |
| 生成 Go ソース | 7 コード生成 / 8 出力 | 文構造は直接書かれたテキスト、式・型は `go/ast` fragment から rendering されたテキスト。`//line` 対応付き |

各フェーズは純粋関数として実装し、フェーズごとにゴールデンテストを置く。エラーは各フェーズ内で集め、フェーズ 4 と 5 で一括表示する。parse errorは後続phaseへ進めないが、resolve error後はbest-effort resolved ASTをcheckへ、check error後はbest-effort typed ASTをpatternへ渡し、損傷に依存しない診断を1回のcompileで集める。一次診断が所有する二次診断はquiet recovery meta、coverage matrixからの損傷arm除外、完全重複診断のdedupで抑える。resolve/check/patternのいずれかにerrorがある限りlower/codegenへは進めず、生成outputも出さない（[decision](decisions/2026-12-04-error-recovery-suppression-matrix.md)）。

コンパイル単位はフェーズごとに異なる（[decision](decisions/2026-11-05-package-compilation-unit.md)）。名前解決と型検査はディレクトリ（＝パッケージ）の全 `.gom` ファイルを 1 単位として扱い（`resolve.Files` / `check.Files`）、トップレベルスコープと型の同一性をシンボルのポインタ同一性で保つ。パターン検査・脱糖・コード生成はファイル単位のままで、兄弟ファイルやインポートしたパッケージの宣言は再解決せずデータとして渡す（`pattern.Options.Decls`、`lower.Env.Siblings`、`check.TypeDeclSource`）。`import` 宣言はファイルローカルだが、`extern go` の signature view はpackage unitで共有し、コード生成はファイルごとの出力。`_test.gom`由来のextern overlayだけはtest-only fileのimport member tableへ適用し、production fileにはraw Go memberを残す。`import "path"` は `internal/gomimport` が対象パッケージの `.gomi` を読んで公開面を作り、`import go` は §2.5 の `internal/goimport` が受け持つ。

呼び出し情報の確定は `checkApply` の一回きりとは限らない。メンバー選択 `x.M` のレシーバ型がまだメタの間、check は選択を pendingSels に留め、その上の適用 `x.M(args)` も pendingApplies として規約を決めずに引数だけ暫定検査する（`_`・`..e`・ラベル・引数タプルは保持し、規約の診断は発行しない）。`finalize` の `revisitSelects` がレシーバ確定と同時にメンバーを解決し、適用を Go 規約（`replayGoApply`）か Gom 規約（`replayGomApply`）で replay して CallInfo を最終確定する。`revisitSelects` は不動点ループ——ある replay が更に先行のメンバーのレシーバを束縛しうるので、解決がある間繰り返す。lower に渡る時点で全件の規約が確定済みという契約は変わらない（[decisions/deferred-member-application](decisions/2026-11-05-deferred-member-application.md)）。

spec 10 章のミュータブル共有警告（`Chan.make` の W0701、`go { ... }` 捕捉の W0702）は `check` 内の推論後スイープ（`lintMutableSharing`）として実装し、全メタが既定化または報告された後の `finalize` の後に走る。同じスイープが spec 8.5 の境界コピー警告（W0501——`Unit` 結果の Go 呼び出しがコピーされる `List` 引数を `[]T` パラメータへ渡すとき）も担当し、コピーの判定はチェッカが引数に包んだ `Slice` 印つき Ascribe（`List` への物質化＝コピーの証拠）を観察して行う。この位置決めが解析に必要なものを与える: 解決済みの要素型、宣言ボディを展開する `tyCons` 宣言表、綴りではなく宣言同一性で builtin を認識する `shadowedBuiltin`。「捕捉」は型付き AST 上の字句的な関係——ボディ内の `Var`/`MemberExpr` が、`go` ボディ外に束縛を持つ `KindVar` シンボルを名指すこと——であり、警告は後続フェーズをゲートしない（[decision](decisions/2026-11-04-mutable-sharing-lint.md)、[decision](decisions/2026-11-05-go-mutation-warning.md)）。

可変判定は「入口は builtin 集合、宣言型は推移律で導出」の2層——`containsMutable` は `Ref`/`Array`/`Ptr`/`Go.Slice`/`Go.Map` の閉じた集合を直接認め（ただし `Ptr T` は `T` が `sync.Mutex`・`sync/atomic.Value` 等の内部同期 Go 型なら `sharedGoTypePtr` で免除）、`Con` は `tyCons` で宣言を展開してフィールドへ再帰するので、可変フィールドを持つ record/sum は宣言のまま判定される（循環は `seen` で止める）。残る盲点は実装がパッケージ境界の向こうに隠れた型だけで、extern 裏付けと abstract export（`.gomi` が kindAbstract だけを出す）の両方が該当する — これは手書きの `//gom:mutable <name>` directive（`.gomi`、name-only 形、toolchain は生成せず再生成時に引き継ぐ）で著者が表明する（wave39 lane D で実装 — [decision](decisions/2026-11-23-user-mutable-structures.md)）。

### 2.1 Core IR の不変条件

Go コード生成器に言語の意味を判断させない。次のことは Core IR の時点ですべて確定し、`codegen` は決められた手順で生成 Go ソースを出力するだけにする。

1. **評価順序**: 部分式はすべて、評価順に並んだ束縛（ANF）になっている。ラベル付き引数の並べ替え、`_` プレースホルダ、`select` の腕の式、パイプの展開はすべてここで順序付きの束縛に変換済み
2. **関数の arity と呼び出し規約**: 各呼び出しは「既知の関数への飽和呼び出し」「部分適用（生成するクロージャを明示）」「未知の関数値への残り arity の呼び出し」「Go 関数の呼び出し」のどれかに分類済み
3. **Go 相互運用の変換**: `(T, error)` から `Result` への変換、数値変換、`any` へのボックス化、スライスのコピー、interface への代入はすべて明示的なノード 0 戻り値の Go 呼び出しは `GoResultsNone` の discard 文と明示的 Unit 値に lower し、1 戻り値とは区別する（[decision](decisions/2026-11-03-void-go-call-results.md)）。3 個以上の結果は `GoResultsNary`（タプル物質化）と `GoResultsTupErr`（末尾 error → `Result (Tuple) GoError`、payload 要素ごとの変換は `ResultFromGo.ElemConv` が担う）に分類済み（[decision](decisions/2026-11-18-nary-go-results.md)）。
4. **match は決定木**: パターンは残っていない。ADT の不正値に対する panic の分岐も明示
5. **脱出**: `try` は利用者の最内関数境界、`|?>` は lower が作るパイプ式だけの局所境界を明示した脱出ノード（明示的 `try` を含むパイプは、try を含むステップを利用者の境界側で評価し、残りを局所境界のセグメントに融合する。4.6 節）
6. **型の具体化**: 多相な定義と、実行時の関数値を区別する。多相な定義を値として使う箇所では型引数が具体化済みで、必要なラッパーも確定済み（関数値の表現は [decisions/function-value-representation](decisions/2026-11-02-function-value-representation.md)、多相定義との区別は [decisions/function-representation](decisions/2026-11-01-function-representation.md)）。コンストラクタノードの ADT 具現化は `Typ` の終着 `Con.Args` が唯一の正 — `TypeArgs` フィールドは廃止され、codegen は結果型から派生する（[decisions/ctor-typeargs-removed](decisions/2026-11-19-ctor-typeargs-removed.md)）
7. **エントリポイントの判定**: `package main` の `fn main () -> Unit` という言語規則は `FuncDecl.IsEntry` として確定済み。codegen はパッケージ名・関数名を見ず、このフラグだけで `func main()` を出力する（[decisions/fn-main-entrypoint](decisions/2026-11-04-fn-main-entrypoint.md)）
8. **等価のレシピ**: `==` / `!=` / `assert_eq` がどう比較するか（ネイティブ `==`・ランタイムのフォールバック・エラーの文字列比較・生成した比較関数の呼び出し）は `core.Equal` / `CallBuiltin.Eq` のプランとして確定済み（4.9 節）
9. **整数の符号・幅**: `Int`/`Int64` は int64、`Uint`/`Uint64` は uint64 を普通の値表現にし、raw `int`/`uint` は Go 境界の view（内部では `Go.Int`/`Go.Uint`）として変換する。`Uint64` は `Int64` と同じく `@method` raw signature で 64 ビット幅を正確に要求する綴りであり、root の raw `uint` には `Uint` を使う（[decision](decisions/2026-11-25-uint-first-class.md)）

10. **数値演算の定数回避**: `Float` の `+ - * / < <= > >= == !=` と整数系の `+ - * /` で被演算子が両方とも数値リテラルのとき、左オペランドを変数に束縛する。Go が定数式として畳むのは言語の「演算ごとの機械演算」の意味（spec 3.3）とずれるので、実行時評価を強いる束縛として Core IR で確定する（[decision](decisions/2026-11-05-numeric-arithmetic-per-operation.md)）
11. **ソースの由来**: すべてのノードが元の Gom ソースの範囲を指す
12. **論理演算の短絡**: `&&` / `||` の右辺が atom だけで済む場合は Go の lazy な演算子に対応する `core.Binary` でよい。complex な場合は `core.If` へ下ろし、右辺の束縛列を選択された branch body 内へ置く — 両 operand を enclosing な ANF seq へ置くと短絡前に右辺が評価される。この合成 `core.If` は `ShortCircuit` 印を持ち、`@tailrec` は branch body をソースレベルの末尾位置として数えない

例: ラベル付き引数の並べ替え。

```
// Gom
transfer ~amount: (expensive_a ()) alice ~to: (expensive_b ())

// Core IR（評価はソース順、呼び出しは宣言順）
let t1 = expensive_a ()
let t2 = alice
let t3 = expensive_b ()
call transfer(t2, t3, t1)
```

Top-level `let` bindings that are pure references to local non-thunk functions
(including alias chains) lower to canonical arity-one named wrappers.
`core.FuncDecl.ValueAlias` preserves the variable symbol and `Var`/`CallFunc`
references while making the absence of a Go package initializer explicit.
Computed initializers remain eager `VarDecl`s. The classification that
selects the wrapper candidates lives in `internal/staticalias`, shared with
the evaluator's package-initialization graph so eval gives these `let`s the
same node kinds the compiled unit has
([shared-static-alias-classification](decisions/2026-11-06-shared-static-alias-classification.md)). See
[static-function-alias-declarations](decisions/2026-11-03-static-function-alias-declarations.md).

The same wrapper rule applies to function-typed variables bound by
destructuring patterns (`let (again, _) = (count, 0)`): the hidden aggregate
keeps its eager `VarDecl` — its initializer, effects, and their order are
unchanged — while the bound symbol becomes a `ValueAlias` `FuncDecl` that
calls the element's root function directly. Element tracing composes only
through statically knowable shapes — tuple/record/list/constructor literals
matched by the pattern's structure, transparent ascriptions, and block tails —
so a call, a conditional, or a variable holding the aggregate keeps the eager
projection. A plain `let g = e` whose `e` the trace peeled through a block
keeps `e` as a hidden eager `VarDecl` too — the wrapper cannot stand in for
the block's statements. Whatever variable-to-variable dependency cycle
remains after the wrapper rule is unorderable in Go's initialization model
and is rejected on the lowered Core IR as E0907, reported against the .gom
bindings rather than left for `go build` to name hidden temporaries. See
[aggregate-function-bindings](decisions/2026-11-05-aggregate-function-bindings.md).

## 2.2 ソース位置の対応

内部では「Gom ソースの範囲 → Core IR の由来 → 生成した Go ソースの範囲」の対応表を持つ。`//line` ディレクティブはこの対応を Go ツールチェーンに伝える手段の 1 つにすぎず、`go build` / `go vet` のエラーを Gom の位置に戻すときや、panic のスタックの変換にも対応表を使う。位置の正は UTF-8 のバイトオフセットで、行・列や UTF-16 の位置は出力時に計算する。

診断の `span.file` は compiler 入力の source identity を保つ一方、generated artifact の `//line` file operand は invocation-independent な artifact-facing path にする。CLI は generated `.go` file の directory から source への slash-separated relative path を `build.Input.LinePath` に渡し、build が generated output の directive だけをその名前へ retarget する。source と output directory は absolute path 化してから relative path を計算し、source 側の symlink は解決する。relative path を作れない場合だけ absolute path になる。anchor span は入力 source identityのまま保ち、CLI が `GoPosIndex` へ artifact path alias を登録して go tool position を入力 path へ戻す（[decision](decisions/2026-12-16-output-relative-line-path.md)）。

対応表の実体は `diag.SourceMap`（生成 Go の行 → .gom の span の `Anchor` 列）で、codegen が `//gomsrc` センチネルの splice と同じ操作で組み立てる — エクスポートされる表と実際のディレクティブは構造上ずれ得ない。`codegen.Output.SourceMap` / `TestSourceMap` 経由で `build.Result` に載り、エディタ系の問い合わせ（生成行 → span は `SpanAt`、.gom オフセット → 生成行は `LineAt`）の内部 API になる（[source-location-correspondence](decisions/2026-11-03-source-location-correspondence.md)）。戻す側は `internal/build` の `GoPosIndex` — 表示された名前をコンパイル入力に解決し `line:col` をクランプした point span に写す。`GoToolDiagnostics` が `file:line:col:` 行を E0001 `source:"go"` の診断に畳み、indented continuation line は直前診断の detail へ集約する。go vetのexact message `non-constant format string in call to fmt.Fprintf`だけは、format string APIとGom interpolationの混同を示すnoteをこのfoldで足す。panic・goroutine dump のフレームは `diag.ParseStack` で分けて `GoPosIndex.ResolveStack` が span に戻す。表示側は `RenderStack` が source-map mapped frame を `file:line:col` にし、`gom run` 用の `RenderStackInPlace` は PC offset trailer を保持したまま同じ列補正を行う。手書きの Go ファイルや toolchain のパスは入力に解決できないので位置なしのまま残る。 dependency `.gomi` の span file も source lookup key として実際に読んだ host path を保持し、module-relative には正規化しない（[decision](decisions/2026-11-28-dependency-gomi-diagnostic-path.md)）。 goroutine panic reporting の observer が capture する raw stack もこの `//line` / SourceMap 前提をそのまま使い、gom が生成する `go {}` / `Task.spawn` root だけを対象にする（[decision](decisions/2026-11-28-goroutine-panic-reporting-policy.md)）。

go tool の実起動は opt-in: `gom build -go` は出力先ディレクトリごとに `go build`、`gom build -vet` は `go vet` を走らせ（両者は独立に併用できる）、出力を上記の fold で `.gom` の位置に戻す（[cli-gotool-invocation](decisions/2026-11-17-cli-gotool-invocation.md)、[build-vet-flag](decisions/2026-11-18-build-vet-flag.md)）。`gom test` の `go test -json` も build-output / panic スタックを同じ経路で畳む。`gom run` は `go build` を temp バイナリへ向けてから直接起動する — 子の終了コードをそのまま返すため `go run` は使わない（[decisions/gom-run](decisions/2026-11-18-gom-run.md)）。実行時 stderr は通常どおり streaming し、panic/fatal error の塊だけを終了時に `RenderStackInPlace` で `.gom` file:line:col へ補正する（[decision](decisions/2026-12-03-runtime-panic-position-display.md)）。module のない run package directory では `gom.local/scratch` を module path とする invocation-scoped な scratch `go.mod` を `O_EXCL` で作り、終了時に消す。toolchain 依存は release build info / source checkout / `GOM_TOOLCHAIN_ROOT` から決め、専用 cache は持たない（[module-external-run-init](decisions/2026-11-27-module-external-run-init.md)）。リンク失敗の診断だけ同じ fold を通る。

`//line` は emit する全行に再置きされる（per-line re-pin — `pad()` が行頭ごとに `curSpan` の sentinel を出し、`}` 系は括りの construct の span を名指す）ため継続行の drift は構造上発生しない。`AddSourceMap` で生成物と対応表を登録した index は `ResolveMatch` で報告行を印刷しうる全生成行を `SourceMap.Candidates` で列挙し、診断を乗せられない行（空行・コメント・ディレクティブ行）を除いた候補が 1 構文ならその span（範囲外なら構文全体 = drift）、複数なら union を ambiguous として返す（[gotool-position-inverse](decisions/2026-11-06-gotool-position-inverse.md)、[sourcemap-repin](decisions/2026-11-17-sourcemap-repin.md)）。残る ambiguous は同一 `.gom` 行を別 span が要求する真の曖昧性のみ。map 未登録の経路は従来の近似のまま。

### 2.3 診断の内部表現

診断はコンパイラ内部のデータ型（`internal/diag`）を正とし、現行の JSON Lines・text はそこからの変換にする。将来 SARIF や editor integration などの出力を追加する場合も同じ内部表現からの変換とする。コンパイラ本体は出力形式を知らない。LSP は wave24 lane C で撤回済みで現行の出力面にはない（[decision](decisions/2026-11-19-lsp-withdrawn.md)）。 `data` は machine-facing の正で、text renderer は key を診断コードごとに解釈して汎用表示しない。人間向けの一覧や表は、診断を作る phase が整形責任を持って `details` / `labels` / `notes` へ置く。text renderer は source snippet と human-facing free text（`message` / `details` / `notes` / fix title / `labels[].message`）内の端末制御文字を renderer-wide に visible replacement へ sanitize し、依存パッケージや入力ソースが terminal state を改変したり診断構造らしき行を作ったりできないようにする。tab は snippet と同じく 4 空白へ展開し、free text の newline は `␊` へ置き換える。JSON payload・`data`・fix edit text・test output は machine-facing/生データの責務なので sanitize しない。

error recovery では同じ型不適合を複数の span で繰り返さない。例えば pipe operand を record seed つきで検査し、その trailing conformance が失敗したときは、失敗済みであることを `pipeCall` へ渡して parameter conformance の再診断だけを省略する。result tail の settle は行い、正しいコードの推論規則を変えずに回復用の E0407 も抑える（[decision](decisions/2026-11-27-record-contextual-inference.md)）。

E0401 の expected type provenance は `checkExprAt` の annotation/field declaration span を正とし、同じ expected type が供給される if/match 腕と、その経路上の block 最終式へだけ明示的に渡す。record literal では、field declaration の型が declaring type の type parameter を含まないときだけ `checkRecordLit` が `fieldInfo.sp` を `checkExprAt` へ渡す。generic record の monomorphic field は対象だが、`v: a` のような type parameter を含む field は対象外。分岐の内部 join で detached にした腕、bare `Go.Any` への境界、lambda 本体・演算子の内部には伝えない — 最終 conformance mismatch にだけ `expected type declared here` label が付き、独立した constraint mismatch や numeric literal の constraint failure を注釈や field declaration へ結び付けない（[decision](decisions/2026-11-27-diagnostic-ux-next-step.md)、[record field decision](decisions/2026-11-28-e0401-provenance-expansion.md)）。

call argument provenance は `types.FuncParam` を拡張せず、callee symbol の declaration syntax から flattened parameter index 用の provenance table を作る。`checkGomApply` が計算する `pi` をそのまま使い、明示 monomorphic annotation を持つ Gom `fn` / constructor だけを対象にする。constructor/record field の判定は alias expansion 前の surface type が declaring type parameter を mention するかで行い、その事実は typed interface を通して imported declaration へも保持する。deferred member replay は現行の対象 callee に Gom `fn` / constructor がないため v1 から外す（[decision](decisions/2026-11-28-e0401-call-argument-provenance.md)）。

application-selectorとnegative literalの括弧noteは、型判断を変えないdiagnostic contextとして実装する。application-selector側はexact surface shapeをapplication checking時にqueueし、inference後にselector argument自身の型とresidual result typeを再判定して、同じspanに残ったover-application mismatchへだけnoteを付ける。record spread展開でsurface/typed argument数が変わることがあるため、unit extraと直前selectorをvalue spanで対応付けてsurface source orderのadjacencyを見る。deferred memberではstanding metaがuse siteに先へ束縛されることがあるため、member resolutionで得た実signatureを別途記録してhint判定に使う。negative literal側はparserが保持するbinary operator spanで`-`の前後空白を区別し、left operand typeが未解決metaの間はconstraint recordへ候補フラグを残し、constraint failure時のfinal typeがfunction typeの場合だけnoteへ昇格する。E0801側はsyntax shapeとtyped body shapeの両方を見て同じnoteを付ける（[decision](decisions/2026-12-16-application-selector-negative-literal-paren-hints.md)）。

E0201 typo 候補は member typo と bare value name typo に実装済みである。`namespace: "member"` では lookup に使った member table がある診断 — 通常の module member に加え、constructor fallback 経路で出る `Go.Map` / `Go.Slice` operation member miss を含む — にだけ、同一 table 内の距離 1 の候補を note と `data.candidates` へ付ける。候補 kind は参照位置で絞り、value では var/func/constructor/builtin（`pkg.Type.Ctor` の qualifier hop では type も）、type では type、constructor pattern では constructor だけを残す。`namespace: "value"` の bare undefined name では `undefinedTerm` が lexical scope chain を innermost から走査し、var/func/constructor/builtin だけを候補にする。shadowing dedup は filter より先に行い、内側の同名 binding が外側を隠す。TestOnly/Hidden/test-only builtin/3 文字未満の入力は除外する。constructor candidate は owner type symbol が参照位置の type namespace で visible なものだけを残し、owner metadata を持たない constructor は後方互換のため絞らない。`fixes` や import 自動追加は付けない（[decision](decisions/2026-11-28-e0201-member-typo-candidates.md)、[bare-name decision](decisions/2026-11-28-e0201-bare-name-typo-candidates.md)、[member kind policy](decisions/2026-11-28-e0201-member-typo-kind-policy.md)、[owner filter decision](decisions/2026-11-28-bare-constructor-shadowing.md)）。 未 import Gom stdlib module では、unresolved module qualifier に限り stdlib short name exact match を import 忘れ、OSA 距離 1 を typo candidate として `data.candidates` と note に出す。index は `gomimport` を正として `build.Options` → `resolve.Config` へ注入し、exact match は typo candidate を兼ねない。候補名が別 package や module でない名前に束縛されている場合は候補から外し、同じ stdlib package の import 済み名なら typo 指摘だけを残して重複 import は案内しない。alias 提案・Go package 探索は入れない。候補が未 import なら先頭候補の default short-name import を挿入する safe fix を付ける。edit 生成は resolver が syntax.File の import 列・comment・layout から行い、gom fmt の path/Go flag/name 順を保てる場合に限る。連続する行コメントの ownership は保ち、block comment 境界や既存の非 canonical import 列では fix を出さない。`gom fix` は `diag.ImportEdit` metadata を使って同一 import を dedup し、同一点 insertion を canonical sort で連結する（[decision](decisions/2026-11-28-e0201-unimported-stdlib-candidates.md)、[safe-fix decision](decisions/2026-11-28-import-addition-safe-fix.md)）。constructor fallback typo は module member miss 後の same-named type fallback と direct type-qualified constructor miss に限り、実際の resolution path が使う owning type constructor table を候補 source へ加える。同名候補では exact resolution と同じく module member table を優先し、module table に存在する名前の constructor candidate は suppress する。qualified form では shadowing 後の tsym/table をそのまま使うため追加の owner filter はしない（[decision](decisions/2026-11-28-e0201-ctor-fallback-candidates.md)）。

診断 coverage の meta-test は、live code の既定置き場を phase 別に固定しつつ、例外を「unit integration」「checker recovery」「compiler-internal」「reserved」へ分類する。unit / recovery 分類は package 内にコード文字列があるだけでは足りず、例外表が positive evidence として指名した test function の本体で、承認済み positive assertion helper への direct argument としてそのコードが使われることを確認する。現行の承認形は `requireCodes(t, diags, "E0502")` 形で、negative assertion・コメント・無関係 literal は evidence にできない（[decision](decisions/2026-11-27-diagnostic-coverage-positive-assertions.md)）。compiler-internal は lower/core invariant のように利用者ソースからの到達を設計しない診断で、coverage 対象外であることを分類自体で明示する。reserved は production emitter がない診断で、emitter が現れたら分類をやり直す。E0204/E0503/E0704 の方向は wave52 lane E で確定し、E0204/E0704 は spec fixture 側、E0503 は retired へ移した。

### 2.4 実装言語

コンパイラは Go で実装する。`go/types`・`go/importer` をそのまま使えるので Go パッケージの読み込みを自前で書かずに済み、`go/ast`・`go/printer` は生成コードの式・型 fragment の rendering に使う。配布も単一バイナリで済む。Go には sum type とパターンマッチがないため、コンパイラ内部の AST は sealed interface＋type switch で表す（Gom が生成するコードと同じ形）。type switch の網羅性は go-sumtype のような静的検査ツールで補う。ツールが実際に漏れを検出することを確かめるため、AST にバリアントを足したときに CI が失敗するテストを置く（Go のバージョンとジェネリック型への対応も確認する）。

### 2.5 Go パッケージの読み込み

`internal/goimport.Loader` は `import go` されたパッケージを、`go list -export` で得た export data と `go/importer.ForCompiler` で読み、`go/types` の情報から Gom の型を自動で作る（[採用済みの読み込み方式](decisions/2026-11-03-import-go-loading-mechanics.md)）。`go/packages` への依存は追加しない。`Config.Dir` は対象モジュールのディレクトリ、`Config.GoBin` は利用する Go コマンドを指定し、標準ライブラリだけでなく `replace` を含むモジュール依存も同じ経路で扱う。

`types.Identical` は named type の object 同一性を比較するので、1 回のコンパイルでは 1 つの `Loader`（`token.FileSet` と importer）を共有し、シンボルや import ごとにローダーを作り直さない。Gom 側の named type はパッケージパスと宣言名を持つ参照で表し、ローダーが同じ参照に対応する `go/types.Named` を保持してメソッド解決に使う。Go の alias は元の型へ正規化し、`error` への alias も単一 error / 末尾 error の戻り値規約を引き継ぐ（[error alias](decisions/2026-11-03-go-error-alias-results.md)）。

process をまたぐ `go list` の繰り返しは exportCache で吸収する（[file cache](decisions/2026-11-18-golist-export-cache.md)）。key は package path・`Config.Dir`・go binary の identity・GOOS/GOARCH/GOFLAGS/GOWORK・最寄り go.mod/go.sum の mtime、hit 時は export file の stat とソース dir の max mtime で検証する。`GOM_GOIMPORT_CACHE_DIR` / `GOM_GOIMPORT_NOCACHE` で制御し、読み書きの失敗は常に素通りする。cold build cache時の依存 compile 自体は toolchain の責務として許容し、source-based loader・追加の並列 `go list`・init/install prewarm では隠さない（[decision](decisions/2026-12-01-goimport-cold-export-data-cost.md)）。 decoded export dataのprocess-wide共有は採用せず、同一module context内ではCLI schedulerのloader poolでdedupし、moduleをまたぐtype identity/freshnessは共有しない（[decision](decisions/2026-12-03-goimport-decode-sharing.md)）。

表現できない型を含むシンボルも理由を付けて名前解決の表に残し、参照されたときだけ E0501 を出す。パッケージとシンボルはローダー内でキャッシュし、export data は Go のビルドキャッシュを利用する。`extern` 宣言があれば導出したバインディングを上書きする。extern signature照合のview compatibilityはloaderが持つnamed func / named collection oracleを使い、method-less defined func typeの`Go.FuncN` expansionと、underlying一致のnamed collection↔raw `Go.Slice`/`Go.Map` pairを認める。loweringは既存の`core.ConvNamed`経路で必要なGo型変換だけをemitする（[decision](decisions/2026-12-16-extern-named-collection-views.md)）。依存する Gom パッケージについては、実装ではなく `.gomi` だけを読み込む（`internal/gomimport` — 自前の型名は import path 修飾の `types.Con` に付け替え、コンストラクタのフィールド名や宣言 arity も公開する）。

**Go interface と struct field の境界（P3-2a）**

`check.InterfaceSource` は共有 `go/types` セッションの assignability を式の期待型境界で照会し、型付き `Ascribe.Iface` に記録する。型の単一化には代入関係を混ぜず、lower は数値の具体型を `ConvNum` で確定してから、この印に従って `core.ConvIface` を作る。未解決の field 型（別名経由を含む）は field 解決後まで代入判定を遅延する。`check.FieldSource` は exported field の型と raw Go 型を返し、型付き `MemberExpr.GoFieldType` が差を運ぶ。lower は field selector を即座に一時変数へ束縛し、副作用のある後続式より前の読み取りと nil panic を保持してから数値変換する。codegen は既存の `FieldGet` と `Conv` を出力するだけである。

type-test implementability のように「不明」と「反証」を区別する位置では `check.InterfaceAssignabilitySource` を使う。instantiated named Go type は loader が generic named typeの `go/types.Named.Origin()` を保持し、type argumentがすべて boundary typeへ写像できたとき `types.Instantiate` で reconstruct する。写像できない type argumentや invalid instantiationは false ではなく undecidedで、type-testは possibleに残す（[decision](decisions/2026-12-01-instantiated-go-methodset-oracle.md)）。generic named type自体の公開 admission は変えない。

`Go.Any`（Go の `any`）の境界も同じ物質化の形を取る: `conformExpr` は `Go.Any` want への適合を `Ascribe{Conv: true}` で包み、lower は `ConvBoxAny`（`any(x)`、数値は `convBoxSrc` で Gom 表現へ先に物質化）を emit する。ボックスが Core の型として残るので、`-> Go.Any` の宣言結果や `.gomi` の `let x : Go.Any` は `d.Body.Tail.Type()` 経由で宣言型をそのまま拾う（`var X any`）。型引数位置では受理ではなくインスタンス化の選択になる — check の `unify`（値スロット判定）と `unifySub`（構造判定）を分け、`Option Go.Any` 型のもとでは ctor の未解決 meta を `Go.Any` に bind して `Option[any]` の合成を組み立て、concrete な `Option Int` は Go ジェネリックの型不変性どおりに拒否する（[decision](decisions/2026-11-06-go-any-conformance-materialize.md)）。

method-less な Go defined func typeの境界でも、raw `Go.FuncN` から nominal handle への適合は型付きASTへ残す。`conformExpr` は non-conversion `Ascribe` でexpected typeを運び、lowerはそのペアを `core.ConvNamed`（`pkg.F(x)`）へ落とす。Go call引数のようにascriptionを通らない経路では `goConvKindOf` が同じdirectionを `ConvNamed` と判定する。逆方向（named handleからraw `Go.FuncN`）もexplicitなexpected typeでは `(func(...))(x)` をemitしてCoreの静的型を合わせるが、Go call境界ではassignabilityで足りるためnodeを増やさない。container型そのものの比較はinvariantなので、この変換は値位置だけに閉じる（[decision](decisions/2026-12-16-defined-func-implicit-conversion.md)）。

Named Go collection type（`type S []T` / `type M map[K]V`）にも同じ形を限定して広げる。goimport loaderはhandleのunderlyingからraw `Go.Slice`/`Go.Map` spellingを返し、checkerはraw↔named pairを値位置だけでunifyする。non-conversion `Ascribe`はlowerで `core.ConvNamed` になり、raw→namedは `pkg.S(x)` / `pkg.M(x)`、explicit contractのnamed→rawは `[]T(x)` / `map[K]V(x)` をemitする。Go call引数では `goConvKindOf` がraw→namedを同じくconversion、named→rawをassignability pass-throughと判定する。collection要素・key・valueはinvariantで、interface expected typeへの連鎖はない。raw↔named展開のstructural比較で内側型が失敗するとき、checkerは元のcollection pairをtransient diagnostic contextへ積み、E0401の`data.expected_collection` / `data.actual_collection`とnoteへ残す。main messageと既存`data.expected` / `data.actual`は失敗した内側pairのままにする。func型とは違いmethod-bearing collectionも対象とする — `sort.Float64Slice` / `net/http.Header` が主要な利用例であり、method-bearingを外すとempty collectionのdirect inferenceが成立しないためである（[decision](decisions/2026-12-16-named-collection-implicit-conversion.md)）。

`List T`からnamed Go slice typeへのchain conversionは、このraw↔named pairの手前にspec 8.5のboundary copyを1段足す。checkerは`List`とnamed sliceの要素が合うとき、raw `Go.Slice T`を型に持つ`Conv+Slice`のinner `Ascribe`と、named typeを型に持つplain outer `Ascribe`のnested nodeを作る。lowerはinnerを`core.ConvSliceToGo`、outerを`core.ConvNamed`へ落とすため、生成Goは`pkg.S(xs.ToSlice())`となる。chainは一方向で、checkerは要素mismatchを先にunifyして報告せず、concrete mismatchは外側のcollection pairのE0401へ落とす。W0501のcopied-List lintもnested `Ascribe`を剥がし、named slice parameterをunderlyingのslice parameterとして扱う（[decision](decisions/2026-12-16-list-named-collection-chain-conversion.md)）。

検証と範囲は [HTTP boundary](sketch/2026-11-03-go-http-boundary-verification.md)、決定は [Go interface assignment and fields](decisions/2026-11-03-go-interface-assignment-and-fields.md)。

### 2.6 Builtin type identity

`types.Con{Qual: "", Name: "Result"}` cannot tell the builtin `Result` from a package-local `type Result`. When any file of the unit declares a `type` under a builtin name, the unqualified name denotes only the local declaration unit-wide ([decisions/builtin-type-identity](decisions/2026-11-02-builtin-type-identity.md) — V-6 以降はパッケージ単位). Every "is this `Con` the builtin X?" question consults the phase's own declaration index before the name:

- `check`: `typeInfo.sym` on `tyCons` (non-nil for local declarations) → `shadowedBuiltin` / `isBuiltinCon`
- `lower`: `typeD` → `declaredT` / `builtinName` / `isResultCon` / `isOptionCon`; `variantsOf` and the equality plans (`eqKindOf`) also try local declarations first
- `core.Validate`: `localT` collected from the unit's `TypeDecl` names → `conIs` / `resultType`
- `codegen`: `g.localT`; Core carries the semantic decisions, so the guards only pick the generated representation
- `eval`: `interp.localT` → `VVariant.IsResult` / `resultTag` / `errIsGoError` / `intOperandWidth` (the evaluator and generated code share the same reading)

Constructs that specifically need a shadowed builtin — `try`/`|?>`, builtin constructors, list literals, `for`/`select`, foreign signatures mentioning the name, and so on — report E0415 in check, and the validator rejects the same reading on hand-built IR.

---

## 3. ディレクトリ構成

```
gom/
├── go.mod
├── AGENTS.md / CLAUDE.md
├── TODO.md
├── cmd/
│   └── gom/          CLI（build, check, test, run, dump, fmt, fix, info, explain, schema）
├── internal/
│   ├── syntax/       字句解析・構文解析・表層 AST（コメントと空行を trivia として保持）
│   ├── format/       gom fmt（プリティプリンタ）
│   ├── resolve/      名前解決、.gomi と Go パッケージの読み込み
│   ├── gomimport/    依存 Gom パッケージの .gomi 読み込み（`import "path"` の公開面を作る）
│   ├── goimport/     go/importer・go/types から Gom の型を作る、extern による上書き
│   ├── types/        型の表現、単一化、HM 推論、ラベル付き引数
│   ├── check/        型検査（型付き AST を作る）
│   ├── pattern/      網羅性・冗長性の判定と反例の生成（match、let、関数引数で共用）
│   ├── iface/        .gomi の検査とハッシュ、gom info の下書き生成（directive の付着 scan、abstract/private 引き継ぎ、durable private type name claim、再生成時の新規 lowercase value private default、prior typed surface に基づく same-package transparent alias spelling carry、最終 draft の canonical formatting を含む）
│   ├── core/         Core IR の定義
│   ├── staticalias/  パッケージ初期化の静的 alias 分類（lower と eval で共用。2.1 節）
│   ├── lower/        脱糖、決定木へのコンパイル、arity 解析、テストの分離
│   ├── codegen/      Core IR → 生成 Go ソース（宛先渡し、sum type、_test.go の出力。文構造は直接 emission、式・型は go/ast fragment）
│   ├── diag/         診断の型、JSON / text 出力、エラーコード表、JSON Schema
│   ├── build/        パッケージグラフ、インクリメンタルビルド、キャッシュ、go build / go vet / go test の呼び出し
│   ├── eval/         意味論オラクルの tree-walking 評価器（生成コードとの比較検証用。7 節。v1では `gom eval` / REPL として公開しない — [decision](decisions/2026-12-04-eval-repl-not-public-v1.md)）
│   ├── gomtest/      testdata 配下のファイルベーステストのハーネス（spec・golden・dump 等）
│   ├── gomgen/       grammar.ebnf からのランダム .gom 生成器（fuzz シード・プロパティテスト用）
│   ├── fuzzutil/     Go fuzz ターゲットの共通部品（シード・watchdog・knownBugs）
│   ├── testbin/      テスト用の native binary 構築（GOM_TEST_BIN_CACHE、7 節）
│   ├── treedump/     `gom dump` の各フェーズ IR 表示
│   ├── stdlib/       埋め込み .gomi から組み込みモジュール表・シグネチャ・arity を作る配線（gomstd.Apply）＋手書きの builtin 表（`Chan`/`Task` — [decision](decisions/2026-11-04-builtin-chan-task-rt.md)）
│   └── tool/         リポジトリのツール（同期ジェネレータなど。コンパイラのフェーズではない）
├── rt/               生成コードが import する補助（Tuple、Task、panic reporting、アサーションなど）。stdlib の表現を参照しない葉
├── bench/            生成コードと handwritten Go の小さい比較ペアを置くローカル実行専用 benchmark。`scripts/bench-generated.sh` が artifact を再生成して測り、`scripts/bench-ratio.py` が gom/handwritten ratio を出す。CI 実行や閾値 failure は持たない（[decision](decisions/2026-11-29-generated-code-bench-pairs.md)）
├── stdlib/           Gom で書いた標準ライブラリ（list, option, result, cmp, str）。各パッケージに .gomi。
│                     types.go が手書きの Go 表現、.go / __internal_test.go は `gom build` / `gom test` の生成物でコミットする
│                     bench_test.go は生成物を直接測る手書きのベンチ（P5-3、[decision](decisions/2026-11-05-generated-code-benchmark-harness.md)）
├── editor/           エディタ同梱物（emacs モード、tree-sitter CLI を使った HTML 出力）
├── tree-sitter-gom/  tree-sitter 文法と共有 highlight query（シンタックスハイライト用）
├── examples/         実行可能なユースケース（gist-cli — 7 節）。`module-layout` は copy templateではなく publishable library / consumer / generated artifact配置の参照例（[decision](decisions/2026-12-02-v010-project-template-and-module-layout.md)）
├── tutorial/         実行可能 tutorial 章（7 節）。`internal/tool/tutorialsite` が README の step table と fixture から static HTML を生成し、生成先 `tutorial/_site/` は commit しない。公開 Pages は main 由来の latest-only / unversioned documentation入口とする（[decision](decisions/2026-12-02-public-docs-latest-only.md)）
├── experiments/      設計検証のスクラッチ置き場
├── skills/           エージェント向けスキル（gom-agent-guide など）。guide は規範・落とし穴を持ち、ツールで得られる inventory は `gom list` / `gom info` へ問い合わせる形を正とする（[decision](decisions/2026-11-27-agent-skill-tool-inventory.md)）
├── scripts/          開発用スクリプト（check-sumtype / check-staticcheck など）
├── testdata/
│   ├── spec/         仕様の規則ごとの .gom と、期待する診断 JSON。パッケージ単位の規則は <name>/ ディレクトリ case（内部の .gom 群を 1 ユニットとしてコンパイル、bare な side file（expected.json / golden.go / case.json のいずれか）が目印 — [decision](decisions/2026-11-05-gomtest-multifile-cases.md)。スイート root 直下の裸 side file は load error — [decision](decisions/2026-11-06-spec-suite-root-bare-side-files.md)）
│   ├── golden/       生成される Go コードのゴールデンファイル。ディレクトリ case は生成ファイルごとに 1 ゴールデン（<name>/<member>.golden.go、[decision](decisions/2026-11-06-gomtest-golden-dir-cases.md)）
│   ├── dump/         `gom dump` のフェーズ IR 表示のゴールデン
│   ├── fmt/          フォーマッタの入力と期待する出力
│   ├── gocall/       Go から Gom 生成 API を呼ぶ end-to-end フィクスチャ（scratch Go module）
│   ├── goiface/      goimport・境界テストの Go 側フィクスチャパッケージ
│   ├── multifile/    複数 .gom パッケージ＋.gomi import の end-to-end フィクスチャ
│   ├── realworld/    実用規模の package main プログラム群（check → build → go build → run）
│   ├── sumtype/      go-check-sumtype のカナリア（nonexhaustive は失敗し続けることが正）
│   └── voidhost/     0 戻り値 Go 呼び出しのホスト側フィクスチャ
└── docs/
    ├── spec.md
    ├── design.md
    ├── open-questions.md
    ├── implementation-gaps.md
    ├── error-codes.md
    ├── grammar.ebnf
    ├── decisions/
    ├── problems/
    └── sketch/
```

- 依存の向きはパイプラインと同じく一方向: `syntax` → `resolve` → `check` → `pattern` → `lower` → `codegen`
- `diag` と `types` はどのフェーズからも使う共通部品。`build` がすべてを束ね、`cmd/gom` は `build` と `format` を呼ぶだけの薄い層にする
- `rt` は生成コードから import されるので `internal/` の外に置く。名前は Go 標準の `runtime` との衝突を避けたもの。境界ヘルパ（`result.FromGo`/`result.FromErr`/`result.AssertOk`/`option.FromGo`）は対象の stdlib パッケージ側に置き、`rt` は stdlib を参照しない葉にする — 生成された stdlib コード自身も `rt` を import できる
- `stdlib` はコンパイラ自身でビルドするので、最初の大きな実用テストになる。パッケージ間の依存は DAG に固定する（`result` のみ葉、`option` は `result` に、`list` は `option` と `result` に、`cmp` は `list` に依存。`str` は byte 面を `@extern` の薄い Go 実装で供給し、compiler-owned builtin member にはしない — [decision](decisions/2026-11-26-string-byte-surface.md)）。`List.map` などの組み込みモジュール参照は `internal/stdlib` が `.gomi` を一度だけコンパイルして得た member 表で解決し、`.gomi` の公開名は `build.Options.Exports` → `core.Decl.Exported` でエクスポート名になる（[decisions/stdlib-packaging](decisions/2026-11-03-stdlib-packaging.md)）。層変換・forwarding member の `Result.to_option` / `Result.sequence` / `Option.to_list` は `.gomi` には置けず（下層 .gom が上層を import できないため）、`internal/stdlib` が `.gomi` 由来の表を読み込んだあと `conversionModules` で手組みメンバーとして追記する — メンバーは下層モジュールの面に、forward 先は上層パッケージの手書き Go（`option.ResultToOption` / `list.ResultSequence` / `list.OptionToList`）という `builtinMember.pkg` 上書きで、`Array.to_list` → `list.ArrayFreeze` と同じパターン（[decisions/stdlib-conv-placement](decisions/2026-11-18-stdlib-conv-placement.md)）

---

## 4. Go へのコード生成

中心となる難所は 4 つ: sum types の表現、`match` の展開、式を Go の文へ落とすこと、カリー化された関数呼び出し。

### 4.1 sum types → sealed interface＋バリアント struct

```go
// type Shape = | Circle (radius: Float) | Rect (w: Float) (h: Float) | Empty
type Shape interface{ isShape() }

type Shape_Circle struct{ Radius float64 }
type Shape_Rect struct{ W, H float64 }
type Shape_Empty struct{}

func (Shape_Circle) isShape() {}
func (Shape_Rect) isShape()   {}
func (Shape_Empty) isShape()  {}
```

非公開メソッド `isShape()` によりパッケージ外から新しいバリアントを足せない（sealed）。ただし Go 側では `var s Shape` が `nil` になり得るので、type switch の `default` は `panic("unreachable")` ではなく、型名を含む契約違反のメッセージで panic する（`rt.InvalidVariant("shapes.Shape", s)`）。`rt.InvalidVariant` の error は型名と値だけを保持し、表示時に文字列を format する — cold path の即時 format が generated match の inline budget を消費するのを避けるためである（[decision](decisions/2026-11-30-invalid-variant-lazy-error.md)）。引数なしバリアントはゼロサイズ struct なので割り当ては発生しない。バリアントはポインタ型ではなく値 struct にし、Go 側から typed nil が渡されても `default` で `rt.InvalidVariant` に落ちるようにする。

ジェネリックな ADT では、マーカーメソッドのシグネチャに型パラメータを含める。シグネチャに出ない型パラメータは phantom になり、呼び出し側の型推論が束縛できない——`Option[int64]` の値が `Option[int]` の引数を構造的に満たしてコンパイルが通り、実行時に `default` へ素通りする静かな誤推論が起きる（P0-1・P0-3 で確認。全 generic sealed ADT に効く罠）。

```go
// type Option a = | Some a | None
type Option[A any] interface{ isOption() A }

type Option_Some[A any] struct{ V0 A }
type Option_None[A any] struct{}

func (o Option_Some[A]) isOption() A { return o.V0 }
func (Option_None[A]) isOption() A   { var z A; return z }
```

組み込みの `List a` と `Result a e` はこの sealed interface ではなく別の表現にする: `List a` は `type List[A] []A`（スライス）、`Result a e` は `struct { state ResultTag; Value T; Error E }`（非公開の 3 状態タグ付き。4.6 節）。`Result` は保持するデータではなく失敗しうる呼び出し規約なので、構築・判定・分解が安い専用表現にする（[decisions/value-representation](decisions/2026-11-01-value-representation.md)）。

tuple は `rt.TupleN[A, ...]`（`V0..Vn` フィールド）だが、`rt` は `Tuple8` までしか持たないため 8 要素超は同じ `V0..Vn` を持つ匿名 struct（`struct{ V0 A; ... }`）に降りる — 8 個の上限は Go 多値戻り値のルールであり、ソース上の tuple arity は縛らない（[decision](decisions/2026-11-24-wide-tuple-anon-struct.md)）。

record は plain struct（`type X struct{ F T; ... }`）だが、フィールドが 1 つだけの record は Go の defined type `type X F` にする — Gom 側の newtype の綴りとしての意味を持たせる（[decision](decisions/2026-11-21-record-single-field-defined-type.md)）。表現の選択は codegen 側ではなく lower の `singleField` が `check.DefinedField`（ローカル宣言）と `TypeOracle.DefinedField`（インポート宣言）に集約して決め、core には結果だけが残る: フィールド読み取り `r.f` は `core.FieldGet{Unwrap: true}` で `F(r)`、リテラル `{f = v}` と `{r with f = v}` は `core.Conv{ConvNamed}` で `X(v)`、record ごとの `gomEq`/`gomShow` の被演算子射影は `EqField`/`ShowField.Unwrap` で `F(v)`。唯一のフィールドが裸の型パラメータのとき（`type Box a = { item: a }`）は Go が `type Box[A any] A` を拒否するため struct にフォールバックし、宣言・利用・インポートのどの面でも同じ判定が効く。

### 4.2 match → 決定木 → type switch

パターン行列を Maranget の決定木コンパイル（"Compiling pattern matching to good decision trees", 2008）で展開し、各分岐ノードを Go の `switch x := v.(type)` か値 `switch` にする。網羅性は検査済みなので、`default` には Go から来た不正値のための panic だけを置く。

```go
func area(s Shape) float64 {
	switch s := s.(type) {
	case Shape_Circle:
		return 3.14159 * s.Radius * s.Radius
	case Shape_Rect:
		return s.W * s.H
	case Shape_Empty:
		return 0.0
	default:
		panic(rt.InvalidVariant("shapes.Shape", s))
	}
}
```

codegen は type switch の guard 変数を narrowed subject の写しとして再代入せず、case 内の参照へそのまま使う。payload projection も、narrowed subject からの直接読み出しで単一参照のものは use site へ inline する。どちらも副作用のない読み出しの emission-time copy elision であり、Core IR の評価順や型付けは変えない。複数参照される payload は一時変数へ読み、参照を複製しない。

網羅性と冗長性の判定は Maranget の usefulness アルゴリズム（"Warnings for pattern matching", JFP 2007）で行う。

1. 型検査後の型付き AST に対して実行する（コンストラクタ集合は型から決まる）
2. パターン行列 P とベクタ q に対し `U(P, q)`（q が P に対して有用か）を再帰的に計算する
3. 網羅性: `U(P, _)` が真なら非網羅。同じ再帰で反例パターンを構築する
4. 冗長性: 各腕 i について `U(P[0..i), p_i)` が偽ならその腕は到達不能
5. Int / String などシグネチャが無限の型は完全なシグネチャではないと扱い、デフォルト行列へ進む
6. ガード付きの行は、網羅性でも冗長性でも、後続の行を覆う行列からは除いて判定する（ガードが常に真とは限らないため）
7. ファイル walker は match の腕本体へ入るとき、同じ安定な source-defined 変数（`@extern let` / Go 変数を除く）に対する root constructor の残余 domain を lexical scope として保持する。nested match の E0301 では root column の constructor signature だけをその domain へ絞り、payload 以降の再帰 column と E0302 は通常の signature のままにする（[decision](decisions/2026-11-27-match-nested-narrowing.md)）

最悪計算量は指数だが、実用的なコードでは問題にならないことが OCaml / Rust で実証済み。反例の列挙は先頭 5 件で打ち切る。

### 4.3 式指向 → 文: 宛先渡し（destination passing）

Go の `if` / `switch` は値を返さないため、IR の各式を「結果をどこへ置くか」という宛先付きで生成する。宛先は `Return`（関数末尾）、`Assign(tmp)`（一時変数へ代入）、`Discard`（Unit を捨てる）の 3 種類。値位置に `match` が来たら `var tmp T` を宣言し、各分岐を `Assign(tmp)` で生成する。即時実行クロージャ（IIFE）は使わない。読みにくく、エスケープ解析も悪化するため。

```go
// let label = if n > 0 { "pos" } else { "neg" }
var label string
if n > 0 {
	label = "pos"
} else {
	label = "neg"
}
```

### 4.4 カリー化 → 引数の数（arity）に基づく呼び出し

トップレベル関数は、宣言どおりの数の引数を取る Go の多引数関数として出力する。

| 呼び出しの形 | 生成する Go |
| --- | --- |
| 既知の関数に引数がちょうど揃う | 直接呼び出し `transfer(alice, bob, m)` |
| 引数が足りない（部分適用） | 残りを 1 引数ずつ受け取る入れ子クロージャ `func(p) ... { return transfer(alice, bob, p, ...) }` |
| 引数が多い（結果が関数） | 直接呼び出しの結果に残りを 1 引数ずつ適用 |
| 未知の関数値への適用 | 1 引数ずつの適用 `f(x)(y)` — 関数値自体がカリー化形なので |

関数値の表現はカリー化形（[decisions/function-value-representation](decisions/2026-11-02-function-value-representation.md) — P0-2 の flat 形を部分的に Supersede）: Gom の `T1 -> ... -> Tn -> R` の値は Go の `func(T1) func(T2) ... R` とし、矢印 1 本につき Go の関数を 1 つ生成する。`types.Equal` は矢印チェーンを平坦化して同一視するため、`Int -> Int -> Int` と `Int -> (Int -> Int)` は同じ型——表現を平坦化済みチェーンの純粋関数にすると、どの綴りでも同じ Go 型になり、境界に変換は要らない（P0-2 の flat 形は宣言 arity で表現を選んだため、check を通った `stage make` が型検査の通らない Go を生成していた）。宣言は従来どおり宣言 arity の Go 関数を出力する。値として参照できるのは宣言 arity 1 のときだけで、2 以上は `func(p0) func(p1) ... { f_(p0, p1, ...) }` のアダプタを生成する——アダプタの最後の矢印が宣言チャンク全体を起動するので、本体の副作用が最初のチャンク適用時に走る順序は変わらない。`.gomi` には引数リストの形でシグネチャを書くので、他パッケージの関数についても arity が分かる。

例外として、宣言 FuncDecl のパラメータで型が >=2 本の矢印チェーンを持つものは flat 表現 `func(T1', ..., Tk') R'` をパラメータ型として emit する（[decisions/flat-fn-params](decisions/2026-11-18-flat-fn-params.md) — `Fold` の要素ごとクロージャ確保を消すため）。飽和呼出は `CallFunc{FlatArity: k}`、canonical 値からの適合は `Uncurry`、値位置での canonical 復元は `curryEta` で、いずれも Core IR で確定させる。flat パラメータへの部分適用は残り引数まで呼出全体を遅延する（作用の発火タイミングが residual 適用時に移る差は decision に記録）。

### 4.5 その他の変換

- Go 関数の呼び出し → タプルを作らず `pkg.F(a, b)` に直接変換する。数値型の変換、`any` へのボックス化、`(T, error)` から `Result` への変換もここで挿入する
- `_` プレースホルダ → `_` 以外の引数を一時変数に評価してから、それを捕捉するクロージャを作る
- ラベル付き引数 → ラベルは消去し、Go 関数の引数は宣言順。呼び出し側の評価順を保つため、並べ替えは一時変数で行う
- パイプ・関数合成 → 脱糖の段階で普通の関数適用に戻す。`>>` で作った関数を値として渡す場合だけクロージャになる
- `try e` → `r := e` として `r.Tag()` で分岐する。`result.ResultTag_Err` なら `return result.Err[...](r.Error)` で最も内側の関数から脱出、`result.ResultTag_Ok` なら `r.Value` に進む。分岐は invalid（タグ 0）を含む完全なものにし、`default` は `rt.InvalidVariant` で panic する
- 自己末尾再帰 → 引数を再代入する `for` ループ。相互再帰は保証しない。型パラメータの恒等インスタンシエーション（`TypeArgs` が宣言の `TypeParams` と位置ごとに同一）だけが変換対象 — `f y x`（`f[B,A]`）のような入れ替え呼び出しは `x, y = y, x` が型不整合になるため `CallDirect` のまま残し、Go の通常再帰として出力する。A parameter a nested `Closure` or `Spawn` can capture is copied to a fresh per-iteration binding at the top of the loop body and every use is rebound to it (internal/lower/tail.go `snapshotCapturedParams`) — without the copy a capture would read the value of the *last* iteration rather than the call that created it (docs/problems/2026-11-02-tailloop-param-capture.md)
- cons 再帰の特殊化 → `match` 蓄積形（`map`/`filter`/`append` 様）の `[h, .., f args]` を、自己末尾呼び出しと同じ `for` ループに載せる（internal/lower/consrec.go、docs/decisions/2026-11-18-cons-recursion-specialization.md）。検出形状は保守的に絞る — 葉本体の tail が `ListNew` で `..rest` が `Var`、その `Var` がその葉の最後の `let` で宣言 arity・恒等インスタンシエーション・非 adapter の自己 `CallDirect` に束縛され、かつ葉の中でその `Var` の使用が `..rest` の 1 箇所だけ、そしてすべての head atom が読み出し時点に依存しない（atom のまま残る head は再帰版では unwind 時に読まれる — Go package 変数のように再代入され得る読み出しを含むものは変換しない）。条件を満たしたらその `let` を落として tail を `TailCall{Prepend: 頭要素}` に書き換え、`Func.ConsLoop` を立てる。codegen は `ConsLoop` の関数で結果用 buffer（`var consN List`）を `for` の前に宣言し、すべての tail を `consN = append(consN, tail…)` に向け、`Prepend` 付き `TailCall` は再代入の前に `consN = append(consN, h…)` を出す — 素の `TailCall`（`[] -> f ys` 形）と混在しても同じループで動く。等価性: `h` の評価は呼び出しより先（ANF の let 列が順序を固定）なので、頭要素の append → 引数再代入 → continue は再帰版の「頭を作ってから末尾を呼ぶ」と同じ構築順で、基底葉の append が反復を閉じる。検出を取りこぼした形は診断も出さず従来どおりの再帰コンパイルに留まる（仕様の挙動は不変、性能だけが変わる）。`@tailrec` から見ると変換済みの cons 呼び出しは `TailCall` として数えられる — ループにコンパイルされる以上スタックは増えないので R1/R2 の保証と矛盾しない
- `@tailrec` → 変換とは別に、ファイル全体を lower し終えて `markTailCalls` が走ったあとで検査するパス（internal/lower/tailrec.go）。残った自己 `CallDirect` があれば E0902、`FuncRef` で値として参照されていれば E0903、ユニット（全ファイルの `Decls`）上の直接参照グラフの強連結成分に自分以外がいれば E0904、変換可能な自己末尾呼び出しがなければ E0905。R1–R3 はファイルごとの `lower.File` 内の検査、R4 は `CheckTailRecMutual` がユニット単位で行う（`CheckInitCycles` と同じ分担）。宣言 arity が 2 以上の関数を値として使う場合（`let g = f`）は `FuncRef` ではなく adapter の `Closure` 列が出るが、その末端の `CallDirect` は `Adapter` フラグを持つので同じく E0903 を報告する — adapter の呼び出しは「値の発火呼び出し」であって R1/R2 の呼び出し箇所ではなく、`go` の中でも R3 の免除はない（値はゴルーチンを離れられる）。`Spawn` の中の自己呼び出しは R2/R4 の対象外（新しいスタックで走るため）で、変換もできないので R1 の証拠にもならない。`markTailCalls` の出力を読むので、ANF が `let` に落とした呼び出しは自動的に末尾位置から外れ、検査が codegen とずれない。R4 のグラフは `FuncDecl` だけでなく `VarDecl` も頂点にする — パッケージレベルの `let` は関数値を保持できるので、`let g = f` や束縛パターン越しの参照巡回（`f` → `g` → `f`）は普通の相互再帰と同じくスタックを増やす。辺は `CallDirect`・`FuncRef` に加えて `VarDecl` を指す `Var` で、`CallFunc` の被呼 `Var` もここに含まれる。`VarDecl` 側の辺だけは初期化時呼び出しと値の振る舞いを区別する — 本体トップレベルの `CallDirect`（`let r = f 0` は init 時に一度走るだけで、保持された値が `f` を呼び戻すわけではない）は辺にせず、内側の `Closure` の中の呼び出しだけを数える。`FuncRef` と `Var` の辺は位置を問わず数える — 値として渡された関数は活性化内で適用され得る、という既存の保守的近似と同じ根拠
- ラムダ → Go の関数リテラル。捕捉変数はすべて不変なのでコピー意味論の問題は起きない（the TailLoop loop registers are the exception — they are rebound every iteration, which is why the snapshot above exists）
- トップレベルの多相関数 → 型パラメータ `[A any]`。一般化した `let` の非関数値（`let e = []`）は niladic のジェネリック関数 `func e[A any]() list.List[A]` として出力し、参照側は `e[T]()` の呼び出しにする。使用箇所の型引数は checker が型付き AST の `TypeArgs` に記録し、Core IR の `CallDirect`/`FuncRef` へそのまま移す（ctor ノードは `Typ` の `Con.Args` から派生 — [decisions/ctor-typeargs-removed](decisions/2026-11-19-ctor-typeargs-removed.md)）（[decisions/let-polymorphism-emission](decisions/2026-11-02-let-polymorphism-emission.md)）。再帰呼び出しの型引数が呼び出し元の型変数を構成子の下に置く（`wdepth inner` が `W (List a)`）と生成 Go は Go コンパイラの instantiation cycle で失敗するので、check は型パラメータ流グラフで成長辺の循環を検出して E0416 で拒否する（internal/check/instant.go、[decisions/generic-instantiation-cycles](decisions/2026-11-03-generic-instantiation-cycles.md)）。`.gomi` の `let` シグネチャが型変数を含む場合、member table は同じ thunk 形を運ぶ — シンボルの `Thunk` フラグと `() -> T`（`TypeParams` 付き）のシグネチャで、check の `valOf` と lower の `funcRefOrFlatten` の oracle はローカルの `thunks` マップとそのフラグの両方を見る（[decisions/gomi-poly-let](decisions/2026-11-18-gomi-poly-let.md)）
- 一般化されなかったトップレベル `let` は型パラメータのスコープを持たない。すべての宣言の推論・最終化後に束縛型を検査し、他の宣言の型変数が残れば E0412 で拒否する。宣言訪問時点だけの検査では、後続の使用による型変数の漏れを見逃す（[decisions/top-level-let-type-variable-scope](decisions/2026-11-03-top-level-let-type-variable-scope.md)）。
- 生成コードには `//line foo.gom:12` ディレクティブを埋め込み、panic のスタックトレースとデバッガを元ソースへ対応させる。file operand は generated `.go` file の directory から source への relative path で、通常の colocated output では basename、`-o` 出力では output directory からの `..` を含みうる path になる。compiler diagnostic の入力 path spelling とは分離しつつ、同じ source/output locationでは invocation cwd に依存しない（[decision](decisions/2026-12-16-output-relative-line-path.md)）

### 4.6 `|?>`

`|?>` は spec 9.2 のとおり Result 値を返す式であり、失敗してもパイプ外の後続処理を中断しない。lower は連続するパイプチェーンを即時適用する Unit 引数の局所クロージャとして確定し、各ステップを `err` の確認と**その局所境界からの**早期リターンに展開する。連続チェーンでは成功 payload をそのまま次の段へ渡し、Go の既知の単項ステップと直接呼び出しは `EscapeCall` に融合して中間の `Result` 値を作らない。任意の Gom 関数・関数値が返す Result は実際の呼び出しの結果として検査する。明示的 `try` を含むチェーンは、ラムダに遮蔽されていない `try`（unguarded try）を持つステップを境界として分割する: `try` を含むステップの適用は利用者の関数側の列で評価して `try` の脱出先を保存し、その前後の `try` を含まない連続区間はそれぞれ局所境界のセグメントとして融合し、区間境界は Ok/Err の決定木で payload を渡す。unguarded ステップが Go `(T,error)` 呼び出しのときは、引数（`try` を含みうる）の評価を利用者側の列に残したまま呼び出し本体を次セグメントの `EscapeCall` として融合し、中間 `Result` を作らない（P2-4c）。ラムダ内の `try` はラムダ自身が脱出境界なので融合を妨げず、ラムダしか書かれていないチェーンは全体が一つのセグメントになる。決定と検証は [result-pipe-local-boundary](decisions/2026-11-03-result-pipe-local-boundary.md) と [pipe-try-segmented-fusion](decisions/2026-11-03-pipe-try-segmented-fusion.md)。`Result` は言語上は stdlib の sum type だが、Go 側の `Result`/`ResultTag`/コンストラクタはコンパイラが生成する標準ライブラリの `result` パッケージに置く（`List` など他の組み込み型の Go 側表現も stdlib 側の特別扱いとして生成する）。表現は `struct { state ResultTag; Value T; Error E }`（`state` は非公開、0=invalid・1=Ok・2=Err）で、コンストラクタは `result.Ok[T,E](v)` / `result.Err[T,E](e)`、判定は `r.Tag()`（[decisions/value-representation](decisions/2026-11-01-value-representation.md)）。ステップが返す `Result` の検査は必ず invalid を含む完全な分岐にする——bare な comma-ok 型アサーション（`r.(Result_Err[...])` 型）は invalid 値を Ok 側のパスに流すので使わない（P0-4 で確認）。

```go
// load_config の局所パイプクロージャ内の生成コード（抜粋）
b, err := os.ReadFile(path)
if err != nil {
	return result.Err[Config, error](rt.StepErr("os.ReadFile", err))
}
r := parseToml(b)
switch r.Tag() {
case result.ResultTag_Ok:
	// r.Value を使って続行
case result.ResultTag_Err:
	return result.Err[Config, error](rt.StepErr("parse_toml", r.Error))
default:
	panic(rt.InvalidVariant("result.Result", r))
}
```

`rt.StepErr` は `*rt.StepError{Step, Err}` を返す — `Error()` は
`<step>: <message>`（旧来の `fmt.Errorf("<step>: %w", err)` と同じ
文言）、`Unwrap()` が `Err` を返し、`Step` が構造化されたステップ
名として `errors.As` で読み出せる（[decision](decisions/2026-11-05-result-pipe-wrap-frame.md)、spec 9.2）。

### 4.7 並行処理

`go { e }` は `go func() { ... }()`、`Chan a` / `RecvChan a` / `SendChan a` は `chan A` / `<-chan A` / `chan<- A`、`Chan.recv` は `v, ok := <-ch` と `Option` の構築になる。`select` 式は宛先渡しで Go の `select` 文に変換する。各腕は Go の `case` に 1 対 1 で対応する。受信腕は `case v, ok := <-ch:` から `Option` を作り、腕の本体（中の `match` を含む）を通常どおり生成する。チャネル式と送信値は Core IR の時点で順序付きの束縛になっており、Go の評価規則と回数が一致する。

### 4.7.0 `@extern` backing witness

`@extern fn` / non-embed `@extern let` は実装を生成しないが、codegen は declaration ごとに backing を宣言型へ代入する未使用 witness を main half へ出す。monomorphic な declaration は package-level の blank variable、polymorphic な declaration は generated generic function の中の blank variable で、Go compiler が missing backing と signature drift を unused declaration でも報告する。`fn` の witness 型は通常の宣言出力と同じく declared arity と ≥2-arrow parameter の flat repr を使い、`let` は canonical な値表現を使う。`//gom:embed` は compiler が backing 自体を生成するので対象外（[decision](decisions/2026-11-29-extern-backing-validation-boundary.md)）。

### 4.7.1 `Scope`

`Scope` は `*rt.Scope` になる。`Scope` モジュールは `Ref` と同じく rt-backed な組み込みモジュールで、`run` / `defer` / `on_err` は `rt.ScopeRun` / `rt.ScopeDefer` / `rt.ScopeOnErr`、`Result` を扱う `run_result` / `defer_err` は `result.ScopeRunResult` / `result.ScopeDeferErr` を呼ぶ（rt は `stdlib/result` を import できないため）。`rt.Scope` は後片付けのスタックで、`Close` が各後片付けを個別の Go の `defer` として登録して逆順に実行し、エラーを `errors.Join` する。本体の終わり・`try` の脱出・panic の区別は Go の関数境界と `defer` に任せる。

SC-3: 本体関数が scope ハンドルを登録引数以外で使わないとき、lower 段（`internal/lower/scopedefer.go`）で登録点を `core.Defer` ノードに書き換え、呼出し側を `f (rt.NewScope())` に変える。`run_result` で `defer_err` / `on_err` があるときは `Body.ResBind` で結果を名付け、エラー join 用の `DeferErrFold` を本体先頭に置く。`s` を登録以外で使う本体（クロージャ・他呼出しへの受け渡し等）は変換せずランタイム scope を残す（[decisions/sc3-native-defer](../decisions/2026-11-22-sc3-native-defer.md)）。

### 4.7.2 panic reporting policy

`Panic.install` は `rt.InstallPanicPolicyGom` に進む rt-backed な組み込みモジュールで、callback は report tuple `(payload, message, payload_type, stack, goroutine, spawn)` 1 つを取る `func(rt.Tuple6[any, string, string, string, string, string]) struct{}` として渡る。内部の Go API は `rt.InstallPanicPolicy` / `rt.PanicReport` で、process-wide policy は atomic pointer に置くが、callback 自体は直列化しない — 複数 goroutine の panic は並行に同じ callback へ入り得る。`Panic.install` のような Gom callback からは raw payload を opaque に保ち、JSON Lines の例は `rt.PanicReportJSONL` が writer 注入で提供する。

codegen の `go { ... }` は goroutine 先頭に `if rt.PanicPolicyInstalled() { defer rt.ObservePanic("<file>:<line>:<col>") }` を出す。policy 未設定時には defer 自体が走らず、runtime panic 出力を変えない。`Task.spawn` は capture boundary で `reportPanic` を直接呼び、observer が install されているときだけ internal な `propagatedPanic` wrapper に包んで `Task.await` へ送る。await 側を通った panic が別の `go {}` や外側 `Task` の root に届いても、wrapper marker で二重報告しない。wrapper は `Error()` を元 payload の表示へ委譲し、process 最終出力が内部 struct 名で劣化するのを避ける。

`ObservePanic` / `Task` は report 後に必ず rethrow する observer-only 実装で、処理継続 recover は持たない。`message` は root の `error` / `fmt.Stringer` を panic isolate 付きで試し、複合値は reflection を depth 6・各容器 4 要素・各 string 128 rune までに制限する。map は concurrent iteration/write が fatal になり得るので中身を走査せず型名だけに留める。最後に escaping と 512 rune cap を掛けるため、cyclic slice/map や巨大文字列を `fmt` 素通りで深追いしない。policy 自身の panic は別の defer で isolate して stderr fallback を出し、元 panic を優先する。policy callback は child goroutine で走らせて完了を待つため、callback の `runtime.Goexit` は child だけを終わらせ元 panic を失わない。policy deadlock は同期的には防げないので契約違反である（[decision](decisions/2026-11-28-goroutine-panic-reporting-policy.md)）。

### 4.8 テスト

- `gom build`: 型検査のあと、脱糖の段階で `test` と `@test` 定義を取り除く。lower の `Env.Tests` がその切り替えで、 `@test` の fn / let も `@test let` の分解が生む隠れ一時変数も `Sym.TestOnly` 印で落とす
- `gom test`: ordinary file `area.gom` から `area.go`（本体）と `area__internal_test.go`（compiler-internal test half）を出力する。`<base>_test.gom` は file 全体が test-only source で、すべての宣言を自然な `<base>_test.go` に出力する。テストは外部テストパッケージではなく同じ Go パッケージに入る。`test` 宣言と `@test` 定義は compiler-internal test half 側に出る — 本体の生成物には一切入らない
- `test "rect area"` は `func TestRectArea(t *testing.T)` になる。名前が衝突したら番号を付ける。codegen は Go 関数名 → `test` 宣言（名前・宣言・名前置の span）の対応表を `codegen.Output.Tests` に残し、結果オブジェクトの `name`・`span` をそこから引く
- generated test file にも `//line` を入れる。アサーションの失敗行と `try` の脱出アームは `.gom` の位置で報告される
- `assert` / `assert_eq` はtest oracle専用で、ordinary codeのcall/value referenceはcheckerがE0803で拒否する。入力validationは`Result`を返し、panic相当は`todo`の穴かGo boundaryのcontract failureに限定する語彙とする（[decision](decisions/2026-12-16-ordinary-assertions-test-only.md)）。`@test fn` / `_test.gom` のtest-only function内の `assert` / `assert_eq` は、callerのtest contextをimplementation-onlyなhidden parameterで受け取る。checkerはtyped ASTの参照グラフから、assertionを直接参照するhelperとcontext-needing helperを参照するhelperをfixed pointで求め、`Symbol.TestContext`へ記録する。codegenはそのhelperのuser-declared parameterの前に `gomTestT *testing.T` を足し、saturated direct callでは現在のcontext（test宣言では `t`、helper内では `gomTestT`）を先頭へ挿入する。helperをfunction value/partial applicationとして使う場合はcanonical closureへadaptし、closureがlexicalに同じcontextをcaptureするので、Gomの型とfunction value表現は変えない。`gomTestT` はCore binderではないため、codegenのdeclaration indexingで名前を予約してuser binderとの衝突を避ける。function declarationになるlambda-letを除くtop-level `@test let` initializerにはこのcontextが存在せず、captureはE0804。`snapshot`はtest名をnamespaceに使うためtest block専用のままである（[decision](decisions/2026-12-16-test-helper-assertions.md)）
- `gom test` は内部で `go test -json` を実行し、結果を Gom の JSON メッセージ（`kind: "test"`、spec 12 節）に変換する。実行は `go test` のパッケージ粒度 — 入力のあるディレクトリごとに 1 回で、そのパッケージのテストは（手書き・他ファイル由来を含め）全部走る。Gom が生成していないテストも `span` なしの `test` オブジェクトとして報告する。`--update` は `GOM_TEST_UPDATE_SNAPSHOTS=1` をその `go test` 子プロセスへだけ渡し、ランタイムの snapshot helper に書き込みを許可する（親プロセスの環境は汚染しない）
- `gom test -- <args>` は `--` 以降を各ディレクトリの `go test` 呼び出しへそのまま渡す（`-race`・`-run` 等）。`-json` は gom 自身の取得経路なので常に先頭に付ける（[decision](decisions/2026-11-05-gom-test-go-test-flags.md)）
- `go test` の build-output / build-fail や起動不能は `"source": "go"` の E0001 diagnostic に写す。`file:line:col:` の行は `//line` が `.gom` を指すのでそのまま `.gom` の位置に解決される
- panic / goroutine dump を含む `output` は 2 部構成にする — `GoPosIndex.RenderStack` がフレームの位置行だけを `.gom` の位置に書き換えたトレースを先に出し（source-map mapped frame は `file:line:col`、ambiguous/解決できないフレームは生の `file:line` のまま残る）、生の Go トレースをそのまま後段に出す（spec 12 節。`-q`/`--quiet` は生側だけを抑制）。1 行も解決できなければ出力はそのまま — 変換が途中で失敗しても生トレースは消さない。再現しないバグの情報を落とさないため両方出す（[decision](decisions/2026-11-05-gom-test-panic-stack.md)）
- テストを持たなくなった `.gom` について stale な generated test file は消す — `// Code generated by gom.` マーカーのあるファイルだけで、手書きは触れない。file-level test導入前の `<base>_test.gom` → `<base>_test_test.go` layoutも同じ扱いで、`<base>_test.gom` が自然な `<base>_test.go` を所有するときに限り古いgenerated artifactを消す（[decision](decisions/2026-12-04-stale-test-gom-artifact-cleanup.md)）
- `assert_eq` / `snapshot` が値を表示できるよう、表示用の関数をコンパイラがすべての型について自動生成する（利用者からは見えない）。等価比較（4.9）と同じ構成で、operand 型ごとの `func gomShowN(v T) string` を lower が mint して `core.ShowDecl` として持ち、generated test file 側に出す。フォーマットは compiled/eval 共通の comparison display で、レイアウトの正は `rt.Shape` / `rt.ShowShape` に置く: `(1, 2)`、`[1, 2]`、`{ name = "n" }`、`Ctor ~name: v`、`Ok 42`。ネストした operand の括弧は値の表現ではなく静的型で決める — builtin scalar は裸、tuple と builtin List / Array は自身の bracket、record・バリアント・エラー・関数値・opaque Go 値（named Go scalar を含む）・type-erased operand は括弧を付ける（[decision](decisions/2026-11-25-writeoperand-type-driven.md)）。Go 由来の値は spec 11 節どおり `fmt` の `%v` だが、underlying が numeric / bool / string の named Go scalar は `ShowGoScalar` で underlying conversion 後の strconv 表示に揃える（fmt の Stringer は通さない）。表示関数の mint にも等価比較と同じ大きさの budget（128）があり、尽きたら runtime renderer に落ちる — 失敗表示が劣化するだけで誤りにはならないので診断は出さない。`ShowRuntime` は comparison 表示で `rt.ShowRuntime`、root の production splice では scalar の裸表示を保つ `rt.ShowDisplay` を呼ぶ。reflection は tuple / slice representation / builtin Option・Result / generated show metadata 付き record・variant を representation-independent な `rt.Shape` へ変換するだけで、comparison display の delimiter・operand 括弧は `rt.ShowShape` / `rt.WriteShapeOperand` が担い、unregistered opaque Go 値は `fmt` の `%v` に留める。evaluator も `eval.Value` を同じ `rt.Shape` へ変換し、scalar formatting・整数 width narrowing・float32 丸め・structural equality は `rt.Format*` / `rt.WrapInt` / `rt.RoundFloat*` / `rt.EqualShape` を使う（[decision](decisions/2026-11-29-runtime-value-shape.md)）。record・variant 宣言は generated Go の type ごとの `gomShowInit_<Type>()` registration function が field/constructor 綴りを `rt.RegisterShowRecord` / `rt.RegisterShowVariant` へ登録する。runtime display を持つ generic function は描画前に unit の registration function を呼ぶ。registration function は同 package の package-level variable を参照しないのでこの呼び出しは初期化依存を増やさず、無関係な package-level initializer の順序を変えず、initializer 内の呼び出しでも先に登録される。import された package は package 初期化でも同じ関数を呼ぶため、importer は unexported function を直接呼べなくても metadata を見られる（[decision](decisions/2026-11-25-type-erased-runtime-display.md)）
- ADT adapter metadata は表示用 metadata とは別の contract として `rt` registryへ登録する。sum declarationの `gomShowInit_<Type>()` は owner/variant/payload shapeを `rt.RegisterADT` へも出す: monomorphic typeはtyped constructor closure付き、generic typeは `[any]` schema-only。concrete generic instantiationは `rt.RegisterADTConstructors` がexact ownerごとのconstructor overlayとして登録し、`rt.LookupADT` はgeneric schemaへ重ねて返す。compilerがoverlayを出すのはproduction outputのtype declaration bodyと実際のconstructor application/referenceから確定できるinstantiationだけで、binderや式のinferred type全件、test-only declarationは対象外にする。これはGo reflectionがgeneric instantiationを作れないためで、initialization/binary costもuse-drivenに抑える。builtin `Option` はhand-written representationなのでschema registrationをstdlib側に手書きし、concrete `Option T` のSome/None closureはuseを知るcompilation unitが出す。flat representationのbuiltin `Result` はこのmetadata modelの対象外。同じpackage unitのsibling file間では `core.UnitScope.Sums` がowner type parametersとpayload field shapeを運び、宣言fileとuse fileが分かれてもoverlayを生成できる。concrete-use overlayはunit全体でmergeし、最初のproduction memberへ1回だけemitする。schema/overlay metadataはgofmt-stableな複数行literal/callとしてemitし、test-only fileのtest-half overlayはproduction境界を保つためfile-localのままにする。imported packageのgeneric ADTでも、exported sum declarationのowner type parametersとpayload shapeは `.gomi` type oracleから `core.UnitScope.ForeignSums` へ運び、type-only useのconcrete instantiationへ全variantのoverlayを出す。constructor useがある場合も同じowner shapeとuse nodeのpayload shapeから出る。abstract typeなど `.gomi` がrepresentationを公開しないADTは対象外（[decision](decisions/2026-12-03-adt-constructor-metadata-overlay.md)、[unit emission decision](decisions/2026-12-03-adt-metadata-unit-emission.md)、[imported type-only overlay decision](decisions/2026-12-03-imported-adt-type-only-overlay.md)）
- `assert_eq` の codegen は rendered operand に加えて raw operand も `testutil.AssertEq` へ渡す。等価 verdict は変えず、失敗時だけ go-cmp diff を付ける。`snapshot value key` は `testutil.Snapshot(t, testName, key, rendered value)` に下ろし、runtime が test binary 起動時の package cwd を capture して `__snapshot__/` を読み書きする。`rt.Assert` / `testutil.AssertEq` はGomの `Unit` に対応する `struct{}` を返し、helper関数tailのassertionをそのまま `return` できる。helper内のassertion failureではprimary positionをhelper内のassertion行へ残し、runtimeがstack frameからhelper call以降の `.gom` 位置をbest-effortで辿って `called from:` に出す。evaluator oracle は snapshot file を持たないので key の型を確認して `Unit` を返すだけ — 比較意味論は runner 側の観測機構であって program semantics ではない（[decision](decisions/2026-11-25-test-snapshots-go-cmp.md)、[test-helper decision](decisions/2026-12-16-test-helper-assertions.md)）
- 同じ `ShowPlan`/`ShowDecl` 機構が production の `display`（`"${v}"` 補間の splice）にも載る — `strInterp` が `CallBuiltin{display}` に operand 型の plan を付け、composite 型は `gomShowN` 経由で evaluator の表示と一致させる。production から参照される decl は `ShowDecl.Prod` を立てて main 側へ出し、test 側だけが使う decl は従来どおり `_test.go` に留める（同一型は dedup ののち prod 側へ昇格）。Unit の scalar recipe は結果が定数でも `rt.ShowUnit` 経由にし、match payload など operand の束縛だけが残る位置で生成 Go の unused variable を防ぐ。[decision](decisions/2026-11-24-display-composite-gomshow.md)
- `testutil.AssertEq(t, eq, actual, expected, rawActual, rawExpected) struct{}` の第4・5引数は表示済みの文字列を取り、後ろの raw operand は失敗時の go-cmp diff だけに使う。`eq` は 4.9 の比較レシピで事前計算した verdict、`actual` / `expected` は `gomShowN`（またはスカラーの strconv / フォールバックの runtime renderer）の結果で、失敗メッセージはそれに diff を添えて出す

```go
// area__internal_test.go（生成）
package shapes

import (
	strconv "strconv"
	testing "testing"

	rt "github.com/example/gom/rt"
	testutil "github.com/example/gom/rt/testutil"
)

func unitSquare() Shape { return Shape_Rect{W: 1.0, H: 1.0} }

func TestRectArea(t *testing.T) {
//line area.gom:15
	tmp1 := area(Shape_Rect{W: 2.0, H: 3.0})
	testutil.AssertEq(t, tmp1 == 6.0, strconv.FormatFloat(tmp1, 'g', -1, 64), strconv.FormatFloat(6.0, 'g', -1, 64), tmp1, 6.0)
}
```

### 4.9 構造的等価の生成

型検査で等価の可否を調べる `eqWalk` は、まず全型引数を検査し、次にローカル型宣言の
本体を宣言ごとに一度だけ辿る。本体では宣言の型パラメータを検査済みとして扱い、
具体的な型引数の代入は行わない。これにより `W (W a)` のような拡大する再帰でも
有限の宣言グラフを検査できる。未確定 meta の制約は各適用の実引数から集める。
比較器を生成する lower 側の具体化と E0906 の上限は別の責務として維持する
（[決定](decisions/2026-11-05-test-performance.md)）。

`x == y` / `x != y` は `core.Equal` に下ろされる。`How` に載せる比較レシピ（`EqPlan`）を lowering が被演算子の静的型から決める — codegen はそれをレンダリングするだけで、型を見て判断し直さない（2.1 節の不変条件）。レシピは4種: スカラーや全フィールドがネイティブ比較できる複合は Go の `==`（`EqNative`）、`GoError` は nil 対応のメッセージ文字列比較（`EqError`）、Gom が表現を握らない型（basic underlyingを持たない/不明な名前付き Go 型・`Task`・`Go.Any`）は `rt.Equal`（`EqRuntime`）、それ以外の複合型は型ごとに生成する比較関数 `gomEq<N>_<filetag>` の呼び出し（`EqCall`）。`filetag` は generated artifact の `//line` と同じ artifact-facing path の fnv32a であり、compiler diagnostic に使う入力 path spelling には依存しない。`gomEq<N>_<filetag>` は `File.EqDecls` に集めてファイル末尾に出力し、リストは要素ごと・レコード/タプルはフィールドごと・ADT はバリアントの type switch＋ペイロード比較になる。再帰型は比較関数どうしの再帰呼び出しで表す（ネストした比較は必ず `EqCall` 経由なので、プラン自体が再帰しない）。builtin `Result` はinactive payloadを保持するflat structなので、payloadが全てnativeでも常にtagとactive payloadだけを見るgenerated comparatorを使う（[decision](decisions/2026-12-06-result-equality-active-payload.md)）。`assert_eq` も同じ判定を `CallBuiltin.Eq` に載せ、`testutil.AssertEq(t, 判定結果, actual, expected)` を生成する — `assert_eq` は常に `==` と同じ答えを報告する。evaluator oracle は generated comparators を実行する代わりに eval.Value を representation-independent な `rt.Shape` へ変換し、`rt.EqualShape` で同じ structural equality を評価する（[decision](decisions/2026-11-29-runtime-value-shape.md)）。basic underlyingを持つ名前付き Go 型はoracleが分かる場合に限り`EqNative`へ下ろす（[decision](decisions/2026-12-06-go-named-basic-equality-native.md)）。詳細は [decisions/2026-11-05-generated-equality-comparators](decisions/2026-11-05-generated-equality-comparators.md)。

### 4.10 生成名の台帳と衝突警告

`indexDecls` がパッケージスコープの emit 名を確定させるとき、型・バリアント構造体・fn・let・生成ヘルパ・テスト関数を `gen.emitLog`/`emitOwner` の台帳に記録する（`internal/codegen/names.go`）。型は `.gomi` の公開面から visibility を決める: 公開型は exported spelling、`.gomi` 未記載の実装型は先頭を lowercase にした package-private spelling、abstract sum のバリアント構造体も package-private である（[decision](decisions/2026-11-30-gomi-type-export-visibility.md)）。衝突は 2 形状に分ける: 公開型名と公開透明 sum のバリアント構造体は verbatim で請求するので、二重請求はそのまま壊れた Go（`type FooBar` が 2 つ、`T_SomeOpt` が 2 つ）になり E0608 — span は両 claimant のうちローカルの方に付く（sibling 側は span を持たない）。非公開型・非公開バリアントを含むそれ以外の宣言は suffix 機構で必ず一意になるので、予測名からの追い出しだけを W0602 で報告する — `my_fn` が `myFn1`、decl が `TestX` を取った test が `TestX2`。警告しないもの: `gomEqN` 等の内部名（go-abi-stability で「内部名は約束の外」）、同名テストどうしの dedup、pkgReserved/`safeIdent` の `_` マングル（それ自体が spec 化された退避）。警告は `codegen.Output.Diags`、一覧は `Output.EmitNames` に載り、`gom dump -phase=emit` が `kind・Gom 名・emit 名` で印字する。`gom check`（CheckOnly）は codegen に達しないので両方とも出ない（[decision](decisions/2026-11-23-emit-name-collision-check.md)）

---

## 5. インクリメンタルビルド

`.gomi` は型検査の境界として最初から使う。`gom build` にはこれを活かした増分キャッシュがある（[decision](decisions/2026-11-18-incremental-build-cache.md)）: パッケージ（dir 単位の compile グループ）ごとに manifest を `os.UserCacheDir()/gom/build/` に置き、自分のソースか依存先のインターフェースのハッシュが変わったときだけ再コンパイルする。キャッシュキーは: Gom ソースの正規化ハッシュ（意味token列＋行位置fingerprint。commentやcolumnだけの編集はhitし、宣言を別行へ動かす編集はgenerated `//line` freshnessのためmissする）、依存先の `.gomi` の意味的なハッシュ、`import` が解決した Go パッケージのソース dir ファイル統計（`go list -export` の dep dir を含む — Go API の変更で再生成）、最寄りの go.mod/go.sum と go.work の stat（replace・workspace 変更で解決先が変わる）、コンパイラのコード生成方式のバージョン（`genVersion`＋バイナリ identity）、`rt` と標準ライブラリの ABI、`extern` などの相互運用規則、対象の Go バージョンとビルド条件（`go env GOOS GOARCH GOFLAGS GOWORK`）。dependency fingerprint は commit 時に読み直さず compile 時観測を使う — `.gomi` は loader が compile へ渡した bytes、Go dep dir は importer resolve 時、module file は compile 開始前の stat を記録し、commit 前に現在値がその観測と一致しなければ manifest を書かない。`GOM_BUILD_NOCACHE` で無効化、`GOM_BUILD_CACHE_DIR` で格納先を差し替える。失敗は常に素通りして compile を壊さない。

1. 各パッケージのインターフェース（`.gomi`）を検査し、正規化した構文木から意味的なハッシュを計算する。コメントと書式はこの意味ハッシュに含めない。自分の `.gom` input ではこれとは別に、実tokenの開始/終了行だけを並べたline-layout fingerprintをキーへ足す — byte offsetやcolumnは含めず、行をまたがないformatting editはhitを維持する（[decision](decisions/2026-12-06-build-cache-line-layout-fingerprint.md)）
2. パッケージは、依存先の実装ではなくインターフェースだけを読んで型検査とコード生成を行う
3. 再コンパイルするのは、自分のソースか依存先のインターフェースのハッシュが変わったときだけ
4. テストと `@test` 定義はハッシュに含めない
5. 生成した `.go` が前回と同じ内容なら書き換えない。Go 側の再ビルドは `go build` のキャッシュに任せる
6. 依存関係のないパッケージどうしは並列にコンパイルする。`gom build` / `gom run` は compile 前に `expandModuleLocalDeps` が利用者入力の `import` を辿り、同一 main module 内の依存 dir の direct child `.gom` を auto input として closure 収集する（external module には書かない。auto input は `-o` を引かずソースの隣へ書く — [decision](decisions/2026-11-26-module-local-transitive-emit.md)）。`compileInputs` はこうして入力済みになった dir グループ間の import 辺をソースの `import` 宣言から引き（short name は canonical パスに展開）、Kahn の層構造にして、層内の dir だけ `GOMAXPROCS` 上限のワーカーで並列に `CompileFiles` する。`.gomi` は compile 中は読み取り専用の入力で、再生成するのは `gom info`（`runInfo` が全コンパイル完了後に draft を書き出す）だけ — なので依存先の `.gomi` 再生成が依存側の読み取りと競合することはない。draft は本体のある宣言の `//gom:noescape` / `//gom:result-notaint` を現在の本体から再推論し、`@extern fn` / 関数型の `@extern let` では同じ package directory で canonical シグネチャが無変更の同名メンバだけ既存 `.gomi` の directive を引き継ぐ（[decision](decisions/2026-11-25-gomi-extern-directive-carry.md)）。`runInfo` は既存 `.gomi` を読めたとき interface として別途 compile し、その typed surface を `iface.DraftWithPriorSurface` へ渡す。draft 側は公開宣言が同じ package の transparent alias（type parameterを持つものを含む）を使い、かつ typed surface が実装と同じ contract を示す場合に限り、prior の宣言文言を documentation spelling として再利用する。`@method`付き`fn`はattribute行を落とさず、imported aliasは対象外とする。`iface` は compiler core へ alias provenance を足さず、import qualifier の書き換えと private/abstract directive 引き継ぎと同じ regeneration 層へ閉じ込める（[decision](decisions/2026-12-04-gomi-prior-alias-spelling-carry.md)、[decision](decisions/2026-12-04-gomi-alias-carry-parameterized-method.md)）。dep 層は読み取り順序の安定のための保守的なスケジュールであり、正しさを担うのは共有 Loader と `buildCache` の同期の方である。Loader は二段に分ける: `goimport.Loader` は解決がモジュール＋workspace 文脈に依存するので (go.mod dir, go.work) の単位で共有し、全 public メソッドを内部 mutex で直列化する（`pkgs`/member table/importer fset の mutation もその下）。`gomimport.Loader` は `cfg.Dir` が entry identity（`EntryPath`/`SelfImportPath`・impl-scan の seed）を担うため dir ごとのまま — 共有すると self-import と E0606 の検出を誤解決する。増分キャッシュは `buildCache` の mutex で直列化し、Go 側の dep 集合は Loader と同じ単位（モジュール＋go.work/$GOWORK の workspace 文脈）で集約する（dep 編集で共有する dir 全てが保守的に無効化される）。import サイクルの残件は引数順の直列にフォールバック（E0606 は各コンパイルが報告する）

`.gomi` は Gom の意味論的な型（公開 API）を表す。生成される Go の API（型名・関数のシグネチャ）をどこまで安定させるか（Go ABI の方針）は open-questions.md。

sum type にコンストラクタを足すとインターフェースが変わり、依存側は再コンパイルされる。依存側の `match` が非網羅になる可能性があるので、これは望ましい動作である。

---

## 6. フォーマッタ

`gom fmt` は構文解析器を共有し、表層 AST の trivia（コメントと空行）を使う。行幅を超える式だけを Wadler 流のプリティプリンタで折り返す。冪等性と往復一致（`parse(fmt(x)) = parse(x)`）は、ランダム生成した構文木に対するプロパティテストで検査する。インデントに意味がなく改行が区切りになる構文なので、改行位置の境界ケース、コメントを含む入力、パースエラーからの回復もテストする。

---

## 7. 検証の方針

外部 Go ツールを使う独立ケースは最大4並列で実行する。生成 differential の
コンパイラセッションと評価器は直列に保ち、native build/run のみを並列化する。
`make test` は Go 子プロセスごとの過剰並列を避けるため、明示指定がなければ
`GOMAXPROCS=2` を使用し、パッケージは `-p=4` に制限する。ケース数・race 検査・停止上限は維持する
（[決定と計測](decisions/2026-11-05-test-performance.md)）。

生成バイナリの再利用は `GOM_TEST_BIN_CACHE=on` の試験機能とする。Go標準の
`go run -trimpath -exec cp` に依存入力の検証と実行ファイルcacheを委ね、各ケースの
一時ディレクトリへコピーしてから毎回実行する。既定のハーネスは維持し、位置復元を
検査するE2Eには適用しない。実行結果と判定はcacheしない。詳細と制約は同じ決定を参照する。


- **意味論の比較テスト**: 小さな Gom 評価器（単相の純粋な式、ADT、`match`、関数適用から始める）を作り、生成した Go コードの実行結果と比べる。評価順序、パターンマッチ、部分適用の検証に使う。評価器の数値は機械幅に正規化される — 整数は幅に sign/zero-extend され、evaluator の `VInt` は unsigned interpretation を保持して type-erased display でも compiled と同じ符号で描かれ（decisions/2026-11-05-eval-int-width-aware-ops）、float は named Go 型の underlying が float32 の位置で float32 像を保持する（decisions/2026-11-25-eval-float32-width-aware）。float32 の幅は named Go 型の underlying を要するため評価器だけでは決められず、比較 harness が `Evaluator.SetFloatWidthOracle` で loader の oracle を注入する — 未注入なら全て幅 64 にフォールバックし、float32 の位置は compiled と分岐しうる
- **Go 相互運用テスト**: Gom → Go と Go → Gom の両方向。特に `nil`、スライス、named type、interface、ジェネリクス
- **実行可能なユースケース**: `examples/gist-cli/` は引数解析・ファイル走査・JSON生成・HTTP新規/更新・診断をGomで組み合わせ、生成CLIをfake serverへ実行して検証する。Goの書き込み先decode・struct構築/callbackのような未対応操作はGist固有の方針を含まないexample-local adapterに隔離し、コンパイラ機能が整い次第縮小する（byte I/Oと引数走査は`Byte`型導入でGomへ移行済み）（[decision](decisions/2026-11-03-gist-cli-host-boundary.md)、[検証](sketch/2026-11-03-gist-cli-prototype.md)）。
- **実行可能 tutorial**: 各章をコンパイラ API と実際の CLI の両方で変換し、生成 Go の一致と実行時の期待出力を検査する。コンパイラの実装依存に加え、CLI/fixture と `go list -deps` で得た生成 Go のモジュール入力を直接読み込み、runtime/stdlib の変更やソース追加でも Go のテストキャッシュを無効化できるようにする（[検証](sketch/2026-11-03-tutorial-iteration.md)）。
- **生成コードの品質テスト**: `go build`、`go vet`、`go test -race`、ベンチマーク、エスケープ解析。link/実行/Go diagnostic foldingを必要としない単一packageのcompile-only検査は、compiled export dataをimporterとするin-process `go/types`を使ってよい（[decision](decisions/2026-12-05-compile-only-go-types-boundary.md)）
- **bounded fuzz advisory**: CIではmain pushと週次scheduleだけを対象にし、PR既定実行しない。高riskなPRではmerge前にlocal `make check-fuzz`を使う。`FUZZTIME=25s`を維持し、issue起票はpush/scheduleに限定する（[decision](decisions/2026-12-05-fuzz-advisory-frequency.md)）
- **compile fuzz oracle**: `FuzzCompile` は single-file compile canary とし、file framing・dependency implementation・extern signature/backing は mutationしない。fixed dependency backing を import する 1 file は fuzz してよいが、source dependency emit や handwritten backing drift は oracle に入れない。`@extern` / tutorial package import を含む入力は初期 seed だけでなく mutation-time でも compile 前に skip する（[decision](decisions/2026-11-29-compile-fuzz-oracle-boundary.md)）。別target `FuzzCompilePackageContext` は、先頭byteで sibling same-package / fixed dependency import / fixed extern backing の3 modeを選び、残りをmutable caller sourceとしてcompileする。context fixtureはimmutable、package unitは`CompileFiles`、成功時generated Goはfixed backingを含めてparse/typecheck/vet-equivalentを通す。mutable caller自身の`@extern`宣言はskipする（[decision](decisions/2026-12-04-compile-fuzz-package-context-target.md)）
- **race target registry**: `go` statement、channel send/receive、`sync` importをGo ASTで数え、signalのあるpackageが`scripts/race-targets.txt`へtarget/exemptどちらかで登録されていなければCIをfailさせる。registryはrace分割そのものではなく、将来の分割で対象を取りこぼさないための完全性gateである（[decision](decisions/2026-12-05-race-target-ast-registry.md)）
- 既存のゴールデンテスト、仕様テスト（`testdata/spec/`）、フォーマッタのプロパティテスト

## 8. 参考文献

4.2 節が依拠する論文（2026-11-02 に確認。詳細は [sketch: reference-verification](sketch/2026-11-02-reference-verification.md)）:

- Luc Maranget. "Warnings for pattern matching". *Journal of Functional Programming* 17(3), May 2007, pp. 387–421. doi:10.1017/S0956796807006223 — 網羅性・冗長性の検査（usefulness アルゴリズム）と反例生成の根拠
- Luc Maranget. "Compiling pattern matching to good decision trees". *Proceedings of the ACM SIGPLAN Workshop on ML* (ML '08), Victoria, BC, Canada, September 2008, pp. 35–46. doi:10.1145/1411304.1411311 — パターン行列から決定木へのコンパイルとヒューリスティクスの根拠。Le Fessant & Maranget "Optimizing pattern matching" (ICFP 2001) は backtracking automata の別論文なので混同しないこと

内部 AST の sealed interface 網羅性検査（2.4 節）: フォークの alecthomas/go-check-sumtype を `//sumtype:decl` 注釈付きで採用した（B-3、scripts/check-sumtype.sh。選定経緯は [sketch: sumtype-check-selection](sketch/2026-11-02-sumtype-check-selection.md)）。BurntSushi/go-sumtype はメンテナンスが停滞しておりジェネリクス未対応。`default` が単一文の `panic(...)` なら網羅性検査が継続するので、内部 AST の type switch 規約と整合する。
