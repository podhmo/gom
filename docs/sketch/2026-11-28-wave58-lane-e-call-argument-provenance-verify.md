# wave58 lane E: call argument provenance 調査

- 日付: 2026-11-28

## probe

現行コンパイラでは monomorphic な直接呼出しでも、引数 mismatch に parameter provenance は付かない。

```gom
package main

fn takes (x: Int) -> Int = x
fn add (x: Int) (y: Int) -> Int = x + y
fn pair (x: Int) (~s: String) -> String = s

fn f () -> Unit = {
  ignore (takes "bad")
  ignore (add 1 "bad")
  ignore (pair 1 ~s: true)
  ()
}
```

3 件とも `type mismatch: expected ..., got ...` の primary span だけで、`labels` は空だった。`add 1 "bad"` は flattened curried parameter、`~s:` は labeled parameter の代表例である。

## 構造上の確認

- `checkGomApply` は positional / labeled argument を flattened parameter list へ対応付け、argument ごとに `pi` を計算している。labeled argument は returned-function level を含む flattened index domain を使う
- `replayGomApply` は deferred member が確定したあと同じ index 計算をやり直す。ただし現行の deferred member は record/Go struct field か Go method に確定し、v1 対象の Gom `fn` / constructor には到達しない。function-typed field は function value と同じく対象外なので、deferred replay は v1 scope に入れない
- `types.FuncParam` は `Label` と `Type` だけで span を持たない。`Signature` も型・arity・type parameter情報だけである
- `resolve.Symbol.Def` は local `fn` では `syntax.FnDecl` を指す。`.gomi` compile でも resolver が同じ declaration node から symbol を作り、loader の extraction はその symbol identity を保持するため、imported fn でも interface file の syntax へ辿れる
- `FnDecl.Params` は declared arity、`Ret` の `TypeFn` は returned-function level を表す。flattened parameter span table はこの両方から作る必要がある
- constructor は `variantInfo.fields` / `fieldInfo.sp` を既に持ち、record field provenance と同じ所有関係を使える

## 設計判断

call argument provenance は有用だが、無制限に入れると false provenance が多い。特に function value は型が同じでも宣言の所有者を一意に決められず、generic parameter の `x: a` は concrete `Int` を直接宣言していない。

そこで v1 は statically resolved な Gom callee、明示 parameter annotation、type parameter を含まない宣言型に限定する。curried/flattened/labeled は checker が既に flattened index `pi` を計算しているため、この範囲では index mapping を新規設計せずに済む。deferred replay は対象 callee が現れないので v1 から外す。

## 結論

bounded な call argument provenance を採用する。実装では callee symbol から declaration syntax への provenance table を作り、`pi` 経由で `checkExprAt` / `conformExprAt` へ渡す。Go callee・function value・generic parameter・`@method` call・deferred member replay は v1 から外す。

詳細は [decision](../decisions/2026-11-28-e0401-call-argument-provenance.md)。
