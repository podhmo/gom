# PR test cacheはtest result entriesだけ保存しbuild artifactsはmain seedへ寄せる

- 状態: 採用（wave98 lane B調査・実装[検証](../sketch/2026-12-06-wave98-lane-b-pr-test-cache-quota-verify.md)）
- 日付: 2026-12-06
- Supersedes: [pr-test-cache-immutable-pr-key](2026-12-06-pr-test-cache-immutable-pr-key.md)の「PR cacheがGOCACHE全体を保存する」部分

## Problem

immutable PR keyで同一PR内のcache増殖は止まったが、PRごとにtest shard 2件分のfull cacheが残る。2026-12-06時点のPR #649ではshard 0が395,815,909 bytes、shard 1が329,439,393 bytesで、1 PRあたり圧縮後約725MBだった。GitHub Actions cache quotaに対して大きく、PR数比例で残る。

## 計測

freshな`GOCACHE` / `GOMODCACHE` / staticcheck cacheでCIと同じ`go test -race -vet=off`をshardごとに実行した。uncompressed sizeは次のとおりだった。

| shard | GOCACHE | GOMODCACHE | staticcheck cache |
| --- | ---: | ---: | ---: |
| 0 | 708MB | 1MB | 0 |
| 1 | 643MB | 1MB | 0 |

したがってPR cacheからGOMODCACHEやstaticcheck cacheを除外しても、ほぼquotaは減らない。支配的なのはGOCACHEであり、その大部分はcompile済みartifactで、test result cache本体は小さい。

Goのtest result cacheはcontent-addressedなGOCACHE内に、test input logと`ok`行で終わるtest outputを小さいtext entryとして保存する。これらのpayloadと、それを指す`-a` index entryだけを抽出すると、shard 0はpayload 29,993,835 bytes / index 17,500 bytes、shard 1はpayload 27,030,975 bytes / index 13,300 bytesだった。gzip tarではそれぞれ約2.7MB / 2.5MBで、1 PRあたり約5.2MBに収まる。

## Decision

PRのtest shardではfull build cacheを保存しない。full build cacheはmain pushが保存するshared rolling cacheをrestoreし、compile済みartifactはcross-PR/main seedから得る。

same-PR reuseが必要なのはtest result entriesなので、PR番号keyのimmutable cacheは残すが、保存対象を`GOCACHE`全体ではなく抽出したtest result entriesだけにする。`scripts/extract-test-cache.py`がtest input log / cached test outputのpayloadと対応するindex entryだけを小さいstaging directoryへ抽出し、後続runではそれを`GOCACHE`へmergeしてから`go test`を実行する。

main push側の`-count=1` race/schedule auditは変えない。lint / experiments / fuzzのcache運用も変えない。

## Alternatives

- **PR cacheからGOMODCACHE/staticcheck cacheだけを外す**: 不採用。両方合わせてもshardあたり1MB程度で、約700MBの問題を解かない。
- **PR cacheをやめてcross-PR/main seedだけにする**: 不採用。未変更packageはmain seedで拾えても、PR内で変更されてから後続pushで変わらなかったpackageのtest resultは残らない。same-PR reuseのbenefitを失う。
- **full GOCACHEの差分cacheを作る**: 不採用。base cacheとのfile差分をrestore後に合成し、save前に再計算する設計ならquotaを削れるが、cache内部layoutへの依存と運用 complexityが大きい。test result entriesだけなら抽出対象をtext entryへ限定でき、小さく単純である。
- **cache keyをbase SHAや日付で共有する**: 不採用。immutable cacheを消せない以上、keyを変えてもfull cacheを保存する限りquotaを押し上げる。PR間共有はcache scopeとinvalidation境界も複雑にする。

## Consequences

- PRあたりのtest shard cacheは圧縮後約725MBから約5.2MBへ減る見込み（約99%削減）
- compile artifactはmain seedに依存する。依存が薄いrunやmain cache eviction直後の初回runではcompile時間が増えうるが、quotaを優先する
- test result entriesの抽出はGo build cacheのfile layoutとtest cache entry形式に依存する。cache keyにGo versionを入れているため、Go更新時は旧entryを参照せず、必要なら抽出器を更新する
- immutable keyなので後続pushで新規entryは増えないが、初回run以降に追加されたtest resultは保存されない。これは従来のimmutable PR cacheと同じ境界である
