# wave76 lane G4 mutation/control/runtime 検証

- 日付: 2026-12-03
- lane: wave76 G4

## 結論

mutation/control/runtime論点を以下へ分割した。

| 論点 | 結果 |
| --- | --- |
| immutable rebuild vs record field mutation / mutable builder | general record field mutationは非採用。`Ref`・immutable rebuild・adapterで足りる |
| Go in-place rewrite / node identity | adapter層の責務。coreへ入れない |
| backtracking/error recoveryのbracket/cleanup | 新構文は非採用候補。explicit stateと既存`Scope`で足りる強い反証は出なかった |
| cyclic function type | decision candidateとしてopen question化 |
| ADT variant metadata runtime discovery | adapter generation/metadataのdecision candidateとしてopen question化 |
| panic/recover | recoverは非採用。panic送出だけ低優先度のdecision candidateとしてopen question化 |

## 根拠

lane G1監査で、filtering/mergeはpure rebuildへ移行済み、scanner/parser stateは`Ref`で成立し、parser bailoutはpanic/recoverではなく`nest_bailed` explicit stateで実装されていた。逆にvisitorの`Go.Any`とreverse adapterのexplicit variant tableは局所workaroundではなく型表現/metadataの不足として残った。

## checks

調査/decisionのみ。spec/designのユーザー向け挙動は変えない。docs更新後にrepo共通の `gofmt -l .` / `go vet ./...` / `go test ./...` を実施する。
