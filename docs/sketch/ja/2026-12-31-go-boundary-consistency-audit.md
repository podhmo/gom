# Go 境界面の整合性監査

調査日: 2026-12-31  
対象: `main` (`c4203bc1`)、`docs/spec.md` / `docs/design.md` / `docs/open-questions.md` / `TODO.md` / `docs/implementation-gaps.md` と `internal/goimport` / `internal/check` / `internal/lower` / `internal/codegen`

目的は、既存の TODO・open questions・roadmap に載っている項目の再確認ではなく、Go との境界面で「仕様・実装・生成コードのどれかがずれている」「仕様にない意味を実装が持っている」と考えられる場所を洗うこと。確認には小さな scratch module による `gom build` / `go build` を使った。再現ファイル自体は commit していない。

## 結論

優先度高では少なくとも 3 件、確認済みの不整合がある。

1. **deferred member application の中では `Go.funcN` の inline lambda seed が効かない**。同じソースを直接呼び出すと通り、高階関数経由で receiver 型が後から決まる形にすると E0510/E0407 になる。
2. **`@method` の `Result (Option T) GoError` で nil 許容でない `T` を reject していない**。`gom build` は成功し、generated Go だけが compile error になる。
3. **Go boundary の builtin 判定が shadowing に弱い場所が残っている**。`type Any` や `type Result` を宣言すると、nilability 判定や `Result` unwrap が user-defined type を builtin と誤認する。

設計判断が必要そうなものとしては、**pointer receiver method を temporary receiver に対して許すと、mutation が temporary に捨てられる**ことがある。Go なら compile error になる形が、Gom では生成時の一時変数化によって静かに通る。

低優先では、spec の「method 自身の type parameter を持つ generic method」という表現は Go の仕様上あり得ないため、少なくとも文言としては誤りに見える。

## 1. deferred member application で `Go.funcN` の期待型が届かない

### 再現

Go 側:

```go
package runner

type Runner struct{}
func New() *Runner { return &Runner{} }
func (r *Runner) Do(f func(int64)) { f(1) }
```

直接呼び出しは通る:

```gom
package main

import go "example.com/case5/runner"

fn main () -> Unit = {
  runner.New ().Do (Go.func1 (fn n -> ()))
}
```

同じ呼び出しを、receiver 型が後から決まる高階関数経由にすると失敗する:

```gom
fn main () -> Unit = {
  let later = fn x -> x.Do (Go.func1 (fn n -> ()))
  later (runner.New ())
}
```

実際の診断:

```text
E0510: `Go.func1` cannot convert the parameter type ?1: its type is not determined yet — add an annotation
E0407: type annotation required: the lambda parameter's type could not be determined
```

### ずれ

`docs/spec.md` §8.8 には、inline lambda は `Go.funcN` の変換対象として期待型からパラメータ型を推論するとある。直接呼び出しではその通りだが、deferred member application では member 確定前に引数を暫定 check するため、期待型 `func(int64)` が lambda へ届かない。

§8.5 の type parameter union constraint には「deferred member application replay では補助が間に合わない」という明示があるが、今回の問題は union 向け forward inference ではなく、もっと普通の `Go.funcN` inline lambda seed である。利用者からは、同じ意味の呼び出しが式の組み立て方で通ったり通らなかったりする。

### 実装上の見え方

`internal/check/apply.go` は pending apply を provisional に check し、receiver が後で確定したら replay する。しかし `Go.func1` 自体の変換検査と inline lambda の型検査は provisional 側で実行されてしまう。receiver 未確定の間は callee signature がないため、本来 seed されるはずの情報がない。

### 対応案

- 理想: pending apply に属する `Go.funcN` 引数の conversion 検査自体を replay まで遅らせる。
- 次善: replay 時に確定した Go method signature から expected `Go.FuncN` を再供給し、inline lambda の parameter meta が未束縛なら bind し直す。
- すぐに直さないなら: 「direct call と deferred call で推論力が違う」ことを spec か diagnostic hint に明示する。ただしこれはかなり不便な仕様になる。

## 2. `@method` が non-nilable `Option` payload を受け入れ、生成 Go が壊れる

### 再現

```gom
package main

type X = { x: Int }

@method
fn (x: X) probe () -> Result (Option Int) GoError = Ok None

fn main () -> Unit = ()
```

