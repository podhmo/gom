# wave77 prompts

- 日付: 2026-12-03
- 状態: lane B1/P2/P3/R1/R2/C1 採択済み（2026-12-03、実行順 B1 → P2 → P3 → R1 → R2 → C1）
- 入力: [wave76 round](2026-12-03-wave76-round.md)、[open-questions](../open-questions.md)、[TODO](../../TODO.md)、[implementation-gaps](../implementation-gaps.md)

## B1. `gom info` のADT payload括弧落ちを直す（小・bug）

`GOMI-PTR-PAYLOAD`。`type X = | A (Ptr Y)`が`.gomi` draftで`| A Ptr Y`になり、出力自体がE0401になる。型表示の precedence/atom 判定を修正し、`.gomi`出力のround-trip testまたはspec fixtureを足す。明確なbugなので最優先候補。

## P2. shallow `List T` ↔ `Go.Slice T` のGom宣言要素対応（中・実装）

`GOAST-2`。`Ptr <Gom type>`や宣言型を要素に持つ場合でも、要素型が同じGom型ならcompiler-owned copy conversionを許す。nested conversionや要素coercionは入れない。spec fixture、golden、Go→Gom/Gom→Go双方のtestが必要。

## P3. `Go.Slice.append` / `Go.Map.entries` を実装する（中・実装）

`GOAST-3`。Go builtin/rangeが必要なgeneric operationをcompiler-owned操作面へ足す。entries順序はunspecifiedとしてspec/guideへ明記する。P2と独立だが、両方を入れるとgoast系のextern shimを多く消せる。

## R1. cyclic function typeをprototype付きで決める（中〜大・調査/decision）

go/ast visitorの`Option Node -> Option Visitor`相当を`Go.Any`なしで書けるかを調べる。Go emitted named func typeで表現できるか、cyclic type alias rejectionの例外を型検査へ入れられるか、recursively defined typeの扱いと無限展開を避ける規則をprototypeする。採用実装までは行わずdecision候補を確定する。

## R2. ADT metadata / generated adapter supportの層を決める（中〜大・調査/decision）

reverse adapterの全件variant tableとmanual `Option` runtime instantiationを減らすため、compiler-generated metadata、typed adapter generation、runtime reflection supportのどれを採るか決める。`reflect`本格対応とは分け、generated adapterの保守性問題として扱う。採用実装はscope外。

## C1. panic送出の最小surfaceを決める（小〜中・調査/decision）

invariant violationやunreachableをformatted panicで落とす最小surfaceを持つかを、recoverとは分けて決める。goastでは`scanner_panic_size`だけが観測されたため、需要不足なら非採用でcloseする。既存panic reporting policyや`Panic.install`との境界を明確にする。

## 再評価したがwave77では採用しない候補

- E3 benchmark再測定: rotation/allocation workload中心の安定した差が出るかだけ確認し、 tuningは差が出た場合のみ
- I2 `gom inspect` dogfood: lane Dでrenameした公開面を実利用し、cross-package implementation jump/referencesの需要を再評価
- T `gom fix` build-tag境界: sibling `.gom` resolutionの条件付きpackage構成を決める
- U UTF-16 diagnostic position helperのdead API: 将来LSP用に残すか削除するかを決める

## 実行上の注意

実行順は `B1 → P2 → P3 → R1 → R2 → C1`。1 lane = 1 branch = 1 PR。前lane未mergeならchainして積み、GitHub stacked PRsの規範に従う。mergeはpodhmo。R1/R2/C1はdecisionとledger整理で閉じてよい。v0.1.0 tag/publish/post-tag proxy smokeはwave77 laneではなくpodhmoのrelease gate。
