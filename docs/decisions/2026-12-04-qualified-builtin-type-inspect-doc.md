# qualified builtin typeのinspect hover説明を出す

- 状態: 採用（検証: [sketch](../sketch/2026-12-04-wave85-lane-d-qualified-builtin-hover-verify.md)）
- 日付: 2026-12-04
- Extends: [builtin-type-inspect-doc](2026-12-04-builtin-type-inspect-doc.md)

## Problem

wave84 lane Dでは、declarationを持たないunqualified builtin type（`Int` / `List` / `Ref` など）にfake declarationを与えず、hoverの `doc` にspec 3.1への短いポインタを出すことにした。一方、`Go.Slice` / `Go.Map` / `Go.Any` / `Go.FuncN` もdeclarationを持たないcompiler-owned typeだが、qualifiedなためその対象外で、hoverに説明がなかった。

## Decision

compiler-owned `Go` namespaceのdeclarationを持たないbuiltin typeに対しても、fake declarationを作らずhover `doc` だけを出す。

- `Go.Slice` / `Go.Map` / `Go.Any`: spec 8.3への短いポインタ
- `Go.Func0` / `Go.Func1` / `Go.Func2` / `Go.Func3`: spec 8.8への短いポインタ

`peek-def` では従来どおりdefinitionを捏造しない。説明はtype hitの `doc` に限り、module qualifier `Go` やmember名のhitへは広げない。

## 採らなかった案

### declarationを持たないのでdocも出さない

不採用。primitive typeへfake declarationを与えることは明示的に見送られているが、利用者がtype hitで得る説明を欠く必要はない。unqualified builtin typeと同じく、definition sourceと説明文は別の問題である。

### Go primitive surfaceの全member docを整備する

不採用。lane Dの範囲はqualified builtin typeそのもののhover説明だけ。`Go.Slice.length` などtype memberや`Go.conv`の説明は別途member documentationとして扱う。

## 影響

`gom inspect hover` で `Go.Slice` / `Go.Map` / `Go.Any` / `Go.FuncN` のtype名を指すと、definitionなしのまま短い説明が返る。既存のunqualified builtin type説明と同じく、local shadowingがある場合はbuiltin説明を出さない。

## Verification

wave85 lane Dとして、`Go.Slice Int` / `Go.Map String Int` / `Go.Any` / `Go.Func1 Int Int` のtype annotation位置でhoverし、期待したspec参照を含むdocが返ることを確認した。詳細は [検証レポート](../sketch/2026-12-04-wave85-lane-d-qualified-builtin-hover-verify.md)。
