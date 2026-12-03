# goimportのdecoded export dataはmodule pool単位に留めprocess-wide共有は採用しない

- 状態: 採用（prototype計測済み、検証: [sketch](../sketch/2026-12-03-wave82-lane-e-goimport-decode-sharing-verify.md)）
- 日付: 2026-12-03
- 関連: [golist-export-cache](2026-11-18-golist-export-cache.md)、[goimport-subprocess-batching](2026-11-24-goimport-subprocess-batching.md)

## Problem

`go list -export` のsubprocessとfile cacheは既に最適化しているが、export dataのdecode自体は `importer.ForCompiler` 内部で行われる。大きなbuildで複数のgoimport Loaderが同じstdlib archiveをdecodeすると、process内CPU hotspotになりうる。

## Decision

decoded type identityをprocess-wideで共有する仕組みは採用しない。現行の「1 module context = 1 goimport Loader」poolを維持し、同一module内のdirectory compileでdecodeを共有する範囲に留める。

将来multi-module buildのprofileでdecode costが実害として出た場合に限り、resolution contextとexport file freshnessを1 compile generationでfreezeする設計を別途検討する。

## 採らなかった案

### decoded package/typeをprocess-wide cacheする

`importer.ForCompiler` のlookupはexport data readerを返すだけで、decode後の `*types.Package` を外から差し替えるhookはない。shared importerを使えば同一pathのtype identityは保てるが、importer内部cacheには freshness generationやevictionがない。moduleごとに `replace` / workspace / build flagsが変わりうるため、pathだけではdecoded packageの意味を key できない。

stdlibだけならtoolchain内では不変に見えるが、module packageのexport dataはstdlib typeを参照し、gc importerは依存をそのimporter session内で解決する。stdlib専用importerとmodule専用importerを混ぜると、依存type identityが分かれて同じ `time.Time` などが一致しなくなる危険がある。安全にやるにはcompile開始時に全resolution contextとexport file stateをfreezeし、generationごとにshared importerを切り替える必要がある。

### reader cacheだけ共有する

export file pathのcacheは既にprocess-spanning file cacheで行っている。reader自体を共有してもdecodeは各importerがやり直すため、今回のhotspotには効かない。

## 影響

- 同一module内の複数directoryでは従来どおりloader poolがdecodeを共有する
- module contextをまたぐ場合はtype identityとfreshnessを守るためdecodeを共有しない
- 実装変更はしない。`go list` subprocess削減は既存のexportCache / prefetch batchingが担う

## Verification

マイクロprototypeでは、10 packageを20回importする独立importerが約147–160ms、shared importerが約7–9msで、decode自体は繰り返すと大きなcostになりうることを確認した。一方、現行CLI compileはmodule contextごとにLoaderをpoolしており、通常のsingle-module buildではこの重複は既に発生しない。安全性の制約と効果範囲を比較し、process-wide共有は採用しない。詳細は [検証レポート](../sketch/2026-12-03-wave82-lane-e-goimport-decode-sharing-verify.md)。
