# `//gom:` ディレクティブと `@` 属性の用途・必要性・整合性監査

- 日付: 2026-12-31
- 状態: 調査メモ（規範ではない）
- 対象: 現行 `main`（`0ac69be4`）の `docs/spec.md`、関連 decisions、`internal/syntax` / `internal/iface` / `internal/lower` / `internal/goimport` / stdlib
- 検証方法: コードリーディングに加え、`gom version v0.2.1-0.20261231100712-0ac69be4047a` を使った小さい reproducer で診断・`.gomi` 再生成・生成 Go witness を確認した

## 目的と範囲

`TODO.md` / `docs/open-questions.md` / roadmap に載っている項目の再掲ではなく、全ての `//gom:foo` ディレクティブと全ての `@foo` 属性について、用途・必要性・実装との整合性をユースケースごとに再検証した。特に「この仕組みは残すべきか」「利用者が書いたつもりのメタデータが読み捨てられないか」「安全性に関わる契約が過不足なく伝わるか」を見た。

対象は現行仕様の閉じた語彙である。

- `//gom:` directive: `allow`、`embed`、`noescape`、`result-notaint`、`mutable`、`abstract`、`private`、`role-method`、`slice-nonmutating`
- `@` attribute: `@test`、`@tailrec`、`@extern`、`@method`

`extern go` は `@extern` とは別の import 宣言構文なので、この監査の属性一覧には含めない。

既存の 2 件の監査（`2026-12-31-consistency-confidence-audit.md`、`2026-12-31-go-boundary-consistency-audit.md`）で登録済みの `@method` の型メンバ衝突、`Option` payload、builtin shadowing 等は繰り返さない。

## サマリ

| 優先度 | 論点 | 評価 |
| --- | --- | --- |
| 高 | stdlib の `@extern` 高階関数の一部（`List.map` / `List.filter` / `cmp.sort_by`）に `noescape` がなく、Scope 内の自然な利用が hard error になる | interface metadata の漏れ。`//gom:allow` では回避できない |
| 中 | Scope capture closure をコンテナへ入れて即時消費する batch pattern は、constructor 格納の一律禁止で成立しない | 仕様と実装は一致。表現力制限として要判断 |
| 中 | `@tailrec` の第一級値利用禁止について、spec・decision・実装の適用範囲がずれている | decision と実装は一致、spec が過剰に広い |
| 中 | `@extern` は spec 内で `let` 不可と書かれている一方、§8.10 と実装は `@extern let` を正式に扱う | spec 内矛盾 |
| 中 | `//gom:abstract` は現行実装では抽象性の保存に実質効いていない。directive がなくても `type T` は抽象のまま維持される | decision/spec と実装のずれ。retire 候補 |
| 中 | `//gom:private` は legacy migration を除くと現行用途がない | positive-only の absence-based visibility があれば不要。retire 候補 |
| 中 | `//gom:role-method` の `<name>` typo は警告なく無視され、package-level function が公開へ戻る。再生成時は directive 自体も消える | fail-safe ではない。検証が必要 |
| 中 | 既知だが位置や payload が不正な directive の多くは W0004/W0003 の対象にならず、静かに無視される | 横断的な UX / 安全性の問題 |
| 中〜低 | `result-notaint` は Bool / Unit / Int などでは意味を持たない位置まで大量に出力され、`.gomi` を noisy にしている | 正しさよりも契約面のノイズ。正規化余地あり |
| 中〜低 | `@` 属性は grammar 上 1 宣言 1 個だが、spec に明示がなく、複数記述時のエラーも分かりにくい | 合成不能な属性の設計を決める必要がある |
| 低 | `@extern` backing の Go 名は Gom visibility と衝突 rename に依存し、公開面変更や無関係な宣言追加で要求名が変わる | witness で検出はできるが契約が不安定 |

## 評価の基準

`docs/decisions/2026-11-30-metadata-attribute-directive-boundary.md` の基準を使った。

- declaration の意味・診断要求・codegen contract を author が明示するものは `@attribute`
- package interface を跨ぐ事実、`.gomi` の公開面/再生成 intent、`gom info` が推論して書き出す metadata は `//gom:` directive
- 診断の報告レベルだけを変えるもの、file-scope metadata、複雑な payload は `//gom:` directive

