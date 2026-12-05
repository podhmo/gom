# wave93 lane B 検証: child process input trackingとtest result cache

- 目的: tutorialの`trackGoInputs`相当を共有化し、`gom`/`go` child processを使うE2EでGo test result cacheを安全に使えるか再評価する
- decision: [CI test cache導入を先に設計し race対象分割は保守的な機械判定まで保留する](../decisions/2026-12-05-ci-test-cache-race-boundary.md)
- 検証日: 2026-12-05

## 実装内容

`internal/testbin`へ`TrackGoInputs`を移した。`go list -deps`でchild processが使うmodule inputを列挙し、親test processからGo/source file、embed file、package directory、go.mod、go.sumを読む。directoryも読むので、既存packageへのsource追加でcacheが残らない。

child process起動は`testbin.GoCommand`または`testbin.Build`へ寄せた。`testbin.Build`はfixture binary build前に`.`のmodule inputを登録する。`gom` CLIをin-processまたはchild binaryとして実行し、その先で`go test`/`go run`が孫processとして動く`cmd/gom`と`tutorial`では、TestMainで`rt/...`と`stdlib/...`を登録する。`.gom` fixtureは既存のcompile/copy harnessが親processで読む形を使い、module-layoutでは`TrackFiles`で明示した。

directな`exec.Command`/`exec.CommandContext`とtest-local runnerを走査するmeta-testを`internal/testbin`へ追加した。現在のallowlistは、test binary自身の再実行、export dataを親で読む`go list -export`、package inputを持たない`go version`の3件だけである。

移送中に、embed file名に空白を含む`testdata/gocall/assets`で`TrackGoInputs`が`hello space.txt`を誤読する既存bugを再現した。共有helperでは`go list` template側でfile名をquoteし、親側でunquoteする形へ修正した。`TestEndToEnd_GoCallsGom`がこのcaseを通ることを確認した。

## cache確認

- `go test ./tutorial -vet=off` — 2回目は`(cached)`
- `rt/doc.go`へcommentを足すprobe — `go test ./tutorial -vet=off`はcached replayせず再実行
- `go test ./internal/goimport -vet=off` — 2回目は`(cached)`
- `rt/doc.go`へcommentを足すprobe — `go test ./internal/goimport -vet=off`はcached replayせず再実行
- `go test -race ./internal/goimport -vet=off` — 2回目は`(cached)`

probe用のcommentは確認後に除去した。

## decisionへの追記

PR CIではouter `go test`の`-count=1`を外せると判断した。ただしrace検出はschedule依存なので、main push側はauditとして`-count=1`を残す必要がある。workflowを変えるときはPRとmain pushでtest commandを分ける。このlaneはCI変更をscope外なので、`.github/workflows/ci.yml`は変更していない。

## 検証

- `go test ./internal/testbin -run TestChildProcessCommandDiscipline -count=1 -v`
- `go test ./cmd/gom -run TestEndToEnd_GoCallsGom -count=1`
- `go test ./... -count=1`

## 残件

- CI workflowでPR/mainのtest commandを分け、PR側のouter `-count=1`を外す作業は未実施。race対象分割もscope外のまま
- test cache correctnessはmeta-testで起動経路を強制できるようになったが、個別testが追加する非Go fixtureを`TrackFiles`へ登録する判断は引き続きreview対象
