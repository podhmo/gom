# wave99 lane C 検証: PR test cache population率低下

- 目的: extracted test result cache restoreがhitしても`(cached)` packageが少ない原因を、input log・package分布・local/CI差・mtime/env差から特定する
- 検証日: 2026-12-06
- 対象: PR #650 run 47621936454、shard 1、controlled local cache

## 観測

PR #650 same-PR runのshard 1では`(cached)`だったのは`internal/check`、`internal/core`、`internal/lower`、`internal/resolve`、`rt`、`stdlib/cmp`、`stdlib/option`の7/19 test packageだった。`cmd/gom` 14.494s、`internal/format` 10.015s、`tutorial` 7.523sなどは再実行だった。

一方、同じworking treeを変えないlocal repeatでは`cmd/gom`を含む多くのpackageが`(cached)`になった。したがってtest自体に非cacheableな乱数出力があるわけではない。

## Go test cacheのinput semantics

Go 1.27の`cmd/go/internal/test`はtestlog中の`open`/`stat`について、file contentではなく`Size`・`Mode`・`ModTime`をhashする。fresh checkoutはrunごとに全fileのmtimeを変えるため、repo内fileを読むtestはsame-PRでもinput IDが変わる。

最小moduleで確認した。

| tree状態 | result |
| --- | --- |
| 初回 | `ok ... 0.002s` |
| 直後repeat | `ok ... (cached)` |
| content/sizeを変えずmtimeだけ変更 | `ok ... 0.002s` |
| mtimeをnanosecondまで復元 | `ok ... (cached)` |

raceの有無やenv差を追う前に、このmtime差がhit分布を説明する。pureなpackageだけがCIでhitし、repo fileを読む重いE2Eがmissしていたためである。

## deterministic mtimeのcontrolled実験

`scripts/normalize-checkout-mtimes.py`でfile mtimeをcontent-derived deterministic値へ揃え、test result entriesだけを除いたwarm build cacheを使ってshard 1を2回実行した。2回目前には全fileを一旦touchし、fresh checkout相当のmtime乱れを作ってから再正規化した。tree内容は2回とも同じである。

2回目は19 test package中15 packageが`(cached)`になった。特に`cmd/gom`、`examples/gist-cli`、`internal/fuzzutil`、`internal/diag`がhitした。再実行されたのは`tutorial`、`internal/format`、`internal/testbin`、`skills`だった。

この4 packageは単独repeatではいずれも`(cached)`になることを確認した。したがってmtime正規化後も残るmissは、shard内並行実行のtransient repo状態である。`tutorial`はgenerated `main.go` / `main__internal_test.go`をin-place生成・復元し、`internal/testbin`と`skills`はrepo treeをwalkする。別packageの生成・復元と同時に走ると、directory entryやgenerated fileのtransient状態をinput IDへ拾う。

## 採用した最小修正

PR test shardでcheckout後・test前にmtime正規化を行う。fileはcontent hash、directoryはdirect entry境界のdigest、mtimeは過去20年の範囲へ写像する。root `.git`はsource inputではないので固定mtimeとする。

詳細とalternativeは[decision](../decisions/2026-12-06-pr-test-cache-deterministic-checkout-mtimes.md)。

## 残件

`tutorial`、`internal/format`、`internal/testbin`、`skills`のshard内並行干渉は残る。conditional restoreや生成fileのrepo外隔離、repo walk対象の縮小、`-p`調整のbenefitは別laneで評価する。
