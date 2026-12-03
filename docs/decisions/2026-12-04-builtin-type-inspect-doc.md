# declarationを持たないbuiltin typeにはinspect hoverの説明だけを出す

- 状態: 採用（prototype検証済み、検証: [sketch](../sketch/2026-12-04-wave84-lane-d-primitive-type-definition.md)）
- 日付: 2026-12-04

## Problem

`Int` / `List` / `Ref` などのbuiltin typeはソース上のdeclarationを持たないため、`gom inspect hover` でtype hitとcanonical型は返る一方、`doc` は空、`definition` はない。wave83 lane Bで `Option` / `Result` とそのconstructorにはcompiler-owned logical prelude declarationを与えたが、primitive type全件に同じ prelude declarationを作るかは未決だった。

## Decision

declarationを持たないbuiltin typeには、fakeなdefinitionを作らず、hoverの `doc` へ短いbuiltin説明を出す。説明はspec 3.1へのポインタ付きの1行とし、`Unit` / numeric / `String` / `List` / `Ref` / channel / `Task` / `Ptr` / `View` / `GoError` などcompilerがbuiltin scopeへ登録するunqualified type名だけを対象にする。

`Option` / `Result` は既に `stdlib/prelude.gom` のlogical declarationとdocを持つので、この仕組みでは上書きしない。ファイル内で同名の `type Int` などを宣言した場合はbuiltinではなくlocal declarationなので、builtin説明は出さない。

`peek-def` にはdeclarationを捏造しない。declarationを持たないbuiltin typeではこれまでどおりdefinitionなしでexit 1とする。

## 採らなかった案

### 全builtin typeにprelude declarationを与える

不採用。`Option` / `Result` はsum constructorのdefinitionが必要だったのでlogical declarationに意味があったが、`Int` や `List` にはconstructor declarationがなく、preludeへ書く `type Int` は実在する宣言ではない。inspectionのためだけに「宣言らしきもの」を増やすと、型システム上の正とdocumentation sourceの区別が曖昧になる。

### 現状維持

不採用。type hitは既に正しいので、definitionを持たない理由を説明なしに利用者へ返す必要はない。spec 3.1への短い説明は実装コストが小さく、definition modelを歪めない。

## 影響

`gom inspect hover` はdeclarationを持たないbuiltin typeで `doc` を返す。`definition` model、`peek-def`、型検査、name resolution、shadowing規則は変わらない。

## Verification

wave84 lane Dとして `Int` / `List` のhover doc、local `type Int` shadowing時にbuiltin docが出ないこと、builtin typeの `peek-def` がdefinitionなしのままであることを `cmd/gom` testで確認した。詳細は [検証レポート](../sketch/2026-12-04-wave84-lane-d-primitive-type-definition.md)。