この分類自体はおおむね妥当に見えた。問題は分類ではなく、個々の directive の「不正時に気付けるか」「推論できる範囲と表現できる範囲が一致しているか」に集中していた。

TODO 化の前提として、legacy `.gomi` との互換や migration cost は必要性の根拠にしない。現時点の言語仕様で必要な use case がないものは「残す理由なし」と評価する。この基準では `//gom:private` は migration 用途を差し引くと現行では不要であり、`//gom:abstract` と同じ retire 候補である。

## `//gom:` directive の再検証一覧

| directive | 主な用途 | 必要性の評価 | 整合性メモ |
| --- | --- | --- | --- |
| `//gom:allow` | exhaustive match の一部緩和、warning 抑制、移行期の局所運用 | 必要。ただし file-wide で強力 | 実装は概ね仕様通り。任意位置に書けるが効果はファイル全体なので、位置から scope を誤解しやすい |
| `//gom:embed` | `@extern let` を `//go:embed` backing にして静的 asset を埋め込む | 必要。Go mirror として自然 | 正規形はよいが、typo・空行 detach・wrong target での気付きやすさが悪い |
| `//gom:noescape` | Scope capture closure を受け取っても保持しないことを package boundary 越しに伝える | 安全性上必要。高階関数の実用性を左右する | 直接関数・型変数中心の出力は constructor 格納禁止と組では一貫。stdlib の extern 注釈漏れが実害になっている |
| `//gom:result-notaint` | callback の生産物が戻り値へ載らないことを伝え、`map` と `iter` のような関数を区別する | 必要。`noescape` だけでは足りない | 意味のない位置まで機械出力される。index 基準も未明記 |
| `//gom:mutable` | 実装を隠した型が内部に mutable 値を持つことを可変構造リントへ伝える | 必要。opaque 型では推論不可能な場合がある | 手書き trust boundary としては一貫。不正 payload は静かに無効化されやすい |
| `//gom:abstract` | 再生成時に抽象型を維持する意図を示す、はずだった | 現行では不要 | positive-only 再生では bare `type T` 自体が明示契約であり、directive なしでも抽象性が保たれる |
| `//gom:private` | positive-only 前の legacy `.gomi` から hidden メンバーを移行する | 現行では不要。legacy 互換を必要性の根拠にしないなら retire 候補 | absence-based visibility で代替できる。migration 機構を残すかは互換性ポリシーだけの問題 |
| `//gom:role-method` | Go interface 用 method contract は残し、package-level function は Gom consumer から隠す | 必要。現在の `.gomi` 構文では代替手段がない | stale guard typo が silent かつ fail-open。ここが最大の弱点 |
| `//gom:slice-nonmutating` | `List` を copied Go slice へ渡す callee が in-place mutation しないことを表明し、W0501 を抑止する | 必要。型では表せない所有権情報 | stale 時は W0501 が戻るだけなので fail-safe 寄り。`.go` 内の head typo 自体は警告されない |

## `@` attribute の再検証一覧

| attribute | 主な用途 | 必要性の評価 | 整合性メモ |
| --- | --- | --- | --- |
| `@test` | 非公開 implementation を使う test helper を通常コードから切り離す | 必要。`.gomi` からも外れている | 単独利用は一貫。他属性と合成できない点だけ課題 |
| `@tailrec` | best-effort の tail call 変換を proof obligation へ変える | 必要。長い再帰の保証に直結 | spec の第一級値禁止範囲が実装より広い。`gom check` で検査されないのは decision 上の trade-off |
| `@extern` | handwritten Go による高速実装・特殊な Go 表現・embed backing を供給する | 必要。stdlib が実際に依存している | spec の `let` 可否が矛盾。backing 名契約が不安定。extern では escape metadata を手で保守する必要がある |
| `@method` | Gom record に Go interface 実装用の method surface を与える | 必要。Go interop の中核 | 既知 gap は別監査に登録済み。`noescape` index で receiver を数えること、属性合成不可は未整理 |

## 1. `noescape` の浅い出力は一貫だが、constructor 格納禁止が batch use case を塞ぐ

### 事実

