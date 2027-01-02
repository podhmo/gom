# Gom 言語仕様

本書は Gom の**規範的仕様**であり、利用者から観測可能な振る舞いのみを定義する。実装方針は [design.md](design.md)、未決事項は [open-questions.md](open-questions.md)、決定経緯は [decisions/](decisions/) を参照。

Gom（拡張子 `.gom`）は、直和型（sum type）・網羅的パターンマッチ・式指向を中核とし、可読な Go コードへトランスパイルする静的型付き言語である。名称は Go + ML およびオランダ語 gom（ゴム・樹脂）に由来する。

---

## 1. 構文と式指向

関数適用は並置 `f x y`、ブロックおよび制御構造は波括弧で記述する。`let ... in`、`begin ... end`、`$`、`where`、オフサイドルールは持たない。全構文が式であり、ブロック `{ ... }` の値は末尾の式の値となる。

```gom
package shapes

import go "fmt"

type Shape =
  | Circle (radius: Float)
  | Rect (w: Float) (h: Float)
  | Empty

fn area (s: Shape) -> Float =
  match s {
    Circle r -> 3.14159 * r * r
    Rect w h -> w * h
    Empty -> 0.0
  }

fn main () -> Unit = {
  let shapes = [Circle 1.0, Rect 2.0 3.0]
  let total = shapes |> List.map area |> List.sum
  fmt.Println(total)
}
```

（`List.map` / `List.sum` は組み込みモジュール `stdlib/list` が提供する）

### 1.1 式指向の規則

1. ブロック `{ e1; e2; ...; en }` の値は `en`。改行は `;` と等価（§1.5）。
2. 末尾以外の式の型が `Unit` 以外の場合はコンパイルエラー。値の明示的な破棄には `ignore e` を用いる。関数型の途中式の次式が後続行かつより深い列にある場合、複数行適用の意図を問う note を付与する（診断表示専用。字下げは意味論に影響しない）。破棄した値の型が関数型の場合は W0901 を警告する（§4.1）。
3. `if c { a } else { b }` は式。`else` の省略は `a : Unit` の場合に限り許可する。
4. `let x = e` はブロック末尾までのレキシカルスコープを導入する。再代入不可、シャドーイング可。
5. `let` 左辺は論駁不可能（irrefutable）なパターン（タプル・レコード分解・単一コンストラクタ型）に限る。論駁可能なパターンには `match` を用いる。
6. `return` / `break` / `continue` は持たない。早期脱出には `Result` と `try` 式を用いる。
7. 反復の基本は再帰である。次の 2 形は Go の `for` へ変換することを保証する。
   - 自己末尾再帰
   - `match` 分岐の結果が `[h, ..f args]` 形であり、自己再帰呼び出しの結果が `..rest` のみに現れる cons 蓄積再帰（対象形状はこれ以上拡張しない。非該当形は診断なしで通常再帰としてコンパイルされる）

   糖衣構文 `for x in xs { ... } : Unit` の反復対象は `List a`、`View a`、`Go.Slice a`（いずれも `range []T` と同様の添字順。nil は 0 回反復）および受信可能なチャネル（§10）。パターンは各要素型を束縛する。
8. `fn` 宣言には属性 `@tailrec` を付与できる（`let` には不可）。すべての自己再帰呼び出しが末尾位置にあるか、項目 7 の cons 蓄積形としてループ化可能であることをコンパイラが要求する。検査は lowering 段階（`gom build` / `gom test` / `gom run`）で実施し、`gom check`（§12）は対象外。
   - **末尾位置**: ブロック末尾、`if` / `match` / `select` の各分岐結果、最外の `|>` / `<|` 適用。
   - **非末尾位置**: オペランド、`let` 右辺、`for` 本体、`try`、`|?>` 適用、ネストした `fn` / ラムダ内部。
   - **例外**: `go { ... }` 内の自己呼び出しは別ゴルーチンスタックで実行されるため、末尾位置として数えない（§10）。
   - **制約**:
     - 第一級値としての利用は、marked function 自身の body 内では不可（E0903）。body 外では値として渡せるが、その呼び出しは当該 `@tailrec` の constant-stack 証明の一部ではない。
     - 相互再帰（`f -> g -> f`、および関数値を保持するパッケージレベル `let` 経由の循環を含む）は不可（E0904）。検査は静的に解決可能な参照のみを追跡し、関数引数経由の間接再帰は保証対象外。
     - cons 蓄積形（項目 7）は末尾位置ではないが、スタックを増やさない変換対象として計上する。
     - 変換可能な直接自己末尾呼び出し（末尾位置の直接呼び出し、または cons 蓄積形）が 0 個の場合は E0905（非再帰、別名経由のみ、`go` 内のみを含む）。非末尾位置の直接呼び出しは E0902。
9. `fn` / `let` 宣言には属性 `@extern` を付与できる（`.gomi` には不可。[decision](decisions/2026-11-18-cons-buffer-array-extern-impl.md)）。`@extern fn` の宣言はシグネチャのみを持ち `= body` を書けず、全パラメータと戻り値に型注釈が必須となる。名前解決・型検査・`.gomi` 適合検査・呼び出し出力は通常の `fn` と同一であり、宣言自身は実装を生成せず、同一 Go パッケージ内の手書き Go 関数（生成名、例: `map` → `Map`）を実装とみなす。引数なしの `@extern fn no_args () -> T` は Gom 上 Unit パラメータを持つため、Go 側は `func noArgs(_ struct{}) T` と定義する。`@extern let` は §8.10 の型注釈付き宣言だけを持ち、handwritten Go の変数または `//gom:embed` backingを参照する（[decision](decisions/2026-11-23-extern-let-embed.md)）。生成コードは non-embed の `@extern` 宣言ごとに実体を宣言型へ代入する未使用の witness を出力するため、未参照宣言の実体欠落・シグネチャ不一致を含め Go の `go build` / `go test` が検出する（[decision](decisions/2026-11-29-extern-backing-validation-boundary.md)）。

### 1.2 式・リテラル・演算子

- **結合順序**: 関数適用は左結合で全二項演算子より強い（`f x + g y` = `(f x) + (g y)`）。フィールド / モジュール選択は適用より強い（`f p.name` = `f (p.name)`）。負数リテラルを実引数に渡す場合は括弧が必須（`f (-1)`）。
- **宣言属性**: `@test` / `@tailrec` / `@extern` / `@method` の 4 種のみ。1 declaration につき最大 1 個。未知の `@name` は構文エラー E0204。
- **ラムダ**: `fn x -> x + 1`、`fn a b -> a + b`。パラメータは `(x: T)` で型注釈でき、裸のラベル `fn ~x -> x` または注釈付き `(~x: T)` でラベル付きパラメータも記述できる（[decision](decisions/2026-11-23-labeled-arg-relaxation.md) 案 D）。ラベル付きラムダの型は `~x: T -> R` であり、期待型のラベルと名前で対応づく（ラベルなし期待型への逆方向導入はしない — §2.1）。本体は可能な限り右へ伸びる。
- **無引数関数**: `Unit` を引数に取る（定義 `fn main () -> Unit`、呼び出し `main ()`）。
- **複合リテラル**: タプル `(a, b)`、リスト `[1, 2, 3]`、レコード `{ name = "a", age = 3 }`、更新 `{ p with age = 4 }`、非破壊リスト先頭追加 `[x, ..rest]`。
  - レコード型名を前置すると型を直接指定できる（`ValidatedOrder { id = id, total = total }`）。同名フィールド衝突による E0407 を回避し、型パラメータはフィールド値と期待型から推論する。レコードへの透明エイリアスも前置可能（展開後の型として扱う）。前置識別子がコンストラクタ等の値として解決できる場合は関数適用を優先する（`Wrap { value = x }`）。前置なしリテラルの推論は §3.3。
  - フィールド punning: `{x, y}` は `{x = x, y = y}`、`{ p with x }` は `{ p with x = x }` と等価。`{x}` 単独はブロック式のため、1 フィールド pun は `{x,}` と末尾カンマを要する（パターン側 §4.1 と同一規則）。
- **コメント・文字列補間**: `//`、`/* */`、ドキュメントコメント `///`、文字列補間 `"hello ${name}"`。補間 `"${expr}"` は静的型駆動で以下の表示形式に従う（[composite](decisions/2026-11-24-display-composite-gomshow.md) / [writeoperand](decisions/2026-11-25-writeoperand-type-driven.md) / [splice](decisions/2026-11-25-splice-display-type-driven.md) / [named-scalar](decisions/2026-11-25-go-named-scalar-display.md) / [runtime-fallback](decisions/2026-11-25-type-erased-runtime-display.md)）。
  - スカラー: 裸表示（`String` 無引用符、`Char` コードポイント、`()` は `()`）。
  - ADT / レコード / リスト / タプル: テスト失敗表示と同一の複合形式（`Ok 42`、`{ name = "n" }`、`[1, 2]`、`(1, 2)`、ADT は `Ctor ~name: v`）。スカラーリテラルから構築された 1 フィールド定義型（`let f : Flag = true`）も宣言のレコード形 `{ on = true }` で表示する。
  - Go 由来値: underlying が numeric / bool / string の named scalar は underlying の表示（ネストしたオペランド位置では opaque Go 値として括弧で包む）。その他は `fmt` の `%v`。
  - `GoError`: `error("text")`。
  - 型パラメータを残す複合値: ランタイムレンダラへフォールバックする（ルートのスカラーは裸のまま）。表現から識別可能なスカラー / タプル / リスト / 配列 / レコード / バリアント / `Option` / `Result` は同一の複合形式、未登録の opaque Go 値は `fmt` の `%v`。`Char` は `rune`/`Int32` と区別不能なため数値表示となる。
- **二項演算子優先順位（高 → 低）**:
  1. `* / % &&& &&^ <<< >>>`
  2. `+ - ||| ^^^`
  3. `== != < <= > >=`
  4. `&&`（短絡評価）
  5. `||`（短絡評価）
  6. パイプ系（`|>` `<|` `|?>` `>>` `<<`、§1.4）
  - ビット演算子 `&&&` / `&&^` / `|||` / `^^^` / `<<<` / `>>>` は Go の `&` / `&^` / `|` / `^` / `<<` / `>>` に対応（[decision](decisions/2026-11-23-bit-operators.md)）。被演算子は `%` と同じく組み込み整数型と underlying が整数種の named Go 型（§3.3）。単項ビット反転は持たない（符号付き型は `x ^^^ -1`、符号なし named 型は `y &&^ x` を用いる）。

### 1.3 カリー化

全 Gom 関数はカリー化される（`add 1 : Int -> Int`）。部分適用の専用構文は持たない（Go 関数の `_` は §8.2）。

2 本以上の矢印を持つ関数型の宣言パラメータ（`fn g (f: A -> B -> C) -> ...` の `f`）は flat 呼出規約で渡される。この場合、部分適用 `f a` は残余引数が揃って flat arity を満たすまで呼び出し全体の評価を遅延し、`todo` 等の副作用も飽和時点で初めて発火する（未飽和なら発火しない）。生成コード・eval 間で同一タイミングを保証する（[flat-fn-params](decisions/2026-11-18-flat-fn-params.md) / [flat-partial-eval](decisions/2026-11-19-flat-partial-eval.md)）。

### 1.4 パイプラインと関数合成

二項演算子の中で最低優先順位・左結合（`a + b |> f` = `f (a + b)`、`f <| a <| b` = `f a b`）。

| 演算子 | 意味 |
| --- | --- |
| `x \|> f` | `f x`（`x \|> f y` は `f y x`） |
| `f <\| x` | `f x` |
| `f >> g` | `fn x -> g (f x)` |
| `g << f` | `fn x -> g (f x)` |
| `r \|?> f` | `Result` バインドパイプ（§9） |

```gom
let total =
  orders
  |> List.filter is_paid
  |> List.map (fn o -> o.total)
  |> List.sum

let task = Task.spawn <| fn () -> {
  let body = try fetch url
  Ok (parse body)
}

let handle = parse >> validate >> render
```

### 1.5 改行規則（インデント非依存）

改行の解釈は字句トークンのみで決まり、インデントは一切参照しない。

1. `()` および `[]` 内の改行は空白と等価。
2. `{}` ブロック内の改行は式の区切りとなる。ただし行末トークンが式終端になれないもの（二項演算子、`<|`、`=`、`->`、`,`、`(`、`~label:` 等）の場合は次行へ継続する。
3. 次行先頭が二項演算子（`|>`、`|?>`、`>>`、`+`、`&&` 等）または `else` の場合は前行へ継続する。

### 1.6 波括弧の曖昧さ

`if` の条件式および `match` の対象式（scrutinee）の位置では、`{` は式を終端する（レコードリテラルを置く場合は括弧で囲む）。

### 1.7 公式フォーマッタ `gom fmt`

設定項目なし。AST とコメントのみから決定論的に出力し、元の改行・インデントは引き継がない。

- 行幅 100 文字以内に収まる式は 1 行、超過式のみ規定位置で折り返す。
- インデントは 2 スペース。`->` / `=` の縦揃えは行わず、連続行の行末コメントのみ揃える。
- 引き継ぐのはコメント位置とブロック内の空行（連続空行は 1 行へ圧縮）のみ。
- トップレベル定義間は空行 1 行。`import` は整列して 1 グループに統合。連続する行頭 `//gom:` ディレクティブは 1 つの run として内部に空行を入れず保持し、直後の宣言との間に既存の空行があれば保持する。
- 冗長な括弧を除去し、必要な括弧を補う。
- **保証**: 冪等性 `fmt(fmt(x)) = fmt(x)` および AST 等価性 `parse(fmt(x)) = parse(x)`。

### 1.8 予約語

次の 22 語は束縛位置（変数・関数・型・パラメータ・import 別名等）で使用不可:

```
as default else extern false fn for go if ignore import in let
match package select send test true try type with
```

違反時は E0106（パーサは当該トークンを識別子として回復し、二次エラーを抑止）。例外として、宣言先頭語（`let` / `fn` / `type` / `import` / `extern` / `test` / `@`）は E0101 の回復に委ね、`.` 直後のメンバー名（`Chan.send` 等）には全予約語を許可する。`assert` / `todo` / `not` / `show` は予約語ではなく通常関数（§11）。

---

## 2. ラベル付き必須引数

仮引数名に `~` を付すと、呼び出し側でのラベル明示が必須となる。省略可能引数（`?x`）およびデフォルト値は持たない（future work）。

```gom
fn transfer (from: Account) (~to: Account) (~amount: Money) -> Result Unit TxError = ...

transfer alice ~to: bob ~amount: 100
transfer alice ~amount: 100 ~to: bob    // ラベル付き同士は順不同
let to = bob
transfer alice ~to ~amount: 100         // punning: ~to ≡ ~to: to
transfer alice bob 100                  // コンパイルエラー
```

