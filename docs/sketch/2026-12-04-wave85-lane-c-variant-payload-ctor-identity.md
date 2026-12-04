# wave85 lane C: 同一type内同名variant payload slotのimplementation jump検証

- 日付: 2026-12-04
- 対象: wave85 lane C（wave84 lane E残件）
- 結論: 実害あり。named variant payload slotへconstructor identityを配線して修正した

## 実害probe

dependency側に次のtypeを置いた。

```gom
type Expr =
  | Binary (x: Expr) (op: String) (y: Expr)
  | Unary (x: Expr) (op: String)
```

consumer側では `match e { dep.Binary { x = left } -> ...; dep.Unary { x = inner } -> ... }` を置いた。typed dumpでは2つの `x` が別のfield symbolに解決されており、name resolutionには問題がなかった。しかしimplementation jumpは次のようになった。

- `dep.Binary { x = ... }` の `x`: implementation `.gom` の `Binary.x`（正しい）
- `dep.Unary { x = ... }` の `x`: implementation `.gom` の `Binary.x`（誤り）

これはfallbackではなくwrong targetだった。原因はimplementation jump側がowner type名だけでtype declarationを選び、sum type内で最初に見つかった同名payload slotへjumpしていたためである。owner typeだけではsibling variantの同名slotを区別できない。

## 実装方針のprototype

resolverがsum variantのnamed payload slotをbindするとき、field symbolにdeclaring constructor symbolを `OwnerCtor` として持たせた。`.gomi` 自体も通常のresolverでcompileされるため、dependency loaderが返す `check.TypeDecl` のfield symbolにも同じidentityが載る。

inspect側は `OwnerCtor` を持つpayload slotについて、implementation `.gom` のowner type内で同名constructorだけを走査する。これにより `Unary.x` は `Unary` 内の `x` にだけ一致する。

また従来仕様では「曖昧なら `.gomi` declarationへfallbackする」としていたが、実装は最初の同名slotへjumpしていた。このprototypeではowner内の同名matchを数え、1件だけのときだけimplementation `.gom` へjumpする。identityを持たない場合のfallback規則も実際に合わせた。

## Test-first

cross-package fixtureで次を確認した。

```text
--- FAIL: TestInspectHoverImportedVariantPayloadUsesCtorIdentityForImplementationJump (0.39s)
    inspect_test.go:876: Unary x definition start = map[string]interface {}{"col":13, "line":4, "offset":37}, want line 5 (not Binary's same-named payload)
```

実装後は同じtestがpassし、`Binary.x` はline 4、`Unary.x` はline 5へjumpする。

## 結果

- 実害例は作れたため、wave85 lane Cの条件付き実装は採用
- variant identityの配線範囲はinspect向けのsymbol metadataだけで、resolution・型検査・pattern意味は変えない
- primitive typeやmodule memberには影響しない

残る調査価値は小さい。implementation `.gom` が `.gomi` と一致しない・同名constructorが壊れた重複状態にある場合は、従来どおり `.gomi` declarationまたはdefinitionなしへfallbackする。