`internal/iface/draft.go` の `noescapeDirective` は、非脱出と推論された parameter のうち `types.Func` または `types.Var` だけを出力する。`types.Con`、`types.Go`、`types.Tuple` は除外される。一見すると `List (Unit -> Unit)` のような関数を含む container を表現できない穴に見える。

しかし spec §6.1 は `Scope` やそれを capture した closure の「可変セル・コンストラクタ格納」を禁止する。list literal、tuple、record、ADT payload へ入れた時点で escape 扱いなので、現行意味論では `List (Unit -> Unit)` の container 経由で Scope capture closure を合法に持ち込む経路がほぼない。この前提では、container 引数へ `noescape` を出さない実装は矛盾ではない。

実際に次の implementation から `.gomi` を再生成すると、

```gom
package x

fn run_all (fs: List (Unit -> Unit)) -> Unit =
  List.iter (fn f -> f ()) fs

fn apply (f: Unit -> Unit) -> Unit = f ()
```

現行出力は次だった。

```gom
package x

//gom:result-notaint run_all 0
fn run_all (fs: List (Unit -> Unit)) -> Unit

//gom:noescape apply 0
fn apply (f: Unit -> Unit) -> Unit
```

`apply` には `noescape` が出るが、`run_all` には出ない。

### batch use case の reproducer

依存側を上記の interface で公開し、consumer から次を呼ぶ。

```gom
package main

import x "example.com/lib"

fn main () -> Unit = {
  ignore (Scope.run <| fn s -> {
    let r = Ref.new 0
    let f = fn () -> Scope.defer s (fn () -> Ref.set r 1)
    x.run_all [f]
  })
}
```

`run_all` は各 closure を呼ぶだけで保持しないが、consumer は次で失敗した。

```text
error[E0419]: `f` is a `Scope` value (or closes over one) and escapes its scope here
```

重要なのは、`.gomi` に手で `//gom:noescape run_all 0` を足してもこのエラーが消えなかったことである。`internal/check/escape.go` は constructor argument を callee の parameter contract とは独立に escape 扱いする。つまり問題は directive の index が container を表せないことではなく、constructor へ入れた時点で別の禁止規則が先に発火することである。

### 評価

仕様と実装は一致している。ただし、「closure を集めて即時実行するだけ」という安全な batch pattern まで禁止される。`run_all` が返却・保持しない container であっても助けにならないので、これは Scope 周りの表現力制限として意識的に判断する必要がある。

### 提案

1. 現行制限を維持するなら、spec §6.1 に「constructor 格納禁止があるため、`noescape` は直接の関数型または型変数引数を中心に効く。container へ入れた closure は callee が保持しなくても禁止」と明記する。
2. batch use case を許したいなら、constructor 格納を一律禁止するのではなく、「その container 自体が非脱出 callee に消費され、結果・可変セル・長期保持へ流れない」場合だけ許す through-constructor escape analysis を別途設計する必要がある。
3. その場合も `//gom:noescape` が parameter 全体の object graph を意味するのか、直接の関数値だけを意味するのかを先に定義すべきである。現行の directive 表現だけを広げても、constructor 規則が先に立ちはだかる。

## 2. stdlib の `@extern` 高階関数に `noescape` 漏れがある

### 事実

`stdlib/list/list.gomi` では、同じく handwritten Go implementation を持つ高階関数でも注釈が揃っていない。

```gom
fn map (f: a -> b) (xs: List a) -> List b

fn filter (f: a -> Bool) (xs: List a) -> List a

//gom:noescape filter_map 0
fn filter_map (f: a -> Option b) (xs: List a) -> List b
```

`stdlib/list/impl.go` の `Map` / `Filter` は `f` を各要素へ適用するだけで保持しない。`FilterMap` と同じく `//gom:noescape ... 0` を付けられる実装に見える。

`stdlib/cmp/cmp.gomi` の `sort_by` も directive がない。一方 `stdlib/list/list.gomi` の `sort_by` には `//gom:noescape sort_by 0` がある。両者の handwritten Go implementation はほぼ同じで、`slices.SortFunc` へ渡す comparator closure が `lt` を capture するが、callee 返却後に保持しない。

### 実害 reproducer

