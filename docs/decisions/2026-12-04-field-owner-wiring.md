# field symbolにowner typeを配線しimplementation jumpを曖昧性から復元する

- 状態: 採用（prototype検証済み、検証: [sketch](../sketch/2026-12-04-wave84-lane-e-field-owner-wiring.md)）
- 日付: 2026-12-04
- Supersedes: [inspect-field-hit-model](2026-12-04-inspect-field-hit-model.md) のうち field symbolにowner typeを持たせない部分

## Problem

wave83 lane Cのfield hitは、imported fieldのimplementation jumpを「package内でそのfield名が一意」な場合に限り行い、曖昧なら `.gomi` declarationへfallbackした。wave84 lane Cのgoast dogfoodでは、cross-package probe 8件中7件がfallbackになった。go/ast mirrorでは `x` / `value` / `slash` / `from` の同名fieldをsibling node typeが普通に持つため、一意性fallbackは実害だった。

## Decision

record fieldとnamed variant payload slotの `KindField` symbolに、宣言するowner typeのsymbolを持たせる。anonymous record type expressionのfieldやGo struct fieldなどownerを持たないsymbolではnilのままとする。

dependency `.gomi` からimplementation `.gom` へjumpするときは、ownerが一致するtype declaration内だけでfield名を探す。owner内で同名fieldが複数ある場合は従来どおり `.gomi` declarationへfallbackする。ownerを持たないsymbolは後方互換のため、従来のpackage-wide一意性規則を使う。

これはinspectのdefinition jump解決だけのメタデータ配線であり、name resolution・型検査・patternの意味は変えない。

## 採らなかった案

### package-wide一意性fallbackのままにする

不採用。goastではfallbackが通常ケースになり、implementation jumpの価値がほぼ失われた。

### field名だけでなくvariant ownerまで配線する

今回は採らない。owner typeだけでrecord fieldは一意に解決でき、named payload slotも多くの場合解決できる。同一type内の複数variantが同名payload slotを持つ場合だけ `.gomi` fallbackが残るが、wrong targetを避ける判断として十分小さい。必要になればvariant identityを追加する。

## 影響

`gom inspect hover` / `peek-def` で、複数typeが同名fieldを持つdependency packageでも、型が分かっているfield occurrenceからimplementation `.gom` の正しいfield declarationへjumpできる。ownerが取れない・owner内でも曖昧な場合は安全側の `.gomi` fallbackのまま。

## Verification

wave84 lane Eとして、同名 `value` を持つ2つのimported record typeと2つのsum typeで、record literal fieldとconstructor pattern named payloadがimplementation `.gom` の正しいowner declarationへjumpすることを確認した。goast dogfoodではlane Cでfallbackだった7件がすべてimplementation `.gom` の正しいfieldへjumpした。詳細は [検証レポート](../sketch/2026-12-04-wave84-lane-e-field-owner-wiring.md)。