1. 位置引数は宣言順。ラベル付き引数は位置引数の前後いずれにも配置でき、互いに順不同。
2. ラベル直後は単一の単純式（識別子・リテラル・括弧式）に限る。適用・演算は括弧で囲む（`~amount: (base * 2)`）。
3. 位置引数でラベル付き仮引数を埋めることはできない。欠落・重複・未知のラベルはコンパイルエラー。
4. 評価順は呼び出し側の左から右。
5. ラベル付き部分適用を許可する（例: `List.map (transfer ~to: bob ~amount: 1) accounts`）。
6. **カリー化鎖全体へのラベル適用**: `fn f (~a: Int) -> ~b: Int -> Int` に対する `f ~b: 3` は `fn ~a -> f ~a ~b: 3` と等価であり、`f ~b: 3 ~a: 1` は `f(1)(3)` に相当する。位置引数は対象外で、常に現在レベルの未束縛位置引数を宣言順に埋める（[decision](decisions/2026-11-06-label-args-into-returned-functions.md)）。
7. 直和型バリアントにも同一記法を使用可能（`| Transfer (~to: Account) (~amount: Money)`）。
8. **punning**: `~to` は `~to: to` の略記であり、必ず同名の変数を参照する（未定義時はエラー）。
9. **record spread**: `f ~..opts` はレコードの各フィールドを同名ラベル付きパラメータへ対応付ける（`move 0 ~..opts` ≡ `move 0 ~dx: opts.dx ~dy: opts.dy`）。式制約はラベル値と同じく単純式のみ。レコード以外は E0418、未対応フィールドは E0406、重複ラベル（個別 `~dx:` との衝突を含む）は E0405。位置引数・個別 `~label:` と混在可（位置引数は位置仮引数のみ、spread はラベル仮引数のみを埋める）。レコード式は 1 回だけ評価される（[decision](decisions/2026-11-21-record-spread-arg.md)）。

### 2.1 型上の扱い

- ラベルは関数型の一部。型の同値性は、連続するラベル付きパラメータ列を**名前と宣言順の両方**で比較する（`~a: Int -> ~b: Int -> R` ≠ `~b: Int -> ~a: Int -> R`。生成 Go は位置呼び出しのため）。呼び出し記述順は順不同。
- ラベル付き呼び出し時点で関数型が既知でなければならない（未解決型変数の場合は注釈要求エラー）。
- ラベル付き関数型とラベルなし関数型は暗黙変換しない。例外として、**単方向のラベル導入**のみ許可する: 期待型がラベル付きで、供給側の同じ flat 位置がラベルなしパラメータの場合、期待型のラベルを位置対応で貸与する（`Int -> Int` → `~x: Int -> Int` は可）。逆方向（labeled → unlabeled）および途中にラベル付きパラメータが混在する供給型への導入は行わない（[decision](decisions/2026-11-23-labeled-arg-relaxation.md)）。

---

## 3. 型システム

Hindley–Milner（let 多相）に基づく**名前的（nominal）**型システム。構造的部分型は持たない。型適用は並置（`Option (List Int)`）、型変数は小文字。

### 3.1 組み込み型

| Gom 型 | 説明 |
| --- | --- |
| `Int` / `Uint` / `Float` / `Bool` | 64 ビット符号付き整数 / 符号なし整数 / IEEE 754 `float64` / 真偽値（`Int32` / `Int64` / `Uint64` / `Float32` 等のサイズ指定型あり） |
| `String` / `Char` / `Unit` | 文字列 / Unicode コードポイント / 単位型（値 `()`） |
| `Byte` | Go `byte`（`uint8`）。`List Byte` が `[]byte` に対応（§8.3）。リテラル・四則・順序比較なし（`==`/`!=` と `Go.conv` のみ） |
| `(a, b)` | タプル |
| `List a` | スパイン不変リスト（要素の可変性は要素型の契約に従う。境界規則 §8.5） |
| `Option a` / `Result a e` | 標準ライブラリで定義された通常の直和型 |
| `a -> b` | 関数型 |
| `Ref a` / `Array a` | 非 nil 可変参照セル / 可変構築バッファ配列 |
| `Chan a` / `RecvChan a` / `SendChan a` | 双方向 / 受信専用 / 送信専用チャネル（§10） |
| `Task a` | 待ち合わせ可能なゴルーチン結果（§10） |
| `Ptr a` | Go `*T`（§8.3） |
| `View a` | `List` 由来の共有・読み取り専用部分ビュー（§8.3） |
| `Go.Int` | Go `int` のboundary-only scalar。integer literal既定・算術・orderingの対象外で、生成は`Go.conv`のみ（§8.3） |
| `Go.Slice a` / `Go.Map k v` / `Go.Any` | Go `[]T` / `map[K]V` / `any`（§8.3） |
| `Go.FuncN` | Go func 型（§8.8） |
| `GoError` | Go `error` |

**組み込み型名のシャドーイング**: ファイル内の `type` 宣言は組み込み型名を再利用できる。その場合、ファイル全体で非修飾名は局所宣言のみを指し組み込み型へ到達不能となる。組み込み `Result a e` を必須とする構文（`try`、`|?>`、シグネチャに `Result` を含む Go 呼び出し、`Result Unit e` 型の `test` 本体）がシャドーイングされた `Result` に遭遇した場合は E0415。`List` / `Option` / `Int` / `Unit` 等も同様に通常 ADT として扱われる。修飾名（`pkg.Result`、`Go.Slice` 等）はシャドーイングされない。

**anonymous record type の禁止**: 型位置へ inline で書く record type（例: `fn f (p: { x: Int }) -> Int`）は unsupported とし E0401 とする。record type は `type Point = { x: Int }` のように名前を付けて宣言する（[decision](decisions/2026-12-31-anonymous-record-types-rejected.md)）。

### 3.2 直和型・透明エイリアス・タグ・再帰制約

```gom
type Option a =
  | Some a
  | None

type Expr =
  | Num Int
  | Add Expr Expr
  | Neg Expr
  | Let (name: String) (value: Expr) (body: Expr)
```

- **バリアント引数**: 位置引数 `T`、名前付き `(name: T)`、ラベル付き必須 `(~name: T)`。コンストラクタはカリー化関数として第一級値になる。再帰型可。
- **名前付きペイロード選択 `s.f`**: 当該フィールド名を宣言するバリアントが直和型内に**ちょうど 1 つ**の場合のみ型検査を通過し、実行時に保持バリアントを検査して不一致なら契約違反として panic する（§8.6）。位置・別フィールドへの読み替えは行わない。
- **透明エイリアス `type alias X a ... = T`**: 新規型を導入せず、Go の `type X[A] = T` に対応して全位置で `T` へ完全展開する。`alias` は `type` 直後のみ有効な文脈依存キーワード（予約語ではない）。`alias` なしの `type A = Int` は `Int` コンストラクタを持つ単一バリアント直和型を定義する。
- **レコード型**: `type Point = { x: Int, y: Int }` は名前付きフィールドを持つ nominal type を宣言する。パターン上は単一コンストラクタとして扱う（§4.1）。inline record type は §3 のとおり拒否する。
- **Go struct tag**: レコードフィールド型直後に raw 文字列リテラルで verbatim 記述する（`type User = { name: String \`json:"name"\` }`）。PascalCase の生成 struct フィールドに付与される。`key:"value"` 形式違反は E0515。型パラメータ付きレコードおよび 1 フィールド defined-type レコード（§8.7、struct フォールバック時のみ有効）でも記述可能（[decision](decisions/2026-11-24-record-field-struct-tag.md)）。
- **値再帰禁止（E0413）**: インライン配置されるレコードフィールド・タプル・`Result` / `Task` ペイロードを経由する自己/相互再帰は不可。間接参照（関数フィールド、直和バリアント、`List` / `Ref` / `Ptr` / `Array` / `Chan` / `Go.Slice` / `Go.Map`）経由の再帰は許可。

### 3.3 型推論・演算子・等価性

- **value restriction**: トップレベル定義の多相一般化は、右辺が関数（`fn` / ラムダ）または構文的値（リテラル、コンストラクタ適用、それらで構成されたタプル・リスト・レコード）の場合のみ行う。関数適用結果（例: `let r = Ref.new []`）は一般化しない。
- **ローカル `let`**: 一般化しない（v1 の規定規則）。
- **文脈依存レコードリテラル推論**（[contextual](decisions/2026-11-27-record-contextual-inference.md) / [callback-result](decisions/2026-11-27-callback-result-record-propagation.md)）:
  - 型名前置なしレコードリテラルは、静的に既知の前向き期待型（型注釈・戻り値・呼び出し引数・コンストラクタペイロード・レコードフィールド）がレコード型なら、フィールド集合推論より先にその型を採用する。後続使用からの逆方向推論は行わない。
  - **generic 適用での投機的伝播**: 実引数に無名レコードリテラルを含むか、高階コールバック本体の結果位置（ブロック末尾、`if`/`match` 分岐結果、タプル要素。`let` 右辺や後続使用は除外）に無名レコードリテラルを含み、かつ供給スロットが静的に確定する場合のみ、期待結果型をパラメータへ投機的に伝播する。発動時は非レコードの sibling パラメータも同じ投機的解で制約する。
  - **パイプ適用（`|>` / `<|` のみ、`|?>` 除外）**: 期待結果型にレコード型を含む場合のみ同様の伝播を行う。結果位置に限り `Go.Slice` ↔ `List` 間の暗黙境界変換を伴うリトライも試みる（通常適用にはないため、書式により E0407 の出方が異なり得る）。ただし producer 結果全体が未解決メタで境界変換により両綴りが成立し得る場合は、sibling の過剰制約を避けるため伝播しない。
  - **ラベル付き伝播型と位置ラムダ**: 伝播型にパラメータラベルが含まれる場合、位置ラムダが消費するパラメータ位置だけラベルを除去した推論用 view で対応づける（残余ラベルおよび最終適合判定は不変）。
  - **優先度と診断**: 型名前置は常に期待型に優先する。前置レコード型がパイプ期待型に合わない場合、mismatch は operand 位置で 1 回のみ報告する。注釈なしラムダパラメータは、期待される関数パラメータがレコード型のときのみ同型で初期化する。静的期待型がない曖昧リテラルは E0407。
- **`let` 型注釈の型変数導入**: 新規型変数を導入できるのは一般化対象トップレベル `let` のみ。その他は外側の `fn` / `type` シグネチャで宣言済みの型変数しか参照できない。
- **型引数成長再帰の禁止（E0416）**: 自己・相互を問わず、呼び出しごとに型引数が大きくなる再帰（例: `wdepth` が `W (List a)` で再帰）は禁止。型変数の入れ替えのみは可。ADT 定義自身の `W (List a)` フィールド再帰は可。
- **算術・比較・ビット演算オーバーロード**:
  - 組み込み数値型および underlying が数値基本型の named Go 型にオーバーロードし、型検査末尾で具体化する。named Go 型同士は同型のみ演算可（結果同型）。型なしリテラルは相手 named 型へ conform する（`30 * time.Second : time.Duration`）。
  - Go defined type に出力される 1 フィールドレコード（`type UserId = {v: Int}` → `type UserId int64`、§8.7）もフィールド underlying で同規則に従う。数値リテラルは当該宣言型へ代入・物質化され（`UserId(0)`）、`String` / `Char` / `Bool` / `()` リテラルノードも対応する宣言型へ物質化される（型付き変数は E0401）。複数フィールドおよび裸型パラメータの 1 フィールドレコード（struct 出力）は剥がれない。
  - 供給スロットが静的に確定する部分適用では、残余パラメータを期待型へ pin する（`let g : Name -> String = pair "x"` の `"x"` を `Name("x")` へ物質化 — [decision](decisions/2026-11-24-partial-app-pin-params.md)）。
  - named 型と組み込み数値変数の混在は E0401。`%`・ビット演算は整数 underlying のみ、`<` / `>` は整数・浮動小数点 underlying のみ。未解決時は注釈要求エラー。
- **機械型評価**: 定数畳み込みは意味論に含めない。`Float` リテラルは最近傍 IEEE 754 `float64`、`Float32` 位置のリテラルは最近傍 `float32` の値を持ち、各演算は機械型で 1 回ずつ評価する（`869.32 * 38.29 == 33286.262800000004`、`0.1 + 0.2 == 0.3` は `false`）。整数演算は該当機械幅・符号で wrap-around する（オーバーフローエラーなし）。
- **リテラル範囲検査（E0417）**: 式全体でなく各リテラル単位（単項 `-` の直接被演算子は符号込みで判定、例: `-9223372036854775808 : Int64`）。`Go.conv` 直接被演算子は変換先型（named 型なら underlying の幅・符号・精度、非数値 underlying ならリテラル自体の型）で判定し、float リテラル → 整数変換先は Go 定数規則により整数値であること（`1.5` 不可、`2.0` 可）も要求する。
- **定数ゼロ除算（E0414）**: `/`・`%` の右辺が定数ゼロ（定数式 = リテラル・単項 `-`・それらの算術式・型明示のみ。`let` 変数・関数呼び出しは除外）。整数では被除数が非定数でもエラー（`x / 0`）。浮動小数点型（`Float` / `Float32`）では被除数が非定数なら合法（`±Inf`/`NaN`）、式全体が定数ならエラー（`10.0 / 0.0`）。
- **構造的等価（`==` / `!=` / `assert_eq`）**: 関数型を含む型および型変数は v1 では不可（E0409）。名前付き型定義・エイリアス・具現化ジェネリクスを展開して判定する。評価器と生成コードで以下の同一意味論を持つ。
  - スカラー / `Ref` / `Ptr` / チャネル: Go `==`（IEEE NaN ≠ NaN。参照・ポインタ・チャネルは同一性）。
  - `List` / タプル / レコード: 要素・フィールドごと（空リスト == nil）。
  - ADT / `Result`: タグとペイロード。
  - `GoError`: エラーメッセージ文字列。
  - named Go 型 / `Task` / `Go.Any`: ランタイム反射比較 `rt.Equal`（design.md 4.9）。
- `show` / `compare` は v1 では型ごとの個別関数として提供。

---

## 4. パターンマッチと網羅性

`match` の非網羅（E0301）および冗長腕（E0302）は反例付きのコンパイルエラーとする。

### 4.1 パターン種別と規則

| パターン | 例 | 規則 |
| --- | --- | --- |
| ワイルドカード / 変数 | `_`, `x` | |
| リテラル | `0`, `"ok"`, `'a'`, `true` | 無限型は `_` 必須 |
| コンストラクタ | `Some x`, `Add (Num 0) r` | ネストは括弧必須 |
| 名前付きフィールド | `Let { name = n, .. }` | `..` で残余省略 |
| タプル / レコード | `(a, b)`, `{ name, age = 0 }` | 単一コンストラクタ扱い。punning は §1.2 と同規則 |
| リスト | `[]`, `[x]`, `[x, ..rest]` | Nil / Cons の 2 コンストラクタ扱い |
| or パターン | `Circle _ \| Empty` | 全選択肢で束縛変数集合と型が一致すること |
| as 束縛 | `Add _ _ as whole` | |
| 型テスト | `s : String`, `_ : GoError` | `Go.Any` / named Go interface 対象のみ（後述） |
| ガード | `p if cond` | 網羅性・冗長性判定から除外 |