```gom
package main

fn main () -> Unit = {
  ignore (Scope.run <| fn s -> {
    let r = Ref.new 0
    let xs = [1, 2] |> List.map (fn x -> {
      Scope.defer s (fn () -> Ref.set r x)
      x
    })
    List.length xs
  })
}
```

これは `E0419` になる。同様の形でも、既に `//gom:noescape fold 0` を持つ `List.fold` では通ることを確認した。

### なぜ整合性上重要か

`noescape` / `result-notaint` は、少なくとも次の 2 種類の情報を分けるためにある。

- callee が callback 自体を保持するか（`noescape`）
- callback の生産物が戻り値へ載るか（`result-notaint`）

`List.map` は後者が true なので `result-notaint` を持たないのは正しい。しかし前者は false なので `noescape` を持たないのは独立した情報欠落である。現状は extern implementation を人手検証して `.gomi` を直す以外に回避方法がなく、その漏れが stdlib 自身にある。

### 提案

1. handwritten implementation を確認したうえで、`List.map`、`List.filter`、`cmp.sort_by` へ `//gom:noescape <name> 0` を追加する。
2. `@extern` の再生成では noescape を推論できないので、「function parameter を持つ extern は author が escape contract を明示する」ことを spec または guide に書く。
3. stdlib の `.gomi` を対象に、「function parameter があるのに `noescape` / non-noescape の根拠がない宣言」を列挙する簡単な監査テストを持つとよい。

## 3. `result-notaint` は必要だが、出力が noisy で index 契約が読めない

### 必要なユースケース

`iter` と `map` の違いが典型である。どちらも callback を保持しないが、`map` は callback の生産物を結果へ入れる。Scope capture closure の戻り値を安全に扱うには、この区別が必要である。directive 自体の存在意義は確認できた。

### noisy な出力

現行 `.gomi` には、結果が値を運べない型でも directive が出る。

```gom
//gom:result-notaint is_empty 0
fn is_empty (xs: List a) -> Bool

//gom:result-notaint iter 0 1
fn iter (f: a -> Unit) (xs: List a) -> Unit
```

`Bool` や `Unit` は closure を運べないため、これらの claim は importer へ追加情報を与えない。さらに `take` では index 0 の `Int` にも出る。

```gom
//gom:result-notaint take 0
fn take (n: Int) (xs: List a) -> List a
```

`n` は closure を運べない。加えて、現行の constructor / mutable cell / Go 関数渡し禁止を組み合わせると、Scope capture closure はそもそも container へ合法に入れにくい。したがって `xs: List a` のような concrete container parameter が Scope capture closure の供給源になる経路もかなり限られる。`internal/iface/draft.go` の「unlike noescape every parameter type can produce」という前提は、spec の禁止規則と並べると強すぎるように見える。

この noise は無害というだけではない。`--drop-private-claims` migration は `noescape` / `result-notaint` の有無を semantic surface として厳密比較するため、意味を持たない directive の増減まで public API 差分として扱われる。

### receiver を数える index

`@method` では receiver が index 0 に入る。例えば、

```gom
@method
fn (w: W) use (f: Int -> Int) -> Int = f w.n
```

の再生成 interface は次だった。

```gom
//gom:noescape use 1
@method
fn (w: W) use (f: Int -> Int) -> Int
```

これは package-level function `use w f` としては合理的だが、spec 付録 A は `<index>` の数え方を説明していない。`@method` の見た目上 `f` は最初の通常 parameter なので、読者は 0 と誤解しやすい。

### 提案

1. spec に index が receiver を含む flattened positional parameter の index であることを明記する。
2. `result-notaint` の機械出力では、少なくとも result type が closure を運べない明らかな場合（`Unit` / `Bool` / numeric scalar 等）を正規化して落とす。parameter 側も、constructor 格納禁止を前提に直接呼び出し可能な関数型・型変数へ絞れるかを検討する。
3. 完全な type capability 判定が難しいなら、現行の過剰出力を「semantic 差分なしに落とせるか」を migration 比較の観点で先に調べる。

## 4. `@tailrec` の第一級値禁止は spec が広すぎる

### 事実

