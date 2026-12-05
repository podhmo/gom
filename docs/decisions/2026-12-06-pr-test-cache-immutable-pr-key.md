# PR test cacheはPR番号keyのimmutable cacheとして保存する

- 状態: 採用（[wave96検証](../sketch/2026-12-06-wave96-lane-c-pr-cache-population-verify.md)）
- 日付: 2026-12-06

## Context

wave95 lane Dで、PR側commandはcacheableでもtest result cache hit率が0であることを確認した。main pushの`-count=1` auditはtest result cacheへ残さず、PR側はcacheを保存しなかったためである。一方、GitHub Actions cacheはbranch scopeで、PR branchから保存できるが、cache entryはimmutableでquotaはrepository全体で10GBしかない。

## Decision

PRのtest shard jobだけ、cache key suffixをmerge SHAではなく`pr-<number>`にして保存する。初回runはmainのrolling cacheをrestoreしつつPR番号keyをsaveする。後続runは同じPR番号keyへexact hitし、cache saveを行わない。lint/experimentsは従来どおりPRで保存せず、main pushのshared rolling cacheと`-count=1` auditも変えない。

## Alternatives

- **merge SHAごとに保存する**: 不採用。実測で1 pushあたりtest shard合計約650MB増え、quotaをcommit数比例で消費する。
- **PRでも保存しない**: 不採用。test result cacheがpopulateされず、wave95 lane Dで観測したhit率0のままである。
- **cross-PR/main seed policyを作る**: 現時点では不採用。同一PR内reuseの範囲で効果とquota境界を確認できたため、共有cache policyを広げない。

## Consequences

- 同一PR内では7/19 packageずつtest result cache hitを確認した
- PRあたりのcache量はtest shard 2件分に固定されるが、初回保存後は更新されない。長命PRではhit率が下がる可能性がある
- cache-input tracking missへのbackstopとして、main pushの`-count=1` auditは残る
