# wave76 lane G3 declaration surface 検証

- 日付: 2026-12-03
- lane: wave76 G3

## 結論

`.gom` の直接宣言面は広げない。Go exact API compatibilityはadapter層で引き受ける。実装は lane scope どおり対象外。

## 根拠

lane G1の実コード監査で、interface/marker method/uppercase export/1-field structの不足はexact drop-in adapterの要求として現れ、idiomatic coreの要求としては現れなかった。reflection adapterは`gom_node` marker付きrecordをstdlib structへ変換できており、exact shapeの責務はadapter側に置ける。

## 後続

manual variant tableやadapter boilerplateの削減は、宣言面拡張ではなくADT runtime metadata / adapter generation の論点としてG4へ引き継ぐ。

## checks

調査/decisionのみ。repo共通の `gofmt -l .` / `go vet ./...` / `go test ./...` はchained branch上で実施しpass。
