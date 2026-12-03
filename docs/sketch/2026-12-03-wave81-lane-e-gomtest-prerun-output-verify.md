# wave81 lane E gom test pre-run output 検証

- 日付: 2026-12-03
- lane: wave81 E（`gom test` pre-run failureのtext output detail）

## 方法

`TestTestPreRunFailureTextIncludesOutputDetail` を先に追加した。`go.mod` のないdirectoryで `gom test -format text` を実行し、E0001 headerだけでなく `go test output:` detailと `go.mod file not found` を期待した。実装前はheaderとtrailerだけでredになった。

実装ではpre-run failure診断が既に `data.output` へ入れていたrender済みstderrを、spec §12のhuman-facing detail wireにも `go test output` labelで複写した。JSONのdata形は変えない。text rendererは既存のgeneric detail描画を使う。

## 検証

- red確認: `output` detailと `go.mod file not found` がtextにない
- green確認: `go test ./cmd/gom -run TestTestPreRunFailureTextIncludesOutputDetail -count=1` pass
- regression確認: `go test ./cmd/gom -run 'TestTest(PreRunFailureTextIncludesOutputDetail|FormatText)' -count=1` pass

## 残件・scope外

- `go test failed without running a test`（init/TestMain panic系）のdetail化はpre-run failureではないためscope外
- checks: `gofmt -l .`（空）、`go vet ./...`、`go test ./...`、`sh scripts/check-sumtype.sh`、`sh scripts/check-staticcheck.sh` をlane PR作成前に実施
