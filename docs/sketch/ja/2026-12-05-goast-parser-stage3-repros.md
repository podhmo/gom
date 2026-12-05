# go/ast parser stage 3 で迂回・手動対応した箇所の再現セット (2026-12-05)

このメモの目的は移植結果の記録ではなく、Gom 言語/compiler/stdlib/Go interop で「うまくできる場所」「できない場所」「機能不足」「bug または operational hazard」を洗い出すこと。stage 3 の range clause broad rewrite 中に、workaround または手動対応が必要だった箇所を、コピー可能な再現手順として残す。規範ではない。

> 2026-12-05 時点の wave84-91 main への再評価は [2026-12-05-goast-main91-recheck.md](2026-12-05-goast-main91-recheck.md)。type private claim、nonempty invariant、complex scrutinee、`//line` pathの状態はそちらが新しい。

対象 toolchain:

```sh
cd /home/ubuntu/repos/gom
go build -o /tmp/gom ./cmd/gom
export GOM_TOOLCHAIN_ROOT=/home/ubuntu/repos/gom
```

## 1. `.gomi` private claim は exact representation で、stale になると internal type が draft public surface へ出る

### 観測した問題

parser 内部型 `RangeClause` などを導入したとき、`.gomi` の `//gom:private` claim を手で追従させる必要があった。claim は exact signature/representation を持つので、implementation 側の型形だけを変えて claim を古いままにすると、`gom info -o -` の draft で internal type が public type として出る。

これは compiler error にはならず、public surface 管理を手で間違えたまま進められる点が負荷だった。

### 再現手順

```sh
rm -rf /tmp/repro-gomi-private
mkdir -p /tmp/repro-gomi-private
cat > /tmp/repro-gomi-private/repro.gom <<'EOF'
package repro

type InternalState = { value: Int }

fn make_internal (x: Int) -> InternalState = { value = x }

fn public_value (x: Int) -> Int = (make_internal x).value
EOF
cat > /tmp/repro-gomi-private/repro.gomi <<'EOF'
package repro

//gom:private type InternalState = { value: Int }
//gom:private fn make_internal (x: Int) -> InternalState

fn public_value (x: Int) -> Int
EOF

cd /tmp/repro-gomi-private
GOM_TOOLCHAIN_ROOT=/home/ubuntu/repos/gom /tmp/gom info -o - . 2>/tmp/repro-gomi-private/info.err
```

baseline では `InternalState` は private claim に一致し、draft stdout は次のようになる。

```gom
package repro

//gom:private fn make_internal (x: Int) -> InternalState
//gom:private type InternalState = { value: Int }

fn public_value (x: Int) -> Int
```

次に implementation の representation だけを変え、`.gomi` は更新しない。

```sh
cat > /tmp/repro-gomi-private/repro.gom <<'EOF'
package repro

type InternalState = { value: Int, extra: Int }

fn make_internal (x: Int) -> InternalState = { value = x, extra = x }

fn public_value (x: Int) -> Int = (make_internal x).value
EOF

cd /tmp/repro-gomi-private
GOM_TOOLCHAIN_ROOT=/home/ubuntu/repos/gom /tmp/gom check -format text .
GOM_TOOLCHAIN_ROOT=/home/ubuntu/repos/gom /tmp/gom info -o - . 2>/tmp/repro-gomi-private/info.err
```

`gom check` は `success` だが、draft stdout では `InternalState` が public になる。

```gom
package repro

//gom:private fn make_internal (x: Int) -> InternalState

type InternalState = { value: Int, extra: Int }

fn public_value (x: Int) -> Int
```

### 分類

機能不足というより interface management の operational hazard。広域 refactor で内部型を追加・変更したとき、private claim の手追従が bottleneck になる。`gom check` が成功しても draft public surface が意図とずれるため、stage 3 では `.gomi` diff を毎回手で確認した。

望ましい方向の候補:

- exact representation まで要求しない private type claim、例えば型名だけの abstract private claim
- stale private claim が implementation と一致しないときの warning
- `gom info` draft 生成時に「claim が一致しなかったため public にした」理由表示

## 2. `List` は nonempty invariant を表せず、parser では local record へ迂回した

### 観測した問題

Go parser の `parseExprList` は error recovery を含めても少なくとも 1 要素を返す。range clause の lhs arity を型で分けるとき、この nonempty invariant があると `RangeNoKey` のような到達不能 variant を作らずに済む。しかし `List a` は empty を含むので、nonempty だけを返す関数型を直接書けない。