- **リテラル pattern の同一性**: string literalはescape decode後の値で比較する。`"\n"`と`"\u{A}"`は同じpatternであり、後続のunguarded armはE0302になる。`\0`はNULだけを表すため、`"\012"`はNUL + `"12"`であってnewlineではなく、`"\u{0}12"`と同じpatternである。written spellingの違いはcoverage keyを分けない（[decision](decisions/2026-12-30-string-literal-pattern-normalization.md)）。
- **ネスト narrowing（E0301 専用、E0302 非適用）**: 同一ローカル変数に対する内側の `match` では、外側の腕が一致したコンストラクタ集合へ絞り込み、後続腕では先行するガードなし腕がペイロードごと確実に覆うコンストラクタを除外する。ルートの素朴な変数束縛および外側の `pat as name` の `name` は scrutinee の別名とみなす（`x as y` は両方）。or パターン選択肢内・コンストラクタペイロード内の変数は別名としない（[decision](decisions/2026-11-27-match-nested-narrowing.md)）。
- **型テスト `match`（Go `switch v := x.(type)` 相当、上から順の一致）**:
  - `p : T` は一致した値を型 `T` で `p` に束縛する。`_ : T` は束縛せず型だけで分岐する。
  - 対象は `Go.Any` または named Go interface に限る（それ以外は E0306）。目標型 `T` は具象型（型パラメータ・メタ変数なし）に限る。named Go interface 目標はメソッド集合で適合判定。
  - 通常パターンとの混在・ガード付与は禁止（E0307）。
  - 末尾の catch-all（`_` / 変数、または末尾に置いた `any` / 空 interface 目標）が必須（欠落 E0308。`gom:allow` で緩和可能だが未一致時に panic）。
  - 同一 Go 表現の重複目標（例: `Char` と `Int32`）は禁止（E0309）。
  - 対象が named Go interface の場合、非 interface 目標はその interface を実装可能であること（E0307）。Gom 具体型のメソッド集合評価規則: 同一packageのレコードは `@method` 表をexactに使い、組み込み `Result` / `List` は手書き Go 表現メソッド、単一 `Ptr T` は `T` の値・ポインタ両メソッド、二重ポインタおよび interface-defined へのポインタは空集合。シグネチャ比較は method boundary の emitted Go 型同一性（ルート `List T` → `[]T`、`Int`/`Uint` → `int`/`uint`、コンテナ内 int/uint 系 → `int64`/`uint64`、`Char`/`rune`/`int32`・`Array`/`Go.Slice`・`Ref`/`Ptr` 同一視、defined func ≠ underlying func、2 矢印以上の関数パラメータは flat 化・関数結果は curried 保持）。interface 目標（`Option`・ユーザ sum・interface-underlying 1 フィールドレコード）は許可。imported Gom typeとabstract export型は、`.gomi`のmethod contractがvisible lower boundでprivate physical methodを隠しうるためunprovenとして許可。variadic メソッド要求 interface は `@method` では実装不可。
  - Maranget 系の網羅性・冗長性検査は適用しない。
- **関数値破棄警告（W0901）**: `let _ = ...`、`match` パターン内の任意の `_`、`ignore e` で関数型の値・部分値を破棄すると警告する（`fmt.Println` 等への実引数渡しは対象外）。
- 網羅性検査は `let` 左辺（論駁不可能性）および関数引数パターンにも適用する。Go から渡された不正 ADT 値（`nil` 等）は `match` 時点で型名付き panic となる（§8.6）。

---

## 5. モジュールと可視性

1 ディレクトリ = 1 Gom パッケージ = 1 Go パッケージ。

- **可視性**: `.gomi` に記載された定義のみ公開する（`pub` なし。大文字小文字では決まらない — [decision](decisions/2026-11-30-case-based-visibility-not-adopted.md)）。公開名は Go 側で先頭大文字、非公開名は先頭小文字、Go 予約語衝突時は `_` 接尾辞。
- **Go 名衝突**:
  - 公開型名および公開透明直和型のバリアント構造体（`T_Ctor`）は exported 名を verbatim 出力するため、衝突は E0608（ファイル横断ペアは各宣言位置に報告、出力なし）。
  - 非公開型・非公開バリアントを含むその他は数値サフィックスで一意化。型名を値名より先に確定し、押し出された宣言は W0602（テスト関数はファイル内宣言順で dedup し、非テスト宣言に奪われた場合に警告）。内部生成名（`gomEqN`、同名テストのファイルタグ suffix 等）は非警告。確認は `gom dump -phase=emit`（[collision](decisions/2026-11-23-emit-name-collision-check.md) / [verbatim](decisions/2026-11-23-verbatim-dup-error.md) / [visibility](decisions/2026-11-30-gomi-type-export-visibility.md)）。
  - 型メンバ名は silent rename しない。record field 同士、同一 variant 内 payload field 同士、同一 receiver の `@method` 同士、struct 表現の record field と `@method` が同じ Go member 名へ写る場合は E0421。variant の positional payload は `V0` / `V1` / ... を使うため、名前付き payload の exported spelling がこれと衝突する場合も E0421（[decision](decisions/2026-12-31-invalid-go-member-diagnostics.md)）。
- **同一ディレクトリ共有スコープ**: 全 `.gom` が順序非依存で 1 つのトップレベルスコープを共有（別ファイル同名宣言 E0202、`package` 句不一致 E0605）。`import` はファイルローカル。
- **生成ファイル配置と上書き保護**:
  - 生成 `.go` はソースと同ディレクトリに同名出力。`gom build -o` は明示入力の出力先のみ変更し、自動追加された依存パッケージは常にソース隣へ出力。
  - 先頭が `// Code generated by gom. DO NOT EDIT.` でない既存ファイルは上書きせず位置なし E0003（手書き Go は `shim.go` / `shim_test.go` へ退避）。
  - `_test.gom` は `<base>_test.go` を所有。`gom test` は旧レイアウトが残した gom 生成 `<base>_test_test.go` を削除する（手書きファイルは不干渉 — [decision](decisions/2026-12-04-stale-test-gom-artifact-cleanup.md)）。
  - 外部利用向け公開パッケージは `.gomi` と生成 `.go` の双方を成果物として publish する（[decision](decisions/2026-11-29-generated-go-placement-boundary.md)）。
- **`import` 解決**:
  - `import "path"`（Gom）と `import go "path"`（Go）。束縛名はパス末尾要素、ファイルローカル別名は `import alias "path"` / `import go f "fmt"`。生成 Go の import は常に束縛名を明示別名として出力する（[decision](decisions/2026-11-06-generated-import-bound-name-alias.md)）。
  - メインモジュール内は `module path + 相対パス`、外部は import 元モジュールコンテキストの `go list -m` が返すディレクトリ（vendoring 下は `vendor/<path>` 優先、未取得モジュールは `go mod download`）で `.gomi` を探索。
  - E0203 分類: `missing_gomi` / `unreadable_gomi` / `not_in_module_graph` / `module_graph_unavailable` / `no_go_module`。`data` に `module_root` / `module_path` / `package_dir` / `underlying_error` / `next_action`（メインモジュール内の `.gom` あり欠落 `.gomi` は `fix_command: "gom info <dir>"`）。
  - import解決またはimport循環でpackageのmember tableを得られない場合、E0203 / E0606は`data.dependent_inference = "unavailable"`と`type inference depending on this import is unavailable; fix this import before reading downstream type errors`のnoteを持つ。このimportのmember signatureに依存する型推論は仮のまま残し、そこからだけ生じるE0407 / E0510は報告しない。`_` / `..e`が使えるかというcalleeのkindやvariadic shapeへ依存するE0504 / E0505も同様に仮のまま残す。独立したE0201 / E0401や、型が確定しているconversionのE0510は従来どおり報告する（[decision](decisions/2027-01-02-import-unavailable-inference-suppression.md)）。
  - 組み込み stdlib 短名: `"ascii"` / `"cmp"` / `"list"` / `"option"` / `"result"` / `"str"` → `github.com/podhmo/gom/stdlib/{...}`。import 不要の組み込みモジュール `Result` / `Option` / `List` には、層変換 `Result.to_option : Result a e -> Option a`（`Ok x → Some x`、`Err → None`）、`Option.to_list : Option a -> List a`（`Some x → [x]`、`None → []`）、`List.traverse_result : (a -> Result b e) -> List a -> Result (List b) e`（要素順、最初の `Err` で停止）、`Option.traverse_result : (a -> Result b e) -> Option a -> Result (Option b) e`（`None` は `Ok None`）、`Result.sequence : List (Result a e) -> Result (List a) e` を収録する（[decision](decisions/2026-11-18-stdlib-conv-placement.md)）。`str` はバイト基準の最小 API（`length`、`get : ... -> Option Byte`、`slice` 範囲外 panic、`runes` 明示 UTF-8 デコード → `List Char`、不正バイトは U+FFFD — [decision](decisions/2026-11-26-string-byte-surface.md)）。`ascii` はASCII/control byte constantsを`Byte`値として提供し、C0 control codes、`space`、`delete`をcanonical ASCII名で収録する（Enter / Backspace keyのsemantic aliasは持たない — [decision](decisions/2027-01-01-ascii-byte-constants.md)）。stdlib公開面の該当関数はnon-leading labelを使い、`str.slice lo ~hi s`、`List.range lo ~hi`、`List.fold f ~acc xs`、`cmp.member e ~x xs`、辞書合成関数の第2辞書label（`~eb` / `~ob` / `~ee` / `~oe`）とする。`List.append`は同格の両operandを`~prefix` / `~suffix`にlabel化してpipeline対象外とし、`List.rev_append xs onto`はaccumulator `onto`を末尾positionalに残す。`length_go` / `sum_go` / `sumi_go` / `fold_min` / `fold_max` / `list_eq_loop` / `list_lt_loop`の内部helperは公開しない（[decision](decisions/2027-01-01-stdlib-surface-labels.md)）。
- **特殊ファイル名**:
  - Go build constraint suffix（`_GOOS` / `_GOARCH` / `_GOOS_GOARCH`）を持つ `.gom` は E0004 で拒否（`@extern` + constraint 付き手書き `.go` を使用 — [decision](decisions/2026-12-03-platform-constrained-gom-files.md)）。
  - `<base>_test.gom` はファイル全体が test-only スコープ。production からの参照は E0802、`.gomi` 非掲載（ただし `extern go` override は production へ適用せず raw Go メンバーのまま — §8.4）。`gom build` は検査のみで非出力、`gom test` が `<base>_test.go` を生成。通常 `<base>.gom` のテスト部は `<base>__internal_test.go` へ出力されるため、`__internal_test` 終端の `.gom` は E0005 で拒否（[decision](decisions/2026-12-03-test-only-gom-file-semantics.md)）。
- **推移的出力**: `gom build` / `gom run` は同一メインモジュール内の import 依存パッケージ（direct child の全 `.gom`）を推移的に追加してソース隣へ出力する。外部モジュール・stdlib・利用者指定ディレクトリ拡張は対象外（[decision](decisions/2026-11-26-module-local-transitive-emit.md)）。
- **`gom run`のfile input**: file inputはrun packageの1 memberを指定してpackage directoryを選ぶ。compile前にrun package directory直下の`.gom` siblingをcompile unitへ補完し、linkもdirectory全体へ行う。Goのfile-list modeではないため、独立したprobeは別directoryへ置く。`helper.gom`を指定しても同じpackageの`fn main`を実行する（[decision](decisions/2027-01-02-gom-run-file-input-package-unit.md)）。
- **エントリポイント退避**: `package main` の `fn main () -> Unit` のみ `func main()`。その他の `main` / `init` トップレベル宣言は `main_` / `init_` へマングルする（[decision](decisions/2026-11-19-reserved-name-escape.md)）。

### 5.1 パッケージ初期化順

トップレベル `let` は Go パッケージ変数として利用前に 1 度だけ評価される。

- `x` が `y` に依存する条件: `x` の初期化式が `y` を参照する、または初期化式が参照する `fn` / ラムダ本体が推移的に `y` を参照する（関数→関数参照単独では依存辺を作らない）。
- 依存が解消された変数を宣言順（ファイル内出現順、ファイル間はファイル名辞書順）で初期化する。import 先パッケージが先行する。
- 依存循環に残った各変数は E0907。

---

## 6. エラー処理と `try`

例外および `recover` は持たない。失敗は `Result` で表し、Go panic は伝播させる。

`try e`: `e` が `Err x` なら `Err x` で脱出、`Ok v` なら `v` を返す。

1. 脱出先は最内の関数（`fn` / ラムダ）または `test` ブロック。
2. 脱出先の戻り値型は `Result _ e` であり、`e` は `e`（エラー型）と一致必須。
3. `go { ... }` は境界ではない（ラムダまたは `Task.spawn` で包む）。
4. `GoError` の自動ラップは行わない（`|?>` との相違 — [decision](decisions/2026-11-04-try-no-auto-wrap.md)）。

### 6.1 後片付けスコープ `Scope`

組み込み `Scope` モジュールが Go `defer` 相当を提供する（[scoped-cleanup](decisions/2026-11-21-scoped-cleanup.md) / [escape-check](decisions/2026-11-22-scope-escape-check.md) / [extension](decisions/2026-11-23-scope-cleanup-extension.md)）。

| メンバー | 型 |
| --- | --- |
| `Scope.run` | `(Scope -> a) -> a` |
| `Scope.run_result` | `(Scope -> Result a GoError) -> Result a GoError` |
| `Scope.defer` | `Scope -> (Unit -> Unit) -> Unit` |
| `Scope.defer_err` | `Scope -> (Unit -> Result Unit GoError) -> Unit` |
| `Scope.on_err` | `Scope -> (Unit -> Unit) -> Unit` |

1. 登録した cleanup は本体終了時（`try` 脱出・panic を含む）に LIFO 順で実行される。分岐内登録も本体終了まで生存。
2. `Scope.run_result` 内の `try` はスコープ閉鎖後に `Err` を返す。
3. `Scope.defer_err` が `Err` を返したとき、本体 `Ok` なら cleanup エラーを返す（複数時は実行順 `errors.Join`）。本体 `Err` なら本体エラーを優先し cleanup エラーを破棄。`Scope.run` では常に破棄。
4. `Scope.on_err` は本体 `Err` または panic 時のみ実行（cleanup の `Err` では非実行）。
5. cleanup の panic 時も残りの cleanup を全実行してから panic を伝播する。
6. 閉鎖済みスコープへの登録は panic。
7. **脱出検査（E0419）**: `Scope` は型位置ではパラメータの葉または関数型パラメータの引数側（反変位置）のみ許可（戻り値・フィールド・コンテナ要素禁止）。`s`（および別名・捕捉クロージャ）の返却、`Task.spawn` / `go {}` 捕捉、Go 関数渡し、可変セル・コンストラクタ格納は禁止。Go 関数は常に脱出扱い。非脱出パラメータは推論され `.gomi` に `//gom:noescape` として出力される（ラムダ束縛 `let` および別名 `let f = g` 経由の継承を含む）。非保持呼び出しでも結果型が関数を含む（脱出位置）場合、当該パラメータの生産物が結果へ載る限り引数ラムダの戻り値にも同一脱出規則を課す（呼び出し連鎖を遡及解析し相互再帰は保守的）。非汚染位置は `//gom:result-notaint <name> <i>` として `.gomi` へ出力（未注釈外部 callee は保守的に汚染扱い）。`gom info` は本体あり宣言を再推論し、`@extern fn` / 関数型 `@extern let` は同一ディレクトリ・同一 canonical シグネチャのときのみ既存 `.gomi` ディレクティブを引き継ぐ。`//gom:noescape` / `//gom:result-notaint` の `<index>` は、宣言または関数型の positional parameter を source order で flatten した 0 始まり index とする。`@method` では receiver を index 0 に数え、最初の通常パラメータは index 1 である。
8. 合流エラー型は `GoError` 固定。

