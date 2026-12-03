# wave84 lane D: primitive typeのdefinition扱い

- 日付: 2026-12-04
- lane: wave84 D
- decision: [builtin-type-inspect-doc](../decisions/2026-12-04-builtin-type-inspect-doc.md)

## 調査

現状の `gom inspect hover` では、`fn f (x: Int) -> List Int` の `Int` / `List` がtype hitとして `found: true`・canonical typeを返す。一方 `doc` は空で、`symbol.definition` はない。`peek-def` はdefinitionがないためexit 1になる。

`Option` / `Result` だけはwave83 lane Bのcompiler-owned logical prelude declarationによりdefinitionとdocを返す。`Int` / `List` などの他builtin typeにはそのdeclarationがない。

## 判定

小さい改善を採用する。declarationを持たないbuiltin typeにはfake definitionを作らず、hover `doc` へspec 3.1へのポインタ付き1行説明を出す。`peek-def` はdefinitionなしのままにする。

理由:

- type hitは既に成立しており、不足しているのは説明だけ
- `Int` / `List` のprelude declarationは実在する宣言ではなく、inspectionのためだけに型システム上の宣言面を増やす cost が大きい
- local `type Int` のshadowingと区別すれば、doc fallbackは小さく閉じられる

## 検証

fixture先行で `TestInspectHoverBuiltinTypeDoc` が `Int doc = ""` でredになることを確認したあと実装した。

green確認:

- `Int` hover: kind `type`、type `Int`、docに `64-bit signed integer`
- `List` hover: kind `type`、type `List`、docに `Immutable list`
- local `type Int = | IntC` を宣言したfileではbuiltin docが出ず、local definitionは残る
- builtin `Int`の `peek-def` はdeclaration targetがないためexit 1のまま

対象外:

- Go-qualified type（`Go.Slice` / `Go.Map` / `Go.Any`）の説明改善。今回はspec 3.1のunqualified builtin type名に限定した
- primitive typeへのfake definition付与。採用しなかった
