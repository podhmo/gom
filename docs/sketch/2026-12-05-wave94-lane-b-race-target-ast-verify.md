# wave94 lane B 検証: race対象ASTベース機械判定prototype

- 目的: race対象を保つ機械判定のprecision/costを測り、CI fail境界をprototypeする
- 検証日: 2026-12-05
- 決定: [race-target-ast-registry](../decisions/2026-12-05-race-target-ast-registry.md)

## 実装

- scanner: `internal/tool/raceaudit`
- registry: `scripts/race-targets.txt`
- check script: `scripts/check-race-targets.sh`
- CI: lint jobで実行
- local: `make check`へ`check-race-targets`を追加

scannerはGo ASTの`go` statement、channel send/receive、`sync` importをpackage directoryごとに数える。文字列literalへ埋め込まれたgenerated GoはAST nodeにならないためnoiseに入らない。`testdata/`と`experiments/`はroot module race分割の対象外として除外する。

## 初回scan

13 packageでsignalを検出した。

- target: `cmd/gom`, `internal/build`, `internal/fuzzutil`, `internal/goimport`, `rt`
- exempt: `examples/gist-cli`, `examples/linkcheck`, `examples/rgrep`, `internal/eval`, `internal/gomimport`, `internal/pattern`, `internal/resolve`, `internal/stdlib`, `internal/syntax`

exempt理由の代表:

- `sync.Once` / `OnceValue` / `OnceValues`だけのsafe initialization
- parser/pattern termination testのwatchdog goroutine
- httptest server handler内で観測をserializeするtest mutex
- integration testがchild binaryとして実行するgenerated example内のconcurrency
- evaluatorがunsupported inputとして受け取るhost channel値

## Precision評価

AST signalは自動分類器としては低precisionだが、完全性gateとしては使える。初回13件中5件だけが保守的targetで、8件は人がexemptと判断した。主なfalse positiveはtest-only concurrencyとchild binary実行であり、Go ASTだけでは実行主体や到達性を判断できない。

したがって採用するのは「signalがあれば必ずrace対象」ではなく、「signalがあればtarget/exemptの登録を強制する」境界である。

## Costとfail境界

- `sh scripts/check-race-targets.sh`: warm localで約0.19s
- negative probe: 登録のない`go` statementを持つtemporary packageでscannerがexit status 1になり、`unregistered AST concurrency signal`を報告した
- 現在のrepoでは`sh scripts/check-race-targets.sh`がpassする

## 採用判断

採用。ただしregistry完全性gateの採用であり、race実行分割そのものではない。現行の`go test -race ./...`は維持する。将来race分割を実装するとき、このregistryを初期入力にし、CPU/壁時間のbenefitを別途測る。