spec §1.1 item 8 は「第一級値としての利用（`let g = f`、実引数渡し等）は不可（E0903）」と書く。

一方 `docs/decisions/2026-11-02-tailrec-requirement.md` は、marked function 自身の body 内の alias を問題にし、外側での関数値利用は「`f` の stack 上で再帰できないので許可」という方針を示している。実装 `internal/lower/tailrec.go` も `walkTailrec(fd.Fn.Body, ...)` で marked function 自身の body だけを調べる。

次の reproducer は `loop` を外側の `apply2` へ渡すが、`gom check` も `gom build` も成功した。

```gom
package main

@tailrec
fn loop (n: Int) (acc: Int) -> Int =
  if n <= 0 { acc } else { loop (n - 1) (acc + n) }

fn apply2 (f: Int -> Int -> Int) -> Int = f 2 0

fn main () -> Unit = ignore (apply2 loop)
```

body 内 alias は既存 fixture 通り E0903 になるため、実装は「body 内だけ禁止」で一貫している。

### 評価

意味論上は decision と実装のほうが正しそうである。外部へ渡された関数値が後で呼ばれても、それは新しい通常呼び出しであり、現在の `@tailrec` 関数の constant-stack proof を破壊しない。問題なのは、自分自身の再帰を alias 経由で隠して checker から見えなくする body 内利用である。

したがって、ここは実装ではなく spec を直す候補である。「`@tailrec` を付けた関数の body 内では第一級値化できない。body 外で値として渡すことはできるが、その呼び出しは tail-call 保証の一部ではない」と書くのがよい。

## 5. `@extern` は spec 内で `let` の可否が矛盾し、backing 名契約も不安定

### spec 内矛盾

spec §1.1 item 9 は `@extern` について「`let`・`.gomi` には不可」と書く。一方 spec §8.10 は `@extern let name : T` を正式に定義し、`//gom:embed` との組み合わせを説明する。実装も `@extern let` を受理する。

最小 reproducer は次で `gom check` が成功した。

```gom
package main

@extern
let x : Int

fn main () -> Unit = ()
```

これは明確に spec の片方が古い。

### backing 名が visibility に依存する

`@extern fn fast_map ...` を hidden にした interface では generated witness は次だった。

```go
var _ func(func(int64) int64, list.List[int64]) list.List[int64] = fastMap
```

同じ関数を `.gomi` で公開すると、

```go
var _ func(func(int64) int64, list.List[int64]) list.List[int64] = FastMap
```

になる。つまり `.gomi` visibility を変えると、handwritten Go backing に要求される名前も変わる。

さらに無関係に見える Gom 関数 `fastMap` を追加すると、collision rename により witness は `fastMap1` を要求した。

```go
var _ func(func(int64) int64, list.List[int64]) list.List[int64] = fastMap1
```

witness があるため backing 不一致は Go build で検出できる。しかし、handwritten backing の名前が「Gom の公開名」「collision ledger」に依存することは spec の `map` → `Map` という例からは読み取りにくく、extern backing の保守性は低い。

### 提案

1. spec の `let` 不可表現を修正する。§8.10 側が現行仕様に見える。
2. backing 名規則を visibility・collision rename を含めて明文化する。
3. より安定させるなら、`@extern(backing_name)` のような明示名、または compiler-generated forwarding wrapper を検討する。ただし wrapper は generic function と zero-cost 方針へ影響するので、すぐに採用できる結論ではない。

## 6. `//gom:abstract` は現行実装で実質 no-op に近い

### 事実

`docs/decisions/2026-11-26-gomi-abstract-private-carry.md` は、abstract 化を `//gom:abstract <name>` で表し、directive なしで推測しない方針を示す。spec 付録 A も「再生成時に同名・同型パラメータ数の抽象宣言を維持」と書く。

しかし現行実装は、prior `.gomi` に bare `type T` があるだけで抽象宣言を維持する。directive の有無は abstractness 自体に効いていない。`//gom:abstract` が実際にやっているのは、自分自身を次の `.gomi` へ再出力することだけに近い。

検証手順:

```gom
package x

type T = { x: Int, y: Int }

fn make (x: Int) -> T = { x = x, y = x }
```

prior `.gomi` が directive なしの次の形でも、

