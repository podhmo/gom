# wave91 lane A: stdlib test artifact naming 検証

## 調査

- `stdlib/{cmp,list,option,result}` には wave80 以前の generated `<base>_test.go` が残り、`internal/stdlib/fresh_test.go` もその名前を freshness 対象にしていた
- compiler 本体は ordinary `<base>.gom` の test half を `<base>__internal_test.go` に出力済みで、stale generated `<base>_test.go` の削除規則も `cmd/gom` にあった
- 手書き test（`boundary_test.go`・`bench_test.go`・`scope_test.go`）は generated markerを持たず、今回の移動対象ではない

## red-first

freshness harnessの比較名だけを先に `<base>__internal_test.go` へ変え、`go test ./internal/stdlib -run TestStdlibGeneratedFilesAreFresh -count=1` が4件とも `compile produced test source but no committed <base>__internal_test.go exists` で失敗することを確認した。

## 実施

- `internal/stdlib/fresh_test.go` の比較対象と説明を `<base>__internal_test.go` へ変更
- generated artifact `cmp_test.go` / `list_test.go` / `option_test.go` / `result_test.go` を同名内容の `*__internal_test.go` へ移動
- release runbookの freshness gate説明を新しい artifact 名へ同期
- TODO `STDLIB-TEST-ARTIFACT-1` を完了へ更新

## 結果

- red確認後、`go test ./internal/stdlib -run TestStdlibGeneratedFilesAreFresh -count=1`: pass
- `/tmp/gom test stdlib/cmp` / `stdlib/list` / `stdlib/option` / `stdlib/result`: pass。実行後の git status は rename 済み4件と harness/runbook/TODOの差分だけで、旧名artifactの再生成や二重testはなかった
- `go test ./internal/stdlib ./stdlib/... -count=1`: pass
- `go test ./cmd/gom -run 'TestTest(StaleTestFileRemoved|RemovesLegacyTestGomOutput)$' -count=1`: pass（既存のstale/legacy cleanup regression）

## 残件

なし。
