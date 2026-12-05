# wave97 lane C 検証: immutable PR test cacheの実運用効果

- 目的: コード変更を含むsame-PR pushで、immutable PR test cacheのhit率・job wall・quota使用を観測する
- 検証日: 2026-12-06
- 対象: [PR #642](https://github.com/podhmo/gom/pull/642)の初回runと、test assertion追加commit`be55e532`後のsame-PR run

## 観測

| run | shard | cache restore | cached test package | job wall | cache save |
| --- | --- | --- | --- | ---: | --- |
| 初回 | 0/2 | main SHA restore-keyへ部分hit | 0/19 | 57s | `pr-642` keyを新規保存 |
| 初回 | 1/2 | main SHA restore-keyへ部分hit | 0/19 | 57s | `pr-642` keyを新規保存 |
| same-PR再push | 0/2 | `gocache-test-0-...-pr-642`へexact hit | 7/19 | 59s | 新規保存なし |
| same-PR再push | 1/2 | `gocache-test-1-...-pr-642`へexact hit | 7/19 | 58s | 新規保存なし |

same-PR再pushでは`cmd/gom`のtestを変更したため、そのpackage自体は32.2sかけて再実行された。一方で`internal/check`、`internal/core`、`internal/lower`、`internal/resolve`など未変更packageはcache hitした。job wallが大きく下がらなかったのは、変更した`cmd/gom`と既存long poleがcritical pathに残ったためで、exact keyのrestore失敗ではない。

cache entryは`pr-642` shard 0が386.5MB、shard 1が327.5MB。初回作成後、same-PR再pushでは`last_accessed_at`だけが進み、新規entryは増えなかった。`pr-643`も初回でshard 0が384.2MB、shard 1が323.7MB保存された。観測時点のrepo全体では75 entry、約13.1GBだった（既存のmerge-SHA experiment entryも残存）。

## 判断

immutable PR keyは設計どおり動いた。testコード変更後でもGo test cacheはcontent-addressedなので、未変更packageのpartial hitが残り、stalenessによってbenefitが消える状態ではなかった。したがってrefresh policyの追加は不要と判断する。

一方、PRごとに約700MBのentryが残るquota costは実運用で無視できない。cross-PR/main seed policyや保存対象の絞り込みはwave97 lane Cのscope外なので採否せず、次wave候補として残す。
