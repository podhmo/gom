# Go互換宣言面は `.gom` へ広げず adapter 層へ置く

- 状態: 採用
- 日付: 2026-12-03

## 決定

Go interface declaration、unexported marker method、uppercase exported const/function、exact 1-field struct representationのために、`.gom` の直接宣言面を v0.1 へ追加しない。Go exact API compatibility が必要な境界では、idiomaticな `.gom` coreとhandwritten/generated Go adapterを分ける。case-based visibility不採用decisionは維持する。

## 理由

wave76 lane G1の監査では、これら4件はいずれも exact drop-in Go API compatibility の要求だった。`gom_node` markerはGom coreの表現を歪めるが、adapter conversionでは無視でき、stdlib `go/ast` shapeへ復元できていた。uppercase constantsやmarker methodsもshim/adapterで供給可能だった。一方、`.gom`へ限定的なuppercase exportやinterface宣言を入れると、constructor/namespace/`.gomi`所有モデルへ影響し、case-based visibility不採用の根拠を実質的に再開する。adapterのtable maintenance costはあるが、言語意味を広げるcostより小さい。

## 却下した案

- uppercase exported declarationだけ認める案: constructorとの衝突と`.gomi` visibility規則の例外化が要る
- Go interface宣言専用構文を足す案: exact Go API互換のためだけに型宣言とmethod setの正を複雑化する
- 1-field recordのemit optionだけ足す案: adapterで復元可能な実害に対し公開仕様を増やす割に合わない

## 検証

[wave76 lane G3検証](../sketch/2026-12-03-wave76-lane-g3-declaration-surface-verify.md)