`gom build` は成功する。しかし生成される wrapper は概ね次の形で、`go build` に失敗する:

```go
func (x1 x) Probe() (int, error) {
    v, err := result.ToGo(probe(x1, struct{}{}))
    if err != nil {
        return int64(nil), err
    }
    return option.GetOrElse(int64(nil), v), err
}
```

実際の Go 側エラー:

```text
cannot convert nil to type int64
```

### ずれ

`docs/spec.md` §8.9 は `Result` 戻りを `Go.funcN` と同じ規則で unwrap し、`Option` payload は nil 許容形状へ写すと言う。§8.8 の `Go.funcN` は `Result (Option T) GoError` について raw `T` が nil 許容なときだけ許し、他は E0510 と明記している。実際、`Go.func0` 側では `Result (Option Int) GoError` を正しく reject する。

一方 `@method` 側は `internal/check/method.go` の `methodBoundaryResultsMatch` が `Option` を剥がすだけで、payload の nilability を見ない。`internal/codegen/decl.go` も `methodNilLit` が nil 許容型にしか使えない前提で生成する。check と codegen の前提がずれている。

### 対応案

- `@method` declaration 検査で `Result` payload / tuple payload の `Option T` を見たら、`T` の raw boundary type が nil 許容か検査する。
- diagnostic は `@method` 制約なので E0420 が自然。`Go.funcN` と同じ文言を data に寄せてもよい。
- 併せて、`Result (Option Int) GoError`、tuple 内 `(Option Int, String)`、nilable な `Ptr` / interface の許容を spec fixture にする。

## 3. builtin shadowing の扱いが Go boundary helper 間で一貫しない

### 3a. `type Any` が nilability oracle をすり抜ける

再現:

```gom
package main

type Any = { x: Int }

fn cb () -> Result (Option Any) GoError = Ok None

fn main () -> Unit = {
  ignore (Go.func0 cb)
}
```

このプログラムは `gom build` も `go build` も通る。しかし `Any` は nil を持てない user-defined record なので、`None` は Go 側で zero value に化ける。同じ構造の `Option Int` は正しく次で拒否される:

```text
E0510: `Option Int`'s payload is not nil-able — `None` cannot map to a Go value
```

原因は `internal/check/gofunc.go` の `goRawNilable` が `t.Name == "Any"` や `Ptr` / `Slice` / `Map` / `Chan` 系を名前だけで nilable と判定すること。直後にある `nilableType` は `shadowedBuiltin` guard を持ち、コメントでも同種の問題を明示しているので、`goRawNilable` 側だけ guard が追いついていないように見える。

`Any` だけでなく、user-defined `type Ptr a` / `type Chan a` などでも同じ構造の誤判定が疑われる。

### 3b. local `type Result` を `@method` が builtin `Result` として unwrap する

再現:

```gom
package main

type Result a e =
  | Ok a
  | Err e

type X = { x: Int }

@method
fn (x: X) probe () -> Result (Option Int) GoError = Ok None

fn main () -> Unit = ()
```

これも `gom build` は通るが、生成コードでは user-defined `result` 型を stdlib の `result.ToGo` に渡し、Go compile error になる:

```text
type result[...] of probe(...) does not match result.Result[T, error]
```

`internal/check/gofunc.go` 側は `!c.shadowedBuiltin("Result")` を見ているのに対し、`internal/check/method.go` の declaration 登録や `internal/codegen/decl.go` の `methodResult` は名前 shape だけで `Result` を拾う箇所が残っている。spec は shadowing を言語機能として認めている以上、boundary 解釈だけが名前一致へ戻るのは危険である。

### 対応案

- builtin type を意味上の identity で判定する helper を一箇所に寄せ、`goRawNilable` / `@method` / codegen で共有する。
- codegen は言語意味を判断しないという方針上は、checker 側で Core に boundary shape を確定させるのが本筋。少なくとも当面は codegen helper にも shadowing 情報を渡す必要がある。
- shadowing 系 regression は `type Any`、`type Result`、`type Ptr`、`type Chan` をまとめて fixture 化するとよい。

## 4. pointer receiver method を temporary に呼ぶと mutation が捨てられる

再現に使った Go 側:

```go
type Counter struct{ N int64 }
func New() Counter { return Counter{} }
func (c *Counter) Inc() { c.N++ }
```

Gom 側:

```gom
fn main () -> Unit = {
  counter.New ().Inc ()
}
```