```gom
package x

type T

fn make (x: Int) -> T
```

`gom info` 再生成後も `type T` は bare のままだった。`//gom:abstract T` を付けた場合の差分は、その 1 行がまた出るだけだった。

### 評価

positive-only regeneration の思想からは、むしろ現行実装のほうが自然である。bare `type T` は既に「この型は opaque 公開」という positive な interface 契約なので、実装が concrete body を持つようになっただけで勝手に constructor/field を公開しないほうが安全である。実際、`docs/decisions/2026-12-17-gomi-positive-only-regeneration.md` は「abstract type を transparent にしない」と明示している。

したがって、直すべきは実装ではなく旧 decision/spec 側だと考える。`//gom:abstract` は retire し、bare `type T` を唯一の abstractness contract にできないか。少なくとも 2026-11-26 decision が positive-only decision により実質 supersede された関係を明文化すべきである。

### 提案

1. `//gom:abstract` は retire / remove 候補とする。bare `type T` を唯一の abstractness contract にする。
2. legacy file との互換を残す理由として扱わないなら、再生成で新規出力しないだけでなく、仕様・reader・再生成 carry の撤去まで進めてよい。
3. 撤去前に、directive なしで concrete 化する危険と positive-only 原則の関係を decision で再整理する。現状の証拠では positive-only 原則だけで足りる。

## 7. `//gom:role-method` の stale guard typo は silent かつ fail-open

### 事実

`role-method` の `<name>` は staleness guard と説明されるが、一致しない場合の挙動は「無視」である。warning は出ない。

例えば `.gomi` に typo を置く。

```gom
package rolelib

type Shooter = { tag: String }

//gom:role-method fir
@method
fn (s: Shooter) fire (n: Int64) -> Int64
```

consumer では package-level function が見える。

```gom
import rolelib "example.com/rolelib"

fn main () -> Unit = {
  let s = { tag = "x" }
  ignore (rolelib.fire s 1)
}
```

これは `gom check` が成功した。`<name>` を正しく `fire` に直すと、同じ consumer は `E0201: rolelib has no member fire` になる。つまり typo だけで visibility が反転する。

さらに mismatched directive は既知 head のため unknown directive として verbatim preserve もされず、`gom info` 再生成時には消える。利用者は「書いたつもり」が消えたことに気付きにくい。

### 評価

`role-method` は method contract を残しつつ package-level function を隠すための有力な仕組みである。必要性はある。問題は、この directive が visibility を狭める方向の安全弁なのに、壊れたとき公開方向へ倒れることである。

### 提案

1. `@method` 直上で `<name>` が target と一致しない場合は専用 warning を出す。
2. payload が空、target が `@method` でない場合も、少なくとも main module `.gomi` では warning にする。
3. fail-open を避けるため、mismatch 時に公開しない選択も検討できる。ただし typo で API が消えると別の破壊になるため、まずは warning と再生成保持が現実的である。

## 8. directive の malformed / misplaced 入力は静かに無視されやすい

### 確認した例

`.gomi` 専用の directive を `.gom` に並べた次の入力は `gom check` で success だった。

```gom
package main

//gom:private type X
//gom:mutable X
//gom:abstract X
//gom:role-method f
//gom:noescape f 0
//gom:result-notaint f 0
//gom:slice-nonmutating xs
type X = { x: Int }

fn f (x: Int) -> Int = x

fn main () -> Unit = ()
```

表の「付着位置」からは効かないことが読み取れるが、警告もない。利用者が `.gomi` からコピーした場合に黙って意味を失う。

`//gom:embed` も境界が粗い。

```gom
//gom:embedded hello.txt
@extern
let x : String
```

これは `gom:embed` prefix match で E0512 malformed embed と、unknown `embedded` の W0004 が両方出る。prefix overmatch である。

一方、空行で detach した次は、

```gom
//gom:embed hello.txt

@extern
let x : String
```

directive なしの普通の `@extern let` として `gom check` は success になる。意味的には正しいが、「embed したつもり」には何も言われない。

### `.go` 側

`//gom:slice-nonmutating` は parameter typo では W0501 が戻るため fail-safe 寄りだった。

