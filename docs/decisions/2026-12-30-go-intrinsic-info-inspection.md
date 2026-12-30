# `gom info`のGo intrinsic inspectionをrow schemaで狭く公開する

- 状態: 採用（wave114 lane C prototype、[検証](../sketch/2026-12-30-wave114-lane-c-go-intrinsic-info-verify.md)）
- 日付: 2026-12-30

## 文脈

`gom info`はstdlib短名の`.gomi`と、compiler-registered module（`Chan`、`Go.Map`など）のsynthetic inspectionを表示できる。しかしcompiler-ownedな`Go` namespaceそのものはfile lookupへ落ち、`gom info Go`が`stat Go: no such file or directory`になる。`Go.Func1`型や`Go.func1` / `Go.fn1` adapterも同様で、利用者がGo interop surfaceを`gom info`から発見できない。

wave114 lane Cのscopeは、広いinspection surface再設計ではなく、`Go`のindex表示、`Go.FuncN`とadapter名の最小synthetic表示に限る。structured surface inventoryそのもの、LSP相当の汎用inspection、`gom inspect`拡張、compiler intrinsic全般のcatalog化は入れない。

## 決定

`Go` namespaceと次のmember名をcompiler-registered inspectionへ追加する。

- `Go` — namespace index
- `Go.Func0` ... `Go.Func3` — raw Go func type constructor
- `Go.func0` ... `Go.func3` — Gom functionからraw Go funcへのadapter
- `Go.fn0` ... `Go.fn3` — raw Go funcからGom functionへのadapter

`Go.Any`、`Go.Int`、`Go.Slice`、`Go.Map`の個別type detailは今回追加しない。`Go.Slice` / `Go.Map`は既存のoperation inspectionがあり、indexからそこへリンクする。

synthetic outputはvalidな`.gomi` seedではない。詳細表示とindex表示の本文は、1行1件のdeterministicなrowとする。

```text
row <kind> <name> - <summary>
```

kindは最小限に絞る。

- `namespace`: `Go` index自身
- `type`: type constructor名
- `special`: `conv` / `nil` / `try_as`のような普通のfunction signatureを持たないspecial form
- `adapter`: `funcN` / `fnN`変換
- `property`: detail表示内のarity、方向、input/outputなどの属性
- `relation`: 関連するadapterや既存inspection
- `reference`: normative docsへの参照

このrow schemaは将来のstructured inventoryへ移しやすい最小形に留める。machine-readable JSON schemaやCLI flagは定義しない。`gom info`のsynthetic textが将来inventoryのcanonical outputになるとは決めない。

## 理由

`Go` namespaceのmemberは普通の`.gom` implementationを持たず、それぞれ型付け規則も違う。`conv` / `nil` / `try_as`はspecial form、`FuncN`は可変個数のtype argumentを取るtype constructor、`funcN` / `fnN`はconversion adapterである。無理に`.gomi`風の`fn` signatureへ押し込むと、正確でないseedらしい出力になる。

一方、発見性のためには完全な型付け規則を再録する必要はない。normativeな規則はspec §8.8にすでにある。inspectionはkindと名前、方向、arity、参照先が分かればよい。`row`形式は人間が読め、後続のcompiler-owned structured inventoryでもkind/name/propertyへ自然に写せる。

## 却下案

- **何も表示せずguideだけへ誘導する**: `gom info Go.Map`だけが見えて`Go`本体がfile errorになる不整合が残る
- **疑似`.gomi`の`fn`/`type`宣言だけを出す**: `FuncN`の可変結果やadapterの方向変換を正確に表せず、valid seedと誤解されやすい
- **JSON schemaや`gom inspect`拡張まで今回作る**: surface inventory laneのscopeへ近づき、release前の小さいwaveに合わない
- **compiler intrinsic全般をcatalog化する**: `assert` / `todo` / builtin typeまで広げると inventory designが必要になる。今回はGo interopの発見不能だけを潰す

## 影響

`gom info Go`、`gom info Go.Func1`、`gom info Go.func1`、`gom info Go.fn1`などがexit 0のread-only synthetic outputを返す。これらはfile/dirが同名で存在しないときだけ名前解釈される既存規則に従う。`.gomi`生成入力としては使えず、`-o FILE`も従来どおり拒否する。

compilerの型検査、adapter semantics、generated Go outputは変わらない。変わるのは`gom info`のinspection surfaceだけである。

## 検証観点

- `gom info Go`がnamespace indexを返し、`FuncN` / adapter / special formのrowを含む
- `gom info Go.Func1`がtype constructorのarityとadapter relationを返す
- `gom info Go.func1` / `gom info Go.fn1`が方向とinput/outputを返す
- 既存の`gom info Go.Map` outputを変えない
