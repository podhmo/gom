# bare constructor typo candidate の owner shadowing filter

- 状態: 採用・実装済み（wave60 lane B）
- 日付: 2026-11-28

## 決定

bare undefined name の typo candidate に constructor を含めるときは、constructor の owning type が参照位置の type namespace で visible なものだけを候補にする。そのために constructor symbol に owner type symbol への参照を持たせる。実装では bare candidate filter を `valueTypoCandidates` 側へ置き、wave59 lane B の qualified constructor candidate 機構とは距離計算・sort・上限だけを共有する。

## 最小 metadata

`resolve.Symbol` の constructor に owner type symbol（仮に `Owner`）を持たせる。候補 `c` について、

```text
sym.Kind == KindCtor && sym.Owner != nil
```

なら、参照位置から `lookupType(sym.Owner.Name)` で得られる type symbol が `sym.Owner` と同一のときだけ visible とみなす。local `type Option` が builtin `Option` を隠すと、builtin `Some` の owner と visible type symbol が食い違うため `Som` → `Some` を出さない。user-defined constructor は owner type が同じ unit scope で visible なので残る。

owner を持たない既存/外部 constructor symbol は後方互換のため filter しない。metadata が揃った builtin・local・imported constructor から順に絞る。

## 責任分界

- bare typo candidate: `valueTypoCandidates` が lexical scope chain を辿りながら owner visibility を判断する
- qualified typo candidate: wave59 lane B の実装が実際の resolution path の constructor table を使うため追加 filter しない
- check phase: constructor が型として使えるかの意味判断を担い、typo candidate の ownership filter は resolver に閉じる

## 理由

`Som` を `Some` に直しても、その constructor が作る owner type自体が shadowing されていて使えないなら、修正提案は次の意味エラーへ進めるだけである。一方、bare constructor は qualified constructor と違い実際に使われる owner table を持たないため、lane B の table 選択だけでは絞れない。owner symbol への参照は type/ctor table 再構築より小さい metadata で、qualified form の設計を侵さない。

## 非目標

- constructor の型スコープ化や bare constructor 解釈そのものの変更
- module member table との merged candidate の再設計
- 候補へ qualified spelling を表示する UX 変更

検証記録: [調査](../sketch/2026-11-28-wave59-lane-e-ctor-shadowing-verify.md)、[実装検証](../sketch/2026-11-29-wave60-lane-b-ctor-owner-filter-verify.md)。