---

## 7. インターフェースファイル `.gomi`

1 パッケージに 1 ファイル（`<pkg>.gomi`）。公開面、透明/抽象選択、`//gom:` メタデータ、適合検査境界、インクリメンタルコンパイルのハッシュ単位を担う。非 `main` パッケージでは必須。

```gom
package shapes

/// 透明型（コンストラクタ公開）
type Shape =
  | Circle (radius: Float)
  | Rect (w: Float) (h: Float)
  | Empty

/// 抽象型
type Canvas

fn area (s: Shape) -> Float
fn new_canvas (~width: Int) (~height: Int) -> Canvas
let unit_circle : Shape
```

1. 記述可能要素は `import`、型定義、`fn` / `let` シグネチャ、`///` のみ（式不可）。`.gomi` の `import` はシグネチャ解決専用の閉じたスコープで、実装・利用側へ漏れない。実装側（`.gom`）の import 循環および `.gomi` 同士の再入循環は経路付き E0606。`.gomi` 辺のみが逆向きに依存する場合（例: `a.gom -> b`, `b.gomi -> a`）は循環扱いしない。
2. 公開 `let` は Go 側でパッケージ変数 `var`（不変契約 §8.7）、型変数を含む多相 `let`（例: `let empty : List a`）は niladic ジェネリック関数 `func Empty[T]() T` として出力される。
3. 関数引数個数とラベルは契約の一部。直和型・レコードは本体記載で透明、名前のみで抽象（抽象型のコンストラクタ・フィールドはGom利用側に非公開。抽象型へのワイルドカード `match` は可）。Go 側可視性も `.gomi` が決定し、記載型および透明直和型バリアント構造体は exported、未記載型および抽象/未記載直和型バリアント構造体は package-private（[decision](decisions/2026-11-30-gomi-type-export-visibility.md)）。ただしこの規則が決めるのは型・バリアント宣言名の物理的な export であり、公開レコードのフィールドや 1 フィールドレコードの defined type conversion を抽象化しない。abstract は Gom consumer 向けの representation hiding であり、Go consumer 向け encapsulation は §8.7 のとおり別途 `internal/` package layout（必要に応じて facade / adapter）が必要である。positiveな`@method` declarationは通常、package-level functionのGom visibilityとreceiver typeのmethod contractの両方を持つ。`//gom:role-method <name> [note]`を付けた`@method` declarationはreceiver typeのmethod contractだけを残し、package-level functionをGom import visibilityへ入れない（[decision](decisions/2026-12-30-gomi-role-method.md)）。これはgenerated Goのphysical surfaceを変えない。`<name>`はstale guardとして必須、`[note]`はcompilerがresolveしない人間向け注記である。cross-package Gom call surfaceはreceiver expressionへのmethod call構文ではなく、positive declarationが公開するordinary package-level functionを`pkg.name receiver args...`と呼ぶ形である（[decision](decisions/2027-01-02-gom-method-cross-package-call-surface.md)）。`.gomi`ではabstract `type T`も`@method` receiverにできる。これはrepresentationを公開せず、implementationがそのreceiverを持つrecordとしてmethod contractを満たすことを要求するinterface contractである。
4. 適合検査（型変数のリネームのみ許容、`@extern fn` も同一対象）は `gom check` / `gom build` / `gom test` で実行し、不適合時は生成物出力・テスト実行を抑止する（[decision](decisions/2026-11-04-gomi-conformance-in-gom-test.md)）。依存再コンパイルはコメント・書式を除く意味的インターフェース変更時のみ発生。
5. **`gom info` 生成・再生成規則**（出力は `gom fmt --check` を通る canonical 書式 — [canonical](decisions/2026-11-30-gom-info-canonical-formatting.md) / [private-default](decisions/2026-11-29-gom-info-new-helper-private-default.md) / [alias-carry](decisions/2026-12-04-gomi-prior-alias-spelling-carry.md) / [param-alias](decisions/2026-12-04-gomi-alias-carry-parameterized-method.md)）:
   - `.gomi` がないパッケージでは、全トップレベル定義のシグネチャを型推論結果から書き出した下書きを生成する。初回生成は従来どおり maximal で、著者が公開しないメンバーを削る。
   - 既存 `.gomi` がある再生成は positive-only が default で、公開集合を広げない。公開宣言にない新規メンバーは公開面へ出さない。`--positive-only` は script 互換のため残るが、bare `gom info` と同じ動作である。
   - 型の抽象性は bare `type T` そのものが contract であり、hidden visibility は `.gomi` へ宣言を書かない absence だけで表す。legacy `//gom:abstract` / `//gom:private` は retired tombstoneとして認識するが解釈せず、main moduleでは interface fileごとに1回 W0013 を出し、positive-only regenerationでは carryせず出力から落とす。unknown directiveのforward-compatible preservationには載せない。外部dependency `.gomi`では他のmetadata warningと同様に黙って無視する（[decision](decisions/2027-01-02-gomi-legacy-directive-retire.md)）。
   - `//gom:role-method` はauthor-written metadataであり、同名のpositive `@method` declarationが残る限りnoteも含めて再生成で保持する。初回draftで自動生成はしない。payload / guard / 付着 / 対象宣言が壊れた登録済みinterface directive（W0009 / W0010 / W0011のうちfile kind不一致を除くもの。retired tombstoneは除く）は解釈せず、canonical directiveとしても再生成せず、warningとともに原文だけをverbatim保存する（[decision](decisions/2027-01-01-gomi-malformed-directive-preserve.md)、[scanner decision](decisions/2027-01-01-malformed-directive-scanner-semantics.md)）。
   - 複数名 `let` は `.gomi` でメンバー単位の `let` へ展開される。
   - 既存明示公開宣言（`type` / `type alias` / `fn` / `let` / `@method fn`）が absence ベースの hidden 同パッケージ型を参照する場合は書き込みなしで E0006。新規公開型は positive-only regeneration では draft されないため、旧 W0007 は retired。
   - 同一パッケージ透明エイリアス（型パラメータ付き・`@method` 属性保持を含む。imported alias 対象外）の綴りは、展開後の意味が不変の限り既存 `.gomi` から継承し、import qualifier は再生成 draft の別名へ書き換える。
   - 既存公開宣言の signature は推論結果へ追随し、型の抽象性と positive `@method` 契約を保つ。公開メンバ消失、method 契約消失またはGo名変更、抽象型の型パラメータ形状変更で契約を保てない場合は E0610 で更新を止める。canonical な `<package>.gomi`（raw path spelling ではなく実ファイル同一性で判定）が interface として compile できない、または package 名が implementation と一致しない場合も、公開面を空扱いせず E0610 で更新を止める。`-o` の出力先が別 package の既存 draft である場合は canonical interface ではないので、その directive を移植せず新規 draft として扱う。
   - finite migration helperだった `--repair-private` / `--drop-private-claims` は撤去済みで、W0005 / W0006 / W0008 / E0611 は retired codeとして説明だけを残す。これらの番号は再利用しない。

---

## 8. Go 相互運用

### 8.1 Go 呼び出し

n 引数 Go 関数はカリー化しない n 要素タプル関数に見える（`f(a, b)` ≡ `f (a, b)`）。`import go` は型を自動取得する。E0203 分類: `missing_module` / `missing_go_sum` / `no_such_package` / `no_go_module` / `export_data_version_mismatch`。`data` に `module_root` / `module_path` / `require_state` / `go_sum_state` / `underlying_error` / `dependent_inference` が付き、module/go.sum 不足では `fix_command`、export data version mismatch ではコンパイラを更新するか依存の export data をコンパイラの Go toolchain で再生成するための `next_action` が付く。import失敗時の downstream inference suppressionは§5のimport解決規則に従う。

1. 0 引数 Go 関数の呼び出しにも `()` を書く。値として束縛したときの型は `-> T` であり、`Unit` 引数を取る Gom 関数型 `Unit -> T` とは別である。
2. 第一級関数値として渡せる（`List.map strconv.Itoa xs`）。
3. メソッド呼び出し `x.M(args)` は Go 型値専用、左結合連鎖（`x.M(1).N(2)` — [decision](decisions/2026-11-05-post-arg-selector-binding.md)）。pointer receiver methodを`Ptr`でないtemporary receiverへ呼ぶと、loweringはreceiverをaddressable temporaryへ置く。結果が`Unit`の直接呼び出しでは、methodがreceiverをmutateする場合にmutationがtemporaryへ捨てられるためW0503で警告する（[decision](decisions/2027-01-01-temp-receiver-pointer-method.md)）。temporary receiverから作ったmethod valueを`let`のwhole-symbol alias chain経由で呼ぶ場合も同じ条件で警告し、同一method valueのreceiver captureに対する警告は1回へdedupする（[decision](decisions/2027-01-01-w0503-indirect-coverage.md)）。直接のvariable、package-level value member、およびそれらをrootとするfield chainは対象外で、`Ptr T` receiverと非`Unit` resultも対象外。parameter、callback、aggregateなどを経たmethod value callは追跡しない。
4. 可変長引数展開 `..xs` は同一可変長パラメータの通常引数と併用不可（E0505）。固定引数との併用可。
5. 暗黙数値変換は無損失組のみ（`int`/`int64` ↔ `Int`、`uint`/`uint64` ↔ `Uint`、`float64` ↔ `Float`、`float32` ↔ `Float32`）。その他は `Go.conv`。型なし Go 定数は期待 Gom 型へ適合。
6. **Go ジェネリクス**: 対応制約は `any`、`comparable`、構造制約（`~[]E`、`~map[K]V`）、型パラメータ不含 union（`~int | ~string`、ラップされた named union interface を含む。termはinstantiated generic named typeでもよい）、およびtype parameterを含むexact unionの限定形（`[]T`、`func() []T`、`*pkg.Signal[[]T]`のようなslice/callback/instantiated named shape）。宣言順推論。全termがtype parameterを含むexact unionでは、constraint対象type argumentの確定後に一意なexact matchから参照先type argumentへforward inferenceする。generic関数と、method自身のtype parameterを持つgeneric methodに適用する。`S ~[]E` は `Go.Slice E` スロットとして読み、`List` 引数はコピー・`E` は要素から推論。制約判定は出力 Go 型基準（`Int` は `int64` のため `~int64` のみ適合）。slice/map union 項は `List` を拒否。非対応制約（メソッド集合・交叉、近似項へtype parameterを含むunion、map/chan/array/struct等へtype parameterを含むunion）を持つ関数/methodは非公開（§8.5）。
7. `any` 引数は任意 Gom 値を暗黙ボックス化する。既に Go 型を綴る値（`GoError`、named Go 型、`Ptr` / チャネル、関数型等）は非ボックスで素通しする（`go vet` printf 解析保全 — [decision](decisions/2026-11-24-goany-arg-passthrough.md)）。
8. Go interface 期待位置（引数・注釈束縛・戻り値・Gom 関数引数）は Go 由来値に `go/types` 代入可能性を適用。コンテナ要素・関数型は不変。Gom 型の Go interface 実装は `@method`（§8.9）を用いる。

### 8.2 `_` プレースホルダ

Go 関数呼び出しの引数 1 箇所のみ `_` を置け、1 引数関数（`cute` 相当）を作る。他引数は関数生成時に 1 回だけ評価される。

### 8.3 型対応と組み込み操作面

| Go 型 | Gom 型 |
| --- | --- |
| `func(a A, b B) R` | `(A, B) -> R` |
| `(T, error)` | `Result T GoError`（`T` がメソッド付き interface の場合 `Result (Option T) GoError`。`any` / named 空 interface は verbatim） |
| `(T, bool)` | `(T, Bool)`（`Option T` 化は標準バインディングまたは `extern` のみ） |
| `(A, B)` | `(A, B)` |
| `(T, U, ..., error)`（3+） | `Result (T, U, ...) GoError`（メソッド付き interface 要素は `Option` ラップ） |
| 3+ 非 `error` 戻り値 | タプル（8 要素まで。9 以上は非公開） |
| `error` 単独 | `Result Unit GoError`（`extern` / 標準バインディングで `GoError` または `Option GoError` 可） |
| `*T` | `Ptr T` |
| `int` / `int64` / `int32` (`rune`) / `float64` / `float32` | `Int` / `Int` / `Int32` / `Float` / `Float32` |
| `uint` / `uint64` | `Uint` / `Uint` |
| `byte` / `uint8` | `Byte` |
| named type | 名前的型 `pkg.Name`（基底型変換は `Go.conv`） |
| instantiated generic named type `pkg.Name[A]` | 名前的型 `pkg.Name A`（opaque。型引数はidentityの一部） |
| `[]T` | `List T`（境界双方向コピー — §8.5） |
| `map[K]V` | 不透明型 `Go.Map K V` |
| `chan T` / `<-chan T` / `chan<- T` | `Chan T` / `RecvChan T` / `SendChan T` |
| interface | 名前的型 `pkg.Iface` |
| `error` / `any` (`interface{}`) | `GoError` / `Go.Any` |

