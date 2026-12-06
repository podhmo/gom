# `cmd/gom` test cache分割とsharding重み付けはbenefit不足のため採用しない

- 状態: 採用（wave98 lane C計測 — 分割・grouping・重み付けは不採用、[検証](../sketch/2026-12-06-wave98-lane-c-cmd-gom-test-cache-verify.md)）
- 日付: 2026-12-06
- 関連: [pr-test-cache-results-only](2026-12-06-pr-test-cache-results-only.md)、[race-target-split-rejected](2026-12-06-race-target-split-rejected.md)

## Context

same-PR cache hit後も`cmd/gom`がcritical pathへ残ることがあるため、wave98 lane Cではpackage分割、test grouping、sharding重み付けのbenefitを測った。

`cmd/gom`はstandaloneで約12s、`go test ./...`内のCPU contention下では約40sまで伸びる。一方でtest時間は長尾ではなく、最長testの`TestEndToEnd_GoCallsGom`が4.48s、長いtestは既に`T.Parallel`だった。

## Decision

`cmd/gom` test packageの分割、同じpackage内でのtest grouping、sharding重み付けはいずれも採用しない。現行の単一packageと均衡済みの2 shardを維持する。

理由は3つある。

1. 同じpackage内のtest groupingはcache粒度を細かくできない。Goのtest cacheはtest binary単位で効き、無関係なtest fileへbinaryへ影響する変更を足すと、対象testだけのcache entryも再実行へ落ちることを確認した。
2. package分割の上限benefitはあるが適用範囲が狭い。`cli_test.go`だけなら約12sから約1.8sまで下がりうる一方、直近126 commitのうちproductionを含む変更は91件で、これらはcompiler本体の変更により分割後も広く無効化される。test-onlyでも`gocall_test.go`のように最長testを含むfileではbenefitが小さい。
3. 現行のshard weightは85対84で均衡している。`cmd/gom`を隔離しても`internal/build`や`internal/format`が残り、cache hit時はcached packageの実行時間が消えるため、cold CPU時間へ合わせた重み変更は効かない。

## Consequences

- `cmd/gom`のtest file分割やCLI本体のinternal package化は行わない
- `scripts/test-shard.sh`のweightは変更しない
- same-PR runでcacheable entry自体が少ない問題は独立した課題として残す。package分割より先に、CIでのcache population条件を調べる方が効く可能性が高い
- 将来再検討する場合は、test-only変更の頻度ではなく、実CIのwall削減をcache hit分布つきで測ること
