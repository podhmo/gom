# CI test cache導入を先に設計し race対象分割は保守的な機械判定まで保留する

- 状態: 採用（wave92 lane B調査 + wave93 lane B input tracking実装 + wave94 lane A workflow反映。[wave92検証](../sketch/2026-12-05-wave92-lane-b-ci-cache-race-verify.md)、[wave93検証](../sketch/2026-12-05-wave93-lane-b-test-cache-inputs-verify.md)、[wave94検証](../sketch/2026-12-05-wave94-lane-a-pr-test-cache-verify.md)）
- 日付: 2026-12-05

## Context

wave90/91までのCI改善で、rolling build cache・job分割・`GORACE=atexit_sleep_ms=0`・test 2 shardが入り、CIのwall timeは大きく下がった。残るopen questionは、`go test`のtest result cacheを使うか、race検出器を全packageに掛け続けるかである。どちらもCPU/timeを削れる一方、誤ったcache再利用やrace対象漏れは古い成功を再生する。

## Investigation

2026-12-05のmain run `47494859775`では、test shard job全体がshard 0約40s・shard 1約42sだった。ローカルの温まったGOCACHEでは、`go test -race -count=1 -vet=off ./...`が51.72s（user 286.36s）、`go test -count=1 -vet=off ./...`が16.38s（user 79.20s）だった。race計装の有無でwall約3.2倍、CPU約3.6倍の差がある。

test result cache自体は小さいpackageで期待どおり動く。`go test -vet=off ./internal/diag`は初回0.292s、直後の再実行は`(cached)`だった。ただしcompilerのE2Eは`gom`バイナリ、生成Go、`go build`/`go test`/`go run`を子プロセスで実行し、生成Goだけが使う`rt`や`stdlib`の入力はGo test cacheから見えない。tutorialだけは`trackGoInputs`が`go list -deps`でmodule inputを親processから読み、cache keyへ登録している。

race対象の機械判定も単純ではない。`cmd/gom`のparallel compile、`internal/goimport`のloader、`internal/fuzzutil`のsandbox、`rt`のchan/task/panic、`internal/build`のtest-side workerには同期primitiveやgoroutineがある。一方、`internal/codegen`や`testdata/golden`の`go func`文字列は生成されるGo sourceの表現であり、test binary自身の並行性ではない。また、`go test -race`はtest binaryを計装するが、testが別途`go build`/`go run`するchild binaryまで自動では計装しない。

## wave93 lane B再評価

wave93で最小契約1〜4を実装した。`internal/testbin.TrackGoInputs`が`go list -deps`のmodule input（Go/source file、embed file、package directory、go.mod、go.sum）を親test processから読み、`GoCommand`と`testbin.Build`がchild process起動前に登録する。`gom` CLIをin-processまたはchild binaryとして実行し、その先で`go test`/`go run`が孫processとして動く`cmd/gom`と`tutorial`は、TestMainで`rt/...`と`stdlib/...`を登録する。directな`exec.Command`とtest-local runnerは`internal/testbin`のmeta-testが走査し、module inputを持たない3件だけをallowlistする。

2026-12-05のlocal確認では、`go test ./internal/goimport -vet=off`の2回目が`(cached)`になり、`rt/doc.go`へのcomment追加probeでは再実行になった。`go test -race ./internal/goimport -vet=off`でも2回目は`(cached)`だった。したがって、**PR CIではouter `go test`の`-count=1`を外せる**。ただしrace検出はschedule依存のため、main push側はauditとして`-count=1`を残す運用が必要である。つまりworkflowを変えるときはPRとmain pushでtest commandを分ける必要がある。このlaneはCI変更をscope外とするため、workflow自体はまだ変えていない。

なお、`trackGoInputs`の移送ではembed file名に空白を含むpackageでfile listを誤読する既存bugが見つかった。共有helperでは`go list` template側でfile名をquoteし、親側でunquoteする形へ修正した。

## Decision

wave92時点では、`go test` result cacheは価値が大きい一方、input trackingがないまま`-count=1`を外せないと判断した。先に中央化されたinput trackingと機械的な漏れ検出を実装し、その後でPR側の`-count=1`削除を再評価する。実装するときの最小契約は次とする。wave93 lane Bの再評価では、これらが入ったあとのPR側削除は可と判断した（上記）。

1. tutorialの`trackGoInputs`相当を共有helperへ抽出し、`go list -deps`でchild processが使うmodule inputを親processから読む
2. fileだけでなくpackage directoryも読み、既存packageへのsource追加でcacheが残らないようにする
3. compiler binary、generated Goが使う`rt`/`stdlib`、`.gom` fixture、go.mod/go.sumをinputへ含める。標準library/toolchainはCIのGo version/cache key側の責務とする
4. test内の`gom`/`go` child process起動はhelper経由に寄せ、directな`exec.Command`や個別runnerをmeta-testでallowlist管理する
5. 移行期はmain pushでは`-count=1`を残してauditとし、PRでcacheを使う。cache漏れはmainで検出できるが、主たる安全機構は1〜4とする

race対象分割は現時点では採用しない。wall timeは既に2 shardへ分割されており、raceを外すCPU差は大きい一方で、対象判定を間違えるとrace signalを失う。再検討するときは、文字列searchではなくGo ASTで`go` statement、channel send/receive、`sync` importを見る機械判定を作り、test binary自身が並行実行するpackageだけを対象にする。`testdata`やgenerated goldenの文字列は対象外、child binaryは別途`-race`でbuildしない限りrace coverageに数えない。初期候補は`cmd/gom`、`internal/build`、`internal/fuzzutil`、`internal/goimport`、`rt`を保守的なallowlistとし、新規並行コードを足したpackageが未登録ならCIがfailする形に限定する。

## Alternatives

- **今すぐ`-count=1`を外す**: 不採用。child process inputの追跡漏れで古い成功を再生しうる。
- **全packageのraceを今すぐ外す**: 不採用。race対象の機械判定がなく、`cmd/gom`や`internal/build`のtest-side workerを落とすriskがある。
- **raceなしを既定、raceはnightlyだけにする**: 不採用。PR時点のfeedbackが遅れ、wall timeは既にshardingで抑えられている。
- **test result cacheを使わない**: 現時点の安全な既定ではあるが、cache input trackingを作ったあとも外したままにする理由はない。

## Consequences

- wave92 lane BではCI workflow・test harnessを変更しなかった
- wave93 lane Bでtest cache input trackingを実装した
- wave94 lane AでPR/mainのtest commandを分け、PR側はouter `-count=1`なしのtest result cacheを使い、main push側はaudit用に`-count=1`を残した
- race分割を再検討するときは、保守的allowlistとASTベースの機械判定を先に作る