- `Char` は Go 型写像から現れず（`rune` → `Int32`）、リテラル・型なし rune 定数・`Go.conv` で得る。`Byte` は Go の `byte` / `uint8` 境界（`[]byte` の要素を含む）、`Go.conv`、またはstdlib `ascii` moduleのASCII/control byte constantsで得る。`Byte` literal、ordering、arithmeticは持たない（[decision](decisions/2027-01-01-ascii-byte-constants.md)）。
- **instantiated generic named type（[decision](decisions/2026-12-29-go-generic-named-use.md)）**: 型構文と診断表示はexact arityなGom type application（`pkg.Name A`。不足・過剰はE0401）で、省略引数の推論はしない。direct type constructorは全type parameterのconstraintが`any`の場合だけ公開し、constraint付きconstructorはE0501。compiled Go signatureやmethod setに現れるinstantiationはorigin constraintに関係なくimportする。method/field lookupはinstantiation後のmember typeを使い、type argumentをGo boundaryへ再構成できないreceiverのmethod lookupはE0501。generic alias re-exportはpublic alias spellingで生成する。
- **Go type alias spelling（[decision](decisions/2026-12-29-go-alias-emission-spelling.md) / [late resolution](decisions/2026-12-30-go-alias-spelling-late-resolution.md)）**: exported aliasがGo signatureやsource annotation上で直接使われた場合、generated Go・診断表示・`.gomi` draftはgeneric/non-genericを問わずそのpublic alias spellingを保持する。unexported/internal target occurrenceはconsumerが綴れないため、import sessionで最初に見たpublic alias spellingへ寄せる。alias packageの読み込みがtarget occurrenceのtype handle作成より後でも、emission時にはsessionへ登録済みのspellingを使う。exported target occurrenceはtarget spellingを保持する。alias identityはGoどおりtargetへ透過的で、spelling差は型identityや`.gomi`公開API同一性の差分にしない。
- **`Go.Int`（[decision](decisions/2026-12-29-go-int-boundary-type.md)）**: raw Go `int`を表すboundary-only scalarとして型位置に綴れる。出力Go型は`int`。integer literalは`Go.Int`へdefaultせず、算術・ordering演算の対象にもしない。値は`Go.conv x : Go.Int` / `Go.conv x : Int`で明示変換し、`Go.Int`と`Int`の暗黙変換はない。`Go.Int`同士の`==` / `!=`は使える。imported Go signatureのGom viewは従来どおり`int`を`Int`へ読み、lowerがraw `int`との変換を入れる。
- **`os.File.Fd` narrow bridge（[decision](decisions/2027-01-01-fd-narrow-bridge.md)）**: exactly `os.File.Fd`だけは例外的に` -> Int`として公開し、fdをsmall integer handleとしてraw `int`のfd要求APIへ渡せる。戻り値はborrowed descriptor / handleであり、closeせず、`File`のcloseやfinalizer後には使わない。deadlineやWindows handleなどplatform依存の挙動はGoの`os.File.Fd` contractに従う。この例外はpointer arithmeticやunsafeを認めるものではなく、他の`uintptr`、および`uint16` / `uint32`は非公開のままである。
- **`Float32`（[decision](decisions/2026-12-29-float32-first-class.md)）**: IEEE 754 binary32の固定幅数値型として型位置・算術・比較・等価に使える。出力Go型は`float32`。`Float`（`float64`）との暗黙変換はせず、幅をまたぐ変換は`Go.conv`で明示する。期待型が`Float32`の位置では数値リテラルを直接置けるが、generic type argumentの推論では型なしfloat literalは従来どおり`Float`を選ぶ。exact `float32` constraint termへ適合する。
- **非公開対象（参照時診断）**: `uint16`/`uint32`/`uintptr`、`int8`/`int16`、複素数、固定長配列 `[N]T`、`unsafe.Pointer`、constraint付きgeneric named typeのdirect constructor、method setをGo boundaryへ再構成できないinstantiated generic type、§8.1 の Go ジェネリクス規則に適合しない制約付きジェネリック関数/method、メソッド付き無名 interface、§8.8 外の func 型、9 個以上の戻り値。
- **Go struct 読み書き**: exported field を値またはポインタから `v.Field` で読み取る（promoted / 曖昧性規則は Go 準拠、非対応型フィールドは E0501、nil ポインタ経由は Go と同じく panic）。書き込み `ptr.Field = v : Unit` は `Ptr T`（`T` は named struct）のみ可。変数・レコードフィールド・`Ptr` でない struct 値への代入は E0511。評価は受取側の後に値の順で、代入値は読み取りと同じ対応（§8.5 のコピーを含む）で Go の field 型へ変換する。struct 複合リテラルは非提供（`Ptr.new ()` + 代入、または Go factory を使用 — [construction](decisions/2026-11-17-struct-construction.md) / [field-write](decisions/2026-11-19-struct-field-write.md)）。
- **`Ptr`（[decision](decisions/2026-11-05-ptr-ops-surface.md)）**: `Ptr.get : Ptr a -> a`（`*p`。nil で panic）、`Ptr.set : Ptr a -> a -> Unit`（`*p = v`。nil で panic）、`Ptr.is_nil : Ptr a -> Bool`、`Ptr.new : Unit -> Ptr a`（ゼロ値 `new(T)`。out-pointer API 用）、`Ptr.make : a -> Ptr a`（新しいコピー `&v`）、`Ptr.nil : Unit -> Ptr a`、`Ptr.to_option : Ptr a -> Option a`（nil なら `None`、非 nil なら `Some *p`）。`==`/`!=` はポインタ同一性。
- **`Ref`（[decision](decisions/2026-11-19-ref-members.md)）**: `Ref.new : a -> Ref a`、`Ref.get : Ref a -> a`、`Ref.set : Ref a -> a -> Unit`、`Ref.as_ptr : Ref a -> Ptr a`（同一セルを共有する明示変換）。出力は非 nil の `*T`。`==`/`!=` は同一性。`Ref` → `Ptr` 暗黙変換なし、`Ptr` → `Ref` 変換不可。
- **`Go.Map`（[ops](decisions/2026-11-05-go-map-ops.md) / [ownership](decisions/2026-12-03-go-primitive-surface-ownership.md)）**: `Go.Map.make : Unit -> Go.Map k v`、`Go.Map.get : Go.Map k v -> k -> Option v`（missing key は `None`）、`Go.Map.set : Go.Map k v -> k -> v -> Unit`、`Go.Map.delete : Go.Map k v -> k -> Unit`、`Go.Map.length : Go.Map k v -> Int`、`Go.Map.entries : Go.Map k v -> List (k, v)`（順序不定スナップショット）。`k` は `comparable` 必須（違反 E0508）。nil map の `get`/`delete`/`length`は動作し、`set` は Go と同じく panic。
- **`Go.Slice`（[ops](decisions/2026-11-05-go-slice-ops.md) / [for](decisions/2026-11-05-for-over-go-slice.md) / [empty](decisions/2026-12-16-go-slice-empty.md)）**: `Go.Slice.empty : Unit -> Go.Slice a`（非 nil 空スライス）、`length : Go.Slice a -> Int`（nil は 0）、`get : Go.Slice a -> Int -> Option a`（範囲外は `None`）、`slice : Go.Slice a -> Int -> Int -> Go.Slice a`（`s[lo:hi]`。共有・境界違反 panic）、`append : Go.Slice a -> a -> Go.Slice a`（Go `append` を返しバッキング共有可）、`fold : Go.Slice a -> (b -> a -> b) -> b -> b`（左 fold。nil は acc）、`to_list : Go.Slice a -> List a`（コピー）。`for x in s` は添字順・nil は 0 回。
- **named Go コレクション暗黙変換**:
  - raw `Go.Slice T` / `Go.Map K V` と同一 underlying の named Go コレクション型（メソッド付き `sort.Float64Slice` / `net/http.Header` を含む）は値位置で双方向暗黙変換可（`pkg.S(x)` / `[]T(x)` 等を出力）。要素・key・value は不変比較、型コンストラクタ内への伝播および interface 期待型への連鎖は不可（[decision](decisions/2026-12-16-named-collection-implicit-conversion.md)）。
  - `List T` → underlying が `[]T` の named Go スライス `pkg.S` は値位置で単方向連鎖暗黙変換可（`pkg.S(xs.ToSlice())`、コピー所有。in-place 変更 Unit 呼び出しは W0501）。逆方向 `pkg.S` → `List T` は非暗黙（[decision](decisions/2026-12-16-list-named-collection-chain-conversion.md)）。
- **`Array`（[impl](decisions/2026-11-18-cons-buffer-array-extern-impl.md) / [init](decisions/2026-11-21-array-make-init.md)）**: `Array.make : Int -> a -> Array a`（`n` 個の `init`。初期値必須、負の長さ panic）、`Array.length : Array a -> Int`、`Array.get : Array a -> Int -> a`（範囲外 panic）、`Array.set : Array a -> Int -> a -> Unit`（同）、`Array.from_list : List a -> Array a`（コピー）、`Array.to_list : Array a -> List a`（ゼロコピー凍結。以後の配列書き込みは契約違反）。
- **`View`（[decision](decisions/2026-11-18-list-view.md)）**: `List.view : List a -> View a`、`List.slice : List a -> Int -> Int -> View a`、`View.length : View a -> Int`、`View.get : View a -> Int -> Option a`、`View.slice : View a -> Int -> Int -> View a`、`View.fold : View a -> (b -> a -> b) -> b -> b`、`View.to_list : View a -> List a`。`List`/`View` のスライス境界違反は Go と同じく panic。ビュー作成・部分ビュー・長さ・添字読み取り・`to_list` はバッキング共有の O(1)、`fold` は要素走査の O(n)。`for x in v` 可。生成元は `List` のみで、`List`/`Go.Slice`/`Array` との暗黙変換なし。
- **`Go.Any`（[spellable](decisions/2026-11-06-go-any-spellable.md) / [materialize](decisions/2026-11-06-go-any-conformance-materialize.md) / [extraction](decisions/2026-11-24-go-any-extraction.md)）**: `Go.` 修飾のみ（裸の `any` は型変数）。`type Token any` は別型、`type alias T = Go.Any` は展開。値スロットはボックス化（`any(int64(42))`）。型引数・関数型では不変（`Option Int` ≠ `Option Go.Any`、`Go.Any -> Int` ≠ `String -> Int`。呼び出し実引数 conform のみ `String` を受理）。スカラー `Go.Any` は多相実引数を具体化しない（`let x : Go.Any = None` は E0407）。逆方向抽出は `Go.try_as x : Option T` のみ（`x : Go.Any`、具象 `T` ≠ `Go.Any`、違反 E0514。`Go.conv` は E0507）。

### 8.4 `extern`（上書き専用）・標準バインディング・`Go.conv`

```gom
extern go "flag" {
  fn Lookup(name: String) -> Option (Ptr Flag)
}

extern go "io" {
  fn Copy (~dst: Writer) (~src: Reader) -> Result Int64 GoError
}
```

- **スコープ**: `extern go` は対象 Go パッケージの **exported 関数**シグネチャを上書きする（型・変数・定数・メソッド不可）。適用範囲はパッケージ単位（`import go` 別名はファイルローカル）。ただし `_test.gom` 内の override は `_test.gom` 内の参照のみに効き、production（および通常 `.gom` 内の `test` / `@test`）は raw Go メンバーを見る（E0802 非発生）。同一関数への重複宣言は同綴りでも E0202（[decision](decisions/2026-12-16-test-extern-override-visibility.md)）。
- **照合規則（不一致 E0509、型変数・ジェネリック Go 関数不可）**:
  - パラメータ数一致。型は同一型または対応表組（`Int`/`Int64` ↔ `int`/`int64`、`Uint`/`Uint64` ↔ `uint`/`uint64`、`List` ↔ `Go.Slice`、および `List` 非連鎖の invariant named/unnamed Go コレクション等価）。
  - 無引数 Go 関数は `fn F () -> T`（または `(u: Unit)`）。
  - 許容戻り値:
    - `()` → `Unit`
    - `T` → `T`、`*T` → `Option (Ptr T)`、interface → `Option T`
    - `error` → `Result Unit GoError`（既定）、`Option GoError`、`GoError`（非 nil 境界検査 panic）
    - `(T, error)` → `Result T GoError`。`T` が nil 許容（`*T` / 任意 interface）なら `Result (Option T) GoError` も可。`T` がメソッド付き interface で verbatim `Result T GoError` 宣言時は `(nil, nil)` 境界検査 panic
    - `(T, bool)` → `Option T` または `(T, Bool)`
    - その他 `(A, B)` → `(A, B)`
    - 3–8 要素の末尾 `error`: `Result (T, U, ...) GoError`（nil 許容要素の `Option` 化可、メソッド付き interface の verbatim は不可）。3–8 要素の非 `error` は verbatim タプルのみ。9 個以上は不可。
  - 出力は `option.FromGo` / `result.FromGo` / 非 nil panic ガード、および named コレクションへの共有バッキング変換 `pkg.S(x)` / `pkg.M(x)`。
- **標準バインディング**（[decision](decisions/2026-11-05-error-result-bindings.md)）: `errors.New` / `fmt.Errorf` → `-> GoError`、`errors.Join` / `errors.Unwrap` → `-> Option GoError`。明示 `extern` が優先。
- **`errors.As` リント（W0502）**（[target](decisions/2026-11-05-errors-as-target-lint.md) / [nested](decisions/2026-11-19-errors-as-nested-ptr-lint.md)）: 非 `Ptr`、`Ptr.nil` / `Go.nil`、具象非 interface 形状（組み込み・関数・タプル・レコード）の `Ptr E`、および `E` が無名型または interface 表現（直和型・`Option`・`GoError`・`Go.Any`）の `Ptr (Ptr E)` に警告。
- **`Go.conv`**: Go 変換規則に従う明示変換。1 フィールド defined-type レコードは連鎖的に剥がして named オペランド規則で検査（同一 underlying、または両側数値 underlying のみ。`List` ↔ `Go.Slice`・チャネル方向変更・defined type からの interface 適合は E0507）。リテラル範囲検査も剥がし後型（E0417）。複数フィールド・直和・裸型パラメータ 1 フィールドレコードは剥がれない（E0507）。`List T` ↔ `Go.Slice T`（および underlying `[]repr(T)` の named Go スライス）はコピー変換（同一要素型必須。Gom 宣言型要素および `Int64`/`Int`・`Int32`/`Char`・`List Int`/`sort.IntSlice` 等の表現不一致は E0507 — [copies](decisions/2026-11-04-goconv-list-slice-copies.md) / [mismatch](decisions/2026-11-05-goconv-slice-list-element-mismatch.md)）。

### 8.5 境界データ規則・W0501・Go ジェネリクス詳細

