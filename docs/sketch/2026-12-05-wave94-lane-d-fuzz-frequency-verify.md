# wave94 lane D 検証: fuzz advisoryの実行頻度

- 目的: PRごと・main push・定期実行のどこでfuzz advisoryを回すか決める
- 検証日: 2026-12-05
- 決定: [fuzz-advisory-frequency](../decisions/2026-12-05-fuzz-advisory-frequency.md)

## 証拠

GitHub Actions APIで2026-12-05 04:41-14:22 UTCの直近80 CI runsを集計した。

- pull_request fuzz job: 354件、平均約44s/job。5 target分で1 PR runあたり約220 runner秒
- push fuzz job: 45件、平均約40s/job
- 非成功はcancelledのみで、失敗による新規findingはなかった
- `fuzz-finding` labelのissueは#11/#12の2件だけで、両方とも2026-11-04のmain push runで起票され、同日にcloseされた
- repo visibilityはpublic。直接課金はないが、runner時間とqueue pressureは残る

## 判断

PR runはissue起票もなく、main merge後すぐ同じbounded fuzzが走るため、直近の観測では早期発見価値に対してrunner時間が大きい。stacked PRでは同系統の変更に複数のfuzz matrixが乗りやすい。週次scheduleならpushのない期間のrandom探索を小さいcostで残せる。

したがって、既定実行はmain push + 週次scheduleへ絞り、PR既定実行はやめる判断とした。`FUZZTIME=25s`は維持する。

## 実施状況

このlaneは調査laneであり、workflow変更は行っていない。実装時の条件はdecisionへ記録した。

## 検証

- `gh issue list --label fuzz-finding --state all`
- `gh run list --workflow ci.yml --limit 80`
- `gh api repos/podhmo/gom/actions/runs/<id>/jobs`によるjob duration/conclusion集計
- `gh repo view --json visibility,isPrivate`