stage 3 では `ExprList1 = { first: ast.Expr, rest: List ast.Expr }` を定義して迂回した。これは十分動くが、parser 固有の local type であり、stdlib の再利用可能な nonempty list 表現ではない。

### 再現手順

まず `List Int` から nonempty のみを扱う関数を書く。

```sh
rm -rf /tmp/repro-nonempty
mkdir -p /tmp/repro-nonempty
cat > /tmp/repro-nonempty/bad.gom <<'EOF'
package main

fn head_nonempty (xs: List Int) -> Int = match xs {
  [x, ..rest] -> x
}

fn main () -> Unit = ()
EOF

cd /tmp/repro-nonempty
GOM_TOOLCHAIN_ROOT=/home/ubuntu/repos/gom /tmp/gom check -format text bad.gom
```

実際の診断:

```text
error[E0301]: non-exhaustive match on `List Int`
  --> bad.gom:3:42
   |
3  | fn head_nonempty (xs: List Int) -> Int = match xs {
   |                                          ^^^^^^^^^^
4  |   [x, ..rest] -> x
   | ^^^^^^^^^^^^^^^^^^
5  | }
   | ^
   |
   |  patterns not covered:
   |    []
   = help: add the missing arms (placeholder)
For more information about this error, run `gom explain E0301`.

error: aborting due to previous error
```

これは型として正しい。`List Int` には `[]` があるため、empty arm を書かない限り exhaustive ではない。nonempty を表すには record へ落とす。

```sh
cat > /tmp/repro-nonempty/main.gom <<'EOF'
package main

type IntList1 = { first: Int, rest: List Int }

fn head1 (xs: IntList1) -> Int = xs.first

fn main () -> Unit = ()
EOF

cd /tmp/repro-nonempty
GOM_TOOLCHAIN_ROOT=/home/ubuntu/repos/gom /tmp/gom check -format text main.gom
```

この workaround は `success` になる。

### 分類

型表現上の feature gap 候補。record で表現できるため blocker ではないが、parser/compiler のような「文法上 1 要素以上」の構造では再利用したい invariant である。現状は各プロジェクトが `XxxList1` のような local record と conversion helper を持つことになる。

望ましい方向の候補:

- stdlib に nonempty list 相当の型と基本操作がある
- もしくは普通の `List` のまま、parser 内部では record invariant を局所導入する方針を guide 化する

## 3. 長い関数適用を direct な `match` scrutinee に置くと formatter output が読みにくく、`let` へ手動回避した

### 観測した問題

`parse_simple_start p` のような副作用のある parser helper の結果を direct に `match` すると、長い関数シグネチャ内では formatter が次の形を生成した。

```gom
fn parse_simple_statement_mode_for_repro (parser_state: Int) (simple_statement_mode: Int) -> Int = match (parse_start
  parser_state) {
  A n -> n
  B n -> n
}
```

これは compile も format も通る正しい canonical output だが、application が行をまたぎ、`match` の scrutinee が視覚的に分かりにくい。stage 3 では type refactor と分けて、appearance-only commit で `let start = parse_start p` へ回避した。

### 再現手順

```sh
rm -rf /tmp/repro-fmt
mkdir -p /tmp/repro-fmt
cat > /tmp/repro-fmt/main.gom <<'EOF'
package main

type Start =
  | A Int
  | B Int

fn parse_start (x: Int) -> Start = if x == 0 { A x } else { B x }

fn parse_simple_statement_mode_for_repro (parser_state: Int) (simple_statement_mode: Int) -> Int = match parse_start parser_state {
  A n -> n
  B n -> n
}

fn main () -> Unit = ()
EOF

cd /tmp/repro-fmt
GOM_TOOLCHAIN_ROOT=/home/ubuntu/repos/gom /tmp/gom fmt -w main.gom
cat main.gom
```

実際の formatted output:

```gom
package main

type Start =
  | A Int
  | B Int

fn parse_start (x: Int) -> Start = if x == 0 { A x } else { B x }

fn parse_simple_statement_mode_for_repro (parser_state: Int) (simple_statement_mode: Int) -> Int = match (parse_start
  parser_state) {
  A n -> n
  B n -> n
}

fn main () -> Unit = ()
```

回避後の input:

