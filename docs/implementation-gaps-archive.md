# 仕様・実装・文書のずれ archive

解消済み (`[x]`) の implementation gap を保管する。live 台帳は
[implementation-gaps.md](implementation-gaps.md)。ここは規範ではなく履歴であり、
追記時は live 台帳から項目本文を移す。

## 記録

- [x] **Go パッケージ読み込み方式の説明が古い**: TODO/design は `go/packages`、
  採用済み decision と実装は `go list -export` + 共有 `go/importer` だった。
  対応: 既存 decision に説明を合わせ、型同一性と別モジュール取り込みを実行検証。
  参照: [decision](decisions/2026-11-03-import-go-loading-mechanics.md)、[検証](sketch/2026-11-03-go-import-session-audit.md)。

- [x] **`error` の Go alias だけ Result 対応から外れる**: spec 8.3 の `error` 戻り値の規則に対し、
  `type Failure = error` の戻り値はタプル等に分類されていた。
  対応: alias を正規化して分類し、単一・末尾戻り値と Go → Gom → Go を検証。
  参照: [spec 8.3](spec.md#83-型の対応)、[検証](sketch/2026-11-03-go-import-session-audit.md)。

- [x] **トップレベルの関数別名から型変数が漏れる**: 一般化しない `let` が他の宣言の型変数を保持し、
  check/build が成功しても生成 Go は未定義の型パラメータで失敗していた。
  対応: 仕様の一般化範囲を変えず E0412 で拒否し、正常な別名・多相関数も検証。
  参照: [spec 3.3](spec.md#33-型推論の範囲)、[検証](sketch/2026-11-03-poly-functions-verification.md)。

- [x] **単純な循環関数別名が生成 Go の初期化循環になる**: check/build は成功するが、
  `fn f (x: Int) -> Int = g x; let g = f` の生成 Go はコンパイルできなかった。
  対応: Core IR で純粋な関数別名を wrapper にし、評価時機も実行検証。集約値経由は別項目。
  参照: [検証](sketch/2026-11-03-static-function-alias-verification.md)。

- [x] **集約値経由の循環関数値は初期化循環が残る**: 単純別名は直ったが、
  `let (again, _) = (count, 0)` を関数本体から参照すると check/build 成功後に Go が拒否する。
  対応: 集約内の関数型束縛を named `ValueAlias` ラッパーに下ろして初期化依存の変数辺を外し、
  残る変数→変数サイクルは lowered Core IR 上の解析で E0907 として拒否。レビューで発見した
  `let g = { …; f }` の初期化式喪失（評価順回帰）は hidden eager var で修正。合法・拒否の
  両形状を実行回帰で検証。
  参照: [decision](decisions/2026-11-05-aggregate-function-bindings.md)、
  [検証](sketch/2026-11-05-aggregate-function-bindings-verification.md)、[TODO P2-2c](../TODO.md)。

- [x] **`|?>` の失敗が外側の関数を脱出する**: spec 9.2 と評価器は Result 値を返すが、
  lower は外側から早期 return し、パイプ外の処理が続かないことがあった。
  対応: 局所境界と明示的 `try` の決定木経路で仕様に合わせ、短絡・継続・error chain を検証。
  参照: [spec 9.2](spec.md#92-意味)、[検証](sketch/2026-11-03-result-pipe-local-boundary.md)。

- [x] **Result パイプの Go 流入だけ数値・Unit の扱いが異なる**: 通常呼び出しでは行う
  `int` → `Int` 変換が抜け、戻り値なし呼び出しを値として代入する生成 Go もあった。
  対応: 通常の境界変換を適用し、数値・多値・Unit の生成 Go を実行検証。
  参照: [検証](sketch/2026-11-03-result-pipe-local-boundary.md)。

- [x] **明示的 `try` を含むパイプは中間 Result が残る**: design 4.6 の中間 Result を省く生成に対し、
  脱出先を保存する保守的な経路には未融合の Result が残る。値の意味は検証済み。
  対応: セグメント融合でステップ数比例の物質化を解消（unguarded try を挟むチェーンは
  セグメント境界の `Ok` 構築のみ残存、意味は不変）。残る最適化余地は TODO へ。
  参照: [design](design.md)、[検証](sketch/2026-11-03-result-pipe-local-boundary.md)、
  [decision](decisions/2026-11-03-pipe-try-segmented-fusion.md)、
  [検証](sketch/2026-11-03-pipe-try-segmented-fusion.md)、[TODO P2-4b](../TODO.md)。

- [x] **Go slice の既定対応が spec と異なる**: spec 8.3/8.5 は `[]T` → `List T` と両方向コピー、
  loader は `Go.Slice T` を返す。`Go.conv os.Args : List String` も E0507。
  対応: シグネチャ境界の `[]T` を `List T` に写し、両方向のコピーを Core Conv
  （`.ToSlice()` / `list.FromSlice`）として生成。`Go.Slice` は明示の no-copy 経路。
  `Go.conv` に `List` との相互変換は足していない（境界では暗黙変換のため不要 — 要 spec 確認）。
  参照: [decision](decisions/2026-11-04-go-collections-and-generics.md)、
  [検証](sketch/2026-11-04-p3-3-go-collections-verification.md)、
  [golden](../testdata/golden/go_slice_boundary.golden.go)。
  追記（P3-2/P3-6 worktree）: `Go.conv` は go/types oracle 導入後 `Go.Slice T ↔ List T` を受理する
  （同一 underlying の raw pun で**コピーしない** — `list.List[T](xs)` キャストを生成）。
  spec 8.5 のコピーは暗黙の境界適合位置のみが `list.FromSlice`/`.ToSlice()` を生成する
  （検証: `testdata/gocall` の `freeze`/`thaw`、[sketch](sketch/2026-11-04-p3-2-p3-6-interop-verification.md)）。
  conv の pun 挙動を spec 明文化するかは open-questions の未決事項。
  追記（2026-11-05）: pun は解消 — `Go.conv` も両方向コピーに。`convKind` が
  `goConvKindOf` を経由して `ConvSliceToGo`/`ConvSliceFromGo` を返す実装
  （golden `go_conv`、gocall `freeze`/`thaw`/`bump`）。spec 8.4 は先行して
  コピーを明記していた。残る pun は要素型不一致対のみ（下の別項目）。
  追記（2026-11-24・wave38 lane E）: `List T` ↔ named Go スライス型
  （underlying `[]repr(T)` — `sort.Float64Slice` など）は従来 `B(xs)` の
  raw pun でバッキングを共有していた。emit を
  `B(xs.ToSlice())` / `list.FromSlice([]T(b))` の合成に修正し spec 8.4 に
  明記（検証: `testdata/spec/ok_go_conv_named_slice.gom`、要素不一致の
  `sort.IntSlice` ペアは E0507 — `E0507_go_conv_slice_elem_mismatch`）。

- [x] **Go interface の代入規則が未実装**: spec 8.3 は Go 由来の値を代入規則に従って渡せるとするが、
  `*strings.Reader` → `io.Reader` や `*os.File` → `io.Writer` が E0401 になる。
  対応: Go 由来の引数・注釈境界で代入規則を照会し、明示的 Core 変換を生成。Gist の接続関数も削減。
  参照: [spec](spec.md#83-型の対応)、[検証](sketch/2026-11-03-go-http-boundary-verification.md)。

- [x] **interface へ渡す整数リテラルの動的型が Gom の型と異なる**: HTTP 境界の修正試作を
  独立レビューしたところ、`Int` に解決した `1` が named empty interface へ渡る時に Go の
  `int` となり、想定する `int64` と異なることを `%T` で再現した。
  対応: named interface へ包む前に `ConvNum` で数値型を具体化し、動的型を実行検証。Go.Any は別項目。
  参照: [型の対応](spec.md#83-型の対応)、[レビュー対応と再レビュー](sketch/2026-11-03-go-http-boundary-verification.md)。

- [x] **既存の Go.Any 経路でも整数リテラルの動的型が int になる**:
  `fmt.Sprintf ("%T", 1)` を main `5e792f4` で生成・実行すると `int` を返した。
  Gom `Int` の `int64` 表現と異なり、named interface の修正だけではこの既存経路は直らない。
  対応: `ConvBoxAny` の全 emit サイトで `convBoxSrc` が `ConvNum` で数値型を具体化
  （`any(int64(42))`、`any(float64(x))`）。実行検証は `testdata/gocall` の
  `TestAnyBoxingFromGo`（literal/binding/arithmetic + Go 側型 switch）。
  参照: [検証](sketch/2026-11-04-p3-2-p3-6-interop-verification.md)、
  [lower/expr.go](../internal/lower/expr.go)。

- [x] **Go チャネルを interface に渡せない**: 同じ修正試作で、Go から返る `chan string` を
  named empty interface の引数へ渡すと E0401 になった。Go の代入規則では可能。
  対応: 全方向のチャネルと `chan any` の型復元を追加し、同一性と typed nil を検証。
  参照: [レビュー対応と再レビュー](sketch/2026-11-03-go-http-boundary-verification.md)。

- [x] **型が後で分かる Go field を interface に渡せない**: 同じ試作で、高階関数のラムダ内の
  `model.Accept x.Count` はレシーバの型が後で決まると E0401 になる。
  数値リテラル以外の未解決型についても、field 解決後まで代入判定を待つ必要がある。
  対応: field とその別名は型確定後に代入を検証し、裸のラムダ引数の推論は維持。
  参照: [レビュー対応と再レビュー](sketch/2026-11-03-go-http-boundary-verification.md)。

- [x] **Go struct フィールドの参照が未決・未実装**: HTTP の Header/StatusCode/Body を使いたいが、
  spec には対応表がなく、open-questions に未決として残り、実装は参照を拒否する。
  対応: exported field の読み取りを決定・実装し、Go の selector・nil・評価順・raw 型変換を検証。
  参照: [decision](decisions/2026-11-03-go-interface-assignment-and-fields.md)、[検証](sketch/2026-11-03-go-http-boundary-verification.md)。

- [x] **Go ジェネリック関数の扱いが文書内でも異なる**: spec 8.3 は未対応、8.5 は
  `any` / `comparable` 制約なら呼べるとするが、loader はすべて非公開にする。
  対応（一部）: `any` / `comparable` 制約のジェネリック関数は宣言順の型引数で呼べる
  （E0508 は comparable 違反）。
  対応（wave14 hygiene・文言側）: spec を実装に合わせた — §8.1.6 の例
  `slices.Contains`（構造制約 `~[]E` で E0506 非公開のまま）を any/comparable
  限定の記述に置き換え、§8.3 の未対応一覧を「ジェネリック型、`any`/`comparable`
  以外の制約を持つジェネリック関数」に修正、§8.5 に E0506/E0508 を明記。
  構造制約の拡張は行わない（open-question / widening は別 decision）。
  対応（wave15 lane 2）: `~[]E`/`~map[K]V`/基本型 union 制約を公開 — `S`/`M`
  スロットは `Go.Slice`/`Go.Map` として読み、`List` 引数はコピーで渡る
  （[decision](decisions/2026-11-17-structural-constraints.md)、
  [検証](sketch/2026-11-17-wave15-structural-constraints.md)）。
  参照: [decision](decisions/2026-11-04-go-collections-and-generics.md)、
  [詳細](problems/2026-11-04-generic-go-fns-hidden.md)、
  [検証](sketch/2026-11-04-p3-3-go-collections-verification.md)。

- [x] **戻り値なしの Go 呼び出しを関数末尾に置けない**: Unit として型検査を通る
  `fn stop () -> Unit = os.Exit 1` が `return os.Exit(...)` を生成し Go でコンパイルできない。
  対応: Core の `GoResultsNone` と discard → Unit 正規化で区別し、各値位置・副作用順を検証。
  参照: [Gist probe](sketch/2026-11-03-gist-cli-prototype.md)、[検証と独立レビュー](sketch/2026-11-03-void-go-call-verification.md)。

- [x] **Go の引数なし関数は値にすると呼べない**: spec は Go 関数を値として公開するが、
  `let f = e.Error; f ()` は直接の `e.Error ()` と異なり E0401 になる。
  対応: `-> T` 値への `()` 適用を 0 引数呼び出しと決定し checkGomApply/replayGomApply・
  lower の unknownCall・core の不変条件を実装。pendingSel の立つ meta 上の `m ()` は
  メンバー確定まで defer（`pendingApply.alwaysGom`）。spec 8.1 項目 1 に型 `-> T` と
  `f ()` = `f()` の規則を追記。
  参照: [decision](decisions/2026-11-06-go-nullary-fn-value-application.md)、
  [検証](sketch/2026-11-06-check-residuals-verification.md)、
  [fixture](../testdata/spec/ok_go_nullary_fn_value.gom)。

- [x] **Float の評価器と生成 Go で丸めが異なる**: 評価器は各リテラルを float64 にして演算し、
  生成 Go は任意精度定数式を畳み込むため、同じ式の数値・文字列表示が異なる。
  対応: 数値演算は演算子ごとに機械型で 1 回評価する（eval 側の意味）と決定。
  lower がリテラル同士の Float 演算・比較と Int 系 `+ - * /` の左被演算子を
  変数に bind し、生成 Go が定数式にならないようにする（`litFoldDiverges`）。
  Int リテラルオーバーフロー（`9223372036854775807 + 1`）の go build 失敗も解消。
  参照: [decision](decisions/2026-11-05-numeric-arithmetic-per-operation.md)、
  [検証](sketch/2026-11-05-numeric-arithmetic-per-operation.md)、
  [詳細（解消済み）](problems/2026-11-02-float-const-fold-arithmetic.md)。

- [x] **Float に推論された整数リテラル束縛が Go では int のままになる**:
  `fn f () -> Float = { let n = 1; n + 0.5 }` は Float に型解決されるが、
  生成 Go の `n := 1` が int を推論し `0.5 truncated to int` でコンパイルできない。
  対応: codegen/eval/パターンで整数リテラルを型ごとに物質化（`n := float64(1)`）。
  `1 / 2` in Float context は `float64(1) / float64(2)` を出し float 除算を維持。
  参照: [golden](../testdata/golden/float_int_literal.golden.go)、
  [problems（解消済み）](problems/2026-11-02-let-int-literal-go-type.md)。

- [x] **別バリアントのペイロード参照の結果が異なる**: `s.r` を `Rect` に適用すると、
  eval は別名の同じ位置の値を返し、生成コードは型アサーションで panic する。spec の失敗時の意味も未定義。
  対応: assertion 意味を採用 — `.f` はそのフィールドを宣言する唯一のバリアントを
  値が保持することを要求し、違うバリアントは契約違反として panic する
  （eval は E9003、生成コードは既存の型アサーション panic。match の invalid-value
  腕と同じ系統）。spec §3.2/§8.6 に明記。
  参照: [decision](decisions/2026-11-05-variant-field-assert-owning-ctor.md)、
  [検証](sketch/2026-11-05-variant-field-assert-owning-ctor.md)、
  [詳細（解消済み）](problems/2026-11-02-variant-field-wrong-variant.md)。

- [x] **チュートリアルが `ignore` を未実装と説明する**: chapter 1 はすでに `ignore` を使う一方、
  README は未実装とし、他章は `let _ =` を使っている。
  対応: 全章の discard と README を更新し、追加2章を含む12章を実行検証。
  参照: [tutorial README](../tutorial/README.md)、[検証](sketch/2026-11-03-tutorial-iteration.md)。

- [x] **チュートリアルの成功キャッシュがコンパイラ変更を追跡しない**: 外部 CLI 経由だけのテストでは、
  コンパイラを壊しても `go test ./tutorial` が過去の成功を返すことを専用 worktree で再現した。
  API 依存を追加した試作の独立レビューでも、生成コードが使う `stdlib/result` を壊すと
  cached 成功することを再現。コンパイラだけでなく生成コードの実行依存も追跡が必要。
  対応: API/CLI 生成比較と実際の Go モジュール入力の追跡を追加し、コンパイラ・CLI・fixture・
  runtime の破損と runtime ソース追加を検出することを実測。
  参照: [テスト本体](../tutorial/tutorial_test.go)、[独立レビューと追加検証](sketch/2026-11-03-tutorial-iteration.md#fresh-review-and-runtime-input-follow-up)。

- [x] **ignore の problem file が実装済みなのに未解決のまま**:
  problems/2026-11-04-ignore-discard-syntax-unparsed.md は「パーサーに ignore がない（E0201）」
  と主張するが、現在は `ignore` がキーワードとして実装済みで tutorial 全章も使用している。
  ファイル自体の状態が更新されていない。
  対応: problem file を「解消」に更新し、解決の経緯（ignore キーワード実装済み、
  `let _ =` は別形として残存）を追記。
  参照: [problem](problems/2026-11-04-ignore-discard-syntax-unparsed.md)、[lexer](../internal/syntax/token.go)、
  [decision](decisions/2026-11-02-ignore-keyword.md)、[tutorial](../tutorial/01-hello/main.gom)。

- [x] **overapply-labeled-params の problems doc の記述が陳腐化**:
  `mk () 5` が位置引数で `~x` を埋めると説明するが、`flattenFunc` が全
  arrow を畳むため `overApply` の `rparams` 分岐は到達不能になり、
  現在は常に meta 拡張で E0401 になる (spec 2 規則3と結果は整合)。
  到達不能分岐の削除と E0401 文言の是非が残る未決。
  対応: 「到達不能」は誤りだった — `ret` が未束縛 meta のとき引数チェック中に
  Func 型へ束縛され、`id mk 3` が位置引数で `~x` を埋めて通ってしまう
  （`gom check` で実測: `id mk 3` は受理、`mk 3` は E0401）。`rparams` 分岐を
  削除し、extras は戻り値型に対する curried 拡張の unify に一本化 —
  `unifyFunc` の labeled-run 規則が位置引数→labeled を裁くので `id mk 3` も
  E0401 になった。正当な over-application（`id id 3`、`id add3 1 2`）は維持。
  E0401 文言の是非は problem doc が引き続き追跡。
  参照: [problem](problems/2026-11-03-overapply-labeled-params.md)、
  [overApply](../internal/check/apply.go)、
  [fixture](../testdata/spec/E0401_positional_for_labeled_via_meta.gom)。

- [x] **E0404 のコード表の例が発火しない形を示していた**:
  例の `transfer alice ~to: bob` は Gom 呼び出しでは合法な部分適用で、
  E0404 は Go callee でしか発火しない。対応: 例を `extern` 経由の
  Go 呼び出しに差し替えた。Gom 側の文言の未決は problems doc が追跡。
  参照: [error-codes](error-codes.md#e0404--missing-labeled-argument)、
  [problem](problems/2026-11-02-gom-missing-label-is-partial.md)、
  [fixture](../testdata/spec/E0404_go_missing_label.gom)。

- [x] **CLI usage の計画中コマンド名が P4-1 の決定と食い違う**:
  `cmd/gom/main.go` の usage は計画コマンドとして `gomi` を列挙するが、
  TODO P4-1 は `moon info` 流の `info` という名前を決めている（spec 7.5 も `gom gomi` 表記）。
  実装はまだ無いが、名前の正が文書間で不一致。
  対応: 下の [x] 項目と同一内容の重複登録 — `gom info` 実装済みで
  `gomi` はリネーム通知（exit 2）。usage・spec 7.5 とも `gom info` 表記に統一済み。
  参照: [usage](../cmd/gom/main.go)、[iface](../cmd/gom/iface.go)、[spec 7](spec.md#7-インターフェースファイル-gomi)、[sketch](sketch/2026-11-05-moon-cli-command-structure.md)。

- [x] **`struct{}` の Gom 側の対応が定められていない**: spec 8.3 の対応表にも v1 未対応リストにも
  `struct{}` が現れないが、spec 10 章の例は `ctx.Done()` の `<-chan struct{}` を `select` の腕に書く
  （`Unit` → `struct{}` なら `RecvChan Unit` が自然）。実装は "unsupported Go type struct{}" で
  E0501 にするため、10 章の例はメンバー未実装とは別の理由でもコンパイルできない。
  対応: `struct{}` → `Unit` のマッピングを採用（`goimport/mapping.go`）。実際の
  `context.Context` + `ctx.Done()` + `time.After(time.Second)` を select 腕に書く
  spec 例がコンパイル＆実行まで確認済み。
  参照: [decision](decisions/2026-11-04-chan-direction-go-boundary.md)、
  [検証](sketch/2026-11-04-p5-1-concurrency-verification.md)。

- [x] **spec の例の `Result Int64 GoError` が 8.3 節の対応表と食い違う**: 9.2 節の
  `parse_port`（`strconv.ParseInt` の結果）と 8.4 節の `extern io.Copy` は `Int64` を
  宣言するが、対応表は Go の `int64` → `Int` と定める（decisions/go-types-mapping も同じ）。
  `check` は "expected Int64, got Int" を出す。extern の `Int64` は変換の上書きとして
  意図的かもしれないが、9.2 の `parse_port` は少なくとも表とずれている。
  参照: [spec 8.3](spec.md#83-型の対応)、[spec 8.4](spec.md#84-extern上書き専用)、
  [spec 9.2](spec.md#92-意味)、[decision](decisions/2026-11-03-go-types-mapping.md)、
  [監査](sketch/2026-11-03-spec-examples-audit.md)。
  追記（P3-5）: extern 側は解消 — `BindExtern` の view 照合が `Int64` ↔
  `int`/`int64` の数値ペアを許すので 8.4 の `extern io.Copy` は実装通りコンパイルできる
  （[extern.go](../internal/goimport/extern.go)、[検証](sketch/2026-11-03-extern-binding-verification.md)）。
  残るのは 9.2 `parse_port` 側 — `strconv.ParseInt` を自動マッピングで読むと `Int` であり
  `Int64` を宣言したいなら extern か `Go.conv` が要る。例を直すか対応表に `int64` の扱いを
  明記するかは未決のまま。
  対応（wave8）: 9.2 の例を `Result Int GoError` に修正（ParseInt は自動マッピングで
  `int64 → Int`）し、Int64 を得たい場合は extern 宣言か `Go.conv` を使う旨の注記を
  同一節に追加 — 「例を直す」側を採用。

- [x] **成長する多相再帰が check を通るが生成 Go が拒否される**: `fn wdepth (w: W a)` が
  `wdepth inner`（`W (List a)` で自己呼出）すると check/build は成功するが、
  生成 Go は `instantiation cycle`（`@tailrec` 版は型不整合ループ）でコンパイルできなかった。
  対応: 型パラメータ流グラフで成長エッジの循環を検出し E0416 で拒否。型変数の入れ替えだけの
  再帰と ADT の型レベル再帰（`W (List a)` フィールド）は合法のまま。
  参照: [spec 3.3](spec.md#33-型推論の範囲)、[decision](decisions/2026-11-03-generic-instantiation-cycles.md)、
  [検証](sketch/2026-11-03-p2-5-generic-emission-verification.md)。

- [x] **非恒等の自己インスタンシエーションが末尾呼出変換で型不整合ループになる**: `fn f (x: a) (y: b)` の
  `f y x`（`f[B,A]` での自己呼出）は合法（E0416・Go とも受理）だが、`markTailCalls` が
  `x, y = y, x` の `for` ループへ書き換え、生成 Go が型エラーになった（収縮 `f x x`・回転
  `f z x y` も同じ）。main 上に存在したずれ。
  対応: 恒等インスタンシエーション（`TypeArgs` が宣言 `TypeParams` と同一順）のみ `TailCall`
  へ変換し、非恒等の自己呼出は `CallDirect` のまま Go の通常再帰として出力。`@tailrec` 下は
  従来どおり E0902。
  参照: [検証](sketch/2026-11-03-p2-5-generic-emission-verification.md)、
  [golden](../testdata/golden/tailcall_instantiation.golden.go)、
  [decision](decisions/2026-11-03-generic-instantiation-cycles.md)。

- [x] **CLI usage の計画中コマンド名が P4-1 の決定と食い違う**:
  `cmd/gom/main.go` の usage は計画コマンドとして `gomi` を列挙するが、
  TODO P4-1 は `moon info` 流の `info` という名前を決めている（spec 7.5 も `gom gomi` 表記）。
  実装はまだ無いが、名前の正が文書間で不一致。
  対応: `gom info` を実装し `gomi` はリネーム通知に変更、spec 7.5 も `gom info` 表記に統一。
  参照: [usage](../cmd/gom/main.go)、[iface](../cmd/gom/iface.go)、[spec 7](spec.md#7-インターフェースファイル-gomi)、[sketch](sketch/2026-11-05-moon-cli-command-structure.md)。

- [x] **`...any` 位置で `checkBlock` だけが `want` をそのままノードに刻む非対称**:
  if/match/select/recordLit は `bw`（`Go.Any` を nil に倒す）で推論するのに対し、
  `checkExpr` は `checkBlock` に生の `want` を渡し、`checkBlock` はそれを Block ノードの型にする。
  結果として `fmt.Println ({563.33})` の Block ノードは `Go.Any` を持ち、最終式は `Float` のまま —
  `bw` のコメントが lower の不変条件 (E0901) を心配する形と同じだが、`gom build`・lower は通る
  （実測 `ignore (fmt.Println ({563.33}))` → `ok:true`）。意図的な設計か未整合かは未確認。
  対応: 未整合と判定 — checkBlock のコメント自体が「block の型は最終文の型」と
  述べ、`bw` の対象一覧も分岐ノードを挙げていたため `checkBlock(e, bw)` に揃えた。
  E0901 の懸念は want=nil で推論する側に影響しない。
  参照: [checkExpr の bw 分岐](../internal/check/expr.go)、
  [検証](sketch/2026-11-06-check-residuals-verification.md)、
  [fixture](../testdata/spec/ok_go_block_arg.gom)。

- [x] **LSP 側の `go build` / `go vet` 実起動経路**:
  design.md 2.2 は「`go build` / `go vet` のエラーと panic スタックを `.gom` の位置へ戻す」と定める。
  `gom test` の build-output イベントは go build 診断そのものであり、SourceMap 登録済みの fold が
  実起動済み。
  対応（wave14 lane2・CLI 半分）: `gom build -go` を新設 — 書き出し後に出力先ディレクトリごと
  `go build` を走らせ、stderr を `GoToolDiagnostics`（tool=`"go build"`）で `.gom` span へ fold
  （opt-in、既定の transpile-only は不変。起動自体の失敗は E0001/SourceGo 診断）。
  対応（wave15 lane4・LSP 半分）: `gom lsp -go` を新設 — opt-in でユニットを全面コンパイル
  し、publish 前にモジュールルート下の temp dir で `go build` を同期的に走らせて
  `.gom` span へ fold（実 Emacs+Eglot で検証。
  [decision](decisions/2026-11-17-lsp-gotool-invocation.md)、
  [検証](sketch/2026-11-17-lsp-gotool.md)）。
  対応（wave18 lane4・`go vet` 半分）: `gom build -vet` を新設 — `-go` と
  同じ directory grouping で `go vet`（`build.RunGoVet`）を走らせ
  `GoToolDiagnostics`（tool=`"go vet"`）で `.gom` span へ fold。
  `-vet` 時も incremental cache は無効。
  [decision](decisions/2026-11-18-build-vet-flag.md)。
  残件（wave19 で解消）: `gom run` の実起動経路 — `gom run` として
  compile → temp `go build -o` → exec で着地（引数 passthrough・
  exit code 保全・signal kill は 128+signal）。
  [decision](decisions/2026-11-18-gom-run.md)。
  対応（wave20 lane3・LSP の vet 半分）: `gom lsp -go` が `go build` に加えて
  `go vet` も同じ staging・同じ `GoToolDiagnostics` fold で走らせる（1 フラグで
  build+vet — `runGoTools` の独立 doBuild/doVet と同じく、build 失敗時も vet を試行）。
  `vet:` 前置詞つき出力は raw text 扱いのまま許容。
  参照: [design 2.2](design.md#22-ソース位置の対応)、[GoToolDiagnostics](../internal/build/gopos.go)、
  [decision](decisions/2026-11-06-gotool-position-inverse.md)、
  [decision `gom build -go`](decisions/2026-11-17-cli-gotool-invocation.md)、
  [検証](sketch/2026-11-17-cli-gotool-verification.md)。

- [x] **`//line` ドリフトによる位置エイリアシング（近似のまま）**:
  1 つの `.gom` 行が k 生成行に展開されると、`//line` は後続生成行を連番でドリフトさせるため
  `GoPosIndex.Resolve` の報告行が実在する別の `.gom` 行に alias されうる。旧実装と同等の近似で
  回帰ではないが、「対応表を使う」design.md 2.2 の意図とのずれ。
  対応: アンカー表の逆引き（`SourceMap.Candidates`/`ReportedLine` + `GoPosIndex.ResolveMatch`）を実装。
  報告行を生成しうる全生成行を列挙し、診断を乗せられない行（空行・コメント・`//line` 行）を除いた
  候補集合で exact/drift/ambiguous に分類 — drifted は構文 span、ambiguous は候補 union
  （`data["drifted"]`/`data["ambiguous"]`+`data["candidates"]`）。`GoToolDiagnostics`・`ResolveStack`・
  `RenderStack`・`gom test` の fold が match-aware。`Resolve` 自体は naive 契約を維持。
  参照: [decision](decisions/2026-11-06-gotool-position-inverse.md)、
  [検証](sketch/2026-11-06-gotool-inverse-verification.md)。
  さらに wave-16 で drift そのものを消去 — emit する全行に `//line` 再置き（per-line re-pin）
  して未 pin の継続行を生成しない。`MatchDrift` 分類は旧生成物・map 未登録経路向けに残置。
  [decision](decisions/2026-11-17-sourcemap-repin.md)。

- [x] **`SpanAt` が「生成行」ではなく「内側構文の span」を返す粒度の差異**:
  対応表の逆引きは Go の継続行番号より粗く、エディタが期待する行・列の対応とは意味論が違う。
  LSP で列・範囲単位の対応が要るかは open-questions 参照。
  解消（wave24 lane C）: 列・範囲単位の対応を要する consumer は LSP のみだったが、
  LSP は「必要な状況が来るまで未対応」として撤回 — 逆引きの現行 consumer は
  `gom test`/`gom build -go`/`-vet` の fold で行粒度で足りる
  （[decision](decisions/2026-11-19-lsp-withdrawn.md)）。
  参照: [SourceMap/SpanAt](../internal/diag/srcmap.go)、
  [decision](decisions/2026-11-03-source-location-correspondence.md)。

- [x] **spec が規定する `[x, ..rest]` リテラルを parser だけが拒否していた**:
  spec 6 章と grammar.ebnf はリストリテラルの `..rest` 末尾を書いていたが、
  parse_expr.go は E0101「spread ".." is not allowed in a list literal」で落としていた
  （checker/lower/codegen/eval は対応済み）。
  対応: パターン同様に `..` 要素を受理し `syntax.Spread` を生成。
  `stdlib/list` の `cons`/`append`/`rev_append` がこの構文を使う。
  参照: [decision](decisions/2026-11-03-list-literal-spread.md)、
  [spec fixture](../testdata/spec/ok_list_spread_lit.gom)。

- [x] **`.gomi` の `let` メンバーは表面に出るが外部参照との形が一致しない**:
  generalized let は thunk 実装になるが、member table は `MemberLet` を
  KindVar シンボルとして登録し var 参照を生成する — 単相 let なら動くが
  一般化 let は不整合（gomimport 側も同じ形。conformance は alphaEqual で
  通るため「適合するが実装不可能」な面だった）。
  対応（初回）: `.gomi` の `let` シグネチャ内の型変数を parser が E0602 で
  拒否する bounded fix — member table の let は常に単相になり var 参照と
  一致する。
  対応（解消）: 多相 `let` を許す形に変更 — `.gomi` の `let` シグネチャは
  型変数を書け、member table は `resolve.Symbol.Thunk` と `() -> T` の
  シグネチャで thunk 形を運ぶ。check の `valOf`・lower の
  `funcRefOrFlatten`・lint の捕捉判定はローカルの `thunks` マップと
  このフラグの両方を oracle にする。E0602 の型変数拒否は撤去。
  参照: [decision](decisions/2026-11-18-gomi-poly-let.md)、
  [spec fixture](../testdata/spec/ok_gomi_poly_let/)、
  [検証](sketch/2026-11-05-v6-residual-verification.md)。

- [x] **`.gomi` の type メンバーはモジュールメンバ表に乗らない**:
  `internal/stdlib` は `fn`/`let` メンバーだけを `Modules` 表に登録し、
  `MemberType` はスキップする（モジュール内型 `List.Foo` の参照経路は未実装）。
  現行の `.gomi` は型を宣言しないので不活性。V-6 監査で再確認: gomimport 側は
  type メンバーが `p.Members` に乗るため `pkg.Type` / `pkg.Type.Ctor` は解決
  する — ずれは stdlib builtin-module 側のみ。
  対応: `internal/stdlib` に gomimport extract 同形のテーブル（`tdecls`/
  `byCon`/`ctorFields`/`typeCtors`）を追加し `MemberType` を登録 — `KindType`+
  `KindCtor` の module メンバー、`Sigs` 経由の `TypeDecls`（memberSigs）、
  `Loader` wrap の `CtorsOf`/`CtorFieldsOf`（ctorLoader）、`Lower.Types` の
  `typeOracle` で `pkg.Type`/`pkg.Type.Ctor`/labeled payload/`match` が import
  経路と同等に解決する。requalify 等は mirror（squash `8a0e136`、
  [decision](decisions/2026-11-08-stdlib-gomi-type-members.md)、
  [検証](sketch/2026-11-08-stdlib-gomi-type-members-verification.md)）。
  レビュー修正ラウンドで member sigs の未 requalify（gomimport は `d.Sig` を
  requalify 済みで登録）と `MemberLet` arity 誤記録（0 vs -1）の 2 件の真
  divergence を追加修正。残る構造上不活性な divergence は末尾の `[ ]`
  エントリ 2 件を参照。
  参照: [internal/stdlib](../internal/stdlib/stdlib.go)、
  [検証](sketch/2026-11-05-v6-residual-verification.md)。

- [x] **`SelfImportPath` は `stdlib/<pkg>/` の予約ディレクトリ規約**:
  `gomstd.SelfPath` は入力パスに `stdlib/list|option|result/` を含むと
  そのパッケージの canonical import path を返す。ユーザーのモジュールが
  同名レイアウトを使うと同じ規約が適用される（builtin 型の参照が
  無修飾でそのローカルパッケージを指す）。V-6 監査で懸念を problems file に記録。
  参照: [internal/stdlib](../internal/stdlib/stdlib.go)、
  [problem](problems/2026-11-05-self-import-path-layout-convention.md)、
  [decision](decisions/2026-11-03-stdlib-packaging.md)。
  追記（2026-11-06）: 実害を観測 — `stdlib/list/` 内で `gom build`
  （basename 入力 `list.gom`）を実行すると `SelfPath` が `""` を返し、
  `List` 参照が stdlib `list` モジュール経由で修飾されるため、生成物
  が `package list` 内で `import "...stdlib/list"` する **self-import**
  になる（go build 不能）。正規の再生成は repo root から
  `gom test stdlib/<pkg>`（`//line stdlib/list/list.gom:N` を持つ
  コミット済み成果物がそれ）。ディレクトリ内ビルドを防ぐか、
  SelfPath の判定をパッケージ宣言・go.mod 配置に拡げる余地あり。
  対応（wave11 wording-hygiene）: `gomstd.SelfPath` を削除し
  `gomimport.Loader.EntryPath()`（go.mod 由来の module-relative 計算、
  impl-scan の seed と同一規則）に一本化 — basename 入力の footgun と
  ユーザーモジュール誤検出の双方が解消。self-import は構造的に
  生成不能（emitted import は selfPath でない path 参照からしか
  生まれない。明示的自己 import は既存 E0606 が捕捉）。
  参照: [decision](decisions/2026-11-06-self-import-path-module-derived.md)、
  [検証](sketch/2026-11-06-self-import-path-module-derived-verification.md)。

- [x] **`Result.to_option` / `Option.to_list` は存在しない（Go の循環参照禁止によるもの）**:
  option→result（`to_result`）・list→option（`get`/`head` 等）が既にあるため、
  逆向き変換はパッケージ間で import cycle になる。layering は
  `result < option < list` に固定。各 `.gomi` の末尾に理由を記載済み。
  対応（wave21 lane 2）: メンバーは下層モジュールの面に、実装は上層パッケージに
  置く `builtinMember.pkg` 上書きパターンで解消 — `Result.to_option` は
  `option.ResultToOption`、`Option.to_list` は `list.OptionToList` に forward
  する手組みメンバーとして `internal/stdlib.conversionModules` が登録する。
  参照: [decision](decisions/2026-11-18-stdlib-conv-placement.md)、
  [検証](sketch/2026-11-18-stdlib-conv-verify.md)。

- [x] **`docs/grammar.ebnf` の `list-expr` が `[x, ..xs]` を記していなかった**:
  spec 6 章と実装はリストリテラルの末尾 `..` spread を受理するが、規範文法ファイルだけ
  未更新だった（decision の「grammar.ebnf は既に書いていた」という記述は `list-pat` 側との
  取り違え）。対応: `list-expr` の産出規則に末尾 `".." , expr` を追加しコメント修正、
  decision に訂正を追記。
  参照: [decision](decisions/2026-11-03-list-literal-spread.md)、
  [grammar.ebnf](grammar.ebnf)。

- [x] **制約の分類が型集合の部分集合を comparable と誤認**: `~int`・`int|string`・
  `interface{comparable; ~int}` は `IsComparable` が真でも生成 `pkg.F[int64]` が Go に
  拒否される。`interface{comparable}` は受理する必要があるため IsMethodSet でも判別不能。
  対応: universe `comparable` との `types.Identical` で型集合の同一性を照合し、
  部分集合は E0506 で非公開。`interface{comparable}` 同値表記は受理を維持。
  参照: [decision](decisions/2026-11-04-go-collections-and-generics.md)、
  [fixture](../testdata/spec/E0506_approx_constraint.gom)。

- [x] **コンテナ要素の Int/Go.Int 分裂が lower の E0901 になる**: `[]int`・
  `map[string]int`・`[][]int`・`chan int`・`Ptr int`・`...int` は要素ごとの
  int/int64 変換を Core IR で表せず、check を通って lowering で内部エラーになった
  （P3-3 以前からの潜在バグでもある）。
  対応: `viewsCompatible` で両ビューの整合を境界型ごとに検査し、
  分裂するメンバーは理由付きで非公開（E0501）。要素変換コピー（rt.MapSlice 案）は
  コストが読めないため見送り — `Go.Slice` 経路と spec 修正の余地として記録。
  参照: [decision](decisions/2026-11-04-go-collections-and-generics.md)、
  [fixture](../testdata/spec/E0501_go_container_view_split.gom)。

- [x] **`checkInitCycles` は file-local で Go のパッケージ単位の分析とずれる**:
  E0907 の初期化依存グラフは 1 ファイルの Core IR 上に構築するが、Go は
  パッケージ単位で初期化順を決める。**複数 `.gom` パッケージが実現した
  （V-6）ため発生可能になった**: `a.gom: let x = y + 1` / `b.gom: let y = x + 1`
  は Gom 診断なしに `var x = y + 1` / `var y = x + 1` を生成し、
  `go build` が "initialization cycle" を報告する（2026-11-05 実測）。
  対応: `lower.CheckInitCycles([]*core.File)` が全メンバーの `Decls` 上に
  グラフを構築し、`build.CompileFiles` がユニット検査してファイルごとに
  診断を振り分け・全出力を抑止。隠し tmp は `core.VarDecl.DiagName` で
  `let <pat>` 綴りに報告される。検証: `internal/build` の 3+1 回帰テスト
  （兄弟 var/fn/tmp 経由サイクル、前方参照 OK）。
  参照: [decision](decisions/2026-11-05-package-initialization-order.md)、
  [検証](sketch/2026-11-05-package-initialization-order-verification.md)。

- [x] **spec にパッケージ初期化順序の節がない**: E0907（初期化循環の拒否）の
  `Spec:` 参照先が未定義 — `@tailrec` 系の E09xx は spec 1.1 を参照するが、
  初期化順序の言語仕様自体は spec にない。spec 節を新設するかは未決。
  対応: decision 採用（Go の依存解析をユニット単位で逐語採用）のうえ
  spec.md §5.1 を新設し、E0907 のエントリに `Spec: "5.1"` を付与。
  参照: [decision](decisions/2026-11-05-package-initialization-order.md)、
  [spec](spec.md#51-パッケージの初期化順)、[codes.go](../internal/diag/codes.go)。

- [x] **遅延メンバー適用の引数タプル内で `_` / `..e` が provisional 通過をすり抜ける**:
  `x.M((_, 1), 2)` のように arg タプルの *要素* に置かれた `_` は provisionalArg が
  TupleLit を再帰的に保持するため E0504 を報告されず、メソッド確定後も
  checkGoApply の top-level 引数処理に届かなかった（spec 8.2 の「`_` は Go 呼び出しの
  引数にだけ使える」とのずれ）。対応: pendingApply に minted marker を記録し、
  replay の使用済み marker との差分を flagStrayMarkers で E0504/E0505 として報告、
  stray hole は markQuiet で eager と同じ回復形に揃えた。
  参照: [decision](decisions/2026-11-05-deferred-member-application.md)、
  [検証](sketch/2026-11-05-deferred-member-application.md)、
  [fixture](../testdata/spec/E0504_hole_in_go_arg_tuple.gom)。

- [x] **メソッド呼び出しの連鎖 `x.M(1).N(2)` が arg タプルへの select として parse される**:
  postfix の selector が適用の引数タプルより強く結合するため、`.N` は `(1)` の
  後続ではなくタプル要素とみなされる。`x.AddDate(1,0,0).AddDate(0,1,0)` は
  E0401（arity / "tuple type has no AddDate"）になるが、明示的な
  `(x.AddDate(1,0,0)).AddDate(0,1,0)` は動く。解決済み receiver でも同じ
  失敗 — 推論の問題ではなく grammar の優先順位の問題（spec 8.1.3 は連鎖を定めていない）。
  対応: post-argument selector を適用に結合させ左結合で parse（`f (e).m` は
  `(f e).m` に変化 — 意味変更は decision + spec 8.1.3 に明記）。spec fixture
  `ok_method_chain`。
  参照: [decision](decisions/2026-11-05-post-arg-selector-binding.md)、
  [検証](sketch/2026-11-05-post-arg-selector-binding-verification.md)。

- [x] **eval が Go 呼び出し内の `..e` spread を評価できない**: `*check.Spread` は
  list literal 内でのみ処理され、Go call の引数位置では `CodeUnsupported`。
  CallGo/variadic を eval 側が完全にカバーするには spread 展開の実装が要る
  （P3-4 レビューで観測、pre-existing）。
  対応: eval が `VList`/`VHost` スライスを splice（空リスト→引数 0 個）。
  checker は spread-sole-variadic-tail（E0505）を eager/遅延 replay 両経路で強制。
  参照: [eval.go](../internal/eval/eval.go) `spliceGoSpread`、
  [fixture](../testdata/spec/E0505_go_spread_shared_tail.gom)。

- [x] **any-hole の結果型が callee unify で premature bind されると eager と診断がずれる**:
  deferred 経路だけ `expected String, got Go.Any`。`Go.Any` の受け入れが want 側
  限定であることに起因し、仕様判断が必要。
  対応: premature pin は妥当な絞り込みと決定 — replayGoApply は hole meta を
  パラメータ型へ束縛（`unify(hole, pt)` の向き）し、立つ結果 meta が既に関数型へ
  束縛済みのときは `any` パラメータを want 側に置いて尾部を統合
  （`unifyDeferredResult`）。eager と同じ受理になり `f` は `String -> Unit` に狭まる。
  参照: [decision](decisions/2026-11-06-any-hole-deferred-pin.md)、
  [検証](sketch/2026-11-06-check-residuals-verification.md)、
  [fixture](../testdata/spec/ok_go_hole_any_deferred.gom)。

- [x] **`import alias "path"` 形式と `.gomi` 内 import は文法だけが許す**: spec §5 が
  `import "path"`（Gom パッケージ）を規定したのに対し、grammar.ebnf の
  `import-decl` の `[ ident ]` alias 部と `iface-decl` での import 受理は実装で
  未検証のまま（[PROVISIONAL gom-import-syntax] タグ付き）。`.gomi` 内 import は
  gomimport ローダ経由で機械的には読める（ネスト解決・サイクル検出、
  `TestGomiSideImport`）が spec §7 の規定としては未記述 — 残るずれは仕様定義側。
  参照: [spec 5](spec.md#5-モジュールと可視性)、[grammar.ebnf](grammar.ebnf)、
  [problems](problems/2026-11-01-gom-import-syntax.md)、
  [problems](problems/2026-11-05-gom-package-imports.md)。
  対応（wave11 wording-hygiene）: spec §5/§7 に定義を追加 — 束縛名はパス
  末尾要素、`import alias "path"` / `import go f "fmt"` の別名は
  ファイルローカル、`.gomi` 内 import はインターフェース自身のスコープ
  （公開型は完全 import path で記録され利用側は引き継がない）。grammar.ebnf の
  PROVISIONAL タグ除去。残るずれは別項目（生成 import の別名付与条件、
  interface-only 循環の診断コード — いずれも本ファイル末尾に登録）。
  参照: [decision](decisions/2026-11-06-gom-import-alias-and-gomi-imports.md)、
  [検証](sketch/2026-11-06-import-alias-and-gomi-imports-verification.md)。

- [x] **兄弟ファイルで同名 `test` ブロックは Go 側で重複シンボルになる**:
  パッケージ単位コンパイルで `gomEq*`/`tmp*` 系はファイルタグで回避するが、
  `test "name"` 由来の `func TestX` は無修飾のため、2 ファイルに同名 test が
  あると生成コードの `go build` が重複定義で失敗する（Gom 診断ではない）。
  対応: `core.UnitScope.Tests` が兄弟ファイルの test base name を記録し、
  衝突する名前だけファイルタグ（fnv32a of path、`pkgTmp` と同じ規約）付きの
  `TestX_<tag>` になる。衝突しない名前は無修飾のまま。
  参照: [decision](decisions/2026-11-05-test-name-file-tag.md)、
  [core/names.go](../internal/core/names.go)、
  [検証](sketch/2026-11-05-v6-residual-verification.md)。

- [x] **兄弟ファイルのトップレベル `let` 分解・ワイルドカードが生成 `var tmpN` で衝突する**:
  lower の `tmp()` はファイルタグを持たず、`let _ =` / `let (a,b) =` が 2 ファイルあると
  `gom build` は成功するが生成 Go パッケージが `tmp1 redeclared` でビルド失敗した
  （V-6 最終レビューで検出）。
  対応: package-scope の一時変数は `pkgTmp()`（`tmp<N>_<fnv32a(path)>`、`eqMark` と同型）で
  発行し、関数本体の一時変数は従来の `tmp()` のまま。decision の「`tmp*` はファイルタグを
  持つ」記述も併せて実態通りに修正済み。
  参照: [lower.go](../internal/lower/lower.go) (`pkgTmp`)、
  [テスト](../internal/build/files_test.go) `TestCompileFilesTmpVarsDontCollide`、
  [decision](decisions/2026-11-05-package-compilation-unit.md)。

- [x] **`gom build` が E0601（`.gomi` 不整合）でも `.go` を書き出す**: `checkInterfaces` は
  ファイルごとの codegen の後に走るため `r.Output` は既に設定済みで、exit 1 ながら出力は
  書かれる（サマリには正直に列挙される）。F3 のユニット原子性（失敗したユニットは出力を
  出さない）との整合が取れていない。
  対応: `checkInterfaces` が失敗した package group の全 result を返し、
  `runBuild` がその出力を書き出さない（E0601/E0603 いずれも。パッケージ単位で
  all-or-nothing、他ディレクトリのクリーンなパッケージは書き出す）。
  参照: [decision](decisions/2026-11-05-interface-failure-withholds-output.md)、
  [iface.go](../cmd/gom/iface.go)、[cli.go](../cmd/gom/cli.go)。

- [x] **exported `let foo` と `type Foo` が生成 Go で同名 `Foo` になる**: 単一ファイルでも
  再現（pre-existing）。export 値名と型名が大文字名前空間を共有し dedup されない。
  対応: codegen が型名を先に `Foo` として確保し、値シンボルは unit 全体を
  (emitted base, Gom name) の canonical 順で確保する — `let foo` + `type Foo` は
  `var Foo1 Foo = Foo{...}` になる（単一・複数ファイルとも）。
  さらに `.gomi` member が dedup される衝突は E0607 で拒否する: dedup 済み名は
  importer が綴れない（`lib.foo` は `lib.Foo` に emit され、型や先勝ちの値を指す）。
  `iface.Check` が package surface 上で codegen の確保順を replay し、先勝ちの
  claimant（impl 型・private を含む先の値）がいる interface member を報告する。
  importer 側にも網を置いた: `.gomi` loader が member 名と `core.ExportName` が
  衝突する member symbol に `EmitClash` を付け、resolve が参照位置で E0607 を
  出す — member テーブルに見える衝突（type Foo + let foo）は宣言側未検査でも
  誤参照しない。
  参照: [decision](decisions/2026-11-05-exported-value-vs-type-name.md)、
  [codegen/gen.go](../internal/codegen/gen.go) `indexDecls`、
  [iface/compare.go](../internal/iface/compare.go) `checkEmittedNames`、
  [gomimport/loader.go](../internal/gomimport/loader.go)、
  [resolve/diags.go](../internal/resolve/diags.go) `emitClash`。

- [x] **`.gom` 実装 import の循環が `go build` まで持ち越される**: `.gomi` 同士の
  循環はローダが検出していたが、`.gom` ファイルの `import "path"` 相互・推移的・
  自己循環はコンパイルを通り、生成 Go パッケージが "import cycle not allowed" で
  落ちるだけだった（package-compilation-unit decision の deferred boundary）。
  対応: `gomimport.Loader` が entry パッケージ起点で `.gom` import 辺を
  deterministic DFS し、`resolve.ImportCycleError` を E0606 として import パス
  span に報告（`data.cycle` に連鎖）。`.gomi`→`.gom` の逆向き参照は辺に含めない
  （interface の参照はコード依存を作らない）。cycle の verdict は発見した
  循環の構成員（`implCycleSet`）にのみ適用する — 循環外のパッケージへの
  clean import は通常どおり load され、誤って E0606 を報告しない。
  参照: [decision](decisions/2026-11-05-gom-implementation-import-cycles.md)、
  [loader](../internal/gomimport/loader.go) `visitImpl`、
  [検証](sketch/2026-11-05-v6-residual-verification.md)。

- [x] **Float 型の巨大整数リテラルが eval で失敗し生成 Go では動く**:
  `let m: Float = 99999999999999999999`（int64 超）は eval の `litValue` が
  `strconv.ParseInt` を Float 判定より先に呼ぶため CodeInternal "invalid int
  literal" で失敗するが、生成 Go は `float64(...)` を出してコンパイル・実行
  できる（exotic、Wave 5 hardening レビュー指摘）。
  対応: `isFloatCon` 時は `ParseFloat` → `big.Int.SetString` で評価
  （codegen の `float64(text)` と一致）。検証: `eval_test.go` 回帰 +
  `compare_test.go` の `float_annotated_huge_int_literal`。
  参照: [lit.go](../internal/eval/lit.go) `litValue`。

- [x] **`Go.conv` の `gomOnly` 判定が修飾名 `Qual` を見ない残余の不健全性**:
  `Con{Qual:"geom",Name:"Int"}`（foreign ADT が builtin と同名）は名前検査で
  「未証明」に倒れ、`*types.Go` fallback が `Go.conv <Go handle> : geom.Int`
  を受理しうる（pre-existing、regression ではない — 旧 shape 規則でも受理）。
  `t.Qual == ""` で絞ると `list.List[T]` 表記（qualified stdlib List は
  真に変換可能）を誤拒否するため、真の「Gom 側型か」の答えが要る。
  対応: `convOK` が `tyCons`（ファイル宣言 + `registerForeignTypes` の外部宣言）を
  宣言 oracle として任意の深さで走査する `containsGomDecl` に置き換え、shadowed
  builtin・入れ子の `type Foo`・修飾 Con を `*types.Go` fallback の前に一律拒否
  （`type Int` 隣接の `fs.FileMode → Int` が生成 Go で `Int(x)` 不可を再現→E0507 化を確認）。
  参照: [expr.go](../internal/check/expr.go) `convOK`、
  [検証](sketch/2026-11-06-check-residuals-verification.md)、
  [fixture](../testdata/spec/E0507_go_conv_shadowed_handle.gom)、
  [unit test](../internal/check/check_go_test.go) `TestConvOKQualifiedGomDecl`。

- [x] **`for` の shadowed-builtin E0415 一覧に `SendChan` がない**:
  `checkFor` はファイルローカルの `type List`/`Chan`/`RecvChan` を E0415 で
  報告するが `type SendChan` は一覧に含まれず、shadowed `SendChan` 上の
  `for` は素の mismatch になる（pre-existing、Wave 5 hardening レビュー指摘）。
  対応: `checkFor` の一覧に `SendChan` を追加（fixture
  `E0415_for_local_sendchan`）。併せて select recv/send arm にも
  shadowed-builtin 分岐を追加し E0415 ③ を解消（P5-2）。
  参照: [expr.go](../internal/check/expr.go) `checkFor`。

- [x] **`metasIn(want)` の quiet 化は共有 want の後続 mismatch を抑制しうる**:
  `Chan.close (Chan.recvOnly ch)` の E0407 カスケード削減のため、unify 失敗時に
  want 内の全未束縛メタを quiet にする（旧 `markQuiet(want)` は生のメタにのみ
  効いた）。コンパウンド want（`SendChan ?a` 等）への拡大で、同じ未解決 want
  オブジェクトを複数の conform 位置（if/match/select の兄弟腕）が共有すると、
  最初の失敗で quiet 化されたメタ経由で 2 腕目以降の正当な E0401 が
  `mentionsQuiet` に握り潰されうる — 例: `g (if c { 1 } else { "s" })` の
  else 腕。
  対応（wave14 hygiene）: conform 位置（`conformExpr`/`chanDirConv`）の
  失敗マークを新 flag `metaRec.silent` に分離 — quiet と同じく E0407・
  generalize・flag 伝播は抑止するが `mentionsQuiet` には数えない。
  兄弟腕の mismatch は報告されるようになった（同時に握り潰されていた
  `Option ?1` vs 戻り型の E0401 も顕在化）。quiet は quietMeta 生まれの
  回復メタ専用として維持。
  参照: [expr.go](../internal/check/expr.go) `conformExpr`/`chanDirConv`、
  [unify.go](../internal/check/unify.go) `markSilent`、
  [fixture](../testdata/spec/E0401_silent_want_sibling.gom)（再現 + 兄弟腕双方の
  E0401 を pin）。

- [x] **E0401 の mismatch メッセージが未解決メタを `?n` で綴る**: quiet 化された
  メタを含む型が「expected SendChan ?3, got RecvChan ?4」のように内部名の
  まま表示される（P5-2 `close`/`recvOnly` 例で観測）。診断品質の残差。
  参照: [fixture](../testdata/spec/E0401_close_of_recvonly.expected.json)。
  対応: `types.Display` + `metaNamer` で診断ごとに未解決メタを `?1, ?2, ...`
  へ再採番（occurs bind・mismatch・missing-member の E0401 系に適用。
  [type.go](../internal/types/type.go) `Display`、[unify.go](../internal/check/unify.go)
  `metaNamer`）。残件: E0407/E0409/E0801 の message/`data["type"]` は
  依然 `String()` 由来の raw mint ID を出しうる（下記「`?n` 以外の残存 raw meta」）。
  残件追記（wave18 lane4）: sibling の `.String()` サイト — E0508・E0413・
  E0416・W0501・W0502・W0701・W0702 — も同じく `types.Display`+`metaNamer`
  に掃き出し済み（E0417 の `judgeT` は `litRange` 由来の具象で安全なため未変更）。

- [x] **W0701/W0702 lint の捕捉範囲外**: `let mk = Chan.make` のエイリアス経由は
  callee シンボル一致を外れ W0701 を逃げる。`Task.spawn` の thunk 捕捉・
  クロージャ経由の捕捉（`let f = fn () -> r; go { f () }`）は値の可変性が
  型に現れず W0702 を逃げる。decision の scope-out として記録済み。
  参照: [decision](decisions/2026-11-04-mutable-sharing-lint.md)、
  [lint.go](../internal/check/lint.go)。
  対応（wave18 lane4・W0701 半分）: `lintAliases`/`lintCallee` で
  `let x = <symbol>` の値エイリアスを辿る callee 解決を導入 —
  W0701・W0501・W0502 が alias 経由でも発火（W0501/W0502 のゲートは
  `CallGo` から解決 callee の `IsGo` へ）。W0702 のクロージャ捕捉は
  callee 同一性とは別問題なので scope-out を維持。
  [decision](decisions/2026-11-18-lint-callee-alias.md)、
  [fixture](../testdata/spec/W0701_chan_mutable_elem.gom)（`mk`/`mk2`
  の多段 alias）、[fixture](../testdata/spec/W0502_errors_as_target.gom)。
  再評価（wave19 lane4）: `lintAliases` は `let sym = <whole symbol>` の
  sym→sym 写像で `let f = fn () -> r` の Lambda 値は拾わない。実現経路は
  ある — sym→let値（Expr）写像に拡げ、`go` 本体で捕捉される sym の let値が
  Lambda ならその自由変数の型を `containsMutable` にかける（seen 集合で
  間接参照を bounded に追う）— が、間接参照を1段以上追うと共有を「起き
  うる」と警告するヒューリスティックとして誤検出面が広がる。scope-out は
  維持し、有効化の道筋だけここに記録する。

- [x] **ネスト `go` で同一位置に W0702 が 2 件重複出力される**: 外側・内側の
  `go` 境界がそれぞれ同一の捕捉を報告し、同一スパン・同一メッセージの
  警告が 2 件になる。各 boundary が別の共有イベントという解釈で採用済みだが、
  ユーザーからは判別不能 — boundary を特定する `data` を持たせる余地がある
  （P5-2 レビュー nit）。
  参照: [fixture](../testdata/spec/W0702_go_capture_mutable.expected.json)。
  対応: `goWarned` の `reported` set でスパン単位に dedupe（[lint.go](../internal/check/lint.go)）。
  異なる使用箇所は引き続き個別に警告される。

- [x] **`rune` → `Char` 表記と実装（`Int32`）のずれ**: spec の型対応は
  `rune`/`Char` を書くが、goimport の basicType は `types.Int32` → `Int32`
  に写し、 untyped rune リテラルのみ `Char` になる（`unicode.IsUpper` で実測、
  `Char` とは `Go.conv` が要る）。
  対応（wave11 wording-hygiene）: spec §8.3 を実装に合わせ修正 — `rune`
  （=`int32` 別名）は `Int32` に読まれ、`Char` は `'a'` リテラル・型なし
  rune 定数・`Go.conv` で得る旨を明記。`Char ↔ Int32` の `Go.conv` 摩擦と
  `byte` 類似問題は problems file に残件として記録。
  参照: [spec 8.3](spec.md#83-型の対応)、
  [problems](problems/2026-11-06-rune-char-correspondence.md)。

- [x] **`Go.Map` に操作がない**: `builtinGoMembers` は `conv`/`Slice`/`Map` の
  型名のみで、`Go.Map.make` 等の操作は E0201。`Go.Map` を持つ Go API は
  実質使えない（P3-7 監査で判明、TODO に task 登録済み）。
  対応: ctor-table 経路の `Go.Map` メンバーテーブルで `make`/`get`/`set`/
  `delete`/`length`/`to_list` を追加（rt バック）。nil map は Go のまま、
  非 comparable key は E0508。
  参照: [decision](decisions/2026-11-05-go-map-ops.md)、
  [検証](sketch/2026-11-05-p3-7-interop-ops-verification.md)、
  [builtin.go](../internal/stdlib/builtin.go)。

- [x] **3+ 戻り値の Go 関数は非公開だが spec は arity 上限を書いていない**:
  spec 8.3 は tuple 戻り値の行だけで、実装は 3 つ以上の結果を持つ関数を
  E0501 で隠す（`strings.Cut` 等。P3-7 監査で判明）。spec 文言を足すか
  N-ary 対応かの判断が残る。
  対応（wave11 wording-hygiene）: spec 側に上限を明記（§8.3 対応表の直下と
  §8.4 admission list — 3+ 結果は公開されず `extern` でも E0509 で救えない）。
  N-ary 対応自体は未実装のまま（open-questions 側の未決事項）。
  解消（wave20 lane 1）: 3+ 結果を N-ary 写像で公開 — 末尾 `error` は
  `Result (Tuple) GoError` に、それ以外はタプルに写す（上限 8 結果）。
  `Go.FuncN` の結果 arity も 0..8 に拡張。
  参照: [decision](decisions/2026-11-18-nary-go-results.md)、
  [spec 8.3](spec.md#83-型の対応)、[spec 8.4](spec.md#84-extern上書き専用)、
  [fixture](../testdata/spec/ok_extern_nary_views.gom)。

- [x] **`[]T` を in-place 変更する Go 関数はコンパイルして無音 no-op になる**:
  `sort.Strings` 等は境界でコピーされる List/Slice 規則の帰結として呼べて
  しまうが呼び出し側の値は変わらない。spec としては正しいが無意味 — lint
  警告か `Go.Slice` pun 規則の明文化が要る（TODO に task 登録済み）。
  対応: W0501 lint で警告化 — Unit 結果 + コピーされる `List` 系引数で発火。
  素の `Go.Slice`（verbatim 経路）は沈黙、`Go.Slice`→`Go.Slice` は逃げ道。
  `signal.Notify` 系は文書化済みの偽陽性。
  参照: [decision](decisions/2026-11-05-go-mutation-warning.md)、
  [lint.go](../internal/check/lint.go) `lintGoSliceCopy`、
  [fixture](../testdata/spec/W0501_go_slice_copy.gom)、
  [problems（解消済み）](problems/2026-11-05-go-param-mutation-noop.md)。

- [x] **`gom test` に `go test` フラグ透過がない**: `gom test` は内部で
  素の `go test` を呼ぶため生成コードを `-race` 等で検証できない —
  P5-3 の race 検証は生成物を手動で `go test -race` に掛けて代替した。
  検証基盤の穴（TODO に task 登録済み）。
  対応: `gom test -- FLAGS` で最初の `--` 以降を `go test -json` へ
  verbatim 透過（decision 採用、`TestTestGoFlagPassthrough` でピン留め）。
  参照: [decision](decisions/2026-11-05-gom-test-go-test-flags.md)、
  [検証](sketch/2026-11-05-gom-test-go-test-flags.md)、
  [test.go](../cmd/gom/test.go)、[gotest.go](../internal/build/gotest.go)。

- [x] **spec 12 節は panic 出力を「2 部構成」と限定なく書くが、実装は
  解決フレーム 0 件なら単一部のまま返す**: `renderTrace` は `.gom` 位置へ
  解決できるフレームが 1 つも無い出力（ツールチェーン・手書き Go だけの
  スタック）では rendered==raw となるため raw をそのまま返す。fail-soft で
  妥当な挙動（design.md §4.8 に記載済み）だが、spec の文言とはずれている。
  `-q` でも同じ（全未解決なら raw が返る）。
  対応（wave11 wording-hygiene）: spec §12 を実装どおりに修正 — 2 部構成は
  「少なくとも 1 フレームが `.gom` 位置に解決される場合のみ」の条件付き
  （design.md §4.8 準拠、`-q` 注記も追随）。
  参照: [spec 12](spec.md)、[design](design.md)。

- [x] **未 clean な `.gomi` 入力パスが `gomiInputs[want]` を外れて
  `.gomi` が二重にコンパイル・診断が二重に出る**: `iface.go` の
  `gomiInputs` が入力パスをそのままキーにするため、
  `gom check pkg/../pkg/ex.gomi pkg/a.gom` のような入力で
  `filepath.Join` が組む clean な `want` キーに一致せず、
  `os.ReadFile`+`compileInput` のフォールバックに落ちて同じ
  `.gomi` が二度コンパイルされ、その診断（例: 未定義型の E0201）
  が入力スペリングと clean スペリングの 2 件として出る
  （pre-existing。check/build/test 全経路に影響。
  初版の登録は「`filepath.Dir` 未 clean で `.gom` グループが
  分裂する」と書いていたが、`filepath.Dir` は内部で Clean する
  ため `.gom` 側のグループ化は常に正しかった — 実際の穴は
  `.gomi` 入力キーの方。wave7 gomtest レビューで発見、
  wave8 レビューで機構を訂正）。
  参照: [iface.go](../cmd/gom/iface.go) `checkInterfaces`、
  [cli.go](../cmd/gom/cli.go) `compileInputs`。
  対応: `gomiInputs` のキーと `dirCensus` の `byPath`（glob 結果の
  clean スペリングと照合する側）を `filepath.Clean` して正規化。
  `cmd/gom` の `TestCheckUncleanGomiInput` が未 clean `.gomi`
  入力で診断が 1 件だけ出ることを pin（main では 2 件に重複）。
  `TestCheckInterfaceEquivalentPaths` /
  `TestTestInterfaceEquivalentPaths` は従来通り正しかった
  `.gom` グループ化を pin する。

- [x] **eval は整数演算を型幅に関係なく int64 で計算する**: spec 3.3 は
  `Int32` が 32 ビットで wrap すると定めるが、eval の `VInt` は常に int64
  （`eval.go` の算術は `l.N + r.N` をそのまま返す）。`fn f (x: Int32) -> Int32 =
  x + 1` を `2147483647` に適用すると eval は `2147483648`、生成 Go（`int32`）
  は `-2147483648` を返す。生成コード側は spec 通りで、eval を型幅 aware に
  する必要がある（pre-existing — per-operation 数値意味の spec 文言追加で
  顕在化。Int32 の `%`・`MinInt32 / -1`・単項 `-` も同じ制限）。
  参照: [spec 3.3](spec.md#33-型推論の範囲)、[eval](../internal/eval/eval.go)、
  [decision](decisions/2026-11-05-numeric-arithmetic-per-operation.md)。
  対応: 演算位置の静的被演算子型で幅を引く方式を採用 — `VInt` は
  sign-extended 済み canonical 値の不変条件を持ち、`evalPrim`/`evalUnary`/
  `litValue` が幅に正規化して int64 で計算・wrap する
  （[decision](decisions/2026-11-05-eval-int-width-aware-ops.md)、
  [検証](docs/sketch/2026-11-05-eval-int-width.md)、
  差分テスト `int32_width_arith`/`int64_min_literal`）。ホスト注入 VInt は
  pre-normalized 前提（eval doc.go 契約参照）。

- [x] **`EscapeCall`/`EscapeResult` のスパン規約が unguarded/guarded で揃っていない**:
  P2-4c で unguarded 融合側は `lv.Y.Span()`（ステップ operand）に統一したが、
  guarded 側 `escapeStepPayload` は `e.Sp` を使う。`//line` の指す位置にのみ
  影響、動作は無害（P2-4c+P5-3 レビュー nit）。
  参照: [expr.go](../internal/lower/expr.go) `pipeRest`/`escapeStepPayload`。
  対応: `escapeStepPayload` 全 5 箇所を `e.Y.Span()`（ステップ operand）に統一
  （`try` 自体の `e.Sp` は別規約として維持）。`testdata/golden/result_pipe.gom`
  の `parseWrapped` が行 13/14 の `//line` を pin。

- [x] **`@tailrec` R4 の直接参照グラフは file-local で兄弟経由の相互再帰を見逃す**:
  `checkInitCycles`（E0907）と同型の file-local 制限 — 相互再帰が *兄弟*
  ファイルの関数・let 経由で閉じると E0904 をすり抜ける。修正方向は同じ:
  R4 のグラフをユニット `Decls` 上に構築する（wt/initorder-small の
  package-wide 化と同形）。
  参照: [decision Consequences](decisions/2026-11-05-package-initialization-order.md)、
  [initcycle.go](../internal/lower/initcycle.go) `checkTailRec`/`tailrecNeighbors`。
  対応: `CheckTailRecMutual` がユニット全ファイルの `Decls` 上にグラフを構築
  （[tailrec.go](../internal/lower/tailrec.go)）。`Compile`/`CompileFiles`/`lower1`
  全経路で配線済み。`a.f → b.g → a.f` と兄弟 `let` 経由を driver test が pin
  （[files_test.go](../internal/build/files_test.go)）。

- [x] **`Go.conv` の `Go.Slice T ↔ List T` がコピーしない**: spec 8.4 は（[decision](decisions/2026-11-04-goconv-list-slice-copies.md) で）コピーすると定めたが、実装は `list.List[T](xs)` へのキャスト（pun）のまま。上の Go slice 項目の追記を参照。実装は [TODO](../TODO.md)。
  対応: `convKind` が `goConvKindOf` を先に照会し、同要素のスライス対は
  `ConvSliceToGo`/`ConvSliceFromGo`（`list.FromSlice`/`.ToSlice()`）を返す。
  数値・named・チャネル方向の変換は従来のフォールバックで不変。
  参照: [expr.go](../internal/lower/expr.go) `convKind`/`goConvKindOf`、
  [golden](../testdata/golden/go_conv.golden.go)、
  [検証](sketch/2026-11-05-go-slice-ops-verification.md)。

- [x] **要素型の異なる `Go.conv` `Go.Slice T ↔ List U` は依然 pun のまま**:
  `convOK` の oracle は Go-convertible な対を受理するが、`goConvKindOf` の
  スライス対は要素の `types.Equal` を要求するため、`Go.Slice Int64 →
  List Int`・`Go.Slice Int32 → List Char` のような表現等値の異要素対は
  `ConvNamed` → `list.List[T](xs)` の pun に落ちる — Go.Slice 経由の
  mutation が List に届く、コピー化で潰したクラスと同型の穴。暗黙の境界
  （`sliceConv`）は要素の等値を要求するため `Go.conv` のみが到達経路
  （main 由来、コピー化ブランチの適用範囲外。wave7 slice-ops レビューで発見）。
  対処案: `convOK` で要素不一致対を拒否するか、`goConvKindOf` で
  表現等値の要素対もコピー扱いにする。
  参照: [check/expr.go](../internal/check/expr.go) `convOK`、
  [lower/expr.go](../internal/lower/expr.go) `goConvKindOf`、
  [boundary.go](../internal/goimport/boundary.go)。
  対応: 前者を採用 — `convOK` の `sliceListPair` が一方の `List` と他方の
  `Go.Slice` の要素を `types.Equal` で比較し、不一致は oracle に回す前に
  E0507 とする（同要素ペアのコピー変換と `Go.Slice↔Go.Slice` の verbatim
  pun は不変。ネストした要素の不一致も同じ判定）。
  参照: [decision](decisions/2026-11-05-goconv-slice-list-element-mismatch.md)、
  [検証](sketch/2026-11-05-goconv-slice-list-element-mismatch.md)、
  [fixture](../testdata/spec/E0507_go_conv_slice_elem_mismatch.gom)。

- [x] **W0501 がインライン `Go.conv e : Go.Slice T` 引数を見逃す**:
  `helper.Mutate (Go.conv xs : Go.Slice Int)` のような「コピーを作って
  そのまま渡す」引数は `Ascribe{Conv:true, Slice:false}` のため lint の
  剥がし条件（`as.Slice`）に合わず、`Go.Slice` verbatim として沈黙する。
  `Go.conv` がコピー化した今、この形は真の no-op — 到達条件は狭い
  （extern `Go.Slice` param + インライン conv 引数）が記録に値する
  （wave7 slice-ops レビュー。let 束縛版は値が生きるので沈黙が正しい）。
  参照: [lint.go](../internal/check/lint.go) `lintGoSliceCopy`、
  [check/expr.go](../internal/check/expr.go) `convOK`。
  対応: `lintGoSliceCopy` が Conv な Ascribe を剥がし、剥いだソースが
  builtin `List` ならコピー引数として警告（`Go.Slice` ソースの verbatim
  pun・let 束縛の `Go.Slice`・読み取り専用呼び出しは従来通り沈黙）。
  [fixture](../testdata/spec/W0501_go_slice_copy.gom) にインライン変換の
  warn ケースと verbatim pun の沈黙ケースを追加。

- [x] **CLI では extern の照合（E0509）が走らない**: spec 8.4 は extern の宣言を生の Go シグネチャと照合し、合わなければ E0509 とする。
  `skills/` のスニペット検査（`goimport.Loader` を直接 `Sigs` に渡す）では `fn New (a: Int) (b: Int) -> GoError` のような arity 不一致が E0509 になるが、
  `gom check`/`gom build` は `gomimport.Loader` を `Sigs` に渡し、これが `check.ExternSource`（`BindExtern`）を実装していないため素通りし、生成・実行まで通る。
  参照: [spec 8.4](spec.md#84-extern上書き専用)、[実装](../cmd/gom/cli.go)、[extern-override-binding](decisions/2026-11-03-extern-override-binding.md)。
  追記（wave8）: 従来の記録例 `fn New(text: String) -> GoError` は lone `error` の
  宣言ビュー実装で受理されるようになったため例を arity 不一致に差し替え。
  安全性は `lower` の `goResultsOf` フォールバックが宣言型から同じ shape を分類する
  ため保たれるが、**宣言 arity のずれは救えない**（`fn Remove (n: Int) -> GoError`
  は `os.Remove(int64)` を生成 → go build 失敗に回帰）。宣言ビューが codegen を
  形作るようになった分、この gap の影響面は広がった（wave8 error-boundary
  レビュー F-5）。
  対応: `gomimport.Loader` に `BindExtern` を追加 — 既存の `MethodOf` /
  `InterfaceAssignable` と同じく `Config.Sigs` の `check.ExternSource` への転送で、
  未実装・未設定の場合は空応答で checker の宣言どおりフォールバックを維持。
  `go list` を走らせる面が Go 側のみで留まるため loader fork は不要。
  CLI ドライバ回帰 [TestCheckExternBinding](../cmd/gom/cli_test.go) は
  `gom check` が arity 不一致の extern を `error[E0509]` で落とし、修正前は
  `success` を返していたことを検証（実測: 転送を外すと exit 0）。

- [x] **E0407/E0409/E0801 の message/`data["type"]` が raw meta ID を出しうる**:
  `types.Display`/`metaNamer` による `?n` 再採番は E0401 系（occurs bind・
  mismatch・missing-member）にのみ適用。`unify.go` の E0409/E0407 報告と
  `check.go` の E0801 は依然 `String()` 由来の内部 mint ID を綴りうる。
  同じ `metaNamer()` を診断ごとに新規に作って適用するだけで揃う
  （wave7 lower-residuals レビュー residual-2）。
  参照: [unify.go](../internal/check/unify.go)（E0407/E0409 報告箇所）、
  [check.go](../internal/check/check.go)（E0801 報告箇所）。
  対応: E0409（satisfies・finalize 両箇所）・E0407・E0801 が診断ごとの fresh
  `metaNamer()` で `types.Display` するよう変更。fixture
  [E0409_eq_open_meta](../testdata/spec/E0409_eq_open_meta.gom)・
  [E0801_test_body_open_meta](../testdata/spec/E0801_test_body_open_meta.gom) 追加。
  残件解消: E0701 の Meta arm（ほか 2 報告箇所）も `types.Display` + fresh
  `metaNamer()` に統一（fixture
  [E0701_go_body_open_meta](../testdata/spec/E0701_go_body_open_meta.gom) で
  `?1` を pin）。さらなる残件: E0402/E0403（E0410/E0411 の可能性も）が
  同クラス — wave9 small-bugs レビューで発見、TODO 参照。

- [x] **E0904 の `through`/`path` が隠し `tmpN_xxxx` VarDecl 名を出しうる**:
  `tailrecCycle`/`tailrecPath` は生の `sym.Name` を使うため、`let (g, _) = ...`
  の分解で mint される隠し VarDecl が `data["path"]`・最小名選択の `through`
  に漏れる（`E0904_tailrec_var_destructure.expected.json` で実測）。隣の
  E0907 は `nodeName`/`DiagName` でこれを防いでいる — R4 側も同じ機構を
  再利用すればよい（wave7 lower-residuals レビュー residual-1。pre-existing
  だが今回書き換えた領域なので記録）。
  参照: [tailrec.go](../internal/lower/tailrec.go) `tailrecCycle`/`tailrecPath`、
  [initcycle.go](../internal/lower/initcycle.go) `nodeName`、
  [fixture](../testdata/spec/E0904_tailrec_var_destructure.expected.json)。
  対応: `CheckTailRecMutual` が `vars` を渡し、`nodeName`/`DiagName` で描画。
  上記 fixture は `tmp1_b96eea0a` → `let (g, _)` に更新済み。

- [x] **check が整数リテラルの範囲を検査しない**: `let n : Int32 = 3000000000`
  は型検査を通るが、生成される `var n int32 = 3000000000` は Go が build
  できない。定数畳み込み回避（litFoldDiverges）で `0 - 2147483648` も
  `tmp - 2147483648` に落ちるため裸の `2147483648` リテラルでも同様。
  受理したプログラムが build 不能になる確定済みのずれ。解消方向（Go 型範囲
  要求で拒否するか、wrap 実体化するか）は spec が沈黙しており決定が要る
  （wave7 int32-eval 検証中に発見）。
  参照: [problems](problems/2026-11-05-int-literal-range-check.md)、
  [check/pat.go](../internal/check/pat.go) `litType`、
  [codegen/decl.go](../internal/codegen/decl.go) `varDecl`。
  対応: Go の定数モデルに揃えて拒否する方を採用 — `pendingLit` が式・
  パターンの整数・float リテラルを記録し、`finalize` の
  `revisitLitRanges` が既定後の静的型（単項 `-` の直接の被演算子は符号込み、
  `Go.conv` の直接の被演算子は変換先）で範囲判定、範囲外は E0417。
  eval の wrap 実体化は到達不能の防御分岐になった。
  参照: [decision](decisions/2026-11-05-int-literal-range-check.md)、
  [検証](sketch/2026-11-05-int-literal-range-check.md)、
  [fixture](../testdata/spec/E0417_int_lit_range.gom)、
  [ok fixture](../testdata/spec/ok_int_lit_boundaries.gom)。

- [x] **`Go.conv` のリテラル被演算子は named Go 型の変換先で範囲判定を skip する**:
  `revisitLitRanges` は `Go.conv` の直接のリテラル被演算子を変換先で判定するが、
  変換先が named Go 型（`os.FileMode` のような `Qual != ""` の整数 named 型）だと
  `litRange` が非対応でリテラル自身の型にフォールバックする。そのため
  `Go.conv 5000000000 : os.FileMode` は受理されるが、生成される
  `fs.FileMode(5000000000)` は定数変換の範囲外で Go が build できない
  （E0417 レーン実装中に実測）。float リテラルでも同じ抜けがある:
  `Go.conv 1.5 : time.Duration` はリテラル自身の `Float` 判定に
  フォールバックして `1.5` が表現可能なため受理されるが、生成される
  `time.Duration(1.5)` は非整数の定数変換で Go が拒否する
  （`Go.conv 1e100 : time.Duration` も同様 — wave8 レビュー後の
  float→整数変換対応でも builtin 変換先のみが届く範囲）。
  named 型の基礎幅は oracle（`goimport.Loader`）
  側の知識なので、oracle に underlying-kind を引く照会を足すか、
  lowering で定数被演算子を型付き変換に逃がす必要がある。
  参照: [expr.go](../internal/check/expr.go) `litRange`/`markLitConv`、
  [decision](decisions/2026-11-05-int-literal-range-check.md)（残余として記録済み）。
  対応: oracle 経路を採用 — `check.UnderlyingSource` プロトコルを追加し
  `goimport.Loader.GoUnderlyingKind` が named 型の underlying `BasicKind`
  を返す。`litRange` はその幅・符号で判定（unsigned は `[0,2^bits)`、
  float32 は 32bit 判定、`LitChar` も監視）。非 Basic underlying
  （struct/interface/func/complex/string/bool）は従来どおりリテラル自身の
  型で判定にフォールバック。fixture
  [E0417_go_conv_named_target](../testdata/spec/E0417_go_conv_named_target.gom)・
  [ok_go_conv_named_boundaries](../testdata/spec/ok_go_conv_named_boundaries.gom)、
  [検証](sketch/2026-11-05-goconv-named-target-lit-range.md)。
  なお `let a : os.FileMode = 5000000000`（注釈位置）は従来どおり E0401 —
  リテラル自身の型は num 制約メタで `*types.Go` になれない既存仕様。

- [x] **`(error, error)` 系の結果で先頭の nil-able `error` が `Ok` ペイロードに
  検査なしで入る**: `func F() (error, error)` の派生写像は
  `Result GoError GoError` / `GoResultsErr` になり、`resultFromGo`（emit.go）
  は Ok 側 payload に `convOf` のみで nil 検査を置かない。第 1 結果が nil
  error のとき nil `GoError` が `Ok` に紛れ込み、`e.Error()` で Go 側
  nil-interface panic する。lone `error` の宣言ビュー（`Option GoError` 相当を
  Ok 側 payload に与える余地）で閉じられる同族の穴だが、
  [error-result-bindings](decisions/2026-11-05-error-result-bindings.md) は
  `(T, error)` 形状を明示的に対象外としている（pre-existing、wave8
  error-boundary レビュー F-4 で顕在化）。
  参照: [goimport/mapping.go](../internal/goimport/mapping.go) 派生写像、
  [codegen/emit.go](../internal/codegen/emit.go) `resultFromGo`。
  対応: [decision](decisions/2026-11-05-error-pair-ok-payload.md) を採用 — 派生
  ビューは `Result (Option GoError) GoError`（`nil` は `Ok None`）、宣言による
  `Result GoError GoError` は never-nil の契約として `NilGuard` で境界検査、
  `(T, error)` 上の `Result (Option T) GoError` 宣言を nil 許容な第 1 結果
  （`*T`/`error`）に限り許容（`ConvOptNil` で物質化）。spec 8.3/8.4 を更新。
  [検証](sketch/2026-11-05-error-pair-ok-payload-verification.md)。

- [x] **spec 8.5 の「両方向ともコピーする」は Gom 自身の呼び出し側にしか
  適用されず、生成 API 面（8.7）では `list.List[A]` が verbatim に渡る**:
  boundary-aliasing 検証で実測 — `fn echo (xs: List Int) -> List Int` の
  生成形は `func(xs list.List[int64]) list.List[int64] { return xs }` で
  呼び出し側のバッキングがそのまま出入りし、`List` を返す生成 API も
  コピーしない（Go 側の `out[0]=9` が次の Gom 呼び出しに届く）。spec は
  コピー規則のスコープを「Gom が Go を呼ぶ位置」に限定するか、生成 API
  の入口・出口にも defensive copy を置くかのどちらかを書く必要がある
  （コストのトレードオフ。wave8 boundary-aliasing 検証で確認）。
  参照: [spec 8.5](spec.md)、[spec 8.7](spec.md)、
  [検証](sketch/2026-11-04-boundary-aliasing-hypotheses.md)、
  [fixture](../testdata/gocall/boundary/boundary_test.go)。
  併記: 同じ面で `List (Go.Slice Int)`（`[][]int64` field の読み取り結果）
  は「不変の綴りの List が可変 Go 要素を保持する」形になり、`List` は
  不変という記述は要素単位の留保が要る。
  対応: 文言契約で閉じた — 8.5 のコピー規則は Gom のコード内で `[]T`↔`List`
  の view が切り替わる位置に限定すると明記し、生成 API 面はコピーせず
  8.7 の Go 側契約（要素書き換え・`let` 再束縛は契約違反、診断なし）と
  した。`List (Go.Slice Int)` の要素留保は 8.5（コピーは 1 段目）と
  3.1 の `List a` 行に記載。
  [decision](decisions/2026-11-05-boundary-mutation-contract.md)、
  [検証](sketch/2026-11-05-boundary-mutation-contract-verification.md)。

- [x] **`.gomi` で export した `let` は Go 側から再束縛できる書き換え可能な
  package var になる**: spec 7 はトップレベルの `let` を「定数」として
  説明するが、生成コードは `var Shared list.List[int64]` であり、Go の
  テストから `boundary.Shared[1] = 42`（要素書き換え）と
  `boundary.Shared = []int64{7}`（束縛ごとの再代入）の両方が効く —
  Gom 側の不変性として最も強い違反形。export を読み取り専用にする意図
  なら accessor/façade が要る; 意図どおりなら spec 7/8.7 の契約文言が
  要る（wave8 boundary-aliasing 検証で実測、契約ギャップ）。
  参照: [spec 7](spec.md)、[spec 8.7](spec.md)、
  [検証](sketch/2026-11-04-boundary-aliasing-hypotheses.md)、
  [codegen/decl.go](../internal/codegen/decl.go) `varDecl`。
  対応: 文言契約で閉じた — `var` 形状を採用として明記（Go には読み取り
  専用の exported 変数がない）。8.7 の契約が要素書き換え・再束縛を禁じる。
  accessor/façade（`var shared` + `func Shared() T`）は再束縛は防げるが
  要素書き換えは防げず `Ref`/`Go.Map` 系 `let` には効かないため、生成
  API の硬化策として decision に記録し deferred。
  [decision](decisions/2026-11-05-boundary-mutation-contract.md)。

- [x] **`(NamedIface, error)` / `(any, error)` の第 1 結果は nil-able だが
  `Result (Option T) GoError` を導出・宣言ともにできない**:
  [error-pair-ok-payload](decisions/2026-11-05-error-pair-ok-payload.md) は
  `Result (Option T) GoError` の宣言を第 1 結果が `*T`/`error` の場合に限る
  （`nilablePresence`）ため、`(net.Error, error)`・`(any, error)` は
  `Result <named> GoError`（unwrap なし）に導出され Option ビューの宣言も
  拒否される。named error interface や `any` の nil を `Ok` に紛れ込ませる
  同族の小さな穴 — spec 8.4 の admission 表はこの制限を明記していない
  （wave9 error-tail レビュー F）。広げるか文言を足すかの判断が要る。
  参照: [goimport/extern.go](../internal/goimport/extern.go) `nilablePresence`、
  [goimport/mapping.go](../internal/goimport/mapping.go) 派生写像、
  [spec 8.4](spec.md)。
  対応: メソッド持ち interface を nil-able クラスとして採用 —
  `(I,error)` の派生写像は `Result (Option T) GoError`、`ResNilable`
  （`CallGo`/`GoSig`）で伝搬し verbatim 宣言は一般化 `payloadNilGuard`
  で境界検査。`any` は methodIface でないので verbatim 維持。
  spec 8.4 の admission 表も更新済み（wave10 call-honesty、
  [decision](decisions/2026-11-06-nilable-iface-pair-ok-payload.md)、
  [検証](sketch/2026-11-06-nilable-iface-pair-ok-payload.md)）。

- [x] **返り値関数のパラメータを指す labeled 引数が無診断で位置適用に
  潰れる**: `fn f (~a: Int) -> (~b: Str) -> Int` への `f ~b: "x"` は
  `paramByLabel` が flat index 1 を返すが `pi >= declArity` で
  `overDeclared` が無診断で立ち、`ArgToParam` が nil 化して位置適用
  `f("x")` が出力される → 生成 Go が build 不能。同型なら
  `f ~b: 5` → `f(5)` で `~a=5` の誤束縛が静かに走る。spec は labeled
  引数を「名前で束縛」と規定するが、この経路だけ受理→誤訳に落ちる
  （accept→unbuildable/misbind、wave9 small-bugs レビュー F、pre-existing。
  `reclassifyCalls` の ArgToParam ガードが依存する不変条件でもある）。
  参照: [check/apply.go](../internal/check/apply.go) `overDeclared`、
  [check/reclassify.go](../internal/check/reclassify.go) ガード、
  [sketch](sketch/2026-11-05-reclassify-arg-to-param-guard.md)。
  対応: 意味拡張を採用 — カリー鎖をまたいだラベル引数は η 展開
  （`f ~b: "x"` = `fn a -> f a ~b: "x"`）と決定し、`ArgToParam` を
  flat ドメインに拡張、prefix 規則 `ClassMappedCall` で分類を共有。
  spec §2 規則 6 として明記（wave10 call-honesty、
  [decision](decisions/2026-11-06-label-args-into-returned-functions.md)、
  [検証](sketch/2026-11-06-label-args-into-returned-functions.md)）。

- [x] **`expr.go` に raw `.String()` 描画が残り `?n` リークの可能性
  （到達性は未確認）**: E0402/E0403/E0410/E0411 は wave10 hygiene で
  `types.Display`+`metaNamer` に修正済みだが、E0502 `data["type"]`
  （expr.go ~363、`recv.Type()` raw）、E0401 `data["type"]`（~728）、
  E0507 `data["from"/"to"]`（~773）が同クラス候補として残る。E0507 は
  `convOK` がトップレベル meta のみ defer するため入れ子 meta が出うる
  （例 `Go.conv ([todo ()]) : Go.Slice Int`）。E0417 `judgeT` は常に
  具象で安全。メッセージは spec の診断形式と齟齬しうる。
  対応: E0401 ascription と E0507 を実測で再現（`?4`→`?1`、`List ?n`→`?1` に
  renumber）し fresh `metaNamer()` + `types.Display` に修正。E0502 は surface
  構文では発火しない（値レシーバの `.M` は resolver が KindMethod に束縛せず
  pendingSel へ遅延するため）が同じ修正を適用 — 到達しない旨を記録。
  E0417 `judgeT` は具象であることを再確認して未変更。
  参照: [check/expr.go](../internal/check/expr.go)、
  [検証](sketch/2026-11-06-check-residuals-verification.md)、
  [fixture](../testdata/spec/E0401_ascribe_meta_id.gom)、
  [fixture](../testdata/spec/E0507_go_conv_meta_render.gom)。

- [x] **eval の初期化順は Go の ready-in-declaration-order とずれうる
  （pre-existing、multi-file eval で記録）**: eval は依存を forcing 順に
  遅延駆動するが、Go は「準備完了の中で宣言が最も早い変数」を選ぶ。
  先に宣言された変数が後の変数へ推移的に依存し、その間に独立な
  ready 変数が挟まる形で順序がずれる — 観測は初期化子の副作用順
  （host 呼出しの戻り値が状態依存なら束縛値自体もずれうる）。同じ
  クラスで `test` 宣言も eval は宣言位置で実行・compiled は全 init
  完了後。単一ファイル時代から存在する機序で、`eval.NewFiles` の
  decision §6 が制約として文書化。
  対応: `lower.CheckInitCycles` の refset/vardep 解析を `check.Decl`
  上に移植し（[internal/eval/initorder.go](../internal/eval/initorder.go)）、
  eval の `Run` は「依存がすべて初期化済みの変数のうち宣言が最も早い
  もの」を毎ステップ選ぶ frontier 駆動に変更。`test` 宣言は全 init
  完了後に実行、`main` は最後。通常の let/fn では compiled と stdout
  が一致することを検証済み。残るずれは直下の残差項目へ（wave12
  eval-forcing）。
  参照: [decision](decisions/2026-11-06-eval-init-ready-order.md)、
  [検証](sketch/2026-11-06-eval-init-ready-order-verification.md)、
  [比較テスト](../internal/build/diff_initorder_test.go)。

- [x] **残差: ValueAlias FuncDecl に下る let の初期化順ずれ**: lower が
  static 関数 alias（ValueAlias FuncDecl）へ落とす `check.LetDecl` は
  check レベルではまだ var のままで、eval のグラフは core とノードの
  種別がずれる。ずれは2形態で観測できる: (a) `let f = { …; count }`
  のような副作用つき alias 初期化式は hidden 一時 var + wrapper に
  分割され、Go では呼び出し側は temp に依存しないのに eval では `f`
  への参照が var 依存となり呼び出し側より先に副作用が走る（実測:
  compiled `w,a,f-tmp` / eval `w,f,a`）。(b) `let f = g` のような
  pure alias でも、関数パスが alias 自身へ戻るループ
  （`fn g = { ignore (f); … }`）では `g` 本体の `f` 参照が varNode
  を指し `f` に自己依存が生じて never-ready → leftover sweep で
  宣言順強制される（実測: compiled `w,z` / eval `z,w`。ループを
  含まない pure alias は `f` のスロットが不可視なため観測上一致）。
  分類ロジック（`internal/lower/alias.go`: `bindElems`、推移的
  `static()`、`initNeedsEval`、arity/thunks index）はすべて
  check.Decl/check.Expr 上で動くため、共有層への引き上げは
  ファイル移動に近い。
  対応: 分類を新規共通部品 `internal/staticalias` へ移動し、
  `Classify(decls, universe)` で走査対象と関数 index を分離
  （lower と同じファイル局所走査を eval も再現）。eval の
  `buildInitGraph` は alias 束縛を peeled element を本体とする
  関数ノードとして扱い、VarPat pure alias は var ノードを出さず、
  副作用つき alias は宣言位置に hidden temp var ノードを残す。
  `NewFiles` は alias sym を element を適用する wrapper VFunc に
  先行束縛し初期化子強制から切り離した。両形態とも compiled と
  一致（`w,a,f-tmp` / `w,z`）、集約・混在パターン・ファイル跨ぎの
  敵対例も一致（wave13 eval-alias-lift）。
  参照: [decision](decisions/2026-11-06-shared-static-alias-classification.md)、
  [検証](sketch/2026-11-06-shared-static-alias-classification-verification.md)、
  [staticalias](../internal/staticalias/alias.go)、
  [比較テスト](../internal/build/diff_initorder_test.go)。

- [x] **design.md §2.6 の "file-wide" が V-6 以降 unit-wide とずれ**:
  builtin 名の `type` 宣言の shadowing はパッケージ単位（check の
  `TypeDeclSource`、lower の `declaredT`、codegen の `g.localT` が
  `f.Unit.Types` union）なのに文書だけ file-wide のままだった。
  対応: §2.6 を unit-wide 表記に修正（wave10 eval-multifile レビュー
  指摘、pre-existing）。

- [x] **panic 位置の E2E テストでコンパイル元と逆引きのパスが不一致**:
  `TestPanicStackResolvesToGom` は `main.gom` をコンパイラの cwd に対する相対パスで
  コンパイルするが、位置 index は実行用一時ディレクトリに対する相対パスとしていた。
  実際のスタックにある絶対パスが index に一致せず、変更前の全テストでも失敗した。
  対応: 入力と index に同じ絶対パスを渡し、元の行への復元という検査内容は維持。
  参照: [テスト](../internal/build/e2e_gopos_test.go)、[検証](sketch/2026-11-05-test-performance.md)。

- [x] **`make check` の sumtype 検査が既存の部分 switch と未列挙ノードで失敗する**:
  design 2.4 / AGENTS.md の sealed interface の網羅検査に対し、lower の Atom snapshot、
  format の parenLed、codegen の二つの fixture walker、core の集合検査で5件失敗した。
  今回の性能改善の変更前から該当コードには列挙がなく、完全チェックの計測を阻害している。
  対応: `ab3d42f`（go-check-sumtype 網羅性違反の修正 — ErrorFromGo 等の列挙漏れ）で
  解消済み。wave11 wording-hygiene で `make check-sumtype` exit 0（canary 検出のみ）を再確認。
  参照: [計測記録](sketch/2026-11-05-test-performance.md)、
  [lower](../internal/lower/expr.go)、[format](../internal/format/expr.go)、
  [codegen fixture](../internal/codegen/fixture_test.go)、[core test](../internal/core/core_test.go)。

- [x] **生成Goがimportするruntime/stdlibを外側のテスト依存にも含める**:
  buildテストは子Goプロセスでruntime/stdlibを使用するが、test binary側では明示的な
  依存になっておらず、外側のGoテスト結果cacheが変更を見落とす可能性があった（再現は未確認）。
  対応: test専用のblank importでGoの依存グラフに含め、子の実行ファイルcacheとは別に追跡する。
  参照: [harness](../internal/build/harness_test.go)、[再利用の検証](sketch/2026-11-05-test-performance.md)。

- [x] **tutorial のステップ go.mod 要求が run.sh とずれていた**:
  `run.sh` は `module tutorialrun/<name>` の scratch go.mod を合成するが、
  `tutorial_test.go` の `runStep` は各ステップの `go.mod` を読み `=> ../..` を
  置換していた。"the same flow run.sh performs" という説明と実態がずれ、
  パッケージ跨ぎも別モジュール検証もないステップに go.mod 11件が
  テストから要求され続けていた（README・テストコメント・sketch の
  「各ステップは独立 Go モジュール」という記述とも不整合）。
  対応: runStep も run.sh と同じ合成に揃え、tutorial/*/go.mod を削除して
  リポジトリルートの go.mod 1つに統一。README とテストコメントは実装に
  合わせ、sketch は日付付き記録として残置。ステップ go.mod 不在での
  全ステップ成功を確認済み。wave48 closeout で root README にだけ
  「各ステップは独立 Go モジュール」という stale な一文が残っているのを
  再発見し、tutorial README と同じ scratch module 説明へ修正した。
  参照: [テスト](../tutorial/tutorial_test.go)、[README](../tutorial/README.md)、
  [root README](../README.md)、
  [decision](decisions/2026-11-05-test-performance.md)、
  [sketch](sketch/2026-11-04-v1-tutorial-findings.md)。

- [x] **生成 import の別名は束縛名がパス末尾と違うときだけだった**:
  codegen の `render`（internal/codegen/codegen.go）は `name == pathBase(p)`
  なら別名なしの import を出していた。`import "example.com/m/lib"` で `lib` に
  束縛しても、相手の `package` 句が `other` なら生成物は
  `import "example.com/m/lib"`（Go は `other` に束縛）＋ `lib.X` 参照で
  `go build` 不可だった（`import go "math/rand/v2"` が `rand` 句に食い違う
  同型の穴も同根）。
  対応: `render` が常に `name "path"` を出す — 束縛名を明示別名として
  assert するので相手の `package` 句に依らず `lib.X` が正しく解決される。
  golden 一式を再生成して差分確認済み。
  参照: [decision](decisions/2026-11-06-generated-import-bound-name-alias.md)、
  [検証](sketch/2026-11-06-generated-import-bound-name-alias-verification.md)、
  [spec 5](spec.md#5-モジュールと可視性)、
  [codegen](../internal/codegen/codegen.go) `render`（wave-11
  wording-hygiene レビュー F-1、wave-12 item a）。

- [x] **`.gomi` 同士だけの import 循環は E0203（経路なし）だった**:
  impl scan は `*.gom` の import edge しか見ないため、interface-only の
  循環は loader の in-flight guard が plain error を返し E0203
  `cannot resolve import`（循環経路なし、理由は入れ子の
  "does not check"）になっていた。
  対応: in-flight guard が load stack を保持し、再入時に
  `stack[i:] + [path]` の真の連鎖から `resolve.ImportCycleError` を
  構築。`load` は内側の `.gomi` コンパイルが出した E0606 を
  `data.cycle` から typed error へ復元して伝搬させるので、entry の
  `import` 位置には `.gom` edge の循環と同じ経路付き E0606 が出る。
  impl scan は `*.gom` のみのまま（`.gomi` edge は生成 Go の import に
  ならず、scan に含めると `a.gom→b` + `b.gomi→a` の非循環を誤報する）。
  fixture: `internal/gomimport/cycle_test.go` の
  `TestIfaceImportCycleMutual`/`TestIfaceImportCycleInsideGraph`、
  境界は `TestImplImportNoCycleWhenOnlyIfaceDepends` が維持。
  参照: [decision](decisions/2026-11-06-iface-import-cycle-e0606.md)、
  [検証](sketch/2026-11-06-iface-import-cycle-e0606-verification.md)、
  [loader](../internal/gomimport/loader.go) `Load`/`load`、
  [error-codes E0606](error-codes.md)。

- [x] **`gom lsp` は open file を単独コンパイルするため兄弟ファイルの宣言が E0201 になる**:
  v1 の single open-file モデルではパッケージ単位の入力がないため、
  同一パッケージの兄弟 `.gom` で宣言されたシンボルを参照するファイルは
  E0201（unbound）を報告する — `gom check <pkg>/` では出ない診断。
  v1 scope 制限として記録済み、解消は「複数ファイルパッケージ単位」
  タスク（wave-11 lsp）。
  解消（2026-11-06, wave-12）: `gom lsp` がパッケージ単位コンパイルへ移行 — 兄弟宣言は解決され
  E0201 誤報は消失。overlay gather（buffer shadows disk、member は絶対 `.gom` パスのみ）、
  per-member publish（未オープンは合成 file:// URI）、離脱メンバーの retract は
  [decision](decisions/2026-11-06-lsp-package-unit.md)、検証は
  [sketch](sketch/2026-11-06-lsp-package-unit-verification.md)（Emacs/Eglot 実証 +
  in-process tests）に記録。
  参照: [internal/lsp doc](../internal/lsp/doc.go)、
  [decision](decisions/2026-11-06-lsp-v1-scope.md)、[TODO](../TODO.md)。

- [x] **stray `.gomi` 発見時の E0604 が "no source registered" でエミッション失敗する**:
  （原記述は E0601 としていたが、再現調査で発生源は E0604 stray-interface
  経路と確定 — `mismatch/mismatch.gom` が `package other` で `other.gomi` が
  正当な連動名を持つ場合、残った `mismatch.gomi` は stray として E0604 の
  span に `.gomi` ソースを指すが、`gomiDecl` が内容を `srcs` に登録していなかった。）
  対応: `gomiDecl` が発見した `.gomi` のバイト列を返し `checkInterfaces` が
  `srcs` へ登録してから E0601/E0604 を出す — stray `.gomi` でも通常の exit 1 +
  解決可能な span で報告される。併せて CLI が組み立てる impl `iface.Package` に
  `Name: g.name` を供給（従来は空で `iface.Check` の package 句比較が無効化され
  E0603 が出なかった）。fixture: `cmd/gom/cli_test.go` の
  `TestCheckInterfaceClauseMismatch`（E0603）と
  `TestCheckStrayInterfaceSpanResolves`（E0601+E0604、span 解決可）。
  参照: [iface](../cmd/gom/iface.go) `checkInterfaces`/`gomiDecl`、
  [iface compare](../internal/iface/compare.go)。

- [x] **spec §8.3 の `Go.Any` 段落は決定済み・実装前の規範記述**:
  spec は `Go.Any` を型式の書ける全位置に書けると記述するが、現行
  コンパイラは resolve が E0201 で拒否する（admission は TODO タスク）。
  宣言結果位置のボックス有無も未決で実装レーンへ委任。spec-ahead-of-impl
  の状態は意図的（decision 採用→spec 先出し→impl 追従の順）。
  対応: `builtinGoMembers` に `Any`（KindType）、`goTypeArity` に
  `"Any": 0` を追加し admission を実装。宣言結果はボックス物質化を
  採用（下の残 gap 1–4 の項目参照）。spec §8.3 を実装済みの規範に
  更新。fixtures: `ok_go_any_positions`、`ok_go_any_gomi/`、
  `ok_extern_go_any_views`（`Option Go.Any`・`Result (Option
  Go.Any) GoError` の extern 結果ビュー）、`ok_any_lowercase_typevar`、
  `E0401_go_any_arity`、`E0201_go_any_value_position`、`E0507_go_any_conv`、
  `E0509_extern_option_go_any_param`。
  参照: [decision](decisions/2026-11-06-go-any-spellable.md)、
  [decision](decisions/2026-11-06-go-any-conformance-materialize.md)、
  [検証](sketch/2026-11-06-go-any-conformance-verification.md)。

- [x] **`Go.Any` 宣言結果で check が受理する範囲と lower の materialize
  が不一致 → E0901**: `fn -> Go.Any` / `-> Result Go.Any GoError` の
  本体が named-iface（`json.Token`）や型変数のとき、check は
  `unify(Go.Any, ·)` で受理するが `Ascribe` を発行せず、lower は
  結果位置に変換を挿さないため validate の tailType≠ResidualType に
  落ちる。残 gap 1（admission パッチ適用下での観測）。
  対応: `conformExpr` が `Go.Any` want への適合を
  `Ascribe{Conv: true}` で包み、`ConvBoxAny` 経路で `any(body)` を
  emit — 結果位置の materialize を採用（check 厳格化ではなく）。
  `try dec.Token()` 経路は `result.Ok[any, error](any(t))` で通る。
  参照: [decision](decisions/2026-11-06-go-any-conformance-materialize.md)、
  [検証](sketch/2026-11-06-go-any-conformance-verification.md)、
  [check/expr.go](../internal/check/expr.go)、golden `go_any`。

- [x] **`.gomi` exported `let` の `Go.Any` — 宣言は受理されるが生成
  `var X` が具体型になる**: `.gomi` が `let x : Go.Any` を広告しても
  codegen の `varDecl` は `d.Body.Tail.Type()`（推論型）を出すため
  Go 側 API 面の型が `.gomi` の広告とずれる。残 gap 2。
  対応: 適合ボックスを Core の `Conv`（型 `Go.Any`）として物質化する
  ため `d.Body.Tail.Type()` が宣言型を拾い `var X any` になる —
  codegen に declared 型を運ぶ経路は要らなかった。
  参照: [検証](sketch/2026-11-06-go-any-conformance-verification.md)、
  spec `ok_go_any_gomi/`、golden `go_any`。

- [x] **`Option Go.Any` の `None` を式位置に書けない（E0407）**:
  `let o : Option Go.Any = None` — `isGoAny(w)` の受理は meta を
  束縛しないため `None` の要素 meta が宙吊りになる。Go 呼び出し結果・
  パターン経由では `Option Go.Any` 値は得られる。残 gap 3。
  対応: unify を値スロット判定と構造判定 `unifySub` に分け、
  型引数位置の `Go.Any` は got 側未解決 meta を `Go.Any` に bind
  する規則とした — `None`/`Some`/`Ok` は `any` 要素の合成を直接
  組み立てる（`option.Option_None[any]{}`）。pat.go の手動 pin は
  `unifySub` が包含するので撤去。スカラ `let x : Go.Any = None` は
  制限として E0407 のまま（`Option Go.Any` 注釈が答え —
  spec §8.3 明記、fixture `E0407_go_any_scalar_ctor`）。
  参照: [decision](decisions/2026-11-06-go-any-conformance-materialize.md)、
  [検証](sketch/2026-11-06-go-any-conformance-verification.md)。

- [x] **`Go.Any` コンテナ payload の型/表現乖離は `gom check`・`gom
  build` を通って `go build` で落ちる**: `let o : Option Go.Any =
  Some 42`（`Ok 42`・`[1]` 同型）は bind が `Option[int64]` で emit
  される一方スロットは `Option[any]` — 型不変なジェネリック実引数
  位置で `does not implement` になる。スカラ let 注釈
  （`x := int64(42)`）は使用位置で再ボックスされるため無害で、
  壊れるのはコンテナ型引数位置のみ。残 gap 4（レビュー probe で確認）。
  対応: 構造判定 `unifySub` が型引数位置の `Go.Any` をインスタンス化
  の選択として裁き、payload は `any` 要素スロットへボックス —
  `Some 42` は `option.Option_Some[any]{V0: any(int64(42))}`、
  `[1]` は `list.List[any]{...}`、`Ok 42` は `result.Ok[any, error]`
  を emit。既に concrete な `Option Int` は型不変で拒否
  （`E0401_go_any_invariant`）。
  参照: [検証](sketch/2026-11-06-go-any-conformance-verification.md)、
  golden `go_any`。

- [x] **関数型の等価判定が `Go.Any` パラメータを値スロット受理で
  通し、`any -> Int` と `String -> Int` が同じ型になっていた**:
  `unifyFunc` はパラメータ対を `unify`（値スロット判定）で裁いて
  いたため、`let f : Go.Any -> Int = g`（`g : String -> Int`）が
  受理され、`let` の型は宣言の `any -> Int` に留まる一方、emit される
  `func f(x string) int64` は初期化子の型に倒れる — 下流で
  `h : (Go.Any -> Int) -> …` のスロットに `f` を渡すと
  `h(f)` は `func(string) int64` ≠ `func(any) int64` で
  `go build` が落ちる（レビュー probe で確認 — Gom 側の
  `any -> Int` 広告と生成シグネチャの乖離）。同じ穴は fn 型の
  パラメータスロット・match スロット・`Option (Go.Any -> Int)`
  型のような入れ子にも広がっていた — `unifySub` の「`Go.Any` を
  含むか」の判定が `*types.Con` の直下の型引数だけを見ていた
  ため、`Option (Go.Any -> Int)` は検知自体が漏れていた
  （`Some (fn x -> 1)` が `Option[func(string) int64]` に
  instantiate される）。また期待位置の materialize が fn 型を
  見ていなかったため `let g : Go.Any -> Int = fn x -> 1` は
  ラムダの `x` が `any` ではなく具象型に推論され、emit は
  `func f[A any](x A) int64`（ジェネリック脱出 — 型は合うが
  宣言の忠実度を失う）になっていた。
  対応: `unifyFunc` のパラメータ対を `unifySub` に揃え（結果側は
  元から `unifySub`）、関数型を全位置不変に — `any -> Int` と
  `String -> Int` はどちら向きにも E0401。「`Go.Any` を含むか」の
  判定は `containsGoAny` として型を深く歩く判定に差し替え、
  `Option (Go.Any -> Int)` / `Result (List Go.Any) GoError` などの
  入れ子も `unifyFunc` 入口で構造判定を選ばせる（`unify` の
  `isGoAny(w)` 早期受理はトップレベル限定のまま）。期待位置の
  materialize は `conformExpr` が want の関数型の `Go.Any`
  パラメータをラムダの binder 注釈として流し、
  `let g : Go.Any -> Int = fn x -> 1` → `func(x any) int64` と
  宣言通りに emit する。`any -> R` の callee へ `String` 値を
  渡す適用サイトの conform は従来通り値スロットで受理
  （`ga "s"`、`42 |> ga` はボックス物質化を維持）。match 観察の
  「`?a` 宙吊り」は `let x : Go.Any = None` と同じ E0407 の正直な
  拒否として据え置き（暗黙の型スイッチ emit ではない）。
  fixtures: `ok_go_any_fn`（直接・pipe・over-apply・`>>`・`|?>`・
  期待位置ラムダ・入れ子コンテナ）、`E0401_go_any_fn_param`、
  `E0401_go_any_fn_contra`（逆方向、注釈＋パラメータスロット）、
  `E0509_extern_go_any_fn_param`（extern の関数型パラメータは
  そもそも未対応で E0509 — `any` 適合以前に上流失効）。
  参照: [decision](decisions/2026-11-06-go-any-conformance-materialize.md)、
  [unifyFunc](../internal/check/unify.go)、
  [検証](sketch/2026-11-06-go-any-conformance-verification.md)。

- [x] **spec §3.1 の qualified-name 例 `Go.Int` は現行 base で綴れない**:
  `builtinGoMembers` が公開するのは `conv`/`Slice`/`Map` のみで `goTypeArity`
  も `Go.Slice`/`Go.Map` のみ — spec の例が実装で書けない表記だった。
  対応: 例を `Go.Slice` に置換（squash `8a0e136`、wave-13 tooling-hygiene
  item c）。`Go.Any` は別 lane の admission 対象として既存記述のまま。

- [x] **stdlib の fn/let メンバーシンボルはチェック済み `d.Sym` ではなく新規 mint**:
  `internal/stdlib` の `loadPackage` は `&resolve.Symbol{Name, Kind, Package}`
  を新規生成する一方、gomimport の extract は checked `d.Sym`/`letSyms` を
  そのまま `p.Members` に登録する（`Def` — hover/診断が参照する宣言ノード —
  が失われる）。
  対応（wave14 hygiene）: `loadPackage` を surface 走査から decl 走査へ揃え、
  `d.Sym` をそのまま登録（let は `letPatMembers` — gomimport `letSyms`+`patType`
  の mirror — で展開）。arity 記録も extract と同じ規則（非 thunk fn のみ）。
  `TestLoadTypeMembers` に Def 生存の pin を追加。
  参照: [internal/stdlib](../internal/stdlib/stdlib.go)、
  [gomimport](../internal/gomimport/loader.go)。

- [x] **iface.Surface は thunk `fn` を `MemberLet`（`Type: d.Sig.Ret`）として
  出すが gomimport は `() -> T` の完全 sig を登録する**: 同一 `.gomi`
  メンバーが経路で異なるシグネチャを持つ。`.gomi` は body を持てないため
  thunk `fn` は宣言不可能で構造上不活性 — stdlib 側も iface 経由のため
  同じ MemberLet を見る。
  対応（wave14 hygiene）: 上項の decl 走査への切替で stdlib 側は
  `d.Sig`（thunk は `() -> T`）を登録するようになり gomimport と一致。
  iface.Surface の MemberLet 表現自体は interface 比較の規約として
  残る（Member.Type は値の型 T が正しい）。
  参照: [iface](../internal/iface/iface.go)、
  [gomimport](../internal/gomimport/loader.go)。

- [x] **`Int -> Go.Any` 宣言型へのラムダは結果 meta が早期に数値
  フラグを持ち E0401 で届かない**: `checkLambda` は want を取らず
  `?r` を fresh mint するため、`let f : Int -> Go.Any = fn x -> 1`
  は本体が `?r` を Int に縛った後 `unifySub(Go.Any, ?r)` が
  num フラグ meta の bind に失敗して E0401。宣言 `fn f (x:Int)
  -> Go.Any = 1` は通る（`sig.Ret` への直接 conform）。
  fix diff 前は `func[A any](x A)` のジェネリック脱出で暗黙の
  シグネチャずれだったため、正直な拒否への引き締めとしては改善。
  wave-13 go-any re-review F1。
  対応（wave-14 lane 1）: `checkLambda` が want の flatten 済み
  パラメータをラムダ自身のパラメータで位置対応に消費し、残りを
  `ret` want として本体へ渡す — `fn x -> 1` の本体が `any` に
  conform し `any(int64(1))` を emit。residual は *nested* Func
  として刻む（`types.Fn` の flatten は eval の level モデルと
  lower の arity split が要求する形状を潰す）。
  fixture: `ok_go_any_residual`、golden `go_any`。
  追記（wave-15 lane 1）: residual の実測 — want がパラメータを
  供給する場合のネストラムダ（`Int -> Int -> Go.Any` へ
  `fn x -> fn y -> 1`）は位置対応消費で本体まで want が届き受理。
  `Int -> Go.Any = fn x -> fn y -> 1` のような本体側ネストは
  `?r` に残るため正直な E0407 のまま（pin として維持）。
  pipe/match-arm 経路は wave-15 の `pipeArgWant`/arm detach で
  want が届くようになり同じ挙動。
  追記（wave-16 lane 1）: 残りの正直な拒否を pin —
  `fn a -> a == x`（want `Go.Any -> Bool`）は未注釈ラムダ
  パラメータが fresh meta で本体の使用箇所（`a == x`）から先に
  `Int` に bind され、residual unify が E0401。fixture:
  `E0401_go_any_lambda_use`。
  追記（wave27 lane B）: この拒否の脱出手段 — ラムダ
  パラメータの `(x: T)` 注釈構文を採用（spec 1.2、
  [problems](problems/2026-11-01-lambda-param-forms.md) の
  typed-param 項目が解決）。`fn (a: Go.Any) -> a == x` と
  書けば先の pin ケースは受理される。fixture:
  `ok_lambda_ann_param`。
  参照: [check/expr.go](../internal/check/expr.go) `checkLambda`、
  [decision](decisions/2026-11-06-go-any-conformance-materialize.md)。

- [x] **ctor seeding pin は Con-vs-Con のみ — meta/`types.Go` 戻り値の
  callee では `Go.Any` 入り want が pin されない**: `id (Some 1)`
  （`id : a -> a`、want `Option Go.Any`）は ret が共有 `?a` meta
  のため pin を skip し `?a := Option num` → E0401。`pkg.NewBox v`
  （`*types.Go` 戻り）も同型。`let s : Option Go.Any = Some 1;
  id s` で回避可能。wave-13 go-any re-review F2。
  対応（wave-14 lane 1）: 現状の正直な E0401 を pin — 決定は
  「reject のまま」（一般化は ret pin の推論系変更を要し、
  代替の `let` 束縛ワークアラウンドが単純）。
  fixture: `E0401_go_any_meta_ret`。
  対応（wave-15 lane 1、pin 撤回）: `checkApply` の pin を
  Con-vs-Con 限定から構造 walk へ一般化 — ret が meta なら want
  自身に `Go.Any` を含む場合に直接 bind（`id (Some 1)` は
  `?a := Option Go.Any`）、Con/`types.Go` は同名同 arity で
  対 args を再帰、Func は flatten した params/ret を対応づけ、
  Tuple も同型で辿る。num/ord/flo/intg/eq 制約付き meta は
  `any` を抱えられないため bind を skip し従来どおり正直な
  E0401 となる。
  fixture: `ok_go_any_meta_ret`。
  参照: [check/apply.go](../internal/check/apply.go) `checkApply` pin。

- [x] **pipe 引数位置では ctor pin が効かない**: `Some 1 |> f`
  （`f : Option Go.Any` パラメータ）は E0401 — `x` が `f` 判明前に
  want=nil で確定するため `conformCallee` には settled
  `Option num` が届く。直接適用 `f (Some 1)` は pin が効く。
  fix diff 前は `Option_Some[int64]` を `func(Option[any])`
  スロットへ無言 emit していた — 厳格化は改善だが非対称。
  wave-13 go-any re-review F3。
  対応（wave-14 lane 1）: 現状の正直な E0401 を pin — 決定は
  「reject のまま」: 確定済み ctor の再検査なしには pin し直せず、
  `Option Int` → `Option Go.Any` の事後変換は不変条件を壊す。
  fixture: `E0401_go_any_pipe_ctor`。
  対応（wave-15 lane 1、pin 撤回）: `checkBinary` の pipe 両経路
  で callee を引数より先に check し、`pipeArgWant` が第1引数の
  want として callee の第1パラメータを返す（`Go.Any` 含有時のみ）。
  `Some 1 |> f` は `Option Go.Any` want 下で ctor pin が効き
  `f (Some 1)` と一致する。`Go.Any` 非含有パラメータには want を
  乗せない — 乗せると失敗時に引数 span と pipe span で診断が
  二重化するため。Go callee / 飽和 Go 呼び出しは従来どおり
  want=nil で goWant/chanDirConv 経路を維持。
  fixture: `ok_go_any_pipe_ctor`。
  参照: [check/expr.go](../internal/check/expr.go) `checkBinary`/
  `pipeArgWant`、[check/apply.go](../internal/check/apply.go)
  `conformCallee`。

- [x] **`Go.Any` 値の直接呼び出しが受理され無効な Go を emit する**:
  `a : Go.Any` に対し `a "s"` が `conformCallee` の fallback
  `unify(any, Fn(res, P(argT)))` で `isGoAny` 早期受理を抜け、
  `a("s")` を emit → `cannot call non-function a` で `go build`
  失敗。admission 以前は extern 結果経由のみ到達可能だった
  既存バグ（wave-13 go-any re-review P1）。
  対応（wave-14 lane 1）: `conformCallee` が `Go.Any` callee を
  fallback の前に構造判定 `unifySub` へ振り分け、check で
  `E0401 "expected Go.Any, got String -> ?1"` — `a ()`、
  `a 1 2`、`(x : Go.Any) x`、`a "s" |> g` も同様に拒否。
  fixture: `E0401_go_any_apply`。
  追記（wave-16 lane 1）: fixture に over-application
  `a 1 "s"`（1 個目の extra で conformance 失敗・2 個目は
  quiet）を追加。
  参照: [check/apply.go](../internal/check/apply.go)。

- [x] **`Go.Any` との `==` 比較がリテラルの int 脱ボックスで恒偽に
  なる**: `a == 42`（`a : Go.Any`）は `eqKindOf` が `rt.Equal` に
  流すが `g.lit` は素の `int` を emit し、`rt.Equal(a, int(1))`
  が `reflect.DeepEqual(int64, int)` で恒偽。正しくは
  `rt.Equal(a, any(int64(1)))`。checkBinary が被演算子 conform を
  発行しない既存の穴（wave-13 go-any re-review P2）。
  対応（wave-14 lane 1）: `checkBinary` の `==`/`!=` で片側だけが
  `Go.Any` のとき他側を `conformExpr` し `any(int64(42))` を emit。
  `<` 等の ordered 比較は既に `ord` 制約が `Go.Any` を拒否するため
  対象外。fixture: `ok_go_any_residual`、golden `go_any`。
  追記（wave-16 lane 1）: 方向を対称化 — `42 == a` は従来
  `unify` が先に走りリテラルの numeric meta が `any` に bind
  して「expected a numeric type」で落ちていた。box を unify の
  前に移し、どちらの順序でも `rt.Equal(any(int64(42)), a)` を
  emit。fixture: `ok_go_any_eq`、golden `go_any`。
  参照: [check/expr.go](../internal/check/expr.go) `checkBinary`、
  [lower/equal.go](../internal/lower/equal.go)、
  [codegen/expr.go](../internal/codegen/expr.go) `g.lit`。

- [x] **`match o { Some 42 -> … }`（`o : Option Go.Any`）のリテラル
  腕は到達不能**: ctor pin が `?a := any` に束縛するため
  `DLitTest` は `case 42` を verbatim emit し、`V0 == int(42)` は
  `any(int64(42))` に決して一致しない。pin 前は `case
  Option_Some[int64]` vs `Option[any]` subject で同クラスの
  deadness — emit が変わっただけ。wave-13 go-any re-review P3。
  対応（wave-14 lane 1）: `check.LitPat` がリテラル自身の型
  `LitTyp`（slot want ではなく `litType` の結果）を保持し、
  `core.DLitTest.Typ` へ伝播 — `any` subject 下の `dcaseValue` は
  `case int64(42)` を emit。ctor payload 位置（`Some 42`）と
  直接 subject 位置（`match a { 42 }`）の両方が届く。eval との
  divergence も解消（eval は元来一致していた）。
  fixture: `ok_go_any_residual`、golden `go_any`。
  参照: [check/tpat.go](../internal/check/tpat.go) `LitPat`、
  [core/tree.go](../internal/core/tree.go) `DLitTest`、
  [lower/pat.go](../internal/lower/pat.go)、
  [codegen/emit.go](../internal/codegen/emit.go) `dcaseValue`。

- [x] **素の `Go.Any` want 下で any/concrete 混在 if 腕が順序依存で
  E0401 になる**: `let a : Go.Any = if b { 1 } else { v }`
  （`v : any`）は `1` 側が先に join meta を数値に縛り E0401。逆順
  （`v` 先）は `any` が先に bind され `1` が conform で通る。
  `bw` のスカラー剥がしは既存動作で diff 非起因。
  wave-13 go-any re-review P4。
  対応（wave-14 lane 1）: 現状の順序依存を pin — 決定は
  「順序非依存は two-pass join が必要で今回は見送り、`any`
  腕を先に書く」運用。fixture: `E0401_go_any_if_arm`。
  対応（wave-15 lane 1、pin 撤回）: `armDetached`/`joinArm` で
  順序非依存化 — want=nil のとき join が concrete（`Go.Any`
  非含有）または制約付き meta に settled した後続腕は detach
  して裸 check し、腕が `any` なら join ごと `any` に取り込んで
  先行腕を `conformExpr` で box する。`if`/`match`/`select` の
  3経路で同型。`Go.Any` 入りの settled join は共有を維持し、
  腕自身の ctor pin（`Some 1` under `Option Go.Any`）は従来どおり
  効く。fixture: `ok_go_any_if_arm`。
  参照: [check/expr.go](../internal/check/expr.go) `checkIf`/
  `checkMatch`/`checkSelectExpr`。

- [x] **`xs |> f`（`f : Go.Slice T -> R`）は型 unify が先行して
  E0401、直接適用 `f xs` は sliceConv で通る**: `conformCallee` の
  型レベル `unify` が `conformFirstArg` の List→Slice 変換より
  先に走る既存の非対称（diff 非起因）。wave-13 go-any re-review P5。
  対応（wave-14 lane 1）: `conformCallee` の第1パラメータ受理を
  `conformParam` に集約 — `List`/`Go.Slice` 双方向・`any` 要素
  ボックス・Go interface 代入可能性の conv ペアを型レベルで
  受理し、`conformFirstArg` が対応する Ascribe を emit。
  `Some 1 |> f` 等の settled-ctor pin は変わらず E0401（F3 参照）。
  fixture: `ok_go_any_residual`、golden `go_any`。
  追記（wave-14 lane 1 review）: `>>`/`<<`/`|?>` は変換を載せる
  引数式を持たない（中間適用結果・unwrap 済み payload は lowering
  内部の値）ため、List↔Go.Slice 等の境界変換はそれら経路では
  conv=false でゲート — 受理を止めて正直な E0401 に戻した。
  Go interface 代入可能性は実体化を伴わない（atom がそのまま
  Go 代入可能）ため conv=false でも受理される。
  fixture: `E0401_slice_boundary_compose`。
  参照: [check/apply.go](../internal/check/apply.go) `conformCallee`。

- [x] **E0510 がコード表から抜けていた**: `internal/check/gofunc.go`
  が `Go.funcN` の不適格引数に E0510 を発行していたが、
  [codes.go](../internal/diag/codes.go) / `docs/error-codes.md` に
  未登録だった。対応（wave-16 skill 同期）: E0510 をコード表に
  登録し `go generate ./internal/diag` でカタログ再生成。
  fixture では既に E0510 を期待しており診断自体は従来どおり。

- [x] **gom-agent-guide の wave-16 分のずれ**: SKILL.md の
  implemented-commands 行に `lsp` がなく型一覧に `Go.FuncN` が
  なかった、diagnostics.md のカテゴリ表が E0417/W0501/W0502/
  E0510 を欠いていた、concurrency.md が W0701/W0702 を
  "(planned)" としていた（`internal/check/lint.go` で実装済み）。
  対応: 各記述を現行に同期（PR #34）。

- [x] **design §5-6 の独立 dir 並列コンパイル（P4-7 残件）**: wave20 lane3 で評価 — 実装は小さくないと判定し残件のまま。理由 2 点: (a) dir グループを並列にすると依存先 `.gomi` の再生成と依存側の読み取りが競合する — 現行は CLI 引数順の直列でレースしないが、並列化には dep 順序かロックが要る。(b) `compileOptions` が共有する `gomimport.Loader`（`l.pkgs`/member table/`go/importer` fset）は compile ごとに map を mutate しており並行安全でない — dir ごとの Loader 分離は共有の利点を潰す。`bc.Hit`/`depSink`/`bc.note`/`results[i]` の dir 分割は素直に並列化できるため、真のコストは dep 順序と Loader 同期の設計にある。
  - 対応: import 辺をソースの `import` 宣言から引いて Kahn 層を組み、層内 dir を `GOMAXPROCS` 上限で並列化（(a) 解決）。`goimport.Loader` はモジュール単位で共有・mutex 直列化、`gomimport.Loader` は `cfg.Dir` が entry identity のため dir ごとのまま（(b) 解決 — 共有の利点を潰さない実分配）。Go dep 集合はモジュール＋workspace 単位でプール。サイクル残件は直列フォールバック。[decision](decisions/2026-11-18-parallel-dir-compile.md) / 検証 [sketch](sketch/2026-11-18-parallel-compile-verify.md)
  参照: [runBuild の dir ループ](../cmd/gom/cli.go)、[design 5 章](design.md)。

- [x] **core validator が `CtorApp`/`CtorRef` の `TypeArgs` を検査しない**:
  `internal/core/validate.go` は CtorApp の callee kind と引数数、CtorRef の
  シンボル kind と関数型しか見ず、TypeArgs の個数（ADT 型パラメータ arity
  との一致）や `Typ` との整合を検査しない。codegen は TypeArgs があれば
  信用し、なければ `Typ` の `Con.Args` にフォールバック（`ctorTArgs`）—
  不正形ノードは violation ではなく誤った instantiation を emit する。
  TypeArgs と `Typ` が食い違うときどちらが正かも未規定。
  wave20 lane4 で problems から台帳化。
  対応: wave21 lane1 — TypeArgs は optional-but-authoritative（存在時は
  結果型の `Con.Args` と完全一致を要求）として validator が検査。
  参照: [decision](decisions/2026-11-18-ctor-typeargs-authoritative.md)、
  [検証](sketch/2026-11-18-ctor-typeargs-verify.md)、
  [problems](problems/2026-11-02-ctor-typeargs-unvalidated.md)。

- [x] **`let` アノテーション付き `fn` 本体の内部で期待型伝播が弱い**:
  `let init : Ptr http.Client -> Unit = fn c -> { … }` の中で
  `c.CheckRedirect = Go.func2 (fn _req _via -> Err …)` を書くと
  `_req`/`_via`/`Err` の型引数が E0407 になる。同じ式が `let` で
  束ねたブロック直下（`let c : Ptr http.Client = { … c.CheckRedirect = Go.func2 (fn _req _via -> …) … }`）
  では型検査を通る（gist-cli bce91d6 で検証）。`fn` パラメータに
  アノテーションが書けない（`fn (c: T)` は E0101）ため、回避策は
  束ね側の `let` にだけ型を書くことだが、入れ子 lambda で壁になる。
  2026-11-19 の `tap` 代替調査（wave25 lane B）で再現確認 — 記録は
  [sketch](sketch/2026-11-19-wave25-composite-literal.md)。
  対応（wave26 lane A+B）: 遅延条件を「受け手に未解決メタを含む型」
  へ拡張（`Ptr ?m`）し、deferred field-write の RHS を member 解決時に
  real want で check — `Go.funcN` の seed が届く。検証:
  [fixture](../testdata/spec/ok_fn_body_field_write.gom)、
  [decision](decisions/2026-11-19-ptr-meta-defer.md)。

- [x] **トップレベル `let`/`fn` の束縛名が Go の予約関数名と衝突する**:
  `let init : Ptr goiface.WithFn -> Unit = fn w -> { ... }` は gom 側の
  型検査を通るが、生成コードがそのまま `func init(w ...)` を吐き、
  `go build` が "func init must have no arguments and no return
  values" で失敗する（FuzzCompile seed で 2026-11-19 検出）。
  `main` も同様。codegen で予約名を退避させるか、check で E0xxx として
  拒否するかが要る。再現は上記の `let init` そのもの（`gom check` は
  通り、`gom build` 出力の `func init(w ...)` が `go build` で失敗）。
  [ok_fn_body_field_write.gom](../testdata/spec/ok_fn_body_field_write.gom)
  はこの衝突を避けるため束縛名を `initw` に退避させた検証 fixture で、
  生成コードの失敗そのものは再現しない。参照:
  [codegen](../internal/codegen/)。
  対応（wave27 lane A）: codegen の pkgReserved 退避を採用 — `init`/
  `main` は package-scope 宣言で `_` 接尾辞にマングルし、参照は同一
  シンボル解決で揃う。エントリ `fn main () -> Unit` は `func main()`
  を維持（UnitDecl.Entry）。検証: [golden](../testdata/golden/reserved_names.gom)、
  [decision](decisions/2026-11-19-reserved-name-escape.md)。

- [x] **予約語の一覧が仕様にない（`send` など）**: `send`/`select`/`default` は
  lexer のキーワード（[token.go](../internal/syntax/token.go)）だが、spec に
  予約語の一覧がなく、`fn send (x: T)` は "a function declaration needs at least
  one (param: Type) group, found send" という理由の分からない診断になる。
  [sketch](sketch/ja/2026-11-21-gist-cli-refactor.md)
  対応: spec §1.8 に 22 語の予約語一覧と E0106（reserved word used as a
  name）を明文化 — `fn send`・`let select`・型パラメータ・`~label`・
  `as` 束縛・パターン引数・select receive 束縛の各位置が専用診断になる。
  宣言開始語（`let`/`fn`/`type`/…）は E0101 回復を維持し、member 名
  （`Chan.send`）と `@` 属性名（`@test`）は予約語でも受理。
  参照: [spec 1.8](spec.md)、[fixtures](../testdata/spec/err_fn_keyword_send.gom)
  ・err_let_keyword_select・err_param_keyword・err_pat_keyword・
  err_select_recv_keyword・ok_keyword_member_name（wave28 lane C）。

- [x] **`Array.make` の「ゼロ値」が sum type / `Option` の要素には作れない**:
  spec 8.3 は `Array.make` を「n 個のゼロ値」と説明するが、生成される
  `[]Option[T]` 等のゼロ値は Go の `nil` であって `None` ではなく、
  `Array.get` は "gom: invalid Option value <nil>: not a declared
  variant" で panic する。ADT 要素型には正当なゼロ値が存在しないため、
  仕様（初期値を引数に取る等）か実装（`None` を既定値として生成する等）
  のどちらかを合わせる必要がある。linkcheck 実装中に発見 —
  `ordered_outcomes` で `Array (Option Outcome)` を使うと timeout 経路が
  panic した（`--timeout 1ms` で再現）。`Go.Map` に置き換えて回避済み。
  [spec 8.3](spec.md)、[sketch](sketch/ja/2026-11-21-linkcheck-example.md)
  対応: `Array.make n init` と初期値を必須引数にした（採用の根拠は
  [decisions/array-make-init](decisions/2026-11-21-array-make-init.md) —
  ADT 要素の「None だけ特別扱い」案より一貫する）。`Option` 要素も
  `Array.make n None` で作れる — `Array.get` が `None` を読み戻すことは
  [ok_array_make_init](../testdata/spec/ok_array_make_init.gom) が検証する。
  stdlib/list と testdata/spec の利用は機械移行済み。

- [x] **named func 型（`context.CancelFunc` など `func()` の別名）の値を Gom から呼ぶ方法がない**:
  spec 8.8 の `Go.FuncN` 対応は unnamed の func 型に適用されるため、`context.WithCancel` や
  `signal.NotifyContext` が返す `context.CancelFunc` は named 型のまま読まれる。その値は
  束縛・受け渡しできるが、`f ()` は E0401（引数型が `context.CancelFunc` と解釈される）、
  `Go.fn0 f` は「`Go.FuncN` でない」として E0510、`Go.conv f : Unit -> Unit` は型検査を
  通るが `func(struct{}) struct{}` を生成して `go build` で落ちる。呼べないため
  `context.CancelFunc` を返す API は「呼び捨て」でしか使えない — rgrep 実装中に発見し、
  `ignore stop` で回避（プロセス終了直前なので実害なし）。
  対応: メソッドを持たない named func 型を `Go.FuncN` として読む（mapping の namedType 分岐）。
  メソッドを持つものは名前的な型のまま（`Go.conv` の named キャストで入る）。`Go.conv` の
  func 型誤変換も E0507 で拒否されるようになった。
  参照: [decision](decisions/2026-11-21-named-func-types.md)、[spec 8.8](spec.md)、
  testdata/spec/ok_go_named_fn・E0507_go_named_fn_conv・E0510_go_named_fn_method。

- [x] **`type X = T` の型エイリアス構文がパースされず AliasBody は死んだノード**:
  spec §8.3（`type T = any` が `any` へ展開される）と §4 の等価判定
  （エイリアスを展開する）は `type X = <型式>` のエイリアスを前提にするが、
  `parseTypeBody` は `{` → record、それ以外 → variant-list しか生成しない。
  `type A = Int`・`type C = Option Int`・`type L = List Int` は UIdent を
  コンストラクタ名として**単一バリアントの sum として静かに受理される**
  （`Int`/`Option`/`List` が全て UIdent のため）。`any` や `Int -> Int` 等
  小文字・非 UIdent 先頭の型式は E0101 で落ちる。resolve・check（kindAlias・
  lazy resolveAlias）・iface・treedump は `AliasBody` を処理する実装が揃って
  おりテストも AST 経由で存在するが、パーサが作れない。
  採用には UIdent 先頭の曖昧性（`type Colour = Red` との区別）を解く
  構文か決め方が要る — 検討と推薦は
  [decisions/type-alias-syntax](decisions/2026-11-21-type-alias-syntax.md)。
  対応: `type alias X = T` を採用（wave29 lane E）。`alias` は `type` と
  UIdent の間だけで効く文脈依存キーワード — `type X = …` は従来どおり
  常に新しい型（sum/record）を宣言する一本性を保つ。前方参照・循環
  （E0401）・import 経由の arity・iface draft の綴りも整備済み。
  参照: [decision](decisions/2026-11-21-type-alias-adopt.md)、
  [spec 3.2](spec.md)、testdata/spec/ok_type_alias・E0401_alias_cycle
  ・E0401_alias_record、testdata/golden/type_alias。

- [x] **`Go.conv` が単一フィールド record（Go defined type）との相互変換を認めない**:
  Go では `type UserId int64` に対して `int64(u)` / `UserId(7)` が合法なのに、
  Gom 側は `Go.conv u : Int` / `Go.conv 7 : UserId` を E0507 で拒否する。
  代替は `.value` / `{ value = v }` で足りるが、明示変換の綴りが揃っていない。
  仕様は `Go.conv` の変換対象を列挙する側で defined type を触れていない。
  [仕様](spec.md) §8.5 / [チェッカー](../internal/check/gofunc.go)

  解消（wave31 lane A、2026-11-22）: `convOK` が 1 フィールド record
  （`check.DefinedField` と同じ基準 — `type X a = {f: a}` の裸パラメータは
  除く）をフィールド型に剥がれてから変換規則を適用するようにした。
  剥がれたオペランドは Go の名前付き型なので、受理は underlying 一致・
  数値 underlying 同士に限る（`litRange` の oracle 視点で `time.Duration`
  のような名前付き underlying も数値と判定）。`List`↔`Go.Slice` の
  コピー（キャストはバッキングを共有する）、名前付き channel ラッパ間の
  向き変更、interface 適合（defined type はメソッドを持たない）は
  E0507 のまま。剥がれは `tyCons` を見るので宣言・インポート両方と
  連鎖（`type M = {u: UserId}` → `Int`）に効く。`litRange` も同じ剥がれを
  入れて `Go.conv 3000000000 : U32`（`type U32 = {v: Int32}`）を E0417 にする。
  emit は既存の `ConvNamed` `T(x)` で正しかったが、変換先が `*T` に解像
  される場合だけ codegen が `(*T)(x)` の parens を付けるようにした
  （`*int64(p)` は deref にパースされる）。複数フィールド record・sum・
  裸パラメータ record は従来どおり E0507。検証: spec 8.4、
  testdata/spec/ok_go_conv_defined_type・E0507_go_conv_defined_reject・
  E0417_go_conv_defined_range、testdata/golden/go_conv。

- [x] **未注釈 record リテラルが import 経由の record 型に解決されない（誤検証）**:
  `import "m/shapes"` した `shapes.Point`（`.gomi` にフィールド付き宣言あり）に
  対し `{ x = 1.0, y = 2.0 }` が "no record type has fields [x y]"（E0401）になる。
  フィールド選択 `p.x`・ctor 呼出し `shapes.Point 1.0 2.0` は解決されるので、
  残るはフィールド集合から型を逆引きする `recordByFields` が宣言をファイル
  ローカルに限定していること。未注釈リテラルと record パターンで import 先
  の record が使えない。[チェッカー](../internal/check/expr.go)
  / [problems](problems/2026-11-02-imported-record-fields.md)（2026-11-22 検証）

  解消（wave31 lane C、2026-11-22）: **ずれは存在しなかった**。
  `registerForeignTypes`（V-6 の `32650f7` 由来）が import 先 record を
  `tyCons` と `c.records` の両方に登録しており、`recordByFields` は
  最初から import 先を候補に含んでいた — two-package scratch（main
  `4c50488` でビルド）で `{x = 1.0, y = 2.0}` が `shapes.Point` に
  一意解決し、`match` の record パターンも期待型経由で解決する。
  直前の「検証済み」記述は stale バイナリによる誤検証。残る設計論点
  （import 先 record が曖昧候補集合を広げる点）は現状維持を推奨
  — [decision](decisions/2026-11-22-imported-record-literal.md)。

- [x] **関数型を返す `Scope.run` の生成 Go がコンパイルできない**: spec 6.1 の `Scope.run : (Scope -> a) -> a` は
  `a` が関数型でも書けるが、`fn f () -> Int -> Int = Scope.run <| fn s -> add 1` は Core 検証で E0901
  （`call has 2 args for Go arity 1`）になる。括弧の形 `Scope.run (fn s -> add 1)` は lowering を通るものの、
  平坦化した本体 `func(*rt.Scope, int64) int64` を `func(*rt.Scope) func(int64) int64` へ渡すので go build が失敗する。
  Go の型引数が関数型に具体化されたときの、Go 呼び出しの arity 分割とコールバックの変換の問題で、Scope に限らない可能性がある（未確認）。
  参照: [spec 6.1](spec.md)、[実装](../internal/lower/expr.go)（`goFuncRefOrAdapter`）。
  対応: Scope に限らず rt-backed な多相 builtin（`Task.spawn` も同じ）の問題だった。builtin の GoSig に未具体化の宣言パラメータを載せ、
  コールバック枠の flat arity を型引数で広げないようにした（[実装](../internal/stdlib/builtin.go) `addMember`）。値位置の Go 関数アダプタは
  Go の arity までだけ束縛し、関数型の結果は結果のまま返す。検証: `cmd/gom` の `TestRunNativeScope`（`== fn result` 節）。

- [x] **`run` スコープの `defer_err` が無効な Result で panic しない**:
  SC-3 のネイティブ化で `Scope.defer_err`（`run` 内）は `defer f()` に
  落とされ、クリーンアップが返す Result が `Unwrap` されずに捨てられる。
  runtime の `ScopeDeferErr` は `f().Unwrap()` を呼ぶため、Go 相互運用で
  混入しうる zero 値 Result は panic する — ネイブ化後はそれが静かに
  成功扱いになるずれ。[decision](decisions/2026-11-22-sc3-native-defer.md)
  / [ランタイム](../stdlib/result/scope.go)（2026-11-22 検証）
  対応: `run` 内 `defer_err` を新 `core.DeferErrDrop` に分けて
  `defer func(){ _, _ = f(struct{}{}).Unwrap() }()` を出す。エラーは
  join 先が無いので捨てるが検査は残す。検証:
  [golden](../testdata/golden/scope_native_defer.gom)（`drop_err`）、
  [native_scope](../cmd/gom/testdata/native_scope.gom)（`run_drop` —
  native/runtime 同出力）

- [x] **組み込み stdlib モジュールの `.gomi` の `//gom:noescape` が読まれない**:
  SC-2 のディレクティブは gomimport の loader だけが読み、組み込み
  List/Option/Result を登録する internal/stdlib の loadPackage は
  スキャンしなかった。結果 `List.iter` 等にスコープを捕まえた
  コールバックを渡すと E0419 の偽陽性になる。
  [チェッカー](../internal/check/escape.go) /
  [ローダー](../internal/gomimport/loader.go)（2026-11-22 検証）
  対応: スキャン/適用を internal/iface の共有ヘルパ
  （ScanNoescape/ApplyNoescape）に移し、gomimport と
  internal/stdlib の両方から呼ぶ。コールバックを呼んで捨てる
  consumer だけに `//gom:noescape` を付記（List: filter/iter/find、
  Option: filter/iter、Result: iter、cmp: fold_min/fold_max/sort_by）。
  map/and_then/fold 系はコールバックの結果が callee の結果を通って
  外へ出る（下の未解消項目）ため注釈しない。検証:
  [spec](../testdata/spec/ok_scope_stdlib_callback.gom)

- [x] **non-escaping 引数の「結果経由の Scope リーク」を検査できない**:
  non-escaping と判定された関数型パラメータ（`.gomi` 注釈でも
  check の推論でも）は「引数の値が保持されない」ことだけを意味し、
  コールバックの **戻り値** に載った `s` 捕獲クロージャは追跡されない。
  例: `run_cb (f: Int -> (Unit -> Unit)) (x: Int) = f x` に
  `fn x -> fn () -> Scope.defer s ...` を渡すと、f の結果（捕獲
  クロージャ）が呼出し結果からスコープ外へ出て、close 後に呼ぶと
  runtime panic するが E0419 は出ない。同じ穴はコールバックの結果を
  結果に含む callee（map/and_then/fold 形）全般にある。
  対応: 脱出位置の呼出しで結果型が関数を含むとき、引数ラムダの
  本体の結果位置を danger で walk（result-danger）。ローカル宣言の
  callee は `retainedProducers` でパラメータの生産物が結果に載るか
  絞り、opaque callee は保守的に true。
  [チェッカー](../internal/check/escape.go)（2026-11-22 検証）
  検証: [spec](../testdata/spec/E0419_scope_result_leak/)。
  [decision](decisions/2026-11-23-scope-result-leak.md)。

- [x] **`let` 束縛ラムダ経由の呼び出しが保守的 escaping で E0419 の
  偽陽性**: `let apply = fn f -> f ()` のようなローカル helper に
  スコープ捕獲のコールバックを渡すと `CallUnknown` で一律 danger
  となり E0419 が出ていた。対応: let 束縛ラムダに `fn` と同じ
  パラメータ escape 推論（`CallUnknown` の `*Var` callee でも
  `Symbol.Escapes` を引く）+ let 束縛の alias 伝搬（`let x = cl`
  経由の escape もパラメータに戻す）。
  [チェッカー](../internal/check/escape.go)（2026-11-22 検証）
  検証: [spec](../testdata/spec/ok_scope_let_lambda.gom)。
  なお `Scope.defer` のコールバックに non-escaping flag を付ける
  案は却下 — cleanup は scope に保持され、別スコープを捕まえた
  cleanup がその scope を生き延びて close 後に panic し得るため、
  保守的 escaping が正しい（外側 scope の capture を許せる細粒度は
  flag モデルでは表現不能）

- [x] **`gom fmt` が `//gom:` ディレクティブを `/* */` に書き換えて
  無効化していた**: 式 head・型本体の中にある `//gom:allow` /
  `//gom:noescape` を inline 化するとき `//` を `/* */` に変換して
  おり、`//gom:` 行頭プレフィックスを要求する ScanAllow /
  ScanNoescape に一致しなくなりディレクティブが黙って失われた。
  対応: format の inline 消費で `//gom:` ディレクティブを未使用
  コメントに差し戻し、EOF の own-line tail に出力する
  （name/file ベースのディレクティブは位置非依存なので動作を保つ）。
  連続・先行の空行は付けず冪等化。
  [フォーマッタ](../internal/format/print.go)（2026-11-23 検証）
  検証: [golden](../testdata/fmt/directives.out.gom)。

- [x] **spec §2 の unlabeled→labeled introduction が未実装**: spec
  2.1 は expected 側のラベルを produced のラベルなしパラメータに
  位置対応で貸す一方向の introduction を許すが、check 側の
  unification はまだラベル有無を型の同一性に含めており
  `apply (fn x -> x)`（expected `~x: Int -> Int`）は E0401。
  spec が実装に先行 — 実装 lane は TODO「unlabeled → labeled の
  introduction」を参照。
  [仕様](spec.md)、[decision](decisions/2026-11-23-labeled-arg-relaxation.md)
  対応: wave36 lane B（[PR #156](https://github.com/podhmo/gom/pull/156)）
  で `unifyFunc` の位置対応 introduction を実装し spec と一致。
  検証: [fixture](../testdata/spec/ok_labeled_intro_fn.gom)。

- [x] **production `display`/`"${v}"` 補間と evaluator の composite
  表示がずれている**: evaluator は ADT/record/list/tuple を
  comparison format で描くが、生成 Go の `display`・文字列補間は
  `fmt.Sprint` に落ちる。`lower` の `gomShowN`（assert_eq の
  operand 描画、design.md §4.8）を production 側へ転用する方向が
  lane 候補。
  [problem](problems/2026-11-04-interp-composite-display.md)、
  [棚卸し](sketch/2026-11-23-wave36-problems-sweep.md)（2026-11-23 登録）
  対応: wave43 lane C — `strInterp` の `display` CallBuiltin に
  `ShowPlan` を載せ、composite 型は既存の `gomShowN` 機構（`Prod`
  フラグで main 側へ emit）に回す。scalar は従来どおり strconv、
  `%v` は runtime recipe のまま。
  検証: `testdata/golden/record_one_field.golden.go` 等の補間が
  `gomShowN` を呼ぶ、[decision](decisions/2026-11-24-display-composite-gomshow.md)。

- [x] **`Go.Slice`/`Go.Map` 要素に Gom 宣言型を置くと `~` 制約で常に拒否される**:
  spec §8.5 の `~[]E`/`~map[K]V` 判定は `types.Identical` 前提だが、
  `boundaryTypeOf` が emit される Gom 宣言型を go/types に写せず
  `slices.Reverse` 等に `List Rec`/`Go.Slice Rec` を渡せない（E0508）。
  1 フィールド record（`type UserId = {v: Int}` → `type UserId int64`）は
  Go 的には `~int64` で `cmp.Ordered` を満たすが写せないため拒否される。
  wave37 lane D — [decision draft](decisions/2026-11-23-goslice-gom-elem.md)。
  [実装](../internal/goimport/boundary.go) [実装](../internal/goimport/constraint.go)
  対応: oracle が未判定に留まる pair は `goSatisfiesGomElems` が Gom 型の
  要素一致で受理する（宣言要素を含む con 構成のみ — tuple/関数要素は
  E0508）。残る 1 フィールド record の defined-type 受理可否は下の
  個別エントリへ。wave38 lane D（[decision](decisions/2026-11-23-goslice-gom-elem.md)、
  検証: `testdata/spec/ok_go_slice_decl_elem.gom`、gocall `declslice/`）

- [x] **リテラル shift 除数の E0414 は幅非依存のときだけ検出される**: `7 / (1 >>> 1)` のような shift ノードは `constZero` 判定時に型が未解決メタなので、32/64 bit 両幅で同じ結果に fold できる場合だけ検出される（`0 <<< 1`・`1 >>> 1` は検出可）。`255 <<< 60` のように幅で結果が分岐するものは fold を見送り、実行時に依存する（誤検出はしない）。`(Go.conv 0 : Int) <<< 1` と ascription で幅を与えれば確実に検出される — `Go.conv` は [constFold の Ascribe 透過](../internal/check/expr.go)で fold 対象。count 側の中間式は count の幅が分かるとき `foldIntAt` でその幅に wrap して fold される（`Go.conv` で Int32 にした count の `(2147483647 + 1) % 33` は -2 と fold され、負 count として fold を見送る）。規則: [checkArith の E0414](../internal/check/expr.go)（wave38 lane B レビュー修正時に判明）
  - wave43 lane D で確認: `constZero` は revisitDivs（defaulting 後）で判定するため shift の型は operand の確定幅を持ち、幅分岐はもう未確定に残らない — `x:Int32 / (255 <<< 60)` は 0 に fold して E0414、`x:Int / (255 <<< 60)` は実行時 wrap の非零マシン値と一致で非報告（検証: [E0414_div_shift_width.gom](../testdata/spec/E0414_div_shift_width.gom)、[ok_div_shift_width.gom](../testdata/spec/ok_div_shift_width.gom)）。幅が本当に残るのは defaulting でも解けないメタだけで、両幅一致のフォールバック（`1 >>> 1`）はそのまま残す。

- [x] **`Go.nil` と `Ptr.nil` の重複**: `Ptr T` の nil は `Ptr.nil` と
  `Go.nil` の両方で書ける（wave38 lane C で `Go.nil : Unit -> a` を導入。
  案B として `Ptr.nil` は後方互換のため残置 — [decision](decisions/2026-11-23-nil-spelling.md)）。
  `errors.As` target 検査 (W0502) は両方の綴りを認識する。
  `GoError` 型注釈では unify の通常経路がメタを束縛し
  `rt.Nil[error]()` を emit する。`Go.Any` 型注釈・Go `any` 引数の
  位置では unify の isGoAny 経路が nil-obligation メタだけを捕捉し
  `rt.Nil[any]()` を emit する。
  残件: bare 参照 `{let f = Go.nil; f ()}` の `?a` が宙吊りのままなら
  E0407（注釈を求める — 他の関数値と同じ制約）。
  [実装](../internal/check/apply.go)（2026-11-24 登録・同 wave で解消）

- [x] **1 フィールド record の `~` 制約は依然拒否**: `type UserId = {v: Int}`（Go では `type UserId int64` の defined type）は Go 的に `~int64` を満たすが、boundaryTypeOf が宣言型を写せないため要素比較の対象にならず E0508 のまま。多フィールド record（struct emit）は正しく拒否される — defined type 経由の受理可否は gap として残る（wave38 lane D レビュー対象外・[decision](decisions/2026-11-23-goslice-gom-elem.md)）— **調査済み: wave40 lane D で [decision](decisions/2026-11-24-onefield-record-tilde.md)。解消: wave41 lane A — `goSatisfiesGomElems` が union 制約で宣言型を `definedUnderlying` で peel し、approx 項のみ oracle に再委譲する（exact 項は defined type を含まず拒否のまま）。検証: `testdata/spec/ok_onefield_record_tilde.gom`、`testdata/spec/E0508_onefield_record_tilde.gom`、`testdata/golden/go_generics.golden.go`（`Clamp64[UserId]` の verbatim instantiation）**

- [x] **literal→宣言型の代入可能性**: Go では `Clamp64(u, 0, 100)` は untyped constant が `UserId` に代入可能で通るが、gom はリテラル引数の conform が先に E0401「expected a numeric type, got UserId」で落ちる。`~` 制約受理とは別経路で literal→宣言型の代入可能性が要る（wave40 lane D で発見）**解消: wave42 lane C — [decision](decisions/2026-11-24-literal-declared-assignable.md)。`satisfies` が数値・順序の型クラス判定を `definedUnderlying` の peel 済み underlying で行い、defined type emit の宣言型を Go の defined type 規則で受理（struct emit は拒否のまま）。lower は宣言型に解けた Lit を `core.Conv` に包み `UserId(0)` と materialize。検証: `testdata/golden/go_generics.gom`（`clamp_id_lit`・`bump_id`・`id_bound`）、`testdata/spec/ok_literal_declared.gom`、`testdata/spec/E0401_literal_declared.gom`**

- [x] **sum 要素の slice/map 受理は `comparable` 実行時 panic の余地を残す**: `type Shape = | Rect {r: Int} | Group {items: List Int}` のような sum は sealed interface として emit される。wave38 lane D の要素 fallback で `slices.Contains`（`E comparable`）に `Go.Slice Shape` を渡せるようになったが、interface 値の `==` は動的値が非 comparable（`List` ペイロードの variant など）だと実行時 panic する。Go でも同じコードはコンパイルされて同じく panic するので Go 意味論どおりだが、gom の宣言型が「比較可能」を見た目に依ることは lane D の受理で新たに露出した — `goReprComparable` が interface repr を受理する限り残る（wave38 lane D レビュー指摘・検討対象外） **調査済み: wave40 lane E で [decision](decisions/2026-11-24-sum-comparable-panic.md) — 推奨案 A（`goReprComparable` を sum/Option で payload まで narrow する）。あわせて `Go.FuncN` 型引数が default 分岐で `true` を返し func 型の `comparable` 呼び出しを受理して生成コードが `go build` に落ちる付随 gap を確認。解消: wave41 lane B — kindSum は全 variant の全フィールドに、Option は要素に payload 判定を畳み（再帰は coinductive に受理、`Task` は handle 比較なので常に comparable、import 型は registerForeignTypes の宣言で畳む — foreign 宣言のフィールド内で非修飾名は import 先の builtin を指し、呼び出し側の `type List` などの shadow は届かない）、`Go.FuncN` は func 型として非 comparable に。opaque interface（`GoError`・`Go.Any`・named Go interface）は Go の受理のまま残す。[実装](../internal/check/unify.go)（`cmpWalk.hasS` が宣言スコープを畳む）検証: [ok_comparable_sum_payload](../testdata/spec/ok_comparable_sum_payload.gom)、[E0508_comparable_payload](../testdata/spec/E0508_comparable_payload.gom)、[E0508_comparable_shadow](../testdata/spec/E0508_comparable_shadow.gom)、[gocall cmpsum](../testdata/gocall/cmpsum/)**

- [x] **E0513（`Go.nil` 非 nil-able 拒否）が `internal/diag/codes.go` に未登録**: wave38 lane C で `check.go`/`expr.go` から `diag.Error("E0513", ...)` を直接発行したが codes registry にエントリがなく、`docs/error-codes.md` にも出ない — spec fixture（`E0513_go_nil`）は通るが `gom explain E0513` は機能しない。wave38 lane C の見落とし — **解消: wave40 lane C で E0513 を codes registry に登録（`gom explain E0513` が解説を返すことを確認、例の `P Int` 表記を `Ptr Int` に修正・spec 参照を 8.6 に）**

- [x] **workspace 単位の vendoring（`go work vendor`）を loader が見ない**: Go 1.22+ の
  workspace vendoring は `<workroot>/vendor` を使うが、`gomimport` の vendor 解決は
  importing file の最寄り `go.mod`（module 側）の `vendor/` のみを見ていた。
  **解消: wave42 lane D/E で `vendorDir()` を導入 — workspace（`go env GOWORK` で検出）は
  `## workspace` marker のある `<workroot>/vendor` のみを使い、module vendor は workspace 外のときだけ。
  modules.txt のリストが vendored 集合の正（列挙されているパスは .gomi が無くても vendor 側に
  解決 — Go が組むのはその copy なので、module 側の違う interface に逃げない。manifest が空なら
  dir+`.gomi` の存在でフォールバック — 未列挙の parent dir は module 候補を覆い隠さない）、
  workspace 下で `go list -m all` が失敗する際は `-mod=readonly` リトライ＋ `use` 成员を
  go.work/go.mod から読む。
  検証: [テスト](../internal/gomimport/loader_test.go)（`TestLoadWorkspaceVendoredPackage`）**

- [x] **spec suite の共有 loader が import した record 宣言を後続 fixture の record literal 判定に持ち越す**: spec harness は 1 つの `gomimport.Loader` を subtest 間で使い回し、`registerForeignTypes` が「これまでに読み込んだ全 .gomi の宣言」を呼び出し側の `records` に畳み込む — import した fixture 側 record のフィールド名（`x` 等のありふれた名）が、後続 fixture の `{x = ..}` literal の持ち主判定（E0407 曖昧判定）を汚染し、該当 fixture を単独で回すと通るのに全体実行では fail する（wave41 lane B で発覚 — `testdata/spec/foreignpkg` のフィールド名をユニークに変えて回避）。呼び出し側で実際に import された record だけを畳む正規化が本筋の修正。参照: [実装](../internal/check/files.go)（`registerForeignTypes`）、[実装](../internal/build/harness_test.go)（`specCompile` の共有 `ml`）、[実装](../internal/check/expr.go)（`recordByFields`）
  - 解消（wave42 lane A）: `check.ScopedTypeDeclSource`（`TypeDeclsFor(roots []string)`）を新設し、checker は source が実装していれば「当該ファイルの非 Go import 群（`importRoots` — `res.ImportPathOf` で canonical 化）＋その import 先自身の import を辿る推移閉包」の宣言だけを `registerForeignTypes` へ畳み込む。loader 側は `pkgDecls`（パッケージ別の宣言）と `pkgImports`（そのパッケージの .gomi import 群）を記録し、`TypeDeclsFor` が BFS 閉包を返す — signature が参照する transitive な package も届く。unscoped な source（`internal/stdlib` 等）は従来どおり `TypeDecls()` 全量にフォールバック。`foreignpkg` のフィールド名を意図的衝突名（`x`/`y`/`d`）に戻して spec suite 全体がそのまま回帰検証になる形にした。検証: `TestTypeDeclsForScopesToImportClosure`（loader_test.go）+ spec suite 全体実行。

- [x] **`cmd/gom/cli.go` の `canonicalImport` が `cmp` を stdlib 短名として扱わない**: `stdlibPaths` と同趣の表だが `cmp` が抜けており、import パスの canonicalize でずれが出うる。**解消: wave42 lane B で `gomimport.CanonicalPath` を export して cmd 側はそれに委譲 — 手複写テーブル廃止、`StdlibShortNames()` 全件の unfold を `TestCanonicalImportStdlibNames` でピン**（検証: [実装](../cmd/gom/cli_test.go)、[実装](../internal/gomimport/loader.go)）

- [x] **9 要素以上の spelled tuple が check を通るが codegen が未定義の `rt.TupleN` を吐く**: `rt` の tuple は `Tuple8` までしかなく、関数シグネチャの 8 結果上限（E0510）は型位置の tuple arity を縛らない — `(Int ×9)` をペイロードや戻り型に書くと check は通り、生成 Go が `undefined: rt.Tuple9` で `go build` に落ちる（wave41 lane B で `rt.Tuple64` 相当を確認; fuzz seed#275 も同経路）。check で上限を診断するか rt を拡張するかは未決。参照: [実装](../internal/codegen/types.go)（`tupleType`）、[実装](../rt/tuple.go)
  - wave43 lane A で解消: 8 要素超は `V0..Vn` を持つ匿名 struct に降りて emit（[decision](decisions/2026-11-24-wide-tuple-anon-struct.md)、検証: [tuple9.gom](../testdata/golden/tuple9.gom)）。check 側に arity 上限は設けない。

- [x] **`Ok n` の `Unit` 束縛を文字列補間すると生成 Go が `declared and not used` になる**:
  `match r () { Ok n -> ignore (fmt.Println "ok ${n}") ... }`（`r : Result Unit String`）が
  check/build を通るが、生成コードは補間に `"()"` リテラルを使い、bind した `tmp` が
  未参照で `go build` に落ちる（"declared and not used: tmp3"）。回避は `Ok _ ->`。
  最小再現と文脈は [調査](sketch/ja/2026-11-24-tutorial-gap-enumeration.md)（tutorial 16 章
  執筆中に発見）。未確認: `Unit` ペイロードの他の束縛位置（`let`・他の ctor）でも
  同じか。（2026-11-24 登録）
  - 解消（wave48 lane A）: `display` / comparison scalar の Unit recipe は結果が定数でも
    operand を参照する `rt.ShowUnit` を呼ぶ。match payload の束縛が補間だけに使われる場合も
    生成 Go が残り、`ok ()` を eval/compiled で一致させた。検証:
    [unit-payload-splice-verify](sketch/2026-11-26-wave48-lane-a-unit-payload-splice-verify.md)、
    [unit_payload_splice.gom](../testdata/golden/unit_payload_splice.gom)、
    `unit_payload_splice_binding`（[compare_test.go](../internal/build/compare_test.go)）

- [x] **`gom test` が生成テストを持つパッケージで手書き `main_test.go` を無条件上書きする**:
  `r.Output.TestSource != nil` の場合 `writeFile(tst, ...)` が marker 判定なしで上書きする
  （`cmd/gom/test.go`）。marker ガード（`isGomGenerated`）が効くのは「生成テストがない側の
  stale 削除」だけで、手書き `_test.go` を保持する旨のコメントと実態がずれている — tutorial
  ハーネスは snapshot/restore で回避（tutorial/run.sh・tutorial_test.go、2026-11-24 登録）。
  解消（wave45 lane D）: test の `.go` / `_test.go` 書き出しも `writeGenerated` 経由になり
  marker のない既存ファイルは拒否される（E0003 診断）。検証: `writeGenerated` を両 emit 経路が
  使うこと（[test.go](../cmd/gom/test.go)）と TestBuildClobberGuard（[cli_test.go](../cmd/gom/cli_test.go)）

- [x] **`gom info` の再生成が `//gom:noescape` / `//gom:result-notaint` を落とす**: spec のディレクティブ表は両者を「`gom info` が書き出し」とするが、`gom info stdlib/list` で `stdlib/list/list.gomi` を再生成すると既存の `//gom:result-notaint take 0`・`//gom:result-notaint sort_by 0`・`//gom:noescape sort_by 0` 行が差分で消える（検証は sandbox での観測のみ・revert 済み）。noescape/notaint の推論が info の経路で走らないか、それとも書き出し自体が落ちるのかは未確認。参照: [spec のディレクティブ表](spec.md)（`//gom:noescape`/`//gom:result-notaint` 行）、[実装](../cmd/gom/iface.go)（`gom info` の emit 経路）。記録: [gotchas](sketch/ja/2026-11-24-sandbox-explorer2-gotchas.md) §3（sandbox 探索 run 2）。wave47 lane C として採択（directive bug のみ、2026-11-25）
  - 解消（wave47 lane C）: 原因は extern メンバに推論対象の本体がないこと。本体のある宣言は再推論し、`@extern fn` / 関数型の `@extern let` では同じ package directory で canonical シグネチャが無変更の同名メンバだけ既存 `.gomi` の directive を引き継ぐようにした（[decision](decisions/2026-11-25-gomi-extern-directive-carry.md)、検証: [sketch](sketch/2026-11-25-wave47-lane-c-gomi-directives-verify.md)、`TestInfoCarriesExternEscapeDirectives`）

- [x] **`gom explain E0513` の nil-able 一覧に `Go.FuncN` がない**: spec 8.6 節は `Go.FuncN` を nil-able な型に数えるが、`gom explain E0513` の解説文は「pointers, channels, Go.Slice, Go.Map, Go.Any, GoError, and named Go types whose underlying can hold nil」と列挙し `Go.FuncN` を含まない。参照: [codes.go](../internal/diag/codes.go) の E0513 エントリ、[gotchas](sketch/ja/2026-11-24-sandbox-explorer2-gotchas.md) の E0513 行（sandbox 探索 run 2）。解消（wave48 lane F）: nil-able 一覧に `Go.FuncN` を追加し、生成済み error-codes 表も同期（[codes.go](../internal/diag/codes.go)、[error-codes](error-codes.md)。検証: `go test -count=1 ./...`）。

- [x] **spec §7 が record の abstract 宣言を明記していない**: `.gomi` に `type T` と bare 宣言すると record 型でもコンストラクタが封じられる（import 側の record literal が E0401 — sandbox run 2 の `shop/domain` で実検証）が、spec §7 のルール 3 は「sum type はコンストラクタまで書けば透明、名前だけ書けば抽象」と sum type にしか言及していない。`type Canvas` の例は abstract を示すが record への適用が読めない。検証記録: [sumtypes](sketch/ja/2026-11-24-sandbox-explorer2-sumtypes.md)「言語側の穴」節（2026-11-24 登録）。解消（wave48 lane F）: spec §7 の abstract 規則に record を明記（[spec](spec.md)。検証: `go test -count=1 ./...`）。

- [x] **`Go.conv` の `List` → `Go.Slice` で gom 宣言要素型が E0507 になる制限が spec にない**: spec 8.4 節末尾の `Go.conv` 記述はこのペアを「要素型が一致するときに限る」と述べるが、`Go.conv xs : Go.Slice Entry`（`xs : List Entry`、`Entry` は gom の record）は要素型が一致していても E0507 で拒否される（実測確認）。一方、適合位置の `let gs : Go.Slice Entry = xs`（ascription）は通る — `sliceConv` は gom 要素を許す。`Go.conv` 経路だけが gom 宣言要素を弾く差分が spec に明記されていない。参照: [spec §8.4](spec.md)（`Go.Slice T` と `List T` の間の `Go.conv` の段落）、sandbox 探索 run 2 の観測（[log](sketch/ja/2026-11-24-sandbox-explorer2-log.md)）。2026-11-24 登録。解消（wave48 lane F）: spec §8.4 の `Go.conv` 要素一致規則に `List` ↔ `Go.Slice` の Gom 宣言要素 E0507 制限を明記（[spec](spec.md)。検証: `go test -count=1 ./...`）。

- [x] **String / Char / Bool / unit リテラルは宣言型に代入できない**: `type Name = {n: String}` に `let x : Name = "x"` は型不一致のまま — 数値リテラルは meta 制約経路で `definedUnderlying` の peel が効くが（wave42 lane C、[decision](decisions/2026-11-24-literal-declared-assignable.md)）、文字列系は concrete 型で等価 unify が直接落ちる。Go の untyped constant 規則と同型にするなら等価 unify 側にも peel が要る別規則。発見: wave42 lane C の設計範囲確認で分岐として記録
  - 解消（wave43 lane B）: 値レベルの conform（`conformExpr` の `scalarLitConv`）が `*Lit` ノードだけを剥がれ照合に回し、`Ascribe{Conv: true}` で `Name("x")` と materialize — Go の「untyped constant はリテラルから生まれる」規則の写像で、型付き変数は E0401 のまま（[decision](decisions/2026-11-24-scalar-literal-declared.md)、検証: [ok_scalar_lit_declared.gom](../testdata/spec/ok_scalar_lit_declared.gom)、[E0401_scalar_var_declared.gom](../testdata/spec/E0401_scalar_var_declared.gom)）

- [x] **match アームの literal パターンと record パターンの重複が E0302 に届かない**: 宣言型（`type UserId = {v: Int}` → `type UserId int64`）の scrutinee に対し、数値 literal パターン（`0 ->`）と record literal パターン（`{v = 0} ->`）は同じ値域を表すが、exhaustiveness／重複判定は両者を別の形状として扱い、到達不能アームや非網羅の診断（E0302 系）が逃げる。literal→宣言型 conform（wave42 lane C）の受理側拡大に伴う診断完全性の未整備 — 受理は正しいが判定側の記述子が literal↔record の等価を知らない。発見: #207 レビュー（wave42 lane C）。解消: `conv.alts` が 1-field record 型の literal パターンを等価な record cell（`{v = <lit>}`、ネストは再帰 peel）に変換し両者が同じ cell を共有（wave44 lane H）。検証: [E0302_lit_vs_record_arm.gom](../testdata/spec/E0302_lit_vs_record_arm.gom)

- [x] **宣言型の1-field recordへのスカラー代入で splice 表示が eval と compiled で揺れる**: `type Flag = {on: Bool}` に `let f : Flag = true` と代入したとき、`"${f}"` は eval では `true`、compiled（`.go` 生成物）では `{ on = true }` と描かれる。eval は束縛値をスカラーのまま持ち（1-field record の peel）、codegen は record として materialize するため同一値の表示が分岐。正準形を決める decision が要る — eval を VRecord 化するとスカラー算術・等価が壊れ、codegen をスカラー化すると record literal 代入との整合が取れない。発見: #216 レビュー（wave43 lane C）。関連: [verification sketch](sketch/2026-11-24-display-gomshow-verify.md)
  - 解消（wave45 lane C）: eval の splice 表示を型駆動に統一 — scalar は値として scalar のまま保持し、描く直前に静的型から合成 record 形状を構成（[decision](decisions/2026-11-25-splice-display-type-driven.md)、検証: compare_test.go の splice_*_record_shape）

- [x] **boxed `Go.Any` equality が foreign named scalar の nominal type を落とす**: `time.Duration` と `goiface.Ticks` のような異なる named int64 型は、eval ではどちらも payload `VInt` + static type tag 付き `VHost` になるが、equality が payload だけを `reflect.DeepEqual` で比較するため同値と誤判定する。compiled の `rt.Equal` は生の Go 値どうしの DeepEqual なので dynamic type が違い false。発見: wave46 lane D 調査。解消: `VHost` equality が payload 比較の前に emitted-Go-type 名を比較（`hostBoxRepr`）— nominal type を区別し、`Int`/`Int64` のように同じ `int64` に emit される型は従来どおり一致。検証: compare_test.go の `go_any_boxed_named_type_identity`、[調査](sketch/2026-11-25-wave46-lane-d-width-investigation.md)

- [x] **named Go unsigned integer の eval 算術・表示が幅と符号を落とす**: `os.FileMode`（underlying `uint32`）の `4294967295 + 1` は compiled が uint32 wrap で `0` を返す一方、eval は signed int64 で `4294967296` と計算し、splice も符号付き十進に描く。発見: wave46 lane C review。解消: evaluator に integer width/signedness oracle を追加し、named integer の算術は underlying の幅と符号で wrap、unsigned の splice は `uint64` 十進で描く。検証: compare_test.go の `splice_go_named_unsigned_width`

- [x] **named Go scalar の splice 表示が eval と compiled で分岐**: `let d : time.Duration = 1` は eval が scalar payload を `1` と描く一方、compiled は `%v` が `String()` を呼んで `1ns` を描く。発見: wave46 lane C。解消: underlying が numeric / bool / string の named Go scalar は `ShowGoScalar` で underlying conversion 後の strconv 表示に揃え、fmt の Stringer を通さない（[decision](decisions/2026-11-25-go-named-scalar-display.md)、検証: compare_test.go の `splice_go_named_scalar_underlying`）

- [x] **foreign named scalar（`type SmallRatio float32` 等）の composite 内表示が eval と compiled で分岐**: compiled の showOperand は opaque 値を括弧で包む規則のため `[(0.3)]` / `{ r = (0.3) }` と描くが、eval は値レベルで foreign 性を持たず（VFloat 等の scalar）括弧なしで描く。width-32 の入れ子表示精度（値の幅伝播は wave45 lane B で下地済み）もこの括弧 canonical が決まらないと検証できない。writeOperand の括弧判定を値駆動から型駆動にする再設計が要る。発見: #230 レビュー（wave45 lane B）。解消: evaluator の nested operand を静的型駆動化し、foreign named scalar は scalar underlying の内容を表示しつつ opaque operand として括弧で包む。width-32 と unsigned の nested 表示も検証 — [decision](decisions/2026-11-25-writeoperand-type-driven.md)、[検証](sketch/2026-11-25-wave46-lane-a-writeoperand-verify.md)
  - wave46 lane C メモ: scalar の中身の表示は `ShowGoScalar` に揃ったが、`showOperand` の括弧規則は lane A の再設計対象として変えていない
  - wave46 lane D 調査: width 伝播自体に残件はない（`Go.conv` は eval で unsupported、width-32 算術は `W=32` 伝播済み、cross-width boxed-any は Go の dynamic-type 区別どおり）。残る width-32 入れ子表示の検証は lane A（writeOperand の型駆動再設計）にブロックされている。調査記録: [sketch](sketch/2026-11-25-wave46-lane-d-width-investigation.md)

- [x] **type-erased composite の nested 表示内容が eval と compiled で分岐**: 型パラメータを残す operand（例: generic helper 内の `x: a` を list/tuple に入れる）について、compiled の gomShow は `ShowRuntime` に落ちて Go `%v` の綴り（slice の空白区切り・struct 綴り）を使うが、evaluator oracle は Gom comparison display 側の綴りで描く。lane A は括弧 canonical と runtime fallback の適用境界を揃えたが、描画内容の `%v` 再現は未解決。発見: wave46 lane A 検証（[sketch](sketch/2026-11-25-wave46-lane-a-writeoperand-verify.md)）。wave47 lane A として採択（compiled/eval 共通 runtime renderer で Gom 表示へ寄せる、2026-11-25）
  - 解消（wave47 lane A）: `ShowRuntime` を `rt.ShowRuntime` に変え、runtime representation が識別できる tuple / list/array / record / variant / Option / Result を Gom comparison display で描くようにした。record / variant は generated show metadata を reflection が引き、opaque Go 値は `%v` に留める。`Char` は rune/Int32 と区別できないため runtime fallback では両側とも数値表示（[decision](decisions/2026-11-25-type-erased-runtime-display.md)、検証: [sketch](sketch/2026-11-25-wave47-lane-a-runtime-display-verify.md)）

- [x] **`host.gom`→`host.go` で同名の手書き `.go` を上書きする**: 生成物と同名の手書きファイルが clobber される（selfish 移植 — [sketch](sketch/ja/2026-11-24-selfish-port.md)）。解消（wave45 lane D）: 生成 `.go` の書き出しは marker ガード付き — 既存ファイルが `// Code generated by gom. DO NOT EDIT.` で始まらなければ拒否し、shim.go 慣習をエラーが案内する（`writeGenerated`、[テスト](../cmd/gom/cli_test.go) TestBuildClobberGuard）

- [x] **write 失敗の exit 規則が build-driver decision（stderr + exit 2）と不整合**: E0003 診断化で exit 1 に変更。解消（wave45 lane D）: 新 decision で Supersede — [write-failure-e0003](decisions/2026-11-25-write-failure-e0003.md)。検証: TestBuildClobberGuard が E0003 と exit 1 を確認（[cli_test.go](../cmd/gom/cli_test.go)）

- [x] **引数なし `@extern fn name () -> T` の `name(struct{}{})` 規約が spec に例示されていない**: spec の `@extern` 規則と Unit 呼出し規則（`f(struct{}{})`）は定められているが、Go 側を `func name(_ struct{})` で受ける必要があることは extern 節に例がなく読み取りづらい（selfish 移植 — 同上 sketch）。解消（wave48 lane F）: spec §1 の `@extern fn` 規則に `func noArgs(_ struct{}) T` の例を追加（[spec](spec.md)。検証: `go test -count=1 ./...`）。

- [x] **カリー適用の複数行記述がパースに弱い**: `List.fold\n  (fn ...)\n  acc\n  xs` で E0401 — 文法（NL-2）を変えず慣例で解決すると決定（`|`>` パイプライン or 適用全体を `( )` で括る）。`(`/`[` の line-start 追加は `()` 終端ブロック等を壊すため却下。guide に記述追加（wave44 lane G、[decision](decisions/2026-11-24-multiline-application.md)）

- [x] **`Result (Option T, U)` の payload Option 宣言は extern 宣言側でのみ選べる**: メソッド直呼びの n-ary result は verbatim 固定なので `Ptr.to_option` の後包みが要る（selfish 移植 stage 4 nil 監査 — 同上 sketch）
  - 解消というより決着（wave45 lane G）: verbatim 維持を採用 — auto-wrap は arity 非一貫か err==nil ⟹ non-nil 慣習の多数派 API への unwrap 強制のどちらかになり、後包みは宣言的ビューと意味的に等価な1行のコンビネータ（[decision](decisions/2026-11-25-nary-result-ptr-verbatim.md)、[検証](sketch/2026-11-25-nary-ptr-verbatim-verify.md)）

- [x] **`@method` は `Result` 返りを禁じている（E0420）**: `encoding.TextUnmarshaler` 系（`UnmarshalText([]byte) error` 等 error を返す Go interface）には使えない — defined type の `UnmarshalText` は同パッケージの `shim.go` に Go で書く回避が必要（selfish 移植 — 同上 sketch、open-questions も参照）。解消: `Result T GoError`（および `Result (Tuple ...) GoError`・`Result (Option T) GoError`）を許容し、メソッドは `(T', error)` / `error` に unwrap して emit（spec §8.9、decisions/2026-11-21-go-iface-impl の「2段目」を実装）。非 `GoError` payload は引き続き E0420。検証: gocall `methodres`（io.Writer / encoding.TextUnmarshaler / fs.ReadDirFS の Go 側適合）、golden `method_result`、spec `ok_method_result` / `E0420_method_result_payload`（wave44 lane C）

- [x] **共有メタを持つ部分適用でスカラーリテラルが宣言型に materialize できない**: `fn pair (x: b) (y: b) -> String` の残り `?b` を want 側の `Name` に pin する前に、供給リテラル `pair "x"` の conform が `?b := String` に commit してしまい `let g : Name -> String = pair "x"` が E0401。`?b` が result 位置にも現れる形は result-pin が救う。数値リテラルは bind を遅延するがスカラーは concrete 型で即 bind — 修正は pin 拡大ではなくリテラル→meta bind の遅延（#215 escalate、wave43 lane B）
  - 解消（wave44 lane B）: 供給スロットが静的に決まる部分適用では残余パラメータも want に向けて pin する（`fillUsed` + `applyResidual`）— `"x"` は `Name("x")` に materialize。リテラルの bind 遅延は不要だった（[decision](decisions/2026-11-24-partial-app-pin-params.md)、[検証](sketch/2026-11-24-partial-app-pin-verify.md)、fixture `testdata/spec/ok_scalar_lit_partial_pin.gom`）

- [x] **Char-backed 宣言型の splice 表示が rune 数値になる**: `type C = {ch: Char}` に `let c : C = 'a'` すると `"${c}"` は `97`（rune の数値、`fmt.Sprint`）と出る一方、裸の `Char` は `a` と文字で描かれる。宣言型経由の表示が underlying の Char 表示規則を拾わない非対称。発見: #215 レビュー（wave43 lane B、tutorial step 23 で言及済み）
  - 解消（wave43 lane C）: gomShow 化で declared 型は record renderer 経由となり `{ ch = 'a' }` と描かれる（rune 数値は出ない）。残る分岐は scalar-bound 値の oracle/compiled 表示差 — 直上の「宣言型の1-field recordへのスカラー代入」の項目を参照

- [x] **`@method` の境界綴りで `Int` は `int` に出る — `int64` を要求する interface には適合しない**: `int` と `int64` は Gom 側で同じ `Int` に畳まれるため、メソッド emit は interface 側が期待する `int` を選ぶ（decision doc の `Write(...) (int, error)` 例に倣った）。`io.Seeker.Seek(int64)` や `io.ReaderAt.ReadAt(_, int64)` のような `int64` パラメータを持つ interface には、check 側の `types.Equal` は通っても生成コードが Go コンパイルで不一致になる（wave44 lane C で発見）
  - 解消（wave45 lane A）: 適合判定を raw 視点の幅比較に変更 — raw の `int` 位置は `Int`、`int64` 位置は `Int64` で書き分け、間違いは E0401。検証: [decision](decisions/2026-11-25-method-iface-width-exact.md)、[検証](sketch/2026-11-25-method-iface-width-verify.md)、[ok_method_iface_width.gom](../testdata/spec/ok_method_iface_width.gom)

- [x] **多引数適用の inline lambda が型 pin されず E0401 になる回帰**: `List.fold (fn api op -> op api) base ops`（`ops : List (API -> API)`、`base : API`）は旧 main（33fa68f）では通ったが、wave43/44 以降は lambda のパラメータが `?1 -> ?2` の未解決のまま「expected API」で落ちる。注釈付き lambda（`fn (api: API) (op: API -> API) -> op api`）や名前付き関数にすると通る。[`checkApply`](../internal/check/apply.go) の want-pin 拡張（[decision](decisions/2026-11-24-partial-app-pin-params.md)）前後で、非注釈 lambda への expected-type 伝播が失われた疑い — 受理されるプログラム集合が狭まったため回帰と判断。最小再現: `type API = { config : String }` と `fn api_new (name: String) (ops: List (API -> API)) -> API = { let base = { config = name }; List.fold (fn api op -> op api) base ops }`。発見: selfish 移植スタックの main への rebase（2026-11-25 登録）
  - 解消（wave45 lane H）: 真の原因はメタ callee の pin — `op api` のような未解決メタの適用では flattenFunc が params 空・ret=callee 型自身を返すため、defined-type want の pin が **callee の型メタそのもの**を非関数の want に束縛し、over-application の機構が関数形に整形する余地を奪っていた。引数が flat パラメータを超える適用（over-application）では pin 自体を skip するように修正 — want は連鎖の最終結果のものであって ret のものではない。検証: [ok_lambda_meta_callee_fold.gom](../testdata/spec/ok_lambda_meta_callee_fold.gom)（登録は [#235](https://github.com/podhmo/gom/pull/235) から取り込み）

- [x] **incremental build cache の dependency hash が compile 時観測ではなく commit 時再観測**: design は「自分のソースか依存先のインターフェースのハッシュが変わったときだけ再コンパイル」とするが、`.gomi` / Go dep / module file は compile 中に読んだ内容ではなく commit 時の現在内容を manifest に記録する。compile 中に依存が変わると新しい依存版の fingerprint で commit され、古い依存版から生成した output が後続 run で hit しうる。Quint モデルで race witness を確認（未再現のモデル上の問題）。参照: [sketch](sketch/ja/2026-11-26-buildcache-quint.md)、[実装](../cmd/gom/buildcache.go)
  - 解消（wave48 lane B）: `.gomi` は compile へ渡した exact bytes、Go dep dir は importer resolve 時、module file は compile 開始前の fingerprint を manifest に記録し、commit 前の再検証がずれたら manifest を書かないようにした。検証: [wave48 lane B 検証](sketch/2026-11-26-wave48-lane-b-buildcache-race-verify.md)、`TestBuildCache_CommitRejectsPostCompileGomiEdit`

- [x] **`.gomi` directive scan が spec の attachment 規則を見ていない**: spec 付録 A は `//gom:` directive が効くのを「宣言直上に連続するコメント行の run」に限定するが、`internal/iface.scanDirective` は `.gomi` 全体の行頭 prefix だけを見て収集し、空行を挟んだ detached 行や宣言に付かない行も有効になる。loader 側も同じ scan 結果を使うため、再生成引き継ぎだけでなく import 解釈も spec より広い。発見: wave47 lane C の directive 引き継ぎ調査（2026-11-25）。対象: [scanDirective](../internal/iface/noescape.go)、[spec 付録 A](spec.md)。解消（wave48 lane D）: `.gomi` メンバ directive は宣言または attribute 行へ付着した連続コメント run のみ読むようにし、テストと mutable fixture を規則へ合わせた（[decision](decisions/2026-11-26-gomi-abstract-private-carry.md)、[検証](sketch/2026-11-26-wave48-lane-d-gomi-metadata-verify.md)）

- [x] **E0301 の text 出力は spec 例の不足パターン詳細を出せない**: spec §4 の `--format text` 例は `patterns not covered:` の詳細行を示すが、現行の text emitter は `data.missing_patterns` を解釈せず、E0301 の出力には不足パターン名が出ない。JSON には `data.missing_patterns` と placeholder fix が入っている。DMMF の進化テストでも、追加 variant のどれが不足かを人間が text 出力から読めないことが再確認された。モデル拡張（`labels` / `details`）か spec 例修正かは未決。参照: [spec §4](spec.md)、[text emitter](../internal/diag/emit_text.go)、[problem](problems/2026-11-02-text-format-detail-block.md)、[PR #256 audit](sketch/2026-11-26-wave48-lane-g-owner-ideas-audit.md)、[DMMF fit](sketch/ja/2026-11-26-dmmf-order-taking-fit.md) 解消: wave49 lane D — text emitter が E0301 に限り `data.missing_patterns` を `patterns not covered:` ブロックとして描く。汎用 `labels` / `details` wire は導入せず open question に残す（[decision](decisions/2026-11-27-e0301-text-missing-patterns.md)、[検証](sketch/2026-11-27-wave49-lane-d-e0301-text-verify.md)）。（2026-11-26 登録）

- [x] **`&&` / `||` の右辺評価が evaluator と生成コードでずれる**: evaluator は `false && x` / `true || x` で右辺を評価しないが、lower は両 operand を先に atom 化するため、生成コードでは右辺の副作用や panic が短絡前に実行される。DMMF 適合性調査でも境界ロジックでは `if` に書き分ける注意として扱った。修正自体は spec 明記を伴う実作業として TODO 化済み（wave48 lane H）。解消（wave49 lane A、2026-11-27）: lower で `&&` / `||` を `core.If` へ下ろし、右辺の複雑な評価を分岐内へ閉じ込める。spec §1.2 に短絡規則を明記し、`no () && todo ()` / `yes () || todo ()` の形で eval と compiled の一致を確認。参照: [evalBinary](../internal/eval/eval.go)、[binaryExpr](../internal/lower/expr.go)、[test](../internal/build/shortcircuit_test.go)、[decision](decisions/2026-11-27-logical-shortcircuit-lowering.md)、[調査](sketch/ja/2026-11-26-dmmf-order-taking-fit.md)（2026-11-26 登録）

- [x] **stdlib コメントが層変換の不存在を示したままだった**: `stdlib/result/result.gom` は `Result.to_option` が存在しない旨、`stdlib/option/option.gom` は `Option.to_list` が存在しない旨のコメントを残していたが、wave21 lane 2 では両方とも compiler-owned forwarding conversion として存在し、spec §5 もその面を正にしている。DMMF fit report が stale なコメントを参照して `Result.to_option` 不足と誤判定した。解消（wave48 lane H、2026-11-27）: 両コメントを現行配置へ修正し、report 側の記述も訂正。参照: [decision](decisions/2026-11-18-stdlib-conv-placement.md)、[spec §5](spec.md)、[DMMF audit](sketch/2026-11-27-wave48-lane-h-dmmf-fit-audit.md)

- [x] **静的な期待型のない無名レコードの `List.fold` acc は型推論が通らない（E0407）**: wave50 lane E で戻り値など静的に分かる record 期待型がある場合は解消（[検証](sketch/2026-11-27-wave50-lane-e-record-context-verify.md)）。named type がどこにもない ad hoc shape は named type（`type GistAcc = {...}`）が必須のままだが、wave51 lane E で structural record は不採用・named record 必須を仕様の正として維持すると決着した（[decision](decisions/2026-11-27-labeled-lambda-record-seeding.md)、[調査](sketch/2026-11-27-wave51-lane-e-labeled-records-verify.md)）

- [x] **match の到達不能 arm は `todo ()` に頼る**: catch-all `action ->` の内側で sub-match する形になると網羅性チェックの恩恵が薄れる（selfish 移植 — 同上 sketch）。wave51 lane B で spec/decision の採択範囲どおり same-scrutinee root constructor narrowing を実装し、E0301 のみへ適用することで解消（[decision](decisions/2026-11-27-match-nested-narrowing.md)、[検証](sketch/2026-11-27-wave51-lane-b-match-narrowing-verify.md)）。guard 条件解析や contextual E0302 は仕様上の対象外として残る

- [x] **E0204/E0503 は live code table にあるが production emitter がない**: `gom explain` / [error-codes](error-codes.md) はユーザー向けエラーとして説明するが、E0204 の unknown attribute は現状 parser が E0101 を出し、E0503 implicit numeric conversion の emitter は存在しない。wave52 lane E で E0204 を parser production diagnostic とし、E0503 を retired にした（[decision](decisions/2026-11-27-diagnostic-direction-e0204-e0704-e0503.md)、[検証](sketch/2026-11-27-wave52-lane-e-diagnostics-verify.md)）

- [x] **E0704 の例は parser では E0101 になる**: [error-codes](error-codes.md) / `gom explain` は destructuring select receive arm（`Some job <- jobs`）を E0704 の例として示すが、現状の parser は receive arm の左辺を identifier / `_` だけに制限して先に E0101 を出す。E0704 は checker recovery / typed-AST 経路の診断なので、現行では利用者ソースから到達しない。wave52 lane E で parser が receive arm 左辺の pattern を保持し、checker の E0704 へ到達するようにした（[decision](decisions/2026-11-27-diagnostic-direction-e0204-e0704-e0503.md)、[検証](sketch/2026-11-27-wave52-lane-e-diagnostics-verify.md)）

- [x] **agent guide の `Ref` / `Array` 説明が実装とずれていた**: `references/language-fundamentals.md` は `Ref.*` / `Array.*` の member table が空で E0201 になると説明していたが、現行は compiler-registered helper として提供される。wave51 lane F で compiler-registered helper の意味制約を書く形へ修正した（[検証](sketch/2026-11-27-wave51-lane-f-agent-skill-verify.md)、[guide](../skills/gom-agent-guide/references/language-fundamentals.md)）

- [x] **`gom init` が workspace 解決した依存の checksum を project 側へ残さない**: 既存 Go module への `gom init` は caller の workspace で `go mod download` できれば成功するが、checksum は `go.work.sum` 側へ入り、init 先に `go.sum` が残らないことがある。その project を workspace 外で build すると read-only mode の Go tool が checksum 不足で失敗する。wave52 lane B で init 時の toolchain 解決を `GOWORK=off` へ固定し、standalone に解決できない場合は actionable error にした（[decision](decisions/2026-11-27-init-standalone-checksum.md)、[検証](sketch/2026-11-27-wave52-lane-b-init-checksum-verify.md)、[spec](spec.md)、[実装](../cmd/gom/scratch.go)）

- [x] **pipe 経由の `Result.map` lambda 内の無名 record literal は戻り値期待だけでは推論できない**: spec §3.3 は generic な適用・pipe で結果の期待型を speculative にパラメータへ伝えると読めるが、`input.lines |> List.traverse_result validate_line |> Result.map (fn lines -> { id = input.id, lines = lines })` は record literal が E0407 になった。wave53 lane A で callback 本体の結果位置にある literal へ前向き propagation を実装し、direct generic application / pipe / if / match を spec fixture で固定した（[decision](decisions/2026-11-27-callback-result-record-propagation.md)、[検証](sketch/2026-11-27-wave53-lane-a-callback-record-verify.md)、[spec](spec.md)）。backward inference が必要な未解決 record の二次 E0401 は残り、診断 UX 側の残論点として扱う

- [x] **DMMF fit の recommended form 案内が wave53 lane A の推論拡張に追従していない**: [wave52 lane D 検証](sketch/2026-11-27-wave52-lane-d-dmmf-fit-verify.md) と `experiments/dmmf-fit` は generic higher-order pipe の lambda 本体では型名前置 record literal を推奨形としているが、wave53 lane A でこの位置の無名 record literal は前向き propagation で推論できるようになった。wave54 lane B で experiment の recommended form を無名 literal へ更新し、wave52 lane D 検証と DMMF 元レポートに現行推奨を同期した（[検証](sketch/2026-11-27-wave54-lane-b-dmmf-form-verify.md)、[experiment](../experiments/dmmf-fit/main/main.gom)）

- [x] **design の E0201 typo 候補説明が未実装のままだった**: wave56 lane B で module/operation member typo candidate は実装済みだが、[design](design.md) は「未実装の方針として module member typo から始める」と記したままだった。wave56 closeout で実装済みの第一段と計画段階の bare value name typo の第二段を区別する記載へ修正した（[lane B 検証](sketch/2026-11-28-wave56-lane-b-member-typo-verify.md)、[bare-name decision](decisions/2026-11-28-e0201-bare-name-typo-candidates.md)）

- [x] **E0201 constructor fallback typo candidate は spec 先行で未実装**: wave58 lane D の decision に合わせ [spec](spec.md) は module/type fallback constructor の candidate 統合を記載したが、当時の `noSuchCtor` / `undefinedMember` は constructor table を候補へ統合しなかった。wave59 lane B で module/ctor candidate merge・kind filter・shadowing suppression を実装し、positive/negative fixtureで検証した（[decision](decisions/2026-11-28-e0201-ctor-fallback-candidates.md)、[検証](sketch/2026-11-28-wave59-lane-b-ctor-fallback-verify.md)）

- [x] **E0401 call argument provenance は spec 先行で未実装**: wave58 lane E の decision に合わせ [spec](spec.md) は statically resolved な Gom callee の引数 provenance を記載したが、当時の `checkGomApply` は parameter declaration span を `checkExprAt` へ渡さなかった。wave59 lane C で `fn` / constructor の flattened parameter provenance を実装し、positive/negative/imported/spread fixture で検証した（[decision](decisions/2026-11-28-e0401-call-argument-provenance.md)、[検証](sketch/2026-11-28-wave59-lane-c-call-provenance-verify.md)）

- [x] **spec/design/diag comment は LSP を出力面に残したまま**: [spec](spec.md) §12・[design](design.md) §2.3・`internal/diag` の Diagnostic comment は JSON/text/LSP が内部診断から変換される前提を残していたが、wave62 lane C で現行の JSON Lines/text renderer へ揃え、AGENTS.md の出力形式列挙にある LSP も除去した。UTF-16 helper は現行出力では使わない future conversion helper として明示（[検証](sketch/2026-11-29-wave62-lane-c-lsp-output-docs-verify.md)、[decision](decisions/2026-11-19-lsp-withdrawn.md)）

- [x] **`gom info` の生成する `.gomi` は `gom fmt --check` を通らないことがある**: `gom fmt` は `.gomi` も canonical formatting 対象として diff を出すが、`gom info` の writer は private claim 間の空行や `let x : T` の colon spacing など formatter と違うテキストを出していた。wave65 lane A で `.gomi` の canonical serialization を `gom fmt` 側に決め、`gom info` の最終 draft を同じ formatter に通す形で解消。連続する `//gom:` directive run を formatter が分割する問題も修正した（[decision](decisions/2026-11-30-gom-info-canonical-formatting.md)、[検証](sketch/2026-11-30-wave65-lane-a-gomi-fmt-verify.md)）

- [x] **stdlib 名前空間の束縛規則（prebound capitalized vs import-bound lowercase）が guide 未記載**: `List.map`・`Option.*`・`Result.*`・`Go.*` のような組み込み型の member 面は import 無しで capitalized 名前空間として解決するが、stdlib の `.gomi` パッケージは `import "str"` のような lowercase 短名で束縛される（`Str` と書くと E0201）。guide は capitalized 組み込み面の例と lowercase import 側の記述を併記しているが、どの名前空間が prebound でどれが import 必須かの規則を述べていない — 実験 arm4 のエージェントが E0201 probe で発見した（[実験](sketch/2026-11-30-guide-dist-experiment.md)、issue #401）。skills/gom-agent-guide の Language Tour に規則を記述し、go-interop.md に `os.Args` → `List String` と zero-result Go func → `Unit` の写像も追記した（PR #402）

- [x] **`Go.funcN` の Result-remap が `func() Result[X, NonGoError]` thunk を全て塞ぐ**: `Go.func0` は `Result _ GoError` 系のみ `(T, error)` に読むので panic-capture 用の `Protect[T](func() T) (T, error)` を直接呼べず E0510。回避は `@extern` + `func(struct{})` backing か record boxing。3/3 アームが被弾したが workaround は guide/spec 未記載（`Unit -> T` が `func(struct{}) T` に emit される点も guide 未記載）。wave68 lane B で `go-interop.md` に現行制限と `@extern` workaround / `Unit` → `struct{}` emit を記載。言語・型推論側の制限自体は wave68 lane F で decision 化し、arbitrary `Result` thunk 適応は intended boundary として採用しないことに決着（[decision](decisions/2026-11-30-panic-capture-boundary-adapter.md)）
- [x] **guide の "fn → curried `func(A) func(B) C`" 記述**: top-level fn は flat に emit され、curry adapter は値使用点でのみ materialize（arm-B/C 両者が指摘）— wave68 lane B で `gom-agent-guide` を修正（[検証](sketch/2026-11-30-wave68-lane-b-dmmf-guide-fixes-verify.md)）
- [x] **改行規則が declaration 側をカバーしていない**: `fn` シグネチャは param group 間で改行不可（E0101、arm-C で 54 件）、複数行 record *type* 宣言は `}` 単独行の前に trailing comma が必要。SKILL.md の Newlines 節は expression のみ記述 — wave68 lane B で declaration 側規則を追加（[検証](sketch/2026-11-30-wave68-lane-b-dmmf-guide-fixes-verify.md)）

- [x] **generic Go fn の `Go.FuncN` パラメータ内の型変数が推論されない**: `Protect[T](fn func() T)` は `Go.Func0 ?1 -> Result ?1 GoError` に import されるが、`Go.func0 thunk` が作る `Go.Func0 Int` と `Go.Func0 ?1` は unify せず E0401/E0510。gom lambda の `Go.Func0` 引数への自動適応もない。wave68 lane F で shape-matched `ProtectResult[T](func() (T,error))` でも再現することを確認し、設計制限ではなく compiler bug として TODO 化（[decision](decisions/2026-11-30-panic-capture-boundary-adapter.md)）。wave69 lane A で expected `Go.FuncN` 内の meta を produced raw view へ bind する実装に修正し、spec §8.8 と guide を正に合わせた（[検証](sketch/2026-11-30-wave69-lane-a-go-func-generic-inference-verify.md)）。自動適応がない点は spec §8.8 の明示変換設計どおり
- [x] **1-field record 上の `@method` が `gom check` を通るが `go build` で落ちる**: interface underlying の defined type に method は生やせない。spec §8.7/struct-tag 節は defined type emit を説明するが `@method` 側に前段検査がない（arm-C: `Failure { cause: PlaceOrderError }` で発覚）。wave68 lane B で guide へ警告を追加。wave69 lane B で check 段階の E0420 と spec §8.9 の制約に修正し、guide の警告も更新した（[検証](sketch/2026-11-30-wave69-lane-b-method-interface-underlying-verify.md)）
- [x] **named Go interface を対象にした type-test で不可能な concrete case が check を通る**: Go の type switch は subject interface を implement できない concrete case を拒否するが、spec §4.1 と checker には implementability 検査がなく、`match (x: reflect.Type) { s: String -> ... }` が生成 Go のビルド失敗まで進んだ。wave69 lane B review で E0307 検査と spec 明文化を追加し、interface target は従来どおり許すことを確認した（[検証](sketch/2026-11-30-wave69-lane-b-method-interface-underlying-verify.md)）
- [x] **型名前置 record literal が toolchain から発見不能**: `gom explain`/stdlib/`gom -h` のいずれからも `Type { }` 前置構文に辿り着けず、arm-A（無スキル）は発見できず E0407 を distinct field name で回避した（guide の language-fundamentals.md には記載あり）。wave68 lane B でメイン guide の core facts へ露出。wave69 lane D で曖昧 record literal の E0407 に type-prefixed literal を示す note を追加し、`gom explain E0407` にも同じ escape hatch を明記した（[検証](sketch/2026-11-30-wave69-lane-d-record-literal-discovery-verify.md)）

- [x] **generic `(T, error)` の `T` が interface に instantiate されると payload の `Option` 情報が落ちる**: wave69 lane A review で確認。`ProtectResult[T](func() (T,error))` に `Result (Option GoError) GoError` thunk を渡すと raw view では `T=GoError` に bind され、呼び出し結果は `Result GoError GoError` に見えるが、nil 成功値は `Ok None` ではなく nil を抱えた `Ok` になる。spec §8.8 の `(I,error)` payload は `Option` に包む規則とずれる。正しい正（instantiate 後の結果写像を再適用するか、raw化で情報が落ちる推論を拒否するか）は未決 — 解消: wave70 lane B で lossy generic Go inference を E0510 拒否と決定・実装（[decision](decisions/2026-12-01-go-func-generic-nilable-payload.md)、[検証](sketch/2026-12-01-wave70-lane-b-go-func-generic-nilable-payload-verify.md)）

- [x] **declared Gom type target の type-test implementability は未判定**: wave69 lane B review 対応で builtin / imported Go concrete target の不可能 case は E0307 にしたが、declared Gom type は `@method` conformance が boundary spelling（例: `Go.Slice Int`）まで exact に評価できないため unproven 扱いで弾かない。interface underlying target は interface として正しく許す。spec §4.1 の impossible concrete case 禁止に対し false negative が残る — 解消: wave70 lane C で一元化した method-set oracleによる exact 判定を実装（[decision](decisions/2026-12-01-type-test-gom-methodset-oracle.md)、[検証](sketch/2026-12-01-wave70-lane-c-type-test-methodset-oracle-verify.md)）

- [x] **`.gomi` 未記載の *型* が exported Go 名で出る**: SKILL.md の private-claims 記述は `fn`/`let` への言及が主で、型の unlisted export が残る点と齟齬（arm-B: 私的 `type Protected a` が `Protected[A]` で出る）。go-boundary.md の abstract-type sealing の説明も Go 側には半分しか効かない。wave68 lane B で guide へ現行挙動を明記。wave69 lane C で `.gomi` を Go 側 type visibility の正にする方針を採択し spec §7 を更新したが、compiler 実装は未対応（[decision](decisions/2026-11-30-gomi-type-export-visibility.md)） — 解消: wave70 lane A で `.gomi` visibility に従う generated Go private emit を実装（[PR #430](https://github.com/podhmo/gom/pull/430)）

- [x] **stack を持つ error 値の生成が書けない（`pkg/errors` 系）**: extern signature override recipeで `pkg/errors.Errorf` を直接呼べることを確認し、stdlib helperではなく guide recipeを正とした。
  参照: [decision](decisions/2026-12-01-stack-error-ergonomics.md)、[検証](sketch/2026-12-01-wave71-lane-c-stack-error-verify.md)、[guide](../skills/gom-agent-guide/references/go-interop.md)。


- [x] **`gom ide -h` が top-level usage の案内とずれていた**: `gom <command> -h` で command-specific help を見られる案内に対し、`gom ide -h` は mode validation が先に走り exit 2 だった。lane R で `-h` / `--help` を mode validation より先に処理し、help regression test に `ide` / `info` / `explain` を追加した。[実装](../cmd/gom/ide.go)、[検証](sketch/2026-12-01-wave73-lane-r-release-readiness-verify.md)

- [x] **macOS dangling symlink bug の TODO entry が stale だった**: TODO は未解決 bug としていたが、[a3a6b98f](https://github.com/podhmo/gom/commit/a3a6b98f11da6cf9a4c96c77b6b0347fd0a2b329) で `outputKey` の dangling symlink canonicalization は修正済みで、commit message は macOS pass を報告していた。lane R で live TODO から削除した。[検証](sketch/2026-12-01-wave73-lane-r-release-readiness-verify.md)

- [x] **design の codegen 中間表現と現行実装がずれている**: design は phase 7 を `Core IR → go/ast`、出力を `go/printer` と説明するが、現行 `internal/codegen/gen.go` は文構造・インデント・`//gomsrc` sentinel を `bytes.Buffer` へ直接書き、`go/ast`/`go/printer` を主に式と型の fragment rendering に使う hybrid emission になっている。[文書](design.md)、[実装](../internal/codegen/gen.go)（podhmo指摘、2026-12-01。解消方向は codegen を go/ast 全体へ戻すのではなく、design/spec 側を現行 hybrid emission に合わせる予定）
  - 解消: design 側を現行 hybrid emission に合わせた。spec には対象となる内部 emission 記述がないことを確認。[検証](sketch/2026-12-02-wave74-lane-b-codegen-emission-doc-verify.md)

- [x] **`gom info` の sum variant payload rendering が compile 不可能な `.gomi` を作る**: `(Ptr T)` payload を `Ptr T` へ落とし、出力自体が E0401 になる。wave76 lane G1で current branch 上の最小例で再現。[監査](sketch/2026-12-03-wave76-lane-g1-goast-audit.md)、[実装](../internal/iface/draft.go)。positional payloadをtype argument相当のprecedenceでrenderするよう修正し、生成した `.gomi` の `gom check` round-tripを確認（[wave77 lane B1検証](sketch/2026-12-03-wave77-lane-b1-gomi-ptr-payload-verify.md)）

- [x] **`gom inspect` で module qualifier 自体の hover type が `?a` になる（未確認・要分類）**: 解消（wave79 lane C）— module qualifierはtypeを持たないので `type` を省略しsymbolだけ返すよう修正。`fmt.Println`のqualifierでも再現確認。spec §12に明記、test `TestInspectHoverModuleQualifierOmitsType` でpin: `examples/module-layout` で `textkit` の qualifier 位置へ hover すると module symbol の型が `?a` と表示される。spec は exact position の最小 typed expression/binder を返すとあり、module qualifier の扱いは明記がない。退行ではないが inspect UX として改善余地。観測は [wave78 lane I2検証](sketch/2026-12-03-wave78-lane-i2-inspect-dogfood-verify.md)

- [x] **`x_test.gom` は test-only の `x_test.go` を生成する filename conditional（未確認・要分類）**: 解消（wave80 lane A）— `_test` suffixの `.gom` をfile-level test-only sourceとして受け入れ、production/test visibilityとgenerated output ownershipをGo側の `_test.go` semanticsへ揃えるdecisionを採用。ordinary fileのcompiler-internal test halfは `__internal_test.go` に分離した。spec §5・E0005 fixture・[decision](decisions/2026-12-03-test-only-gom-file-semantics.md)・[検証](sketch/2026-12-03-wave80-lane-a-test-gom-verify.md)を参照。元の観測: wave79 lane Bで `_GOOS`/`_GOARCH` suffixはE0004拒否にしたが、`_test` suffixはGoではtest-only fileの意味を持ち、同じ構造の齟齬が残っていた

- [x] **editor 向け構文定義が `@method`・receiver-first fn・blank Go import など現行構文に追従していなかった**: [spec](spec.md) / [EBNF](grammar.ebnf) には `@method(GoName)`、receiver-first method signature、`.gomi` の type alias、`import go _`、属性後の明示的な区切り、test-only builtin の `snapshot` がある一方、[tree-sitter grammar](../tree-sitter-gom/grammar.js) と [emacs mode](../editor/emacs/gom-mode.el) が不足していた。Emacs の regexp fallback でも receiver-first method名と type alias が font-lock / imenu に出ていなかった。2026-12-03 に両者と EBNF の `.gomi` 側を現行構文へ同期し、`tree-sitter test`（39/39）と `go test ./...` で確認した。

- [x] **builtin moduleのimplementation jumpがcwd依存になる**: spec §12は `.gomi` と同じdirectoryにparse可能な `.gom` implementationがあればjumpするとあるが、`List` / `Result` などbuiltin moduleではdefinition pathが `stdlib/list/list.gomi` のようなlogical relative pathになり、tutorial directoryからは `.gomi` fallback、repo rootからは `.gom` jumpになっていた。wave81 lane Bでbuiltin implementationをtoolchain binaryへembedし、常に `stdlib/<pkg>/<pkg>.gom` へjumpするようにした。検証: [wave81 lane B検証](sketch/2026-12-03-wave81-lane-b-builtin-jump-verify.md)、[decision](decisions/2026-12-03-builtin-inspect-implementation-embedding.md)
- [x] **function-valued / generalized `let` がimplementation jumpで `.gomi` fallbackする**: spec §12はjump対象に `let` を含むが、`testdata/multifile` の `twice` / `empty` / `ident` はimplementationに同名 `let` 宣言がありながら `.gomi` fallbackしていた。consumer側symbolがfunction kindになり、matcherが `fn` declarationだけを探すためだった。wave81 lane Cで `KindFunc` symbolに対して同名 `let` declarationもimplementation jump候補にした。検証: [wave81 lane C検証](sketch/2026-12-03-wave81-lane-c-let-jump-verify.md)
- [x] **type annotation / constructor pattern位置でimplementation jumpへ入れない**: spec §12はimplementation jump対象にtypeとsum variant constructorを含むが、`shapes.Shape` のtype annotation位置は `found:false`、`match` 腕の `shapes.Circle` / `shapes.Rect` 位置はconstructorではなく外側match expressionへhitしていた。wave81 lane Dでconstructor patternをtyped hit化し、type/typevar occurrenceをresolved syntax overlayでhitするmodelにした。検証: [wave81 lane D検証](sketch/2026-12-03-wave81-lane-d-inspect-hit-model-verify.md)、[decision](decisions/2026-12-03-inspect-type-and-pattern-hit-model.md)
- [x] **guideの`_test.gom` filename ruleがwave80仕様とずれる**: spec §3/§10は `x_test.gom` をfile-level test-only sourceとして受け入れ、`__internal_test` suffixだけをE0005で拒否するとあるが、guideは `_test` で終わる `.gom` を一律E0005で拒否すると書いていた。wave81 lane Aでguideをspec側へ合わせた。観測: [spec](spec.md)、[guide SKILL](../skills/gom-agent-guide/SKILL.md)、[project-layout](../skills/gom-agent-guide/references/project-layout.md)

- [x] **qualified record literalのtype名がinspect definitionへ進めない**: spec §12のtype-hit modelではtype expression位置をhitするが、`ast.BadExpr { ... }` の `BadExpr` 位置ではouter expression型 `Ptr ...BadExpr` が返るだけでsymbol/definitionがなく、`peek-def` はexit 1になる。観測: [wave82 lane A検証](sketch/2026-12-03-wave82-lane-a-inspect-dogfood-verify.md) 解消: type hitをexpression hitよりstrictに小さいspanで優先するようhit選択を修正（wave83 lane A、[検証](sketch/2026-12-04-wave83-lane-a-record-type-hit-verify.md)）

- [x] **builtin `Option` constructorにinspect definitionがない**: `Some` / `None` のexpression/patternではconstructor symbolkindと型は返るがdefinitionがない。`Option` はcompiler-registered builtin representationで `.gomi` に通常のsum declarationがなく、implementation jumpの対象declarationを持たない。観測: [wave82 lane A検証](sketch/2026-12-03-wave82-lane-a-inspect-dogfood-verify.md) 解消: compiler-owned logical declaration source `stdlib/prelude.gom` をdefinitionに持たせる（wave83 lane B、[decision](decisions/2026-12-04-builtin-ctor-definition-source.md)、[検証](sketch/2026-12-04-wave83-lane-b-option-ctor-def-verify.md)）

- [x] **incremental build cacheがposition-only editでgenerated `//line`を更新しない**: design/decisionはcanonical token hashからcomment・blank・位置情報を除くが、generated artifactは`//line file:N`に位置情報を含む。comment追加だけではcache hitになり、artifact freshnessとdebug位置が次のsemantic regenerationまで古いままになる。wave94 lane Hで確認（[検証](sketch/2026-12-05-wave94-lane-h-artifact-review-noise-verify.md)）。
  [設計](design.md) / [decision](decisions/2026-11-18-incremental-build-cache.md) / [実装](../cmd/gom/buildcache.go)
  解消: `.gom` input fingerprintへ実tokenの開始/終了行だけを並べたline-layout fingerprintを追加し、行を動かすposition-only editで再生成するようにした。columnや同じ行内のcomment/formattingではcache hitを維持する（[decision](decisions/2026-12-06-build-cache-line-layout-fingerprint.md)、[検証](sketch/2026-12-06-wave95-lane-b-cache-line-layout-verify.md)）。
- [x] **W0007 suppressionがnew draftではなく既存public type/aliasにも適用され、fn/letには適用されない**: specとwave96 decisionは「新しく公開面へ出すtype declaration」を対象とするが、実装はprior public type/aliasも抑止し、prior public fn/letはwarningなしでinvalid宣言を残す。wave98 lane Aで既存public memberはerrorで止める方針をdecision。
  [spec](spec.md) / [実装](../internal/iface/draft.go) / [decision](decisions/2026-12-06-gomi-existing-public-private-reference-error.md) / [検証](sketch/2026-12-06-wave98-lane-a-non-type-private-refs-verify.md)
  解消: existing public memberのhidden type参照をE0006で止め、new public type draftだけをW0007 suppressionへ限定した。type/type alias/fn/let/@method fn、stdout/write modeをCLI testで固定（[検証](sketch/2026-12-06-wave99-lane-a-private-reference-error-verify.md)）。
- [x] **複数名を束縛するtop-level `let`ではexact private claimがmember単位で適用されない**: interface生成は`let (a, b)`を`a`/`b`ごとの`let` memberへ展開するが、regenerationのprivate claim判定は単一名`let`だけを見る。E0006のrepairで参照memberを隠す場合、複数名`let`は単一`let`へ分けるか参照先typeを公開する必要がある。wave99 lane AではE0006検出だけをmember単位へ修正。
  [spec](spec.md) / [実装](../internal/iface/draft.go) / [検証](sketch/2026-12-06-wave99-lane-a-private-reference-error-verify.md)
  解消: 複数名`let`のregenerationをbound member単位へ分け、exact private claim・prior spelling・private reference conflict判定をmemberごとに適用するようにした。write/stdout modeとE0006 repair形をCLI testで固定（[検証](sketch/2026-12-15-wave100-lane-a-multi-let-private-claim-verify.md)）。
- [x] **all-native `Result`のnative struct equalityがinactive payloadまで比較する**: specのstructural equalityでは`Ok`/`Err`のactive payloadだけが意味を持つが、生成コードはflat structの`Value`と`Error`両方を`==`で比較し、Go callerがinactive fieldを変えたvalid `Result`で不一致になりえた。wave99 lane E reviewで確認。
  [spec](spec.md) / [実装](../internal/lower/equal.go) / [decision](decisions/2026-12-06-result-equality-active-payload.md)
  解消: builtin `Result`はpayloadが全てnativeでもgenerated comparatorへ下ろし、tagとactive payloadだけを比較するようにした。stdlib generated artifactsを再生成（[検証](sketch/2026-12-06-wave99-lane-e-named-primitive-equality-verify.md)）。
- [x] **phantom type argumentにだけ現れるimportを使うprior alias spellingが無効な`.gomi`を再生成する**: same-package transparent aliasの型引数がalias展開で消える場合、expanded signatureはそのimportを必要としない。prior declaration spellingだけをcarryすると、修飾子のimportがない無効なinterfaceになる。wave100 lane Aのreviewで確認。
  [実装](../internal/iface/draft.go) / [既存scopeメモ](sketch/2026-12-04-wave87-lane-a-alias-carry-extension-verify.md)
  解消: carry前にprior declaration textのimport qualifierがregeneration後のimport tableへ残ることを確認し、残らない場合はexpanded spellingへfallbackするようにした。builtin pseudo-package `Go`はimport不要、imported alias `Go`はimport必須として区別し、qualifier scanはcomment/string literalをskipする。複数名`let`のmemberでregression testを固定（[検証](sketch/2026-12-15-wave100-lane-a-multi-let-private-claim-verify.md)）。
- [x] **文字列中の`\$`はcheckとgenerated Goで意味がずれる**: `gom check`は`"\$"`を受理するが、generated Goにも`"\$"`が残り、Go compileで`unknown escape sequence`になる。v0.1.0 clean consumer探索で`gom guide -o`の文字列を試して発見。
  [再現](https://github.com/podhmo/gom/pull/667) / [観測](sketch/ja/2026-12-16-sandbox-explorer3-findings.md)
  解消: string/char literalをGom escapeとしてdecodeしてからGo literalへrequoteし、`\$`・`\0`・`\u{...}`がgenerated Goでvalidになるようにした。evaluatorも同じdecoderを使う（[検証](sketch/2026-12-16-wave101-lane-a-dollar-escape-verify.md)）。
- [x] **`_test.gom`のextern overrideがproduction fileのGo member参照をtest-onlyにする**: `extern go`のsignature viewはpackage unitで共有されるが、overrideを`_test.gom`へ置くとextern symbolがtest-only宣言としてmember tableを占め、production fileの同名Go function参照がE0802になる。externはview調整なので、production側にraw Go memberを残すか、`_test.gom`内externを禁止するかの判断が必要。wave105 lane Gとして採択（[prompts](sketch/2026-12-16-wave105-prompts.md)）。
  [spec](spec.md) / [実装](../internal/resolve/resolve.go) / [再現付きissue](https://github.com/podhmo/gom/issues/702)
  解消: `_test.gom`のextern overrideをtest-only fileからの参照へ限定し、production fileはraw Go member signatureを見るようにした。ordinary `.gom`のoverrideは従来どおりpackage unit全体へ適用する（wave105 lane G、[decision](decisions/2026-12-16-test-extern-override-visibility.md)、[検証](sketch/2026-12-16-wave105-lane-g-test-extern-visibility-verify.md)）。
- [x] **named Go collection conversionがextern signatureのview照合に繋がっていない**: raw `Go.Slice` / `Go.Map`とunderlying一致のnamed collectionは値位置でimplicit conversionされるが、`extern go`の照合ではdefined func typeと違ってcollection equivalenceを考慮しない。raw Go collectionを返す関数をnamed collection resultとして公開するexternはE0509になる。wave106 lane Aとして採択され、compatible conversionとexact/raw-only extern policyのどちらにするかをlane内でdecisionする（[prompts](sketch/2026-12-16-wave106-prompts.md)）。
  [decision](decisions/2026-12-16-named-collection-implicit-conversion.md) / [実装](../internal/goimport/mapping.go) / [再現付きissue](https://github.com/podhmo/gom/issues/703)
  解消: extern parameter/result照合でもunderlying一致のnamed collection↔raw `Go.Slice`/`Go.Map`をcompatibleとし、backing共有のGo型変換をemitするようにした。`List` copy conversionはchainせず、要素invariant違反はE0509のまま（[decision](decisions/2026-12-16-extern-named-collection-views.md)、[検証](sketch/2026-12-16-wave106-lane-a-extern-named-collection-verify.md)）。
- [x] **named collection conversionの新旧記述がspec/guide内で矛盾している**: specのnamed collection conversion節とguide前半は`Go.Slice.empty ()` / `Go.Map.make ()`がnamed collection expected typeへ直接適合すると書くが、specのnil/empty節とguideの`Go.Slice.empty`節にはrawのみへ推論しnamed typeには`Go.conv`が必要という旧記述が残る。実装は新しい方で動く。
  [spec](spec.md) / [guide](../skills/gom-agent-guide/references/go-interop.md) / [issue](https://github.com/podhmo/gom/issues/703)
  解消: specのnil/empty節とguideの`Go.Slice.empty`節をnamed collection expected typeへのdirect inference/conversionに合わせ、raw専用/`Go.conv`必須の旧記述を除去した。あわせて`List`からnamed sliceへのchain conversionも同じ節へ同期した（wave104 lane A1、[検証](sketch/2026-12-16-wave104-lane-a1-list-named-chain-verify.md)、[decision](decisions/2026-12-16-list-named-collection-chain-conversion.md)）。

- [x] **design.md のコンパイラ内部構成記述が実装より古かった**: 旧 design.md は CLI 一覧に `guide` / `init` / `list` / `inspect` / `version` がなく、`ResultTag_Ok` / `ResultTag_Err` の旧命名、incremental cache key・cache の配置、stdlib / testdata / examples の構成が実装とずれていた。
  対応: design.md 置き換え時に実装・spec・decisions に合わせて修正し、Markdown リンクと repo-local な inline-code path の機械検査を実施した。
  参照: [design.md](design.md)、[tag rename](decisions/2026-11-02-generated-support-packages.md)。

- [x] **`gom schema` の concept category enum に `concurrency` がない**: 実際の `gom explain --concepts` 出力には `category: "concurrency"` の concept が含まれ、spec 12.3 も controlled vocabulary に含める。一方 `internal/diag/schema.go` が出力する JSON Schema の category enum は `syntax` / `types` / `go-interop` / `packages` / `tooling` のみで、`concurrency` を受理しない。wave110 lane Cとして採択。
  解消: schema enumへ`concurrency`を追加し、catalogのemit categoryをschemaが受理することを`TestSchemaConceptCategoryEnum`で固定。検証: [wave110 lane C検証](sketch/2026-12-29-wave110-lane-c-schema-concurrency-verify.md)。
  参照: [spec.md](spec.md)、[internal/diag/schema.go](../internal/diag/schema.go)、[internal/diag/concept_test.go](../internal/diag/concept_test.go)。

- [x] **`internal/build` の package comment がキャッシュ配置について実装とずれている**: `internal/build/doc.go` は前半で package graph / caching を package build の責務と述べつつ、後半では両方が未実装で `cmd/gom` が thin layerとも述べる。採用済み decision は永続 build cache を driver (`cmd/gom`) 側に置き、実装も `cmd/gom/buildcache.go` が担う。design.md は今回修正したが、Go package comment 側は未修正。wave110 lane Dとして採択。
  解消: package commentをdriver側cache配置へ合わせ、`internal/build`の責務を1 package compile unitのpipelineへ限定。検証: [wave110 lane D検証](sketch/2026-12-29-wave110-lane-d-build-package-comment-verify.md)。
  参照: [incremental build cache decision](decisions/2026-11-18-incremental-build-cache.md)、[internal/build/doc.go](../internal/build/doc.go)。

- [x] **abstract type の説明が Go consumer 側の表現露出をまたいでいる**: `skills/idiomatic-gom/SKILL.md` は `.gomi` が handwritten Go callers が見て構築できるものも決める境界として説明しつつ、abstract type を「bypass できない」invariant 境界のように案内する。一方 spec 8.7 は record field を exported field として公開し、1 field record は conversion 可能な defined type とする。Gom consumer には隠れても Go consumer には隠れない。調査メモ: [visibility exploration](sketch/ja/2026-12-17-visibility-control-exploration.md)。wave109 lane Lとして採択。[lane L監査](sketch/2026-12-29-wave109-lane-l-visibility-gaps-audit.md)ではdocs修正`DOC-ABSTRACT-GO-SURFACE-1`を残件として切り分け。wave110 lane Eとして採択。
  解消: spec §7/§8.7、idiomatic-gom、gom-agent-guide、対象tutorial/exampleへ3層（Gom import visibility / type oracle / generated Go physical surface）を明記し、abstractはGom consumer向けrepresentation hidingであってGo ABI hidingではないことへ揃えた。検証: [wave110 lane E検証](sketch/2026-12-29-wave110-lane-e-abstract-go-surface-verify.md)。

- [x] **`@method` と `.gomi` private claim の Go method surface が未明確**: spec 8.9 は `.gomi` で宣言された method 名が契約になると述べるが、`.gomi` から外した `@method` implementation が generated Go method を export し続けるかは明確でない。selfish#52 では private claim 化しても generated Go method が残り、Gom importer 側の interface satisfaction だけが失われた。visibility list と Go interop type oracle のどちらを `.gomi` の責務とみなすかを仕様化する必要がある。調査メモ: [visibility exploration](sketch/ja/2026-12-17-visibility-control-exploration.md)。wave109 lane Lとして採択。[lane L監査](sketch/2026-12-29-wave109-lane-l-visibility-gaps-audit.md)ではprivate claimがmethod oracleを構成しないこと、positive-only lane E/Fの保存責務、残るrole-method/surface report論点を切り分け。wave112 lane Bで`.gomi`をvisibility listとmethod contractに分け、`//gom:role-method <name> [note]`がreceiver method contractを残しつつpackage-level function visibilityだけを外し、generated Go physical surfaceは変えないことを仕様化した（[decision](decisions/2026-12-30-gomi-role-method.md)、[検証](sketch/2026-12-30-wave112-lane-b-role-method-verify.md)）。
- [x] **`gom info -h` のflag表記とtoolchain floor文書のずれ**: W0008 / spec / guideはsource build判定を「`gom info -h`が`--drop-private-claims`をlistする」と書いていたが、Go flag packageのhelp表示は`-drop-private-claims`の単一hyphen形だった。wave114 lane Aで文書側をflag名`drop-private-claims` / `positive-only`が表示されることへ合わせ、smoke入力も`grep -F 'drop-private-claims'`基準にした（[検証](sketch/2026-12-30-wave114-lane-a-release-readiness-verify.md)）。

- [x] **`//gom:role-method`のguard崩れがvisibilityを静かに反転させる**: `<name>` typo、payloadなし、非`@method`への付着はscannerが無視し、package-level functionが公開されたままになるうえ、known headなので再生成時にwarningなく消えうる（[監査](sketch/ja/2026-12-31-modifier-directive-consistency-audit.md)、[scanner](../internal/iface/rolemethod.go)）
  - 解消: 3形態をmain module / 明示入力の`.gomi`でW0011 warningへし、`gom info`のprior interface読み込みでも報告するようにした（[decision](decisions/2026-12-31-directive-metadata-warnings.md)、[検証](sketch/2026-12-31-wave116-lane-g-directive-warnings-verify.md)）

- [x] **登録済みdirectiveのmisplacement / malformed payloadとembed head overmatchが静かに無視または二重診断される**: `.gom`へ置かれた`.gomi`専用directive、detached directive、payload typoは効かずに無視され、`//gom:embedded`はembed prefix扱いとunknown W0004へ二重に乗る。連続する2個目のattributeはgenericな「attribute applies only to fn/let」errorだった（[監査](sketch/ja/2026-12-31-modifier-directive-consistency-audit.md)、[parser](../internal/syntax/parser.go)、[formatter](../internal/format/items.go)）
  - 解消: file kind / attachment / target mismatchをW0009、payloadやguard mismatchをW0010、embed headをtoken境界で判定し、2個目のattributeを専用E0101 messageへ揃えた（[decision](decisions/2026-12-31-directive-metadata-warnings.md)、[検証](sketch/2026-12-31-wave116-lane-g-directive-warnings-verify.md)）

- [x] **record field / variant payload / `@method` の型メンバ名衝突が invalid Go を成功扱いで生成する**: `foo_bar`と`fooBar`はどちらも`FooBar`へemitされるが、collision ledgerはpackage-scope中心で、record field同士、variant payload field同士、同一receiverの`@method`同士、fieldとmethodの衝突を前段診断しない。`gom check`/`gom build`はexit 0でもgenerated Goは`FooBar`重複やfield/method同名でcompileできず、`gom surface -check-generated`もmultiplicityを落として`match`を返す（[audit](sketch/ja/2026-12-31-consistency-confidence-audit.md)、[codegen](../internal/codegen/gen.go)、[method checker](../internal/check/method.go)）
  - 解消: 型メンバ衝突をE0421でcompile-time diagnosticへ寄せ、surface reparse oracleもduplicate declarationをunexpectedへ返すようにした（[検証](sketch/2026-12-31-wave116-lane-a-invalid-go-verify.md)）

- [x] **build cacheのrt/stdlib ABI keyがimporting module contextで解決されていない**: `cacheKey()`のコメントは`go list`がimporting moduleのbuild listでrt/stdlibを解決すると説明するが、`exec.Command`に`cmd.Dir`がなく、keyもinvocation全体で1値である。別moduleのcwdからの実行や複数module入力では、compile時のmodule-awareなloader解決とcache keyの前提がずれる（[audit](sketch/ja/2026-12-31-consistency-confidence-audit.md)、[実装](../cmd/gom/buildcache.go)）
  - 解消: ABI / Go env keyをpackage dirのmodule contextで評価し、Go loader pool単位でmemoizeするようにした。resolution failureもkeyへ畳み込む（[検証](sketch/2026-12-31-wave116-lane-d-cache-module-abi-verify.md)）

- [x] **panic policyのinstall timing契約がruntime docとspecの読み取りやすさでずれている**: runtimeは`InstallPanicPolicy`を「before spawning goroutines」と要求し、generated `go` rootは開始時にpolicy有無を見てdeferを置くが、specは「初期化時に登録する」とだけ述べ、開始済みgoroutineへ遡及しないことを明示しない。さらに`Task.spawn`はpanic時に現在のpolicyを読むため、契約外の遅れinstallでは`go`とobservable behaviorが違う（[audit](sketch/ja/2026-12-31-consistency-confidence-audit.md)、[spec](spec.md)、[runtime](../rt/panic.go)、[task runtime](../rt/task.go)）
  - 解消: spec §10へ「installはいかなる`go` / `Task.spawn`の開始より前に完了しなければならず、開始済みgoroutineへ遡及しない」ことを明記した（[検証](sketch/2026-12-31-wave116-lane-f-modifier-docs-verify.md)）

- [x] **anonymous record typeは実装が拒否するがspec/problemsは未決定のまま**: `fn f (p: { x: Int }) -> Int`は実装が`anonymous record types are not supported`で拒否する一方、`docs/problems/2026-11-01-record-type-syntax.md`はinline record typeの可否を未解決とし、specにも禁止が明文化されていない（[audit](sketch/ja/2026-12-31-consistency-confidence-audit.md)、[checker](../internal/check/typenv.go)、[problem](problems/2026-11-01-record-type-syntax.md)）
  - 解消: 現行拒否をdecision化し、spec §3 / §3.2とproblemをnamed record必須へ揃えた（[decision](decisions/2026-12-31-anonymous-record-types-rejected.md)、[検証](sketch/2026-12-31-wave116-lane-f-modifier-docs-verify.md)）

- [x] **文書の正の説明が後続決定へ追従していない箇所がある**: `docs/grammar.ebnf`はrecord type syntaxを「spec never defines」とする古いPROVISIONAL注記や現行に合わないspec節番号参照を残し、`internal/eval/doc.go`はlabeled parameter runsのreorderを`types.Equal`が許すと現行spec/types.Equalと逆に説明している（[audit](sketch/ja/2026-12-31-consistency-confidence-audit.md)、[grammar](grammar.ebnf)、[eval doc](../internal/eval/doc.go)、[type equality](../internal/types/equal.go)）
  - 解消: grammarのrecord関連PROVISIONAL注記とspec節参照を現行仕様へ更新し、eval docをlabeled parameter orderがtype identityの一部という現行`types.Equal`契約へ揃えた（[検証](sketch/2026-12-31-wave116-lane-f-modifier-docs-verify.md)）

- [x] **`@method`のnon-nilable `Option` payloadがgenerated Go compile errorになる**: `Result (Option Int) GoError`を返す`@method`を`gom build`は通すが、生成された`T(nil)`変換が`go build`で失敗する（[監査](sketch/ja/2026-12-31-go-boundary-consistency-audit.md)、[spec](spec.md)、[check](../internal/check/method.go)、[codegen](../internal/codegen/decl.go)）
  - 解消: `@method`の`Result` payloadでも`Go.funcN`と同じnilability検査を行い、non-nilable `Option T`をE0420で拒否するようにした（[検証](sketch/2026-12-31-wave116-lane-a-invalid-go-verify.md)）

- [x] **Go boundaryのbuiltin判定がshadowingに弱い箇所がある**: file-local `type Any`が`Go.func0`のnilability検査をすり抜け、file-local `type Result`が`@method`でbuiltin `Result`としてunwrapされる（[監査](sketch/ja/2026-12-31-go-boundary-consistency-audit.md)、[実装](../internal/check/gofunc.go)、[実装](../internal/check/method.go)）
  - 解消: checker / codegenのGo boundary判定をdeclaration-aware identityへ揃え、file-local `Any` / `Ptr` / `Chan` / `Result` / `List`をbuiltinとして誤認しないようにした。reviewで見つかった`Go.nil`の非修飾`Any` / `Slice` / `Map`、`Ptr` receiver unwrap、`Unit` payload/parameterの残件も同じidentity判定へ寄せた（[検証](sketch/2026-12-31-wave116-lane-b-builtin-identity-verify.md)）

- [x] **specのgeneric method表現がGo仕様と合わない**: `docs/spec.md`に「method自身のtype parameterを持つgeneric method」とあるが、Go methodはmethod自身のtype parameterを持てない（[監査](sketch/ja/2026-12-31-go-boundary-consistency-audit.md)、[spec](spec.md)）
  - 解消: 監査の前提はGo 1.27より前の仕様だった。Go 1.27の`MethodDecl`はmethod固有の`TypeParameters`を持ち、repo fixtureもcompileされるため、specは正しく変更しない（[検証](sketch/2026-12-31-wave116-lane-f-modifier-docs-verify.md)）

- [x] **`@tailrec`第一級値禁止の範囲がspecと実装/decisionでずれている**: specは`let g = f`や実引数渡しを広く禁止するが、実装はmarked function自身のbody内だけを検査し、body外の関数値利用は通る。decisionもbody外利用は許可する趣旨（[監査](sketch/ja/2026-12-31-modifier-directive-consistency-audit.md)、[spec](spec.md)、[実装](../internal/lower/tailrec.go)）
  - 解消: spec §1.1をbody内のみ禁止へ限定し、body外利用は証明対象外と明記した（[検証](sketch/2026-12-31-wave116-lane-f-modifier-docs-verify.md)）

- [x] **`@extern`の`let`可否がspec内で矛盾している**: spec §1.1は`@extern`を`let`不可とする一方、§8.10は`@extern let`と`//gom:embed`を定義し、実装も受理する（[監査](sketch/ja/2026-12-31-modifier-directive-consistency-audit.md)、[spec](spec.md)）
  - 解消: spec §1.1を`fn` / `let`双方へ付与可能な現行仕様へ揃え、`@extern let`は§8.10へ委ねることを明記した（[検証](sketch/2026-12-31-wave116-lane-f-modifier-docs-verify.md)）

- [x] **stdlibの`@extern`高階関数の`.gomi`に`noescape`注釈漏れがある**: `List.map` / `List.filter` / `cmp.sort_by`はhandwritten Go実装がcallbackを保持しないように見えるがdirectiveがなく、Scope内の利用がE0419になる。同様の`List.sort_by`や`filter_map`には注釈がある（[監査](sketch/ja/2026-12-31-modifier-directive-consistency-audit.md)、[interface](../stdlib/list/list.gomi)、[interface](../stdlib/cmp/cmp.gomi)）
  - 解消: 3件のhandwritten implementationがcallbackを返却後に保持しないことを確認し、`//gom:noescape ... 0`を`.gomi`へ追加した（[検証](sketch/2026-12-31-wave116-lane-e-stdlib-noescape-verify.md)）

- [x] **`@method` resultの`Int`/`Uint`→`int`/`uint` narrowingの意味論がspecにない**: specは`Int`/`Uint`を64-bitとし、method boundaryではroot `Int`→`int` / `Uint`→`uint`とするが、generated result conversion `int(v)` / `uint(v)`が32-bit targetで値を変えうること、およびそれを許す意味論なのかは書かれていない。正しい側（許容して明記、`Go.Int`系へ寄せる、32-bitで拒否等）は未決定（[audit](sketch/ja/2026-12-31-consistency-confidence-audit.md)、[spec](spec.md)、[codegen](../internal/codegen/decl.go)）
  - 解消: 現行写像を維持し、result conversionがtarget width依存のGo conversionであることをspecへ明記した（[decision](decisions/2027-01-01-method-int-width-result.md)、[検証](sketch/2027-01-01-wave117-lane-b-method-int-width-verify.md)）

- [x] **deferred member applicationで`Go.funcN` inline lambdaの期待型seedが効かない**: 直接呼び出しでは`runner.New ().Do (Go.func1 (fn n -> ()))`が通るが、`fn x -> x.Do (...)`を後から`runner.New ()`へ適用する形ではE0510/E0407になる（[監査](sketch/ja/2026-12-31-go-boundary-consistency-audit.md)、[spec](spec.md)、[実装](../internal/check/apply.go)）
  - 解消: 直接の`Go.funcN` inline lambda conversionをreplayまで遅らせ、settled signatureの期待型でcheckし直すようにした（[decision](decisions/2027-01-01-deferred-gofunc-seed.md)、[検証](sketch/2027-01-01-wave117-lane-a-deferred-seed-verify.md)）

- [x] **temporary receiverへのpointer method呼び出しの意味がGoとずれる**: `counter.New ().Inc ()`がtemporary変数経由でcompile成功しmutationが捨てられる。`internal/goimport/method.go`の「generated Go compile errorになる」というコメントとも実態が合わない（[監査](sketch/ja/2026-12-31-go-boundary-consistency-audit.md)、[実装](../internal/goimport/method.go)）
  - 解消: 現行のtemporary semanticsを維持し、Unit-result pointer methodをtemporary receiverへ呼ぶ形をW0503で警告するようにした。stale commentも実態へ更新（[decision](decisions/2027-01-01-temp-receiver-pointer-method.md)、[検証](sketch/2027-01-01-wave117-lane-c-temp-receiver-verify.md)）

- [x] **stdlib private helperが`.gomi`公開面に残っている**: `stdlib/list/list.gom`は`length_go` / `sum_go` / `sumi_go`を`// --- private helpers ---`の下に置くが、`stdlib/list/list.gomi`は3つとも公開している。`stdlib/cmp/cmp.gomi`も`fold_min` / `fold_max` / `list_eq_loop` / `list_lt_loop`を公開しており、意図したpublic APIか初期draft残存かは未確認（[audit](sketch/2026-12-31-stdlib-signature-label-audit.md)）
  対応: 7個すべてをimplementation helperとして非公開化し、generated Goでもunexportedにした。参照: [decision](decisions/2027-01-01-stdlib-surface-labels.md)、[検証](sketch/2027-01-01-wave118-lane-d-stdlib-surface-verify.md)。

- [x] **malformed directive warningとscanner消費がずれている**: W0009/W0010はdirectiveを適用できない / malformed lineはignoredと説明するが、`//gom:mutable Queue`を`fn`へ付けたwrong-target caseでは`ScanMutable`がpayloadを消費し、同名typeがあればcanonical `//gom:mutable Queue`としてregeneration carryされる。indexed directive scannerもtarget宣言kindを検査しない構造なので、warning済みlineが意味を持ちうる。wave117 lane Dは意味解釈を変えずbroken原文もpreserveするため、canonical carryと重複しうる（[W0009/W0010説明](../internal/diag/codes.go)、[scanner](../internal/iface/mutable.go)、[検証](sketch/2027-01-01-wave117-lane-d-malformed-directive-verify.md)）
  対応: warning semanticsへ合わせ、malformed directiveはscannerへ供給しない。`mutable` / indexed directive scannerはtarget declaration kindとguard名を確認し、canonical carryしないためverbatim保存との重複も解消。参照: [decision](decisions/2027-01-01-malformed-directive-scanner-semantics.md)、[検証](sketch/2027-01-01-wave118-lane-b-malformed-directive-scanner-verify.md)。

- [x] **`//gom:abstract`が旧decision/specの説明と違い抽象性保存へ効いていない**: 2026-11-26 decisionはdirectiveでabstract化を表すとするが、現行実装とpositive-only decisionはprior `.gomi`にbare `type T`があればdirectiveなしでも抽象のまま維持する方向で、directiveは主に自分自身を再出力するだけになっている。wave121 lane Cとしてretire可否のauditを採択（[prompts](sketch/2027-01-01-wave121-prompts.md)）。lane C auditでは`//gom:abstract` / `//gom:private`ともretire可、active readerとmigration helperを撤去しheadはretired tombstoneとしてdropする方向を整理したが、implementation/spec更新はwave123 lane Aで実施。`//gom:abstract` / `//gom:private`はretired tombstoneとしてdropし、bare `type T`とpositive-only absenceだけをcontractとするdecision/spec/implementationへ揃えた。external projectのlegacy artifact scanは残件情報として検証へ記録。wave123 lane Aとしてretire implementationを採択（[prompts](sketch/2027-01-02-wave123-prompts.md)）（[lane C audit](sketch/2027-01-02-wave121-lane-c-directive-retire-audit.md)、[監査](sketch/ja/2026-12-31-modifier-directive-consistency-audit.md)、[旧decision](decisions/2026-11-26-gomi-abstract-private-carry.md)、[positive-only](decisions/2026-12-17-gomi-positive-only-regeneration.md)、[実装](../internal/iface/draft.go)、[retire decision](decisions/2027-01-02-gomi-legacy-directive-retire.md)、[検証](sketch/2027-01-02-wave123-lane-a-directive-retire-verify.md)）

- [x] **`@method` receiverのpointer underlyingがE0420にならずinvalid Goをemitする**: spec §8.9はinterface-underlying 1フィールドrecordの制約を明示するが、pointer underlyingは未検査で、`type P = { x: Ptr Int }`への`@method`が`gom check`を通り、generated Goでは`type p *int64`へmethodを付けて`invalid receiver type p (pointer or interface type)`になる。wave122 closeoutで確認したprobeでは`gom build`自体は`.go` emitまで成功し、Go compile段で失敗した。wave123 lane Bとして採択し、E0420のpointer-underlying caseとして前段診断へ実装。direct `Ptr` / `Ref`、defined type chain、transparent alias、go/types oracleがpointerと証明するnamed Go type（instantiated generic typeはgeneric originで判定）を対象とし、valid named scalarとfile-local shadowはrejectしないことをfixture化した（[prompts](sketch/2027-01-02-wave123-prompts.md)、[decision](decisions/2027-01-02-gom-method-pointer-underlying.md)、[検証](sketch/2027-01-02-wave123-lane-b-pointer-underlying-verify.md)）（[spec](spec.md)、[実装](../internal/check/method.go)、[wave122 round](sketch/2027-01-02-wave122-round.md)）