```go
//gom:slice-nonmutating items
func Store(items []int64) {}
```

は warning を消し、`item` typo では warning が戻る。`.go` source では unknown `//gom:` head が W0004 対象外なので、`slice-nonmutatin` のような head typo でも出るのは抑制されなかった W0501 だけであり、directive typo 自体を示す診断はない。

### 提案

1. 既知 directive が「効かないファイル種別」に置かれた場合は、少なくとも main module で warning を出す。
2. directive scanner を `prefix` ではなく head token 単位で扱い、`gom:embedded` が `gom:embed` と二重解釈されないようにする。
3. malformed payload は unknown directive とは別に warning 化する。特に `.gomi` は機械生成されるとはいえ、`@extern`・`mutable`・`role-method` では人が編集する。
4. `.go` の未知 head を警告すると将来互換性を損なうので、少なくとも既知 head に似た編集距離 1〜2 の typo だけ警告するような限定的な仕組みがあってもよい。

## 9. `@` 属性は 1 宣言 1 個だが、spec に合成規則がない

### 事実

grammar は `[ attribute ]` で、parser comment も「one attribute per declaration」と書く。`docs/decisions/2026-11-02-tailrec-requirement.md` も `@test @tailrec fn` は書けないと述べている。しかし user-facing な spec は 4 種の列挙だけで、複数付けられないことを明示していない。

実際に、

```gom
@test
@tailrec
fn loop (n: Int) -> Int = if n <= 0 { 0 } else { loop (n - 1) }
```

は次のエラーになる。

```text
error[E0101]: an attribute applies only to a "fn" or "let" declaration, found "@"
```

`@test` 自体は fn に付けられる valid attribute なのに、連続属性全体が 1 つの declaration として解釈されず、valid な先頭属性側に orphan 風のエラーが出る。利用者には「2 個目を置いたことが問題」だと分かりにくい。

### 影響

組み合わせたいユースケースは存在する。

- `@test` + `@tailrec`: test helper の再帰保証
- `@tailrec` + `@method`: recursive method implementation の proof obligation
- `@test` + `@extern` は意味的には不要かもしれないが、禁止理由は別途必要

なお spec §8.9 は `@method` と `@extern` の併用不可を制約として書くが、parser がそもそも複数属性を受けないため、この制約は実質 unreachable に近い。文書のどこかで cardinality が変わった履歴の名残に見える。

### 提案

1. spec に「宣言属性は 1  declaration につき最大 1 個」と明記する。
2. parser は連続する 2 個目の属性を専用エラー（例: only one attribute is allowed）で報告する。
3. 長期的には mutually exclusive / composable の matrix を決める。少なくとも `@test + @tailrec` のような衝突しない組み合わせを要望として記録する価値はある。

## 10. 妥当と判断できた部分と最小ユースケース

### `//gom:allow`

典型例は移行期の non-exhaustive match 緩和である。

```gom
package main

//gom:allow E0301

fn f (n: Int) -> Int = match n {
  0 -> 0
}
```

directive なしでは `E0301` は error、ありでは同じ診断が warning になることを確認した。ここまでは仕様通りである。一方で、directive を関数直上ではなくファイル末尾へ書いても効果はファイル全体である。移行期の pragma としては有用だが、位置から局所 scope を期待させないほうがよい。

relaxable error と warning suppression を分けた仕組み自体は妥当である。特に `E0419` のような安全 error が relaxable でないため、Scope 安全性を warning へ落とせないことは正しい。一方でこの hard error 性が、library metadata 不足の影響を増幅する。`List.map` のような stdlib の false positive は利用者が `//gom:allow` で回避できない。`allow` 自体ではなく、安全 error の前提となる interface metadata の品質が重要である。

### `//gom:mutable`

典型例は、実装を見せない queue や handle 型が内部に mutable state を持つことである。`testdata/mutiface/mutiface.gomi` は次の形を使う。

```gom
//gom:mutable Queue
type Queue a

type Plain a
```

consumer が `Chan (Queue Int)` を作れば mutable-sharing lint の対象になり、unmarked な `Plain Int` では対象にならない。interface だけでは representation が見えないため、この種の契約を type syntax ではなく directive で運ぶ必要性はある。