- `List T` ↔ `[]T` は view 切替位置（Go 引数/結果、Go フィールド/変数読取、互換型スロット、`Go.conv`、`Chan.send` 等）で**1 段目のみ双方向コピー**する（要素の可変性は要素型契約に従う。`[][]T` → `List (Go.Slice T)`）。`List` → `Go.Slice` パラメータもコピー（no-copy は `Go.Slice` → `Go.Slice` のみ）。
- **W0501（[decision](decisions/2026-11-05-go-mutation-warning.md) / [contract](decisions/2026-12-29-w0501-slice-nonmutating-contract.md)）**: 結果 `Unit` の Go 呼び出しで、コピーされる引数（`List`、`..xs`、`Go.Slice` 宣言への `List`、`List` スロットへの `Go.Slice`、インライン `Go.conv xs : Go.Slice T`）が `[]T` へ渡るとき、コピー発生を警告する。素の `Go.Slice` 透過は非警告。Go calleeのdoc commentに`//gom:slice-nonmutating <param>...`があり、copied sliceがそのparameter位置へ渡る場合は、そのparameterをin-place mutationしないcallee契約として警告しない。parameterはGo source上の名前で指定し、receiverは数えない。directiveは`go list`がそのcompileで選択した非test Go file（`GoFiles` + `CgoFiles`）にあるconcrete function/method implementationからだけ読み、custom build tagsやGOFLAGSも実際のfile選択へ従う。inactive file内のdirectiveは読まない。`.gomi`やGo interface method宣言のdirectiveはsuppressionへ使わない。interface経由呼び出しではdynamic dispatch先がcontractを持つか分からないため、interface宣言にdirectiveがあっても警告は残る（[decision](decisions/2026-12-30-w0501-contract-propagation-boundary.md)）。unknown / malformed / 無名parameterのdirectiveは無視され、警告は残る。directiveはW0501 precisionだけに効き、boundary copyや生成コードは変えない。
- **Go ジェネリクス検査**: generic関数/methodの制約違反 E0508、非対応制約参照 E0506。constraint内のinstantiated generic named typeはtype argument込みのexact identityで比較する。`~[]E` / `~map[K]V` の Gom 宣言型要素は Gom 型等価で判定。union の近似項 `~X` は 1 フィールド defined type を emitted underlying（`Array T` は `[]T`）で受理、exact 項は拒否（ファイルでシャドーイングされた組み込み名の剥がし結果も拒否）。exact `int` termにはboundary-onlyの`Go.Int`が適合し、exact `int64` termには`Int` / `Int64`が、exact `float32` termには`Float32`が適合する。`comparable` は interface 表現 Gom 宣言型（直和・`Option`）のペイロードまで展開判定（再帰参照は comparable、`Task` は常に comparable、import 型は定義元パッケージの組み込み型を使用）。`GoError` / `Go.Any` / named Go interface は Go 準拠で受理。
- **type parameterを含むunion constraint（[decision](decisions/2026-12-29-go-typeparam-union-constraint.md)、[forward inference decision](decisions/2026-12-30-go-union-forward-inference.md)）**: `V ListValue[T]`のようにconstraint内unionへ同じsignatureのtype parameterが混ざる形は、exact termかつslice/pointer/non-variadic func/instantiated named typeまたはgeneric aliasの組み合わせだけを公開する。全termがtype parameterを含むexact unionでは、constraint対象type argumentが未解決metaを含まない形まで確定した後、termのGom型空間spellingとの一意なstructural matchから参照先type argumentをforward inferenceする。concrete term混在、approximate term、ambiguous match、unmapped term、actual typeが開いている場合は推論しない。この推論はcall引数のcheck順にだけ行い、後ろの引数から前の`Go.funcN` conversionへ戻るbacktrackingはしない。deferred member applicationの直接の`Go.funcN` inline lambda conversionはreplay時にsettled signatureから検査する（[deferred seed decision](decisions/2027-01-01-deferred-gofunc-seed.md)）。type argument確定後にconstraint内type parameterへ呼び出し側のargumentを代入してmembershipを検査する。type argument位置の`List`はnamed `list.List`なので匿名`[]T` termへ適合しない。近似項（`~[]T`）、map/chan/array/struct/interface内のtype parameter、variadic/generic func、自己参照、交叉はE0506で非公開のままとし、type set評価全般は実装しない。go/typesで再構成できる引数は出力Go型identityで判定し、Gom宣言型を含む引数は同一Gom型の場合だけ適合するとみなす（表現が等しいだけの別spellingは適合しない）。

### 8.6 nil と不正値

- Go 由来の不正 ADT 値（`nil` 等）は `match` 時点で型名付き panic。名前付きペイロード選択 `s.f` のバリアント不一致も同様に panic（§3.2）。
- `Ptr` 以外の nil 許容型（`Go.Slice`、`Go.Map`、`Chan`、`Go.Any`、`GoError`、Go 関数型、interface/slice/map/chan/func/ptr underlying の named Go 型）の nil は `Go.nil : Unit -> a`（期待型不明 E0407、非 nil 許容型 E0513 — [decision](decisions/2026-11-23-nil-spelling.md)）。
- 非 nil 空コレクションは `Go.Slice.empty ()`（JSON `[]`）・`Go.Map.make ()`（JSON `{}`）。期待型（named コレクション underlying を含む）から要素型を推論（不明 E0407）。暗黙変換および `List` → named スライス連鎖規則は §8.3 参照。

### 8.7 Go から Gom を呼ぶ（生成 ABI と契約）

- 直和型は sealed interface として公開（例外: `Result a e` は非公開タグ付き struct + `Ok`/`Err`/`Tag()`/`Unwrap()`）。
- `//line` file operand は出力 `.go` ディレクトリからソースへの slash 区切り相対パス（不可時のみ絶対パス — [decision](decisions/2026-12-16-output-relative-line-path.md)）。
- Go → Gom 面ではコピーなし（`List` は `list.List[A]` 共有）。公開 `let` は `var`（多相は niladic generic 関数）。
- レコードは exported フィールド付き struct。ただし 1 フィールドレコードは defined type `type UserId int64` とする（唯一のフィールドが裸の型パラメータの場合のみ struct フォールバック — [decision](decisions/2026-11-21-record-single-field-defined-type.md)）。
- **abstract type と Go consumer**: `.gomi` の bare `type T` は Gom import / type oracle 上の representation hiding であり、generated Go ABI の物理的隠蔽ではない。abstract sum のバリアント構造体は package-private だが、abstract record は exported フィールドを持ち、1 フィールド record は conversion 可能な defined type、公開 `let` は書き込み可能な `var` のままである。Go consumer から representation を強く隠す必要がある場合は、generated package を `internal/` 側へ置き、必要に応じて facade / adapter package を公開面にする。`.gomi` だけではその保証をしない。
- **不変契約（[decision](decisions/2026-11-05-boundary-mutation-contract.md)）**: Go 側は受け取った `List` 要素および公開 `let` 変数を変更してはならない（`Ref`/`Array`/`Ptr`/`Go.Slice`/`Go.Map`/チャネル/関数は共有）。違反は未診断の契約違反。

### 8.8 Go func 型と相互変換（`Go.FuncN` / `Go.funcN` / `Go.fnN`）

- `Go.FuncN`（`N = 0..3`、結果 `0..8`、非可変長。超過は E0501 — [func](decisions/2026-11-17-func-interop.md) / [nary](decisions/2026-11-18-nary-go-results.md)）は生の Go ビュー型引数を取る（例: `Go.Func1 A' T' GoError`）。Gom 内で直接適用不可。
- **`Go.funcN f`**（Gom → `Go.FuncN`、暗黙変換なし → E0401）: 厳密 arity `N`（カリー化 flat 化）、ラベル不可・非関数・arity 違い・非対応形状は E0510。`Go.func0` は `Unit -> R` → `func() R`。境界写像: `Result Unit GoError` → `error`、`Result T GoError` → `(T', error)`、`Result (T, U, ...) GoError` → `(T', U', ..., error)`、`Result (Option T) GoError` → `(T', error)`（raw `T` が nil 許容時のみ `option.NilOr`、他 E0510）。トップレベルタプル結果は多値展開（`GoError` / `Option GoError` 終端タプルは曖昧のため E0510）。ネストタプル・ペイロード外 `Option`/`Result`・カリー化関数引数/結果は E0510。ユーザ宣言型はそのまま可。
  - 期待 `Go.FuncN` との raw view 互換比較（不一致 E0401）はコールバック自身のパラメータ/結果に限り `int`/`int64`・`uint`/`uint64`・`List`↔`Go.Slice` を許容し、型コンストラクタ内は不変比較。generic Go callee の型メタを供給 raw view から bind する。ただしコールバックのメソッド付き interface に写る `Option` ペイロードが generic Go callee の型引数経由で直接結果 `T`・タプル要素・`Result` 直接ペイロードへ露出する場合は、既束縛であっても E0510 で拒否する。インラインラムダは`Go.funcN`の変換対象として期待型からパラメータ型を推論する。deferred member applicationでは、直接引数またはGo引数タプル要素にあるこのconversionをreplayまで遅らせ、settled signatureの期待型で検査する（[decision](decisions/2027-01-01-deferred-gofunc-seed.md)）。このseedは境界専用で、通常のexpected function typeではbody内のuseが注釈なしparameterを先にbindする規則を変えない。
- **`Go.fnN f`**（`Go.FuncN` → カリー化 Gom 関数 — [decision](decisions/2026-11-18-fn-interop.md)）: 逆写像（`Result` ペイロード内のメソッド付き interface は常に `Option` ラップ。単独 `error` は常に honest `Result`）。コンテナ内部不一致（`[]int`/`map[string]int`/`chan int`/`*int`）や arity/型/ラベル違反は E0510。
- **named func 型（[named](decisions/2026-11-21-named-func-types.md) / [implicit](decisions/2026-12-16-defined-func-implicit-conversion.md)）**: メソッドなし `type F func(...)` はトップレベルシグネチャ・メンバー宣言・struct フィールドでは `Go.FuncN`、コンテナ要素・ネスト func 内では名前的型 `pkg.F`。underlying 一致の raw `Go.FuncN` と `pkg.F` は、variadic パラメータ要素・通常引数・型注釈付き束縛・トップレベル `let`・レコードフィールド・戻り値・パイプ・extern result view の値位置で双方向暗黙変換可。型コンストラクタ内への伝播および interface 期待型への連鎖は不可。`Go.FuncN` は `any` / `interface{}` 引数および `Go.conv f : Go.Any` で受理。メソッド付き named func 型（`http.HandlerFunc` 等）は名前的型 `pkg.F` のまま（`Go.fnN` 不可、`Go.conv f : pkg.F` のみ可、暗黙変換なし）。形状変更 func 変換は `Go.conv` で E0507。
- **discovery**: `gom info Go` は compiler-owned namespace index、`gom info Go.FuncN` / `gom info Go.funcN` / `gom info Go.fnN` は最小のsynthetic detailをread-onlyで表示する。いずれもvalidな`.gomi` seedではなく、本文は`row <kind> <name> - <summary>`のcompiler inventory annotationである（[decision](decisions/2026-12-30-go-intrinsic-info-inspection.md)）。

### 8.9 Go interface 実装 `@method`

`@method` または `@method(GoName)`（Go identifier。Go keywordは不可。違反 E0101）を先頭レシーバ関数 `fn (r: T) name (p1: A) -> R` に付与する（[decision](decisions/2026-11-21-go-iface-impl.md)）。Gom から通常の関数として呼べる実装（レシーバを含むシグネチャ）と、レシーバを除去した転送 Go メソッド（`ExportName` または verbatim `GoName`）の両方を生成する。cross-package consumerはreceiver expressionへのmethod call構文を持たず、`.gomi`のpositive declarationが公開するordinary functionを`pkg.name receiver args...`と呼ぶ（[decision](decisions/2027-01-02-gom-method-cross-package-call-surface.md)）。lowercase の verbatim `GoName` も指定でき、implementation-only の unexported Go method として emit する（[decision](decisions/2026-12-30-lowercase-go-method-emit.md)）。Go メソッド側だけ `Unit` ダミー引数を除去し、`Unit` 単独戻りを結果なしとする。引数・戻り値は §8.3/§8.5 の境界変換に従い、`Result` 戻りは `Go.funcN`（§8.8）と同じ規則で unwrap する。`.gomi` のメソッド名との不一致は E0609。

- **幅厳密なシグネチャ比較（[decision](decisions/2026-11-25-method-iface-width-exact.md)）**: ルート位置は `Int`→`int` / `Int64`→`int64` / `Uint`→`uint` / `Uint64`→`uint64`、コンテナ要素位置は `Int`/`Int64`→`int64`・`Uint`/`Uint64`→`uint64`（ネストした raw `int`/`uint` は表現不可）。期待 interface 位置（`let` / `Go.conv` / Go 呼び出し）で適合すればそのまま渡せる。`Int` / `Uint` parameterは`int64` / `uint64`の内部表現へwidenするためlosslessだが、resultはraw `int` / `uint` signatureへ合わせるGo conversion `int(v)` / `uint(v)`を通る。32-bit targetではこのresult conversionが64-bit値をnarrowingしうる。fixed widthが必要なら`Int64` / `Uint64`を使い、Go側interfaceも`int64` / `uint64`で宣言する（[decision](decisions/2027-01-01-method-int-width-result.md)）。
- **lowercase verbatim method（[decision](decisions/2026-12-30-lowercase-go-method-emit.md)）**: `@method(serve)`のようなlowercase `GoName`はverbatimにunexported methodをemitする。これはgenerated Go physical surfaceだけを変え、Gom source上の呼び方やcross-package method call surfaceを変えない。interface conformance oracleはcross-package boundary専用なので、required methodがunexportedなら同名のGom methodがあっても適合しない。same-packageのhandwritten Go interfaceへの適合はGom oracleの対象外で、generated Goを含むpackageをtypecheckするGo compilerが確認する。`.gomi`はlowercase verbatim argumentをroundtripできるが、unexported method行はcross-package interface contractを意味しない。
- **制約（違反 E0420）**: implementationでは自パッケージの非ジェネリック record 型（`Ptr T` 可）、`@extern` 併用不可、interface-underlyingまたはpointer-underlyingの1 フィールド record 不可、foreign abstract typeをunderlyingに持つ1フィールド record 不可、`Result` エラー型は `GoError` 固定。interface/pointer-underlying 1 フィールド recordの制約はrepresentation契約として維持し、canonical workaroundはmulti-field record wrapperである。pointer判定はbuiltin `Ptr` / `Ref`、1フィールドrecord chain、transparent alias、およびgo/types oracleがpointer underlyingと証明したnamed Go typeを対象とし、instantiated generic named typeはgeneric originで判定し、unknownなnamed shapeやfile-local `Ptr` / `Ref` shadowを推測でrejectしない（[decision](decisions/2027-01-02-gom-method-pointer-underlying.md)）。foreign abstract underlyingではimplementation compileでもhidden representationがinterfaceかどうかを証明できないため、同じworkaroundを示してE0420へ寄せる（[decision](decisions/2027-01-02-onefield-method-receiver-representation.md)）。`.gomi` declarationでは、自パッケージのabstract `type T`もreceiverにできる。この場合もimplementation側は非ジェネリックrecordとして同じ制約を満たす必要がある。`Result Unit GoError` は `error`、`Result T GoError` は `(T', error)`、タプルペイロードは多値へ、`Option` ペイロードは nil 許容形状へ写す。`Option T` の `T` が nil 許容でない場合は `Go.funcN` と同じく generated Go を構成できないため E0420（[decision](decisions/2026-12-31-invalid-go-member-diagnostics.md)）。`Unit` 戻りは結果なしメソッドになるため `struct{}` 戻り値 interface には非適合。`.gomi` は `@method` 行を保持する。positiveな`@method` declarationはpackage-level function visibilityとmethod contractの両方を持つ。`.gomi`上の`@method` declarationに`//gom:role-method <name> [note]`を付けると、receiver typeのmethod contractだけをimporterへ残し、package-level functionはGom consumerへ公開しない。`<name>`は対象Gom関数名のstale guard、`[note]`は`as fmt.Stringer or a similar role`のような意図表示で、compilerはresolveもenforceもしない。guardなし、非`@method`への付着、guard不一致はメインモジュールでは W0011 で報告する（[decision](decisions/2026-12-31-directive-metadata-warnings.md)）。directiveはgenerated Goのfunction/method emitを変えない。

