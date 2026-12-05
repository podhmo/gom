# race対象判定はAST signal registryで完全性を保つ

- 状態: 採用（wave94 lane B prototype、[検証](../sketch/2026-12-05-wave94-lane-b-race-target-ast-verify.md)）
- 日付: 2026-12-05

## Context

race検出器を全packageに掛け続けるcostを下げるには、test binary自身が並行実行するpackageだけを選ぶ必要がある。一方、対象判定を人の記憶に任せると、新しく並行コードを足したpackageでrace signalを失う。[ci-test-cache-race-boundary](2026-12-05-ci-test-cache-race-boundary.md)は、この機械判定ができるまでrace対象分割を保留にした。

## Prototype

`internal/tool/raceaudit`はroot moduleの`.go` fileを`go/parser`で読み、package directoryごとに次のsignalを数える。

- `go` statement
- channel send (`ast.SendStmt`)
- channel receive (`<-` unary expression)
- `sync` / `sync/...` import

test文字列へ埋め込まれたgenerated Go sourceはGo ASTではないため自然に除外される。`testdata/`とnested experiment moduleはroot-package race分割の対象外なのでwalk対象から外す。

`scripts/race-targets.txt`はsignalのあるpackageを`target`か`exempt`に登録する。scannerは未登録signalと stale registrationの両方でfailする。`sh scripts/check-race-targets.sh`をlint jobと`make check`へ追加した。

## Decision

AST signal registryを **race対象分割の前提となる完全性gate** として採用する。ただし現時点でrace test commandの分割は行わない。

初期targetは保守的に次の5 packageとする。

- `cmd/gom`
- `internal/build`
- `internal/fuzzutil`
- `internal/goimport`
- `rt`

現在検出されるがtargetにしないpackageは`exempt`へ理由付きで登録する。例として、parser/patternのwatchdog goroutine、`sync.Once`だけのloader cache、httptest serverのhandler観測用mutex、child binaryでだけ実行されるgenerated exampleのconcurrencyがある。

## Precisionと運用

初回scanでは13 packageにsignalがあり、5 packageをtarget、8 packageをexemptに分類した。AST signalは「このpackageを検討する必要がある」という完全性のためのトリガであり、race targetかどうかを自動決定するものではない。channelや`sync`の一部はtest-only watchdog、safe initialization、child-process内部実行であり、ASTだけではtest binary自身が意味ある並行実行をするか判断できない。

このprecisionでも採用するのは、新規signalのtriaging costが小さい一方、race対象の取りこぼしはsilentだからである。warmなlocal実行ではregistry checkは約0.19sだった。

## Boundary

- registryはrace分割そのものではない。`go test -race ./...`の現行実行は維持する
- child processとしてbuild/runされるgenerated binaryのrace coverageは数えない。そのbinaryを`-race`でbuildしない限りroot test binaryのrace coverageではない
- `exempt`は恒久的なignoreではない。packageの並行性がtest binary内のshared mutable stateへ広がったらtargetへ変更する
- scannerは実行到達性やtestだけの利用を推論しない。signalを見つけたら人がtarget/exemptを登録する

## Alternatives

- **文字列searchで対象を保つ**: 不採用。generated Go文字列、comment、parserのtoken名がnoiseになる。
- **AST signalだけで自動的にrace対象を決める**: 不採用。safeな`sync.Once`、test-only watchdog、child binary内だけの並行性を区別できない。
- **登録gateなしでrace分割する**: 不採用。新規並行packageを取りこぼすとrace分割の前提が崩れる。

## Consequences

- CI lint jobと`make check`は`scripts/check-race-targets.sh`を実行する
- 新しく`go` statement、channel send/receive、`sync` importを持つpackageが検出されると、登録されるまでCIがfailする
- race対象分割を実装するwaveは、このregistryを入力にできる。分割採用かどうかは別途CPU/壁時間のevidenceで決める
