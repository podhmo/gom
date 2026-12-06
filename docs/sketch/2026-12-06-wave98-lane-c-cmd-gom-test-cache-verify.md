# wave98 lane C 検証: `cmd/gom` test cache粒度とcritical path

- 目的: `cmd/gom` test packageの時間分布を測り、package分割・test grouping・sharding重み付けのbenefitを判定する
- 検証日: 2026-12-06
- 対象: `cmd/gom`、`scripts/test-shard.sh`、PR #650 run 47621936454

## test時間分布

`GORACE=atexit_sleep_ms=0 go test -race -vet=off -count=1 -v -json ./cmd/gom`で計測した。package pass eventは9.703s、standaloneのrepeatはwall 11.92s / user 29.16s / sys 10.95s / package output 11.191sだった。`go test ./...`内ではCPU contentionで39.554sまで伸びた。PR #650 same-PR runのshard 1では14.494sだった。

top-level testは248件で、elapsed合計は27.17sだった。分布は次のとおり。

| elapsed | tests | sum |
| --- | ---: | ---: |
| <0.1s | 198 | 2.28s |
| 0.1–0.5s | 38 | 10.11s |
| 0.5–1s | 7 | 4.59s |
| 1–2s | 3 | 3.52s |
| 2–5s | 2 | 6.67s |

長い順の先頭は`TestEndToEnd_GoCallsGom` 4.480s、`TestEndToEnd_RealWorldPrograms` 2.190s、`TestTestGoFlagPassthrough` 1.290s、`TestEndToEnd_MultifilePackage` 1.150s、`TestTestSnapshotUpdate` 1.080sだった。これらは既に`T.Parallel`で、tailを直列化する簡単な修正では縮まない。

fileごとのelapsed合計は`test_test.go` 6.85s、`cli_test.go` 4.85s、`run_test.go` 4.69s、`gocall_test.go` 4.48s、`realworld_test.go` 2.19sだった。`cli_test.go`の132 testだけを`-run`で選んだ場合はwall 1.78s / package output 1.241sで、全件の約12sよりかなり短い。

## test groupingのcache粒度

同じpackage内で`go test -run`によるgroupへ分けてもcache粒度は細かくならない。Goのtest cacheはtest binary単位で効き、同じpackageの全test fileがそのbinaryへ入るためである。

実験として`TestUsageListsAllSubcommands`だけを対象にしたcache entryを作り、無関係な`gocall_test.go`へ`var cacheGroupingProbeTemporary = 1`を足した。

| tree | result |
| --- | --- |
| 元のtree | `(cached)` |
| 無関係なtest fileを変更 | 0.052sで再実行 |
| 元へ戻したtree | `(cached)` |

したがって、同じpackage内でtestを複数groupへ分けても、どれか1つのtest fileを変えると全groupのcacheが落ちる。test groupingは採用しない。

## package分割の上限benefit

package自体を分ければtest binaryも分かれる。上限として、`cli_test.go`だけの変更で他の長いtestがcachedになるなら、`cmd/gom`のwallは約12sから約1.8sまで下がりうる。

ただし直近履歴（2026-11-15以降、`cmd/gom`に触れた126 commit）では次のとおりだった。

| commit種別 | count |
| --- | ---: |
| production+test | 74 |
| productionのみ | 17 |
| testのみ | 35 |

testのみ35件の内訳は`cli_test.go`単独15件、`gocall_test.go`単独9件、複数file3件、その他単独8件だった。`cli_test.go`単独では大きいbenefitがある一方、`gocall_test.go`単独では最長test自身を実行するのでbenefitは小さい。production変更を含む91/126件では、compiler本体の変更がtest binaryとruntime inputを無効化するためpackage分割ではほぼbenefitが出ない。

また現状のtestは`cmd/gom` main packageの未公開`run`/`invoke`を直接使う。package分割には、CLI本体をimport可能なinternal packageへ移す大きな構造変更か、testを外部process/公開surfaceへ書き換える変更が必要である。得られるのが主にtest-only commitの一部分だけなので、構造変更costに見合わない。package分割は採用しない。

## sharding重み付け

`scripts/test-shard.sh`の現在weightを展開するとshard 0が85、shard 1が84で、2 shardではほぼ最適に均衡している。PR #650 same-PR runでもshard 1の主要なuncached packageは`cmd/gom` 14.494s、`internal/format` 10.015s、`tutorial` 7.523sで、shard 0にも`internal/build` 21.605sがある。`cmd/gom`を隔離しても他 shard/他 packageがcritical pathへ残り、cache hit時はcached packageの実行時間自体が消えるため、cold CPU時間で重みを動かすbenefitは小さい。sharding重み付けも変更しない。

## 結論

test grouping、package分割、sharding重み付けはいずれも不採用とする。詳細は[decision](../decisions/2026-12-06-cmd-gom-test-cache-split-rejected.md)。

## 残件

- PR #650 same-PR runでは`(cached)`が7/21 packageに留まった。これはlane Bの抽出ではなく、初回run時点でcacheable entryが少ない別問題である。`cmd/gom`はlocalではrepeat runが`(cached)`になるため、CIでのcache population条件は今後必要なら別laneで調べる