### 8.10 `@extern let` と `//gom:embed`

- `@extern let name : T`: 型注釈必須・単純名のみ・`= e` 不可（E0512 / E0101）。手書き Go の `var name <T>` に対する witness のみ生成。
- `//gom:embed <pattern>...`: `@extern let` 直上のコメント run 内に記述（複数行可）。`import _ "embed"` を自動付加し `//go:embed` を出力する。許容型は `String`、`Go.Slice Byte`、named Go 型（`embed.FS` 等）。空パターン・型違反・非 `@extern let` 付着は E0512。ファイル実在検査は `go build` が行う。
- blank import `import go _ "path"` は Go import のみ許可。

---

## 9. 失敗し得る処理のパイプ `|?>`

優先順位・結合は `|>` と同一（§1.4）。

```gom
fn load_config (path: String) -> Result Config GoError =
  Ok path
  |?> os.ReadFile
  |?> parse_toml
  |?> validate
  |?> fn c -> Ok { c with source = path }
```

1. 型: `r : Result a e`、`f : a -> Result b e` → `Result b e`（`Ok v` なら `f v`、`Err e` は短絡伝播）。
2. 開始値が `Result` でなければ `Ok` で自動ラップする。`|>` で先行させた最初の Go 呼び出しの失敗は `StepError` に包まずそのまま流れる。
3. 右辺は `Result` を返す関数必須（非 `Result` 関数は前段 `|>` または後段 `|> Result.map` を使用 — [decision](decisions/2026-11-04-result-pipe-step-must-return-result.md)）。
4. **自動ラップ（`e == GoError` のみ）**: 失敗ステップで `*rt.StepError{Step, Err}` へ 1 回だけラップする（`Error()` は `<step>: <msg>`、`Unwrap()` により `errors.Is`/`errors.As` を保全 — [decision](decisions/2026-11-05-result-pipe-wrap-frame.md)）。後続ステップは素通し。ステップ名は右辺先頭のソース記述名（由来非追跡。無名ラムダ等は `file:line`）。文言設定構文は持たない（[decision](decisions/2026-11-23-pipe-try-wording.md)）。

---

## 10. 並行処理

- **`go { e }`**: `e : Unit` を新ゴルーチンで起動（式型 `Unit`）。
- **チャネル**: `Chan a` / `RecvChan a` / `SendChan a`。方向制限は `Chan.recvOnly` / `Chan.sendOnly` で明示（Go 関数渡し時のみ暗黙変換可）。操作: `Chan.make n`（`n = 0` はバッファなし）、`Chan.send ch v : Unit`、`Chan.recv ch : Option a`（閉鎖時 `None`）、`Chan.close ch`、`for x in ch { ... }`。
- **`select`**: 全腕同型の式。腕は受信 `x <- ch -> e`（左辺は変数または `_` のみ、`x : Option a`）、送信 `send ch v -> e`、`default -> e`（高々 1 つ、違反 E0703）。複数準備完了時は一様ランダム選択（[decision](decisions/2026-11-04-select-arm-choice.md)）。進入時に全腕のチャネル式・送信値をソース順で 1 回ずつ評価（同一チャネル複数腕可）。`time.After` / `ctx.Done()` 直接使用可。
- **`Task`**: `Task.spawn : (Unit -> a) -> Task a`、`Task.await : Task a -> a`（panic は `await` 側へ再送出）。
- **panic reporting policy**:
  - `Panic.install : ((Go.Any, String, String, String, String, String) -> Unit) -> Unit` はプロセス全体で 1 つの同期 observer を初期化時に登録する（`recover` ではなくクラッシュ前通知 hook）。install はいかなる `go` / `Task.spawn` の開始より前に完了しなければならず、開始済み goroutine へ遡及しない。適用対象は `go { ... }` および `Task.spawn` のルートのみ（Go ライブラリ内部ゴルーチン・fatal runtime error 対象外）。未登録時 default は no-op（`go { ... }` では recover しない）。`go { ... }` ルートの未捕捉 panic は observer 報告の有無にかかわらず再送出され、プログラム全体を停止する。
  - 引数タプル: `(payload, message, payload_type, stack, goroutine, spawn)`。`message` は深さ・要素数制限付きで改行・制御文字をエスケープした 1 行文字列、`stack` は `debug.Stack()`、`spawn` は best-effort のソース位置（不明時空文字列）。v1 の `goroutine` も `spawn` と同じソース位置を返す。
  - policy は panic・block 禁止かつ並行呼び出し安全であること（ランタイム非直列化）。policy 内 panic は stderr フォールバックに隔離され元 panic を保持、`runtime.Goexit` でも元 panic は失わない。`Task.spawn` の panic は task ゴルーチンで 1 回のみ報告（`await` 側で二重報告しない）。`Scope` 等の cleanup は observer より先に走る。
- **可変値送信・捕捉リント**: 可変型（`Ref`、`Array`、`Ptr`、`Go.Slice`、`Go.Map`、および `.gomi` で `//gom:mutable` 宣言された型）を要素とするチャネル生成、および `go { ... }` によるそれらの捕捉に警告する。ただし並行安全を契約する閉じた許可リスト型（`sync.WaitGroup` / `sync.Mutex` / `sync.RWMutex` / `sync.Map` / `sync.Once` / `sync.Pool` / `sync.Cond` / `sync/atomic` 各型 / `errgroup.Group`）への `Ptr` は除外。`gom info` 再生成は `//gom:mutable` を同名型宣言へ引き継ぐ。

---

## 11. テスト

- `test "name" { ... }`（型 `Unit` または `Result Unit e`）は非公開定義も呼び出し可。`.gomi` 非掲載。`gom build` でも型・パターン検査を行う（コード出力は `gom test` 時のみ）。
- `@test` 付与定義は test-only スコープ（パッケージと名前空間共有、通常コードから参照不可）。通常 `<base>.gom` のテスト部は `<base>__internal_test.go`、`<base>_test.gom` 全体は `<base>_test.go` へ出力される。
- **アサーション（`assert cond`、`assert_eq actual expected`）**: `assert_eq` は `==` 対応型専用（失敗時は複合/named-scalar/runtime-fallback 表示および go-cmp `diff (-expected +actual)`）。利用可能範囲は `test` 本体、`@test fn`、`_test.gom` 内関数、関数宣言となる `@test let f = fn ...` に限る（通常コードは E0803 — [ordinary](decisions/2026-12-16-ordinary-assertions-test-only.md)）。test context は実装専用の隠し引数として helper 呼び出し（飽和・ネスト・部分適用・関数値・ループ）へ伝播し、失敗時の主位置は helper 内 assert、`called from:` が呼び出し元を辿る。関数宣言にならないトップレベル `@test let` 初期化式が context 要求 helper を捕捉すると E0804（[helper](decisions/2026-12-16-test-helper-assertions.md)）。
- **スナップショット（`snapshot value key`）**: 値を `assert_eq` と同じ複合表示へ直列化し、テスト名ごとの名前空間で一意な `key` に対応する `__snapshot__/<key>.snap` と比較する。`gom test --update` / `-u` のみ期待値を書き込み、通常実行では missing / mismatch をテスト失敗とする。`test` ブロック内でのみ使え、`assert` が使える test-only helper 内を含む外部では E0803。

---

## 12. コンパイラのメッセージ形式と CLI

既定出力は stdout の JSON Lines（`--format text` で人間向け表示）。未指定時の既定は `GOM_REPORT_FORMAT=json|text`（大文字小文字区別、不正値は stderr 警告のうえ JSON へフォールバック。明示 `-format` 優先）。

```json
{"kind":"diagnostic","code":"E0301","severity":"error","message":"non-exhaustive match on `Expr`","span":{"file":"eval.gom","start":{"line":2,"col":3,"offset":41},"end":{"line":9,"col":4,"offset":228}},"data":{"scrutinee_type":"Expr","missing_patterns":["Neg (Num _)"]},"details":[{"label":"patterns not covered","lines":["Neg (Num _)"]}],"notes":["arms with guards do not count toward exhaustiveness"],"fixes":[{"title":"add the missing arms","applicability":"placeholder","edits":[]}]}
{"kind":"summary","ok":false,"errors":1,"warnings":0,"files":["eval.gom"],"outputs":[]}
```

### 12.1 診断ストリーム規則

1. 1 行 1 JSON オブジェクト、末尾行は必ず `summary`。終了コード: 成功 0、診断エラー 1、使用エラーまたは内部エラー 2。
2. `code` は不変・非再利用。
3. `message` は英語 1 行。機械可読情報は `data`、補足ブロックは `details`（`{label, lines}`）、副位置は `labels`（`{span, message}`）。text レンダラは `data` 鍵をコード別解釈せず、snippet および人間向け free text の端末制御文字を 1 文字幅の visible replacement に置き換える（C0 は control picture、DEL は `␡`、C1 は `�`。tab は例外として 4 空白、newline は `␊`）。
   - **E0401**: 直接供給された期待型（`let`/return 注釈、展開前宣言型式が型パラメータを含まないレコードフィールド、ブロック末尾経由 `if`/`match` 腕、静的解決 Gom `fn`/コンストラクタの flattened index 仮引数）との最終適合 mismatch に `expected type declared here` label を付与（deferred member replay、型パラメータ含み仮引数/フィールド、Go callee、関数値、`@method`、内部失敗、数値リテラル制約失敗は除外）。named/raw コレクション暗黙変換の内側 mismatch は `data.expected`/`actual` に内側ペアを残し、外側ペアを `data.expected_collection`/`actual_collection` および `collection conversion context` note に記録。
   - **括弧不足 note（fix・新コードなし）**: (a) 0 引数関数型 selector 直後の余分な位置引数 `()`（record spread をまたぐソース順）で callee 残余結果型がその関数型を真に含む over-application mismatch。(b) `app -num`（`-` 直前 1 byte 空白・直後空白なし）で左辺が関数型となり数値制約に失敗するケース（テスト内 E0801 含む）。
   - **stdlib label migration recovery note（fix・新コードなし）**: wave118 stdlib label migration対象関数のsimple positional application（finite rewriteが1件以上生じる形）そのものまたはtop-level argument位置で最初に立つE0401へ、`gom fix -migration=stdlib-labels FILE|DIR...`を示すnoteと`data.migration="stdlib-labels"` / `data.function=<resolved symbol>`を付ける。検出はfinite migration tableとresolved callee identityを正とし、already-labeled call、spread、hole、over-application、local shadowing、有限rewriteが修復できないpipeline `List.append`には付けない。
   - **E0201 候補提示**: `namespace: "member"` / `"value"` は OSA 距離 1・最大 3 件（距離昇順→名前昇順、`{name, edit_distance}`）を `data.candidates` と `did you mean ...?` note へ出力（member は kind フィルタ + owner ctor テーブル合併で module 優先。value は可視スコープのみでシャドーイング dedup・unavailable TestOnly/test-only builtin/Hidden/3 文字未満/非可視 owner ctor を除外）。`namespace: "module"` は importable stdlib 短名に対し exact（import 忘れ、exact のみ返却）または OSA-1 typo（最大 3 件）を `data.candidates`（`{name, path, edit_distance, match}`）へ出力し、既束縛非モジュール名・別パッケージ束縛名を除外、未 import なら canonical 挿入 `safe` fix を付与（境界ブロックコメント接触・既存非 canonical import 列時は fix なし）。
   - **E0407（曖昧レコードリテラル）**: 最大 5 件の `candidate record <name> declared here` label、全件整列済み `data.candidates`（`{name, qual}`）、超過件数は note で通知。
4. 位置の正本は 0 始まり UTF-8 バイトオフセット（1 始まり行・Unicode コードポイント列は描画時算出）。`span.file` はコンパイラのソース識別子。
5. `fixes[].applicability`: `safe` | `placeholder` | `unsafe`。`gom fix` は `safe` のみ自動適用。`-migration=stdlib-labels`指定時は、wave118 stdlib label migrationに限りtyped AST上のsimple positional applicationから合成したW0012のsafe fixも適用する（[decision](decisions/2027-01-01-stdlib-migration-codemod.md)、[guide](ja/stdlib-label-migration.md)）。
6. Go ツールチェーンエラーは `"source": "go"` で `.gom` 位置へ逆写像（解析不能行は `details` `<tool> output` に raw 保持、字下げ継続行は直前診断へ畳み込み）。`non-constant format string in call to fmt.{Fprintf,Printf,Sprintf}` の E0001 には対応 `Fprint`/`Print`/`Sprint` または定数書式の note を付与（[decision](decisions/2026-12-16-nonconstant-format-note-expansion.md)）。
7. スキーマは `gom schema` で取得（破壊的変更時にバージョン更新）。
8. `summary.ok` はエラー診断 0 かつ失敗テスト 0 のとき `true`。`gom test` は `tests: {run, failed, skipped}`、`gom explain --search` は `concept_search: {queries, results}`（0 件も成功・exit 0 — [decision](decisions/2026-12-16-explain-concept-search-zero-hit.md)）を付与。
9. `//gom:allow <code>...`: relaxable エラー（E0301 / E0302）を warning へ降格、warning を抑止。誤用・未登録・非 relaxable は W0003。
10. `--strict` / `--strict=CODE,...`（`check` / `build` / `test`）: 該当 warning 残存時に exit 1（severity 不変）。
11. `--format text` はエラー診断群の後にコード別の `gom explain <CODE>` 案内を付加。

### 12.2 エラー回復マトリクス

parse エラーは後続フェーズを停止。resolve / type エラー時も best-effort AST に対してパターン検査まで進行し、未解決要素依存の二次診断を抑止（unknown ctor は網羅性除外、owner 不一致 / シャドーイング `Unit` 上の unit リテラルは usefulness 判定スキップ）。resolve/check/pattern のいずれかにエラーがあれば lower/codegen へ進まない。同一フェーズ横断重複（code・severity・message・span 完全一致）は 1 件へ dedup（[decision](decisions/2026-12-04-error-recovery-suppression-matrix.md)）。

### 12.3 コマンド一覧と主要振る舞い

