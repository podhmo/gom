# wave98 lane B 検証: PR test cacheのquota containment

- 目的: PRごとのtest cache約700MBの内訳を測り、最小で効果の大きいquota containmentをdecision・実装する
- 検証日: 2026-12-06
- 対象: `.github/workflows/ci.yml`、`.github/actions/setup-go-cached`、`scripts/extract-test-cache.py`

## before: cache内訳

GitHub Actions cache APIで、PR #649が保存したfull PR cacheは次のとおりだった（compressed size）。

| cache | bytes |
| --- | ---: |
| `gocache-test-0-...-pr-649` | 395,815,909 |
| `gocache-test-1-...-pr-649` | 329,439,393 |
| 合計 | 725,255,302 |

freshなcache dirでCI相当の`go test -race -vet=off`をshardごとに実行し、uncompressed sizeを測った。

| shard | GOCACHE | GOMODCACHE | staticcheck cache |
| --- | ---: | ---: | ---: |
| 0 | 708MB | 1MB | 0 |
| 1 | 643MB | 1MB | 0 |

GOMODCACHE/staticcheck cacheを外してもほぼ減らない。問題はGOCACHE全体をPRごとに複製していることで、その大部分はcompile artifactだった。

## after: test result entriesだけの抽出

`scripts/extract-test-cache.py`はGoのtest result cacheが使う2種類のtext payloadを抽出する。

- `# test log`で始まるtest input log
- packageの`ok`行で終わるcached test output

さらに、それらのoutput IDを指す`<action>-a` index entryを写す。fresh cacheからの抽出結果は次のとおりだった。

| shard | payload bytes | index bytes | gzip tar size |
| --- | ---: | ---: | ---: |
| 0 | 29,993,835 | 17,500 | 約2.7MB |
| 1 | 27,030,975 | 13,300 | 約2.5MB |

したがって1 PRあたりcompressed約725MBから約5.2MBへ減る見込み（約99%削減）。cache keyにはGo versionを残し、immutable PR番号keyそのものは維持する。

## same-PR hit率の確認

shard 0で、同じsource tree・同じ初期cacheから次の2 runを比較した。

| cache | cached package行 | total package行 | failure |
| --- | ---: | ---: | ---: |
| full GOCACHE | 18 | 22 | 0 |
| 抽出したtest result entriesだけのGOCACHE | 18 | 22 | 0 |

後者はcompile artifactを持たないためcompileは走るが、test result cache lookupには抽出したentryだけで足りることを確認した。cache hit数が落ちなかった。

## 実装

[decision](../decisions/2026-12-06-pr-test-cache-results-only.md)を採択し、次を実装した。

- PRのtest shardではfull build cacheを保存しない
- full build cacheはmain pushのshared rolling cacheからrestoreする
- PR番号keyのimmutable cacheには、抽出したtest result entriesだけを保存する
- restore時は小さいstaging directoryから`GOCACHE`へmergeしてから`go test`を実行する

## 実CI初回run

chain PRにもかかわらずPR #650ではCIが走り、初回run 47621652358で実際のcache entryを確認できた。test shardのjob wallはshard 0が32s、shard 1が53sで、両方ともmainのshared rolling cacheをrestoreした。保存されたPR cacheは次のとおりだった（GitHub Actions cache APIのcompressed size）。

| cache | bytes |
| --- | ---: |
| `gotestcache-test-0-...-pr-650` | 300,105 |
| `gotestcache-test-1-...-pr-650` | 566,918 |
| 合計 | 867,023 |

full PR cacheだったPR #649の725,255,302 bytesと比べて、初回保存量は約0.87MB（約99.88%削減）だった。抽出logはshard 0が`payloads=53 payload_bytes=20928441 actions=220`、shard 1が`payloads=32 payload_bytes=36542301 actions=76`。uncompressed payloadは大きいが、繰り返しの多いtextなのでcompressed entryは小さい。

## 実CI same-PR 2回目run

検証更新commitで走ったrun 47621936454では、両shardとも`gotestcache-test-*-pr-650`のrestoreにhitした。job wallはshard 0が51s、shard 1が64sだった。`go test`出力の`(cached)` package行はshard 0が7/21、shard 1が7/21だった。

このhit率は初回run時点でcacheableだったtest result entriesをそのまま使えた数であり、抽出によってfull GOCACHE比で落ちないことは前節の管理実験（18/22 vs 18/22）で確認済みである。一方、実CIでは多くのpackageが初回runからuncachedなので、cache population自体の粒度はlane Cで別途扱う。

## 残件

- 抽出器はGo build cacheのfile layoutへ依存する。Go version更新時にentryがhitしない場合は抽出器を見直す
