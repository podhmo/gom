# wave76 prompts

- 日付: 2026-12-02
- 状態: 草案（採否インタビュー前）
- 入力: [wave75 round](2026-12-02-wave75-round.md)、[open-questions](../open-questions.md)、[TODO](../../TODO.md)

## I2. `gom ide` dependency `.gomi` navigationをdogfoodし次のboundaryを決める（小〜中・調査中心）

wave75 lane Iで入れた hover/peek-def `.gomi` definitionを、repo内exampleと実際の編集シナリオで使う。definition表示の精度、module layout、interface freshness、位置ずれの観測を集め、次に implementation `.gom` jump / reference index / rename / workspace search のどれを扱うか、あるいはdogfood不足で保留にするかを決める。大きなreference index実装はこのlaneに含めない。

## M. nested位置のmethod-bearing interface representationを調査する（中〜大・調査/decision）

wave75 lane A2でgeneric validationを拡張しない理由になった論点。`List GoError`、tuple payloadの外側、Go struct field、slice/map/pointer/channel要素など nested位置でnilable interfaceを `Option` として表すか、現行bare mappingを維持するかを調査する。import mapping、`.gomi` 表現、emitされるelement-wise conversion有無、後方互換への影響を整理し、採用/非採用のdecisionまで行う。実装はscope外。

## T. `gom fix` sibling `.gom` resolutionとbuild tag境界を決める（小〜中・調査/decision）

wave62 lane Aで残った open question。異なるbuild tagの sibling `.gom` で同名binderが意図的に衝突し得る場合、name resolutionへ含める規則をどうするか決める。現行挙動のfixture probe、Go側のpackage semantics、fix write allowlistとの関係を整理する。実装は採用内容が小さい場合のみ。

## U. UTF-16 diagnostic position helperのdead APIを残すか決める（小）

production callerのないUTF-16 conversion helperについて、将来LSP復帰に備えて残すか、使われるまで削除するかを決める。残すならテストと所有方針を明確化し、削除なら小さく実装する。

## E3. rotation/allocation中心のbenchmark baselineを取り直す（小〜中・計測のみ）

wave75 lane E2で整えたmethodologyを使い、fixed inputではなくshuffled rotationとallocation込みworkloadを中心に安定したbaselineを記録する。spreadが小さい形状で構造的退行が見えるかだけを判断し、見えた場合でもtuning実装は次wave以降へ分ける。CI閾値・大規模suite恒久化・memory profileは引き続き入れない。

## 実行上の注意

wave75と同じく単一セッション直列。1 lane = 1 branch = 1 PR。前 lane未mergeなら chainして積み、GitHub stacked PRsの規範に従う。mergeはpodhmo。採否インタビューで laneと順序を確定してから開始する。