| コマンド | 出力 `kind` / 概要 |
| --- | --- |
| `gom build` | `diagnostic`, `summary`（生成 `.go` 一覧） |
| `gom check` | `diagnostic`, `summary`（型・パターン検査のみ） |
| `gom test` | `diagnostic`, `test`, `summary`。実行単位は入力ファイルのあるディレクトリの Go パッケージ全体（手書きテストを含む）。コンパイルエラー時は `go test` を実行せず `tests` 集計はすべて 0。`--update`/`-u` でスナップショット更新、`-q`/`--quiet` で生 Go トレース側のみ抑止（`.gom` 解決済みトレースは残る）、`--` 以降は `go test` へ透過。`-json=false` や未知フラグは `"source":"go"` E0001（[decision](decisions/2026-11-05-gom-test-go-test-flags.md)） |
| `gom run` | 単一の `package main` ディレクトリを `go build` + 直接起動で実行。file inputはrun package member指定で、compile unitは同ディレクトリ直下の`.gom` siblingへ補完する（Goのfile-list modeではない）。最初の `--` 以降は子プロセス argv。複数ディレクトリ入力・非 `package main` は使用エラー（exit 2）。失敗時のみ `diagnostic`, `summary`。成功時は子プロセス出力と終了コードをそのまま透過（`panic:`/`fatal error:` のみ `.gom` 位置補正 — [decision](decisions/2026-12-03-runtime-panic-position-display.md)） |
| `gom init` | 作成・保持ファイル名を行出力。`[-dir DIR] [MODULE-PATH]`。`MODULE-PATH` 省略時は `example.com/<sanitize したディレクトリ名>`。既存 `go.mod` / `main.gom` は上書きせず、片方のみ存在時は欠損側だけ生成、`go.mod` には不足する `require github.com/podhmo/gom`（必要時 `replace`）のみ追記、両ファイル既存は exit 2。standalone 解決で `rt/testutil` / go-cmp は事前取得せず、`gom test` も go.mod/go.sum を自動変更しない。失敗時は作成・変更ファイルを完全 rollback（[init](decisions/2026-11-27-module-external-run-init.md) / [checksum](decisions/2026-11-27-init-standalone-checksum.md) / [atomicity](decisions/2026-11-27-init-failure-atomicity.md) / [test-dep](decisions/2026-12-16-gom-init-test-dependency-resolution.md)） |
| `gom fmt --check` | `unformatted`, `summary` |
| `gom fix` | `applied`（同一箇所の複数 import 追加は canonical 結合し 1 回適用）, `summary`。`-migration=stdlib-labels`は有限なstdlib label migration rewriteをopt-in適用する |
| `gom explain` | `explanation`（`<code>` または全件）/ `concept`（`--concept`、`--search`、`--concepts`。positional と併用不可） |
| `gom inspect hover/peek-def` | `--loc FILE:LINE:COL --json` 必須（繰り返しで同一 package unit を 1 回 compile・batch 検査）。メッセージストリームではなく入力順 JSON Lines。各 object は `loc`、`found`、`compile_ok`、`type`、hit `span`、`symbol.name/kind/definition`、definition doc comment を返す |
| `gom schema` | メッセージ形式の JSON Schema |
| `gom version` | `gom version VERSION` 1 行。`VERSION` は Go build info の main module version（proxy install は release version、source checkout build は `(devel)` または VCS pseudo-version、読めない場合 `(unknown)`） |
| `gom guide` | embed 済み `gom-agent-guide` / `idiomatic-gom` の一覧・表示・`-o DIR [FILE]` コピー。既定は異内容既存上書き拒否、`--update`はmanifest確認付きgenerated copy更新 |
| `gom info` | `.gom` 入力には `.gomi` 下書き生成（ファイルまたは `-o -`。同一ディレクトリ直接 sibling 全件含む）。stdlib 短名は既存 `.gomi` の read-only inspection。大文字組み込みモジュール名（`Chan` / `Task` / `Panic` / `Ptr` / `Ref` / `Array` / `View` / `Scope` / `Go` / `Go.Map` / `Go.Slice` / `Go.FuncN` / `Go.funcN` / `Go.fnN`、N=0..3、および compiler-registered additions の `List` / `Option` / `Result`）は登録メンバーまたはcompiler inventory rowからの synthetic read-only rendering で、valid な `.gomi` seed ではない。inspection 出力では `-o FILE` 不可 |
| `gom list` | stdlib 短名一覧。`-external` はモジュール文脈内の `.gomi` 所在 import パス一覧（module/workspace vendoring 対応） |
| `gom dump -phase` | 指定フェーズの IR ツリーを stdout 出力（診断は stderr） |
| `gom surface` | 単一 package unit の compiler-owned generated-Go surface inventory を stdout へ deterministic JSON で出力（`schema: "gom.surface.v1"`。メッセージストリームではない）。file 入力は直接 sibling 全体へ展開し、診断は stderr。row は `type` / `variant` / `record_field` / `variant_payload` / `member` / `method_impl` / `generated_internal` を分類し、`.gomi` visibilityとmethod oracleを保持する。additiveな`logical` fieldはlabelを含むcanonical signature、宣言型、alias target、型引数をGom surface syntaxで保持する。read-onlyで生成ファイル・`.gomi`を書かない。`-check-generated` はin-memory generated Goを再解析して `oracle.status` / `missing` / `unexpected` を追加し、mismatch時はJSON出力後にexit 1。duplicate package-level type / function / variable、duplicate struct field、duplicate receiver methodも`unexpected`へ入る。同時にexported package-levelのhandwritten additive symbolと、exported owner typeを持つexported handwritten methodを`origin=handwritten`で追加し、handwritten type / function / methodにはAST-renderedなcomparison用`logical` shapeを載せる（unexported symbolのwholesale scan、canonical型情報joinは対象外。build constraintはcurrent build contextだけを評価する）（[decision](decisions/2027-01-02-handwritten-surface-capture.md)）。`gom surface diff BASELINE.json CURRENT.json`は2つのsnapshotを比較し、`gom.surface.diff.v1` JSONをstdoutへ出す。`same`ならexit 0、`changed`ならexit 1。差分は意味的なbreaking判定ではなく、added / removed / changedのfactである。`file`移動は無視し、defaultでは`generated_internal`と`origin=handwritten`を比較しない。それぞれ`-include-internal` / `-include-handwritten`でopt-inできる（[decision](decisions/2027-01-01-go-surface-diff-gate.md)） |
| `gom extern audit` | scan root以下の`.gom` / `.gomi` / handwritten Go backingを読み、`//gom:noescape`を持つextern backingのcallback retention signalをreviewed registryと突合するread-only audit。stdoutは`schema: "gom.externaudit.v1"`のdeterministic JSON artifact（メッセージストリームではない）で、`targets[].signals[].status`は`unregistered` / `allowed` / `compiler-allowed`。既定registryはscan root直下の`extern-callback-audit.txt`、形式は`target DIR NAME INDEX BACKING [reason]` / `allow DIR NAME INDEX SIGNAL DETAIL [reason]`。target identityの`dir`はscan root基準のslash相対path。compilerはreviewed non-retaining helperとして`slices.SortFunc`だけを所有し、import aliasをbacking fileのimport表からcanonical spellingへ解決する。problemがあればJSON出力後にexit 1、cleanならexit 0。build constraintはcurrent build contextだけを評価し、multi-GOOS / custom build tagの全variant監査、joined goroutine lifetime解析、`result-notaint` value-flow解析は対象外。このauditは安全性証明ではなく、directiveをstaleにしうるimplementation diffをreview surfaceへ出すtripwireである（[decision](decisions/2027-01-02-extern-audit-user-integration.md)） |

- **`gom build` incremental cacheの信任model**: cache hitはcompileの再実行ではなく、provenanceに一致するgenerated artifactの再利用である。input・依存interface・module contextに加えて、manifestへ記録したgenerated outputのbyte hashが現在fileと一致するときだけcompileをskipする。outputが欠ける・byteが違う場合はplain missとして再生成する。cache hitではcompileしていないためwarning diagnosticsはreplayせず、warningの監査は`gom check`、常にcompileする`gom test`、またはcacheを使わない`gom build --strict`で行う。output byte一致はprovenance検証であり、generated outputの意味的内容検証ではない（[decision](decisions/2027-01-01-build-cache-trust-model.md)）。
- **compile時のmodule file mutation禁止**: compile-time Go package resolutionでは、effective `GOFLAGS`の最終`-mod`値が`mod`でもgomは`go list`へ`-mod=readonly`を渡し、go.mod / go.sumを更新しない。`-mod=mod`はvendorではなくmodule graphから解決する指定としては維持されるが、不足するrequirementは`go get` / `go mod tidy`で利用者が明示的に直す（[decision](decisions/2027-01-01-build-cache-trust-model.md)）。
- **`gom guide` generated copy manifest**: `-o` copy成功時はcopy先rootへ`.gom-guide-manifest.json`を書き、copyしたrelative pathごとのSHA-256をversion 1 JSONで記録する。`--update`は既存fileがembed内容と異なるとき、manifest entryがありhashが現在bytesと一致する場合だけ上書きし、成功後にmanifestを更新する。manifestなし・entryなし・hash不一致はユーザー編集または由来不明として拒否する。manifest導入前のgenerated copy移行だけ`--update --adopt`を使い、`--adopt`単独は使用エラー。guide fileの中間directory/fileとmanifestのsymlinkは拒否する。updateはoverwriteのみで、embed対象から消えたfile削除やstale entry掃除はしない（[decision](decisions/2026-12-29-guide-generated-copy-update.md)）。
- **`gom explain` オブジェクト**: `explanation` はエラーコード表のエントリをそのまま運ぶ（`code` / `severity` / `title` / `phase` / `explanation` 必須、`spec` / `example` は存在時、`retired` は廃止時）。`concept` は `id` / `title` / `category` / `summary` 必須、必要に応じ `spec` / `guide` / `related_codes` / `keywords` / `aliases` / `example` を持つ。`category` は `syntax` / `types` / `go-interop` / `packages` / `tooling` / `concurrency` に限る。`--concept` は id/title/alias の大小文字を区別しない exact lookup、`--search` は catalog 順の case-insensitive substring search、`--concepts` は全件。`--search` 0 件も成功で、JSON Lines は `summary` のみ、text は stdout 無出力・stderr に `gom explain: no matching concepts` を出す。positional code と concept mode、複数 concept mode の併用は使用エラー。
- **`gom run` scratch module / `gom init` version 解決**: `go.mod` 不在の `gom run` は一時 `gom.local/scratch` を合成・終了時削除する。proxy インストール済みバイナリは build info のリリース版を `require` し、ローカルビルド / `(devel)` は `compile-time source path` または `GOM_TOOLCHAIN_ROOT` への `require v0.0.0` + `replace` を用いる（いずれも不可時はエラー — [decision](decisions/2026-11-30-local-toolchain-bootstrap.md)）。親 `go.work` 下の scratch 実行では Go subprocess の `GOWORK=off` で workspace 解決を無効化し、run package directory 本人に既存 `go.work` がある場合は module 外 run を拒否する（[decision](decisions/2026-11-27-module-external-run-init.md)）。
- **`gom inspect` hit 規則**: exact position を含む最小 typed 式・binder を選択（コンストラクタパターンはコンストラクタ名、non-punned フィールドは owner type / declaring ctor identity を持つ field hit — [field](decisions/2026-12-04-inspect-field-hit-model.md) / [owner](decisions/2026-12-04-field-owner-wiring.md) / [ctor](decisions/2026-12-04-variant-payload-ctor-identity.md)）。型式位置は resolve 済み `Uses` テーブルから最小型識別子を選び canonical 名を返す。依存宣言ジャンプは `.gom` → embed 済み `stdlib/<pkg>/<pkg>.gom`・`stdlib/prelude.gom`（[decision](decisions/2026-12-04-builtin-ctor-definition-source.md)） → `.gomi` の順（宣言なし組み込み型・`Go.*` 型は hover `doc` に spec ポインタを返しシャドーイング時は非表示 — [unqual](decisions/2026-12-04-builtin-type-inspect-doc.md) / [qual](decisions/2026-12-04-qualified-builtin-type-inspect-doc.md)）。hit なしまたは `peek-def` definition なしは全結果出力後に exit 1、入力エラーは exit 2。
- **`gom test` トレース**: panic / goroutine dump は `.gom` 解決済みトレース（一意解決 `file:line:col`、曖昧・未解決 `file:line`）+ 生 Go スタックの 2 部構成（1 行も解決不能なら生出力を無改変返却）。パッケージレベル panic の E0001 も同規則。

---

## 付録 A. `//gom:` ディレクティブ索引

行頭記述のみ有効（行末コメント無効）。付着規則は doc コメントと同一（宣言直上の連続コメント run 内のみ有効、空行で分離）。`gom fmt` は移動しない。未登録ディレクティブはメインモジュール内で W0004、外部依存 `.gomi` では前方互換のため黙って無視する。登録済みディレクティブを効かない file kind へ置いた場合、付着先を失った場合、または宣言種が合わない場合は W0009、payload形状や guard名が合わない場合は W0010、`//gom:role-method` の guard / 対象が崩れている場合は W0011 とする（[decision](decisions/2026-12-31-directive-metadata-warnings.md)）。これらの metadata warning も外部依存 `.gomi` では黙って無視する。`gom info` 再生成時は未知ディレクティブを解釈せず verbatim 保存する（`@method(GoName)` 等の `@` 属性引数は対象外）。登録済みinterface directiveがpayload / guard / 付着 / 対象宣言の形で壊れている場合も、warningに加えて同じpositional規則でverbatim保存する。このbroken lineはsemanticsへ使わず、canonical directiveとしても再生成しない。retired tombstoneの`//gom:abstract` / `//gom:private`は対象外とし、interface fileごとに1回W0013を出して再生成時にdropする。ただしfile kindが合わない登録済みdirective（`.gom`専用directiveやGo shim directiveが`.gomi`にある場合など）はinterface metadataではないため保存しない（[decision](decisions/2027-01-01-gomi-malformed-directive-preserve.md)）。`.go` source内の`//gom:` commentはこの索引に登録されたdirectiveだけを個別実装が読み、未知directiveそのものはW0004対象にしない。

| ディレクティブ | 引数 | 付着位置 | 効果 | 関連 |
| --- | --- | --- | --- | --- |
| `//gom:allow` | `<code>...` | `.gom` 行頭任意位置 | relaxable エラーを warning 降格、warning を抑止 | §12、W0003 |
| `//gom:embed` | `<pattern>...` | `@extern let` 直上 | `//go:embed` 変数生成（`String` / `Go.Slice Byte` / named Go 型のみ） | §8.10、E0512 |
| `//gom:noescape` | `<name> <index>...` | `.gomi` の `fn`/`let` 直上 | 当該パラメータの非脱出を表明（import 側 E0419 判定に使用。index は receiver を含む flattened positional parameter） | §6.1 |
| `//gom:result-notaint` | `<name> <index>...` | `.gomi` の `fn`/`let` 直上 | 当該パラメータ生産物の戻り値非汚染を表明（未記載は保守的に汚染扱い。index は receiver を含む flattened positional parameter） | §6.1 |
| `//gom:mutable` | `<name>` | `.gomi` 型宣言直上 | 可変性不可視の宣言型を可変と表明（可変構造リント対象化） | §10 |
| `//gom:role-method` | `<name> [note]` | `.gomi` `@method` 直上 | receiver typeのmethod contractだけを残し、package-level functionをGom import visibilityから外す（generated Go surfaceは不変。noteは非enforceの人間向け注記） | §7、§8.9 |
| `//gom:slice-nonmutating` | `<param>...` | `.go` のconcrete func/method implementation doc comment（interface method宣言を除く） | 指定parameterをin-place mutationしないcallee契約（copied sliceへ渡すW0501をparameter単位で抑制） | §8.5 |

