# `gom inspect` の次 vertical slice は cross-package implementation jump

- 状態: 採用・実装済み（wave79 lane A）
- 日付: 2026-12-03

## Problem

wave75 lane Iで `gom inspect` は dependency `.gomi` の definition spanを返せるようになった。しかし `.gomi` は公開interfaceの正であり、関数本体やprivate helperを見せない。dogfoodでAPIの型・constructor定義へは辿れる一方、「この依存関数が実際に何をするか」を読む導線が残るかを判断する必要があった。

## Decision

次の `gom inspect` vertical slice は **cross-package implementation jump** とする。dependency packageの `.gom` implementationが利用できるとき、imported symbolのdefinitionを `.gomi` ではなく対応する `.gom` declarationへ辿れるようにする。sourceがない・対応 declarationを特定できない場合は現行の `.gomi` definitionへfallbackする。

このdecisionは方向の採択であり、wave78 lane I2では実装しない。実装laneでは少なくとも `fn` とtype/constructorを対象にし、references・rename・workspace searchはscope外とする。wave79 lane Aで実装済み（[検証](../sketch/2026-12-03-wave79-lane-a-impl-jump-verify.md)）。

## 採らなかった候補

- reference index: compiler identityベースの価値はあるが、全occurrence indexと探索範囲設計が必要で、hover/definitionほど頻繁ではない
- rename: 正確なreferences、shadowing/conflict、複数file編集、rollbackが前提で現時点では重すぎる
- workspace fuzzy search: editor/ripgrepに対するcompiler固有の優位が小さい
- registry doc search: registry/distribution基盤が未確立で、IDE vertical sliceとして独立させにくい

## 根拠

`gom import` loaderはimplementation-import cycle検査のため dependency packageの `.gom` import clausesを既に読み、`dirOf` はmain module / replace / workspace / module cache / vendorをまたいでpackage directoryを解決できる。implementation jumpはdeclaration name mappingとspan抽出を足す vertical sliceに絞れる。

一方 `.gomi` jumpだけでは、repo-local dependencyでも公開signatureまでしか辿れない。API契約確認には十分でも、依存コードの挙動を読むdogfood需要は残る。

## Verification

wave78 lane I2のdogfood観測。詳細は [検証レポート](../sketch/2026-12-03-wave78-lane-i2-inspect-dogfood-verify.md)。
