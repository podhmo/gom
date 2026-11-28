# wave59 lane C: call argument provenance 実装検証

- 日付: 2026-11-28

## 実装面

- `callParamProvenance` は statically resolved な Gom `fn` / constructor だけを対象に、flattened parameter index から declaration span を引く
- `fn` では `FnDecl.Params` の明示注釈を先頭 arity 分へ写し、`Ret` の `TypeFn` を再帰的に flattened returned-function parameter へ連結する。`TypeVar` を含む注釈は absent にする
- constructor では `variantInfo.fields` の payload declaration span を使い、declaring type parameter を使う payload は record field provenance と同じく除外する
- 通常 application の positional / labeled / spread argument では、既存の `pi` mapping から provenance を引いて `checkExprAt` / `conformExprAt` へ渡す
- Go callee・function value・`@method`・deferred member replay・builtin constructor には付けない

## fixture

- positive: monomorphic direct call、curried 2 引数、labeled argument が annotation 位置へ label を持つ
- constructor positive: `Circle "bad"` が payload declaration へ label を持つ
- imported positive: `foreignpkg.takes_int "bad"` が imported `.gomi` declaration へ label を持つ
- spread positive: `pair 1 ~..args` の spread expansion が labeled parameter annotation へ labelを持つ
- negative: generic `x: a` は label を持たず、function value `f "bad"` にも labelを付けない

`go test ./internal/build -run 'TestSpec/E0401_call_argument_provenance'` で確認した。

## 境界

over-applied argument、unmapped/duplicate label、error recovery slot、lambda 本体内部の独立 mismatch、generic parameter provenance は対象外。`types.Func` / `Signature` へ span は混入させず、checker の付加メタデータとして declaration syntax から引く。