```gom
fn parse_simple_statement_mode_for_repro (parser_state: Int) (simple_statement_mode: Int) -> Int = {
  let start = parse_start parser_state
  match start {
    A n -> n
    B n -> n
  }
}
```

この形は formatter 後も同じ構造を保ち、scrutinee が stable local になる。

### 分類

bug ではなく formatter layout / readability の friction。副作用のある parser では scrutinee を一度名前へ置くほうが、改行規則・formatter・review のどれにも安定だった。stage 3 では見た目の話として type refactor とは別 commit に分けた。

望ましい方向の候補:

- formatter が `match` の複雑な scrutinee を自動で let binding へ分解することはないので、guide 側の style rule にする
- または formatter が application をこの形で割らず、scrutinee全体を次行へ置く layout を選べるとよい

## 4. generated Go の `//line` path は invocation cwd/argument に依存し、誤った cwd からの再生成で全行 diff になる

### 観測した問題

`experiments/goast/parser` の generated `.go` / `externs.go` は commit 対象だが、repo root から

```sh
GOM_TOOLCHAIN_ROOT=/home/ubuntu/repos/gom /tmp/gom test experiments/goast/parser
```

で生成したものと、`experiments/goast` 内から

```sh
GOM_TOOLCHAIN_ROOT=... /tmp/gom test parser
```

で生成したものでは `//line` path が違う。後者は `parser/parser.gom` になり、前者は `experiments/goast/parser/parser.gom` になる。そのため generated file 全体に巨大な noise diff が出る。stage 3 ではこの規則を手動運用で回避した。

### 再現手順

repo を直接汚さないよう、worktree で再現する。

```sh
cd /home/ubuntu/repos/gom
go build -o /tmp/gom ./cmd/gom
rm -rf /tmp/gom-line-repro
git worktree add --detach /tmp/gom-line-repro HEAD

cd /tmp/gom-line-repro/experiments/goast
GOM_TOOLCHAIN_ROOT=/tmp/gom-line-repro /tmp/gom test parser >/tmp/gom-line-repro-test.log 2>&1

cd /tmp/gom-line-repro
git diff --numstat -- experiments/goast/parser/parser.go experiments/goast/parser/externs.go
git diff -- experiments/goast/parser/parser.go | sed -n '1,35p'
```

この session で観測した numstat:

```text
21      21      experiments/goast/parser/externs.go
6703    6703    experiments/goast/parser/parser.go
```

diff 先頭は実際にはコード変更がなく、`//line` path prefix だけが変わる。

```diff
-//line experiments/goast/parser/parser.gom:11
+//line parser/parser.gom:11
 type ParseError struct {
-//line experiments/goast/parser/parser.gom:11
+//line parser/parser.gom:11
 	Pos token.Position
```

後始末:

```sh
cd /home/ubuntu/repos/gom
git worktree remove --force /tmp/gom-line-repro
```

正しい再生成は repo root から次を使う。

```sh
cd /home/ubuntu/repos/gom
GOM_TOOLCHAIN_ROOT=/home/ubuntu/repos/gom /tmp/gom test experiments/goast/parser
```

### 分類

compiler correctness bug ではないが、committed generated artifact workflow の operational hazard / reproducibility gap。invocation path によって同じ source から byte-identical でない generated output が出る。PR review では source diff と generated line-noise を分ける必要があった。

望ましい方向の候補:

- `//line` path を module/repo root からの stable path に正規化する
- 少なくとも `gom test parser` が module 外 cwd から呼ばれたとき、generated path が変わる warning か dry-run diff 検出がある
- repo 側では引き続き root からの再生成を運用ルールにする

## 5. range rewrite 自体で「迂回ではなくうまくいった」境界

比較対象として、次は workaround ではなく Gom の機能がそのまま効いた。

- closed alternatives で `RangeBinding` / `RangeLhs` / `RangeAssignment` を表し、fake unary-`RANGE` assignment を parser 内部から消せた
- `RangeExcess` に third/rest を保持させたので、`at most 2 expressions` の最後の expression position を保ちながら invalid state を exhaustive match で扱えた
- `token.NoPos` / `token.ILLEGAL` への downgrade は Go-shaped `ast.RangeStmt` boundary の 1 関数へ閉じ込められた

したがって broad tree rewrite 自体は closed ADT + record + Option で十分書けた。摩擦は主に interface management、nonempty invariant、formatter layout、generated artifact reproducibility に出た。
