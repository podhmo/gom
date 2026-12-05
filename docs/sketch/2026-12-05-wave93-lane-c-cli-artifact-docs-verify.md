# wave93 lane C 検証: publishable CLI artifact docs/example

- 目的: generated `.go`をcommitしたGom CLIが通常の`go install MODULE/cmd/NAME@VERSION`で配布できることをdocs/exampleで明示する
- decision: [v1では`gom install`を公開せず`go install`向けartifact契約を優先する](../decisions/2026-12-05-gom-install-v1-scope.md)
- 検証日: 2026-12-05

## 実装内容

`examples/module-layout`へ`cli/cmd/slugger`を追加した。`textkit`を使う小さなGom CLIで、generated `cmd/slugger/main.go`をcommit artifactとして保持する。repository-local moduleの`replace`はunpublished example用であり、実publishではversioned requireへ置き換える境界をREADMEへ明記した。

`integration_test.go`は次を検査する。

1. `gom build`でtemporary outputへ再生成した`main.go`がcommitted artifactとbyte一致する
2. committed artifactだけで`go install ./cmd/slugger`できる
3. installされたbinaryが`publishable-cli-artifacts`を出力する

docs側はREADME、project-layout guide、module-layout README、release runbookを同期した。commit対象はpublish予定のCLI artifactだけで、repository内のteaching CLI outputを一律commit対象へ変える意味ではないことを表に分けて書いた。`gom install`やrelease automationは追加していない。

## 検証

- `go test ./examples/module-layout -run TestModuleLayout -count=1`
- `cd examples/module-layout/cli && GOBIN=/tmp/gomcli-bin go install ./cmd/slugger && /tmp/gomcli-bin/slugger` — `publishable-cli-artifacts`
- `go test ./... -count=1`
- `gofmt -l .`（空）
- `go vet ./...`

## 残件

- 実module pathやtagでのpublish smokeは、実publish tagが存在しないため未実施。runbook/project guideではtag後にproxy経由の`go install`確認を要求する形に留めた
- release automationはscope外
