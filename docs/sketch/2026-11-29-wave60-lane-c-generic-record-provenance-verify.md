# wave60 lane C: generic record field provenance の調査

- 日付: 2026-11-29
- lane: C（調査のみ。実装なし）
- 対応 decision: [../decisions/2026-11-29-e0401-generic-record-field-provenance.md](../decisions/2026-11-29-e0401-generic-record-field-provenance.md)

## 調査方法

`internal/check/expr.go`・`expr_literal.go`・`typenv.go`・`apply.go` を読み、既存 fixture `testdata/spec/E0401_record_field_generic_negative.gom` に加えて `/tmp/wave60-record-provenance-probes.gom` を `gom check` の JSON 出力で確認した。repo 内の fixture と実装は変更していない。

probe の主要部分は次のとおり。

```gom
type Box a = { v: a }
type ListBox a = { vs: List a }
type alias IntBox = Box Int

fn annotation () -> Unit = {
  let x : Box Int = { v = "bad" }
  ignore x
  ()
}

fn prefixed () -> Box Int = Box { v = "bad" }

fn nested () -> Unit = {
  let x : ListBox Int = { vs = "bad" }
  ignore x
  ()
}

fn aliased () -> Unit = {
  let x : Box Int = IntBox { v = "bad" }
  ignore x
  ()
}

fn takes_box (x: Box Int) -> Unit = ignore x

fn call_boundary () -> Unit = takes_box (Box { v = "bad" })
```

## 現行 fixture 比較

| fixture | mismatch の形 | 現行 labels | 観察 |
| --- | --- | --- | --- |
| `E0401_record_field_generic_negative` | `expected Int, got String` | 空 | type parameter を含む field には provenance を付けない既存 negative が固定済み |
| `annotation` | `expected Int, got String` | 空 | `Box Int` の `Int` は local annotation にあるが、field `v` との接続は type argument 単体では説明できない |
| `prefixed` | `expected Int, got String` | 空 | `Box { ... }` 自体は type argument を書かない。concrete type は return annotation `Box Int` から来る |
| `nested` | `expected List Int, got String` | 空 | `vs: List a` が `List` の形、`ListBox Int` の `Int` が element を供給する。どちらか一方だけでは expected type 全体を宣言していない |
| `aliased` | `expected Int, got String` | 空 | concrete type argument は literal の use site ではなく alias declaration `Box Int` にある |
| `call_boundary` | `expected Int, got String` | 空 | concrete type argument は call site ではなく callee parameter annotation `x: Box Int` にある |

## 実装構造から分かったこと

- record field の値は `checkExprAt(f.Value, ft, fieldFrom)` で調べられるが、`fieldFrom` は `!fi.usesParam` のときだけ field declaration span になる
- `usesParam` は alias expansion 前の surface type が declaring type parameter を含むかの syntactic test で、`v: a` だけでなく `vs: List a` も除外する
- `typeExpr` は surface `syntax.TypeExpr` から span を落とした `types.Type` だけを返す。`types.Type` には type argument の出現位置を入れる層がない
- type-prefixed record literal は `Box { ... }` のように type name で record type を選ぶだけで、type argument を構文上は受けない。generic argument は meta として作られ、周囲の expected type との unify で concrete type になる
- alias の type-prefixed literal では alias body を substitution して record constructor を得る。concrete type argument が alias declaration・alias parameter・outer expected type のどこに現れるかは alias ごとに違う
- call boundary では record literal 自体に type argument がなくても、callee parameter annotation `Box Int` が field mismatch の concrete type を決める

## 位置ごとの評価

### field declaration だけ

採用できない。`v: a` や `vs: List a` は concrete type を宣言していない。`expected type declared here` を付けると事実として偽になる。ただし expected type の形と field への接続はここにあるため、複合 provenance の一方としては必要。

### type argument だけ

採用できない。`v: a` の単純形なら concrete type を示せるが、`vs: List a` では `Int` だけでは `List Int` の形を説明できない。また type argument の位置は use site に限らず、return annotation・alias declaration・callee parameter annotation に移る。direct annotation だけを対象にすると、同じ mismatch で label の有無が記法によって揺れる。

### use site

採用できない。`{ v = "bad" }` は mismatch そのものの位置であり、新しい provenance 情報を持たない。type-prefixed literal や call boundary では concrete type argument が use site に書かれていない。

### field declaration + type argument の複合 provenance

唯一意味が通る方向。field declaration は「この field の型が type parameter からどう構成されるか」、type argument は「その parameter が何へ instantiate されたか」を示す。nested type・alias・call boundary を正しく扱うには substitution chain を追跡する必要がある。

## 結論

1. generic record field に単一の `expected type declared here` label は付けない
2. 将来付けるなら field declaration と type argument 出現位置の複合 provenance に限定する
3. use site には付けない
4. 現行の single-span `expectedFrom` と span を持たない `types.Type` のままでは direct annotation 向けの partial implementation しかできず、alias/call boundary で一貫しないため、現時点では実装しない

この結論を decision として記録した。lane C では実装しない。

## 残課題

- type parameter substitution の provenance tree をどう表すか
- `PairBox a = Box (a, a)` のような alias chain を説明するか、説明できない場合に label を落とす判定をどうするか
- imported `.gomi` で field declaration span と type argument spanのどちらが利用できるか
- 複合 provenance の label 文言と JSON data の表現
