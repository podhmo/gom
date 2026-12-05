# wave96 lane C 検証: PR test cache population

- 目的: PR runでtest result cacheを保存し、同じPRの後続runでreuseできるか確認する
- 検証日: 2026-12-06
- 対象: [PR #637](https://github.com/podhmo/gom/pull/637)

## 観測

最初の実験ではmerge SHA keyを使い、PR runごとにtest shard 2件・合計約650MBのcache entryが増えた。これはquotaコストが大きいため、PR番号をsuffixにするimmutable keyへ修正した。

| run/job | restored key | cached/total | test出力時間合計 | job wall | save |
| --- | --- | ---: | ---: | ---: | --- |
| 初回 shard 0/2 (`145736146933`) | main `343144db...` | 0/19 | 55.6s | 50s | yes |
| 初回 shard 1/2 (`145736146878`) | main `343144db...` | 0/19 | 94.9s | 61s | yes |
| merge SHA reuse shard 0/2 (`145736669314`) | merge SHA `db30d7a8...` | 7/19 | 41.8s | 46s | yes |
| merge SHA reuse shard 1/2 (`145736669495`) | merge SHA `db30d7a8...` | 7/19 | 66.8s | 81s | yes |
| immutable key shard 0/2 (`145738523162`) | `gocache-test-0-...-pr-637` | 7/19 | 48.4s | 48s | no |
| immutable key shard 1/2 (`145738523575`) | `gocache-test-1-...-pr-637` | 7/19 | 68.7s | 79s | no |

immutable key確認では、両shardが`gocache-test-*-pr-637`をexact restoreし、`save build cache` step自体が出なかった。これはexact hit時に再保存しない条件が効いていることを示す。

## 解釈

cache population自体は成功し、同一PR内で7/19 packageずつtest result cache hitした。hitしないpackageはcompiler/integration系の重いtestへ偏っており、test出力時間は減るがjob wallはrunner差・build cache状況に左右される。immutable keyはPRごとのcache量を2 shard分へ固定する代わりに、初回保存後はcache内容を更新しない。長命PRでは古いtest結果のreuse比率が下がるが、10GB quotaをcommit数比例で消費しないことを優先する。

実験で生成した旧merge SHA keyは権限上この環境から削除できなかった。immutable key運用では参照されず、GitHub cacheの未使用expireに任せる。
