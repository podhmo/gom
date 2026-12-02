# generic container-exposed nilable payload validation は拡張しない

- 状態: 採用
- 日付: 2026-12-02

## 文脈

post-instantiation nilable payload validation は、generic Go callee の type argument を通る raw-view 変換で `Option` provenance が落ち、結果側で method-bearing interface payloadがbare interfaceとして読まれるケースを拒否する。wave73 lane Aで direct `T` / trailing-error `Result` payload、wave74 lane Aで plain multi-resultの direct tuple要素まで扱った。残問は `([]T, error)` のように container内へ type parameterが露出する result shapeへ同じ規則を広げるかだった。

## 決定

container内露出へ post-instantiation provenance validationを拡張しない。対象は direct payload shapeに限定した現行scopeを維持する。

## 理由

`List (Option GoError)` のように、container要素へ explicit `Option` を入れた Gom-facing callback resultは `Go.funcN` の raw viewを持たない。adapter は container要素の深い変換を emit しないため、この形は validation に到達する前に E0510（no Go representation）で拒否される。したがって generic type argument inferenceがcontainer内で `Option` provenanceを落とす reachable pathはない。

一方 `List GoError` のような intentionalなbare elementは変換できる。しかし import mappingも nested位置の method-bearing interfaceを `Option` で包まない現行契約では、この形には最初から失われる `Option` provenanceがない。post-instantiation validationは provenance lossを防ぐ規則なので、ここへ適用すると provenanceのない intentionalなbare containerまで新たに拒否するだけになる。

nested位置の method-bearing interfaceを `Option` として表すかは、generic validationとは別の大きな import mapping / boundary representation設計である。それを決めるまでは container内露出をこの validationの対象にしない。

## 検証

[wave75 lane A2検証](../sketch/2026-12-02-wave75-lane-a2-container-nilable-payload-verify.md)。`E0510_go_func_generic_slice_option_payload` は nested `Option` containerが no Go representationで拒否されることを、`ok_go_func_generic_slice_bare_payload` は intentionalなbare `GoError` elementが従来どおり通ることを固定する。
