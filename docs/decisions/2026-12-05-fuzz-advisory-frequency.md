# fuzz advisoryはmain pushと週次scheduleへ絞りPRごとの実行をやめる

- 状態: 採用（wave94 lane D調査 + wave95 lane A workflow反映、[検証](../sketch/2026-12-05-wave94-lane-d-fuzz-frequency-verify.md)）
- 日付: 2026-12-05

## Context

bounded fuzzは`continue-on-error`のadvisoryであり、失敗は「新規bug classの発見」を意味する。main pushでは`fuzz-finding` issueを自動起票するが、PRではtokenとdedup channelの制約から起票しない。1 target 1 runner化でwall timeはtargetあたり約25s + setupに下がった一方、5 target並列なので1 CI runあたりのrunner時間は変わらず消費する。stacked PRを多用するwave運用では、同じ系統の変更に対して複数PRがそれぞれfuzz matrixを起動しやすい。

## Investigation

2026-12-05 04:41-14:22 UTCの直近80 CI runsを対象にjobを集計した。354個のpull_request fuzz jobの平均は約44s/jobで、5 jobそろったPR runあたり約220 runner秒だった。同じ期間のpush fuzz jobは45個で平均約40s/jobだった。失敗は観測されず、非成功はcancelledのみだった。

自動起票された`fuzz-finding` issueは2026-11-04の2件だけで、両方ともmain push run由来だった。2026-11-04以降、issue化された新規findingはない。repoはpublicなのでGitHub-hosted runnerの直接課金はないが、runner時間とqueue pressureは無視できない。特にPRではissue起票もないため、25sのbounded runが稀に失敗しても主な通知経路はjob一覧を人が見ることになる。

## Decision

fuzz advisoryの既定実行は **main pushと週次schedule** に絞る。`pull_request`では既定では実行しない。`FUZZTIME=25s`は維持し、実行回数ではなくrunあたりの探索時間を削る方法は取らない。

実装するときの契約:

1. workflowのfuzz matrixを`push`と`schedule`で動く形にし、`pull_request`ではskipする
2. issue起票条件をmain pushだけでなくscheduleにも広げる。scheduleには人が即座にログを見ない前提なので、起票できなければsignalを失う
3. PRマージ前に追加信号が必要な高risk変更では、ローカル`make check-fuzz`またはmanual dispatchを使う。manual dispatchを足す場合もissue起票はpush/scheduleに限定し、dedup channelを増やさない
4. 頻度削減後にmain/scheduleでfindingが続発する、またはPRでだけ再現するclassが観測されたらPR実行を再評価する

## Alternatives

- **現行維持（PR+main）**: 不採用。直近70 PR runs相当でfindingなし、main pushとの時間差も小さい。stacked PRでは同じ探索を重複実行するcostが大きい。
- **main pushのみ**: 有力だが不採用。コード変更がない期間のfuzzing価値は小さい一方、週1回程度ならrunner costも小さく、bounded fuzzのrandom探索で漏れたlatent bugを拾う余地を残せる。
- **PR/mainを維持し`FUZZTIME`を短くする**: 不採用。すでに25sと短く、さらに短くすると新規classの検出確率を下げる。costは回数側で削る。
- **PRでもissue起票する**: 不採用。fork PR tokenとdedup channelの複雑さが増え、advisoryの運用costが上がる。

## Consequences

- wave95 lane Aで`.github/workflows/ci.yml`へ反映した。週次scheduleはfuzz matrixだけを実行し、test/lint/experimentsはpush/PRに残す
- PR CIのrunner時間は5 target × 約40-45s分減る見込み。main merge直後のpushでは従来どおりbounded fuzzが走り、週次scheduleがpushのない期間を補う
- `fuzz-finding` issueとknownBugs registryのlifecycleは変えない
