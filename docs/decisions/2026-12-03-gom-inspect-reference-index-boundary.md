# `gom inspect` はreference indexを持たずforward navigation scopeを維持する

- 状態: 採用（prototype/dogfood検証済み、検証: [sketch](../sketch/2026-12-03-wave82-lane-a-inspect-dogfood-verify.md)）
- 日付: 2026-12-03

## Problem

wave81でimplementation jumpの3 gapを解消したあと、`gom inspect` を reference index / rename / workspace fuzzy search / registry doc searchへ広げるべきかが未決だった。reverse navigationの需要がforward navigation修正後に実在するかを判断する材料がなかった。

## Decision

v0.1の `gom inspect` は exact-position forward navigation（hover / peek-def）のscopeを維持する。reference index、rename、workspace fuzzy search、registry doc searchは実装しない。

先にforward navigationの残りgapを潰す。goast dogfoodで残った主なgapは、qualified record literalのtype名とrecord literal field名がouter expression型だけを返しsymbol/definitionへ進めない点、compiler-registered builtin constructor（`Some` / `None`）にdefinitionがない点である。これらはreference indexとは独立したhit model / definition sourceの問題として扱う。

## 採らなかった案

### reference indexを作る

goastではADT constructor名が `ExprBad` / `StmtIf` のようにtype prefixを持ち、cross-package function参照も `scanner.scan` のようにqualifiedである。source fileに絞ったtext search（`rg -g '*.gom'`）で reverse lookupの代替がかなり効く。reverse navigationが必要な場面はあるが、compiler-owned indexの正確性・incremental更新・dependency cache整合のcostを正当化する頻度は示せなかった。

### rename / workspace fuzzy searchを追加する

renameはshadowingとmacro相当のgenerated nameを正しく扱う必要があり、reference index前提のcostが高い。workspace fuzzy searchはripgrep/editor searchに対する優位が今回のdogfoodでは見えなかった。

### registry doc searchを追加する

dependency registryのdoc index基盤がない。`.gomi` docをinspect definition経由で読む現行経路で今回の用途は足りた。

## 影響

- spec §12の「reference index、rename、workspace fuzzy search、registry doc searchは持たない」という現行scopeを維持する
- reverse navigationはeditor/ripgrepを使う。`generated .go` のnoiseがある場合は `*.gom` globで絞る運用とする
- forward navigationのgapは個別bug/gapとして修正対象にできる。将来、field単位のreverse navigationやrename需要が具体的なworkflowとして集まったら再評価する

## Verification

wave82 lane Aとしてgoast experimentをdogfoodし、cross-package constructor/function/type、stdlib function、local generalized `let`、constructor pattern、type annotationのforward jumpを確認した。詳細は [検証レポート](../sketch/2026-12-03-wave82-lane-a-inspect-dogfood-verify.md)。