一方で、pure Gom implementation の hidden record については compiler が representation を見ているため、自動推論できそうにも見える。ただし「内部表現が mutable でも公開 API 的には共有 mutation を起こさない」ような semantic contract を author が狭めたい場合があるので、単純な自動公開が常に正しいとは言えない。ここは問題というより、明示 contract としての design tension である。

### `@test`

test helper は通常公開面に出ないことを確認した。

```gom
@test
fn assert_positive (n: Int) -> Unit = assert (n > 0)

test "positive" {
  assert_positive 1
}

fn public_fn () -> Int = 2
```

このファイルから `gom info` を再生成すると `assert_positive` は `.gomi` に出ず、`public_fn` だけが残った。test-only scope と interface visibility の関係は一貫している。

### `//gom:private`

positive-only regeneration では、公開しない宣言は `.gomi` から省けばよい。実際に、

```gom
package x

fn public_fn () -> Int = helper ()
fn helper () -> Int = 1
```

に対し、

```gom
package x

fn public_fn () -> Int
```

を prior interface として再生成しても、`helper` は追加されなかった。

したがって新規コードで `//gom:private` を書く必要はない。legacy exact claim は migration 専用という現在の位置付け自体は一貫しているが、今回の TODO 化基準では legacy 互換を必要性の根拠にしない。つまり `//gom:private` も現行では不要な metadata であり、`//gom:abstract` と同様に retire / remove 候補である。W0005 / W0006 / `--repair-private` / `--drop-private-claims` は移行機構としては妥当でも、現時点の言語機能の必要性を示さない。

## TODO 化の仕分け（legacy 互換を勘案しない）

### そのまま TODO に入れられるもの

1. stdlib `.gomi` の extern noescape 漏れを直す。少なくとも `List.map` / `List.filter` / `cmp.sort_by` を検証する。
2. spec を `@extern let` 対応へ修正する。
3. spec の `@tailrec` 第一級値禁止を body 内 scope へ修正する。
4. `role-method` mismatch warning を追加する。
5. misplaced/malformed directive warning を横断的に整理する。少なくとも `.gom` に置かれた `.gomi` 専用 directive、payload typo、head token prefix overmatch を対象にする。
6. `noescape` / `result-notaint` の index が receiver を含む flattened positional parameter 基準であることを spec へ明記する。
7. 属性 cardinality（1 declaration 1 attribute）を spec へ明記し、連続属性を専用 diagnostic にする。

### decision が先のもの

1. Scope capture closure の constructor 格納を一律禁止する現行制限を維持するか、非脱出 container 消費を許すか。
2. `result-notaint` の noise を型 capability ベースで正規化するか。constructor 格納禁止を前提に対象 parameter を絞るか。
3. `@extern` backing 名を現行の visibility/collision rename 依存のまま明文化するか、明示名・forwarding wrapper へ変えるか。
4. 属性 composition matrix を 1 attribute 固定のままにするか、`@test + @tailrec` などの合成を許すか。

### 現時点では不要であり、retire / remove を検討するもの

1. `//gom:abstract` — bare `type T` がすでに positive な abstractness contract なので不要。
2. `//gom:private` — positive-only regeneration では absence が visibility の正なので、legacy migration を無視すれば不要。付随する `--repair-private` / `--drop-private-claims` / W0005 / W0006 / W0008 も、legacy 互換を残さないなら撤去対象である。

`//gom:allow` は legacy migration 専用ではなく、warning suppression と限定的な relaxable error の escape hatch という現在の用途があるため残す。`//gom:embed` も static asset を生成コードへ載せる現在の Go interop 機能なので残す。ただし両方とも malformed/misplaced 時の warning 強化対象である。

## 既に別資料へあるものとして今回扱わなかったもの

- `@method` の record field / variant payload / method 名衝突
- `@method` の non-nilable `Option` payload で invalid Go が出る問題
- Go boundary の builtin shadowing
- temporary receiver への pointer method mutation loss
- generic method の spec 表現と Go 仕様のずれ
- `.gomi` diff noise や handwritten surface coverage など、open questions に明示されている項目

これらは今回の modifier/directive 監査でも再確認したが、新規情報がないものはここへ重複登録しない。