これは `gom build` / `go build` ともに成功する。生成コードは直接呼び出しではなく一時変数へ置く:

```go
tmp1 := counter.New()
tmp1.Inc()
```

そのため compile は通るが、`Inc` が mutate するのは temporary で、結果は観測できない。Go で `counter.New().Inc()` と書けば non-addressable receiver なので compile error になる。Gom はそこを通し、さらに効果を捨てる。

`internal/goimport/method.go` のコメントは「non-addressable receiver は generated code の compile error になる known gap」と書くが、少なくともこの単純形では generated ANF が temporary を作るため Go compile error にはならない。コメントの予測より静かな意味ずれのほうが問題である。

これは仕様違反とまでは断定できない。Gom が「全ての selector receiver を addressable temporary として評価する」という独自意味を採るなら仕様化できる。ただし、関数型言語の値 semantic と Go pointer mutation semantic の境界ではかなり踏みやすい。`counter.New().Inc()` のように、呼び出しが事実上 no-op になる形までは警告または reject したい。

対応案:

- receiver 式が既に variable / field / pointer dereference 等でなければ pointer method call を reject する。
- または temporary copy semantics を仕様化し、結果を返さない pointer method callへ警告する。
- 少なくとも `internal/goimport/method.go` の stale な known-gap コメントは直す。

## 5. spec の generic method 表現は Go 仕様と合っていない

`docs/spec.md` §8.1.6 には「generic関数と、method自身のtype parameterを持つgeneric methodに適用する」とある。しかし Go の method は receiver base type の type parameterを使えるだけで、method 自身が新しい type parameter を宣言できない。

実装側も `@method` receiver generic record を「Go methods cannot take type parameters」として reject しており、Go 側の理解はそちらが正しい。ここは実装ではなく spec 文言の修正候補である。たとえば「generic 関数、および generic named type の instantiated receiver に属する method」程度に直すのがよい。

## 6. alias spelling の first-seen 規則は deterministic さに自信がない

`docs/decisions/2026-12-30-go-alias-spelling-late-resolution.md` は複数 public alias の選択を first-seen のままにし、canonical identity や global 優先順位を決めないと明示している。したがってこれは decision 違反ではない。

ただし実装では `internal/goimport/mapping.go` の `registerPublicAlias` が target ごとに最初に見た alias だけを保持する。単一 package 内の `scope.Names()` は sorted だが、複数 package 間では compile 中の import discovery 順に依存し得る。copy-on-write snapshot により競合自体は避けているものの、生成コードの spelling が compile 単位や import 順で変わる可能性は残る。

優先度は低い。generated Go が読み物である以上、同じ入力に対する安定性を求めるなら、path の lexicographic order など deterministic な canonical rule に寄せたい。

## 今回の対象外にした既知事項

以下は既に TODO / open questions / problems / decisions 側で追跡済み、または decision 済みの trade-off なので「新規の不整合」には数えなかった。

- untyped Go constant が expected type を取らない問題（`docs/problems/2026-11-02-untyped-go-const-expected-type.md`）
- boundary copy の深さ（`docs/problems/2026-11-05-go-boundary-copy-depth.md`）
- `List` ↔ slice の 1 段 shallow copy 自体（spec §8.5）
- fd / narrow unsigned integer bridge、byte ergonomics（過去の sketch で concrete demand 済み）
- alias の package-scan/global discovery をどこまでやるか（`docs/open-questions.md`）
- `@method` cross-package surface、1-field record、compatibility escape hatch 関連の open questions
- Go → Gom 公開 ABI で copy しないこと（spec §8.7 に明示）

## 推奨順

1. **`@method` の non-nilable `Option` payload を checker で reject する**。generated Go が壊れる確定 bug。fixture も小さい。
2. **`goRawNilable` / `@method` / codegen の builtin shadowing guard を揃える**。静かに wrong value を作る `type Any` ケースを優先。
3. **deferred member application で `Go.funcN` inline lambda seed が落ちる問題を仕様バグとして扱う**。実装は大きいかもしれないが、利用者向けには direct/deferred の推論差が最も分かりにくい。
4. **temporary receiver + pointer method の意味を決める**。reject・警告・仕様化のいずれか。現状のコメントと実態もずれている。
5. spec の generic method 表現を直す。
6. alias spelling determinism は、generated output stability を重視するタイミングで再検討する。
