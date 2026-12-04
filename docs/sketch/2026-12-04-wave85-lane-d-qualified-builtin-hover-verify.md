# wave85 lane D: qualified builtin type hover doc検証

- 日付: 2026-12-04
- 対象: wave85 lane D
- 結論: `Go.Slice` / `Go.Map` / `Go.Any` / `Go.FuncN` に短いhover docを出す

## Probe

次のtype annotationを置いた。

```gom
fn use (s: Go.Slice Int) (m: Go.Map String Int) (a: Go.Any) (f: Go.Func1 Int Int) -> Int = 0
```

実装前、`Slice` selector位置のhoverは `found: true`・`type: "Go.Slice"` を返したが `doc` はなかった。これはfake declarationを作らない方針そのものは正しい一方、wave84 lane Dのunqualified builtin type説明がqualified builtin typeへ届いていないためだった。

## Test-first

`TestInspectHoverQualifiedBuiltinTypeDoc` を追加し、実装前にredを確認した。

```text
Go.Slice doc = "", want substring "Go slice view"
```

## 実装と確認

compiler-owned `Go` namespaceのdeclarationを持たないtype symbolにだけdoc tableを適用した。実装後、同じtestで次を確認した。

- `Go.Slice`: spec 8.3へのポインタ付き `Go slice view` 説明
- `Go.Map`: spec 8.3へのポインタ付き `opaque Go map` 説明
- `Go.Any`: spec 8.3へのポインタ付き `Go any` 説明
- `Go.Func1`: spec 8.8へのポインタ付き `raw Go function value` 説明

`peek-def` のdefinitionなし契約、primitive typeへfake declarationを与えない制約、local shadowing時にbuiltin説明を出さない既存規則は変えていない。
