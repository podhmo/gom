# wave95 lane D 検証: PR test result cache実効

- 目的: wave94 lane A merge後の実PR CIでtest result cache hit率とmiss原因を確認する
- 検証日: 2026-12-06
- 対象run: [PR #629](https://github.com/podhmo/gom/pull/629)の`go test -race` shards

## 観測

PR #629のtest jobsはrolling build cacheを復元していたが、test result cache hitは0だった。

| job | packages | cached | restored key | job先頭〜末尾 |
| --- | ---: | ---: | --- | --- |
| shard 0/2 (`145723833605`) | 19 | 0 | `gocache-test-0-...-b01d0faf...` | 15:25:32〜15:26:25 UTC |
| shard 1/2 (`145723833952`) | 19 | 0 | `gocache-test-1-...-b01d0faf...` | 15:25:32〜15:26:31 UTC |

`internal/tool/decisionsdoc`のようにlane B変更へ直接依存しないpackageもhitしていないため、単に変更影響が広かっただけではない。

## 原因切り分け

主因はinput tracking missではなくcache population境界である。main push側はauditのため`go test -race -count=1`を使うが、Goのtest result cacheは`-count=1` runをcacheへ残さない。PRはcacheへ書けても保存しないため、次PRへ伝わるtest result cache entryが作られない。rolling build cache自体は復元できている。

local確認:

- fresh `GOCACHE`で`go test -count=1 ./internal/pattern`を先に実行すると、次の`go test ./internal/pattern`は`(cached)`にならない
- cacheable commandを一度実行すると、次の`go test -race -vet=off ./internal/pattern`は`(cached)`になる

## 結論

wave94 lane Aのworkflowだけでは実効がない。input tracking漏れの証拠は見つからず、このlaneではinput trackingを修正しない。`-count=1` auditとcache populationを両立するworkflow/policyが必要だが、これはlane Dの範囲外なのでopen questionへ残す。
