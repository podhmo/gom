# wave84 lane E: 曖昧field名のowner wiring

- 日付: 2026-12-04
- lane: wave84 E
- decision: [field-owner-wiring](../decisions/2026-12-04-field-owner-wiring.md)
- 前提検証: [wave84 lane C dogfood](2026-12-04-wave84-lane-c-field-hit-dogfood.md)

## 対象

lane Cで確認された実害: imported record fieldがpackage内で一意でないだけでimplementation `.gom` へjumpできず、goastではcross-package probe 8件中7件が `.gomi` fallbackだった。

## 実装

- resolverがrecord field / named variant payload slotの `KindField` symbolへowner type symbolを配線
- anonymous record type expressionのfieldはownerなしのまま
- inspectのimplementation jumpはowner一致のtype declarationだけを走査し、そのowner内で同名fieldが一意ならjumpする
- ownerなしのsymbolは従来のpackage-wide一意性規則、owner内でも曖昧な場合は `.gomi` fallbackを維持

## fixture先行検証

`KeyValueExpr` / `MapType` が同名 `value` fieldを持ち、`Box` / `OtherBox` が同名 `value` payload slotを持つcross-package fixtureを追加した。実装前は `dep.gomi` へfallbackしてred、実装後は次がgreenになった。

- `dep.KeyValueExpr { ..., value = "v" }` の `value` → implementation `dep.gom` の `KeyValueExpr.value`
- `match x { dep.Box { value = v } -> ... }` の `value` → implementation `dep.gom` の `Box` payload slot

## goast再検証

lane Cと同じ `/tmp/goast-dogfood`・同じprobe位置をowner wiring込みのbinaryで再実行した。

| probe | lane C | lane E |
| --- | --- | --- |
| `scan_comments` | `scanner.gomi:8` | `scanner.gom:11`（`ScanOptions`） |
| `from` | `ast.gomi:408` | `types.gom:118`（`BadExpr`） |
| `slash` | `ast.gomi:394` | `types.gom:92`（`Comment`） |
| `x` (`BinaryExpr`) | `ast.gomi:458` | `types.gom:215`（`BinaryExpr`） |
| `begin` | `types.gom:259` | `types.gom:259`（変わらず） |
| `value` (`ChanType` with) | `ast.gomi:477` | `types.gom:262`（`ChanType`） |
| `type_` (`CompositeLit`) | `ast.gomi:419` | `types.gom:146`（`CompositeLit`） |
| `value` (`KeyValueExpr`) | `ast.gomi:460` | `types.gom:224`（`KeyValueExpr`） |

local `nest_lev`は従来どおり `parser.gom:40` だった。fallbackだった7件はすべて正しいimplementation declarationへ解決され、wrong targetは観測しなかった。

## 残件

- 同一type内の複数variantが同名payload slotを持つ場合はowner typeだけでは区別できず、`.gomi` fallbackが残る。wrong targetを避ける意図的な範囲
- anonymous record type expressionとGo struct fieldにはownerを配線していない。今回の対象はGom type declarationのfield/payload slot
- reverse navigationは対象外

## 検証コマンド

- `go test ./cmd/gom -run TestInspectHoverImportedFieldUsesOwnerForImplementationJump -count=1`
- `go test ./internal/resolve ./internal/check ./cmd/gom -count=1`
