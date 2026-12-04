# named variant payload slotにconstructor identityを配線する

- 状態: 採用（prototype検証済み、検証: [sketch](../sketch/2026-12-04-wave85-lane-c-variant-payload-ctor-identity.md)）
- 日付: 2026-12-04
- Supersedes: [field-owner-wiring](2026-12-04-field-owner-wiring.md) のうち variant identityを配線しない部分

## Problem

wave84 lane Eではfield symbolへowner typeを配線したが、同一type内の複数variantが同名payload slotを持つ場合は区別できないとしていた。wave85 lane Cのprobeでは、AST風の `Expr` typeで `Binary` / `Unary` がともに `(x: Expr)` を持つ例で実害を確認した。`dep.Unary { x = inner }` の `x` は正しく `Unary.x` に解決される一方、implementation jumpは先に出てくる `Binary.x` へ行っていた。fallbackではなくwrong targetだったため、owner typeだけでは不十分だった。

## Decision

named variant payload slotの `KindField` symbolに、owner typeとは別にdeclaring constructorのsymbolを `OwnerCtor` として配線する。record fieldとanonymous record type fieldではnilのままとする。

dependency `.gomi` からimplementation `.gom` へjumpするとき、payload slotが `OwnerCtor` を持てばimplementationのsum type内で同名constructorだけを走査し、そのvariant内のslotへjumpする。`OwnerCtor` を持たないsymbolはowner type/package-wide一意性の従来規則を使う。owner内で同名matchが複数ある場合は最初のmatchへ行かず `.gomi` declarationへfallbackする。

これはinspectのdefinition jump解決だけのメタデータ配線であり、name resolution・型検査・patternの意味は変えない。

## 採らなかった案

### 現状fallback維持とみなす

不採用。実害例ではfallbackではなくwrong targetへjumpしていた。少なくとも安全性の修正は必要で、constructor identityを配線すれば正しいtargetへ行ける。

### `.gomi` declaration位置やvariant順でimplementationへ対応付ける

不採用。interfaceとimplementationの宣言順・省略・docコメントの違いに依存する。constructor symbolを正にするほうが構造的で、resolverが既に持っているidentityを使える。

## 影響

`gom inspect hover` / `peek-def` で、同一type内の複数variantが同名payload slotを持つdependency packageでも、constructor patternのfield occurrenceからimplementation `.gom` の正しいvariant payload declarationへjumpできる。ownerやconstructor identityを持たないsymbolのfallback規則は変わらない。

## Verification

wave85 lane Cとして、`Binary` / `Unary` が同名 `(x: Expr)` payload slotを持つcross-package fixtureで、`Binary` patternの `x` が `Binary.x`、`Unary` patternの `x` が `Unary.x` へjumpすることを確認した。実装前は `Unary.x` が `Binary.x` へjumpしてredだった。詳細は [検証レポート](../sketch/2026-12-04-wave85-lane-c-variant-payload-ctor-identity.md)。
