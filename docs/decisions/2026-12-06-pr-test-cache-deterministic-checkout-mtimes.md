# PR test cacheのcheckout mtimeをcontent-derived deterministic値へ正規化する

- 状態: 採用（wave99 lane C調査・実装。[検証](../sketch/2026-12-06-wave99-lane-c-test-cache-population-verify.md)）
- 日付: 2026-12-06

## Problem

wave98 lane BでPR test cacheをtest result entriesだけへ小さくしたが、same-PR runでも`(cached)`になるpackageはshard 1で7/19程度に留まった。`cmd/gom`を含む重いpackageはlocal repeatではcacheableなので、entry生成やreuseがCI条件で崩れている。

## Investigation

Goのtest cache入力は`open`/`stat`したfileについてcontentではなくsize・mode・mtimeをhashする。同じ内容・同じsizeでもmtimeだけを変えると再実行になり、nanosecondまで戻すと再び`(cached)`になることを最小moduleで確認した。fresh checkoutは全fileのmtimeを毎回書き換えるため、repo内fileを読むtestのinput IDはrunごとに変わる。fileを読まないpureなpackageだけがsame-PR cacheへhitしていた分布と一致する。

mtimeを正規化したcontrolled shard 1実験では、同一treeで全fileを一旦touchしてから再度正規化すると、19 test package中15 packageが`(cached)`になった。残る`tutorial`、`internal/format`、`internal/testbin`、`skills`は単独repeatでは`(cached)`になるが、shard内並行実行では他packageがrepo内generated fileを作成・復元する間にrepo walkやmodule input読み取りを行うため、transientなdirectory/file状態をinput IDへ拾って再実行になる。

## Decision

PR test shardでは、checkout後・test前に`scripts/normalize-checkout-mtimes.py`を実行し、repo内fileのmtimeをcontent-derived deterministic値へ揃える。fileはcontent hashからmtimeを決める。directoryはdirect entryの名前・種別から決め、deep file変更で全parent directoryが無効化されないようにする。timestampは過去20年以内へ写像し、fresh checkout直後のfileがGoの`file too new`判定へ入らないようにする。

root `.git`はtest対象のsource inputではないため固定mtimeへ揃える。これはrepo rootを`open`したときのdirectory entry列挙がcheckoutごとのgit metadata mtimeを拾わないようにするためである。testがgit metadataそのものを読む運用はない。

## Alternatives

- **不採用（調査だけで終える）**: 不採用。checkout mtimeが主因で、小さいCI-onlyの正規化で重い`cmd/gom`を含むhit率が改善した。
- **全fileを同一の固定mtimeにする**: 不採用。同じsizeのcontent変更でmtimeが変わらず、古いtest resultを再利用しうる。
- **fileごとの最終commit時刻をrestoreする**: 不採用。内容ではなくgit履歴へ依存し、同じ内容へ戻したfileとcommit時刻の対応づけが複雑である。content-derived値のほうが小さく、cache入力として直接正しい。
- **`-p 1`でpackageを直列化する**: 不採用。残り4 packageのtransient inputは減らせる可能性があるが、初回runのwall timeを悪化させる。まずmtime正規化のbenefitを採り、並行干渉は別問題として残す。

## Consequences

- same-PR cacheはfile内容が同じならfresh checkoutでもhitし、same-size content変更ではmtimeが変わる
- directory mtimeはdirect entry境界で決まる。deep file変更は、そのfileや直接parentを実際に読んだtestでは無効化されるが、repo rootを読むだけのtestを必要以上に無効化しない
- `.git` metadataの変更はtest cache入力から見えない。source/testdataの correctnessには影響しない
- `tutorial`、`internal/format`、`internal/testbin`、`skills`はshard内並行干渉で再実行されうる。これはmtime正規化とは別の残件である
- CIのみでmtimeを変える。local開発treeのmtime semanticsは変えない
