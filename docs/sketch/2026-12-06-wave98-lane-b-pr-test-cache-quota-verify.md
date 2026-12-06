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

## 残件

- このlaneはlane A未mergeのchain PRなのでGitHub Actions CIはbase main向けにならず、実際のGitHub Actions cache entryをこのPRでは観測できない。merge後のbase-main PRで、保存entry sizeとsame-PR hit率を実測確認する
- 抽出器はGo build cacheのfile layoutへ依存する。Go version更新時にentryがhitしない場合は抽出器を見直す
