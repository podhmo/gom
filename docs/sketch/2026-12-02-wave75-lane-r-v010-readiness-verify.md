# wave75 lane R: v0.1.0 readiness残確認

## scope

wave74 lane D後の README / module-layout / docs導線を consumer pathで再確認し、tag前に残る小さいbrokennessだけを潰す。tag作成、publish、post-tag proxy smokeは podhmoの release gateなので実行しない。external dependency example、multi-package/workspace、実publish versioningは v0.1.0 scope外。

## 確認したconsumer path

source checkoutから `/tmp/gom-v010-bin` を buildして確認した。release-installed binaryではないため、toolchain dependencyは v0.0.0 + local replaceになるのが期待値である。

### module外 `gom run`

clean directoryに README相当の最小programを置いて `/tmp/gom-v010-bin run main.gom` を実行した。

- stdout: `readme-ok`
- generated `main.go` は入力と同じdirectoryに残る
- scratch module用の `go.mod` は残らない

### `gom init` project

```sh
/tmp/gom-v010-bin init -dir /tmp/gom-v010-readiness/init-project example.com/release-smoke
cd /tmp/gom-v010-readiness/init-project
/tmp/gom-v010-bin run main.gom
```

- init stdout: `created .../go.mod`、`created .../main.gom`、`run "gom guide" ...`
- source buildなので `go.mod` は `require github.com/podhmo/gom v0.0.0` + checkoutへの `replace`
- `gom run main.gom` stdout: `hello`
- exit status 0

release binaryの exact version/no replace/checksum確認は post-tag proxy smokeに依存するため、ここでは runbookどおり podhmo側へ残す。module-proxy build identityの unit testは既存 `cmd/gom/scratch_test.go` にある。

### embedded guide / introspection

- `gom guide` は embedded guide file一覧を返す
- `gom list` は `cmp/list/option/result/str` を返す
- `gom explain E0510` は JSON explanationを返す
- `gom schema` は exit status 0でJSON Schemaを返す

### repository artifact freshness / consumer examples

- `go test ./internal/stdlib -run TestStdlibGeneratedFilesAreFresh -count=1` pass
- `go test ./examples/module-layout -run TestModuleLayout -count=1` pass
- READMEの記載どおり repository rootから `gom info examples/module-layout/textkit` / `gom build examples/module-layout/textkit` を実行し、committed `.gomi` / generated `.go` に差分が出ないことを確認
- `go test ./tutorial -count=1` pass

### docs導線

- `sh scripts/tutorial-html.sh` pass
- `tutorial/_site/index.html` / `tutorial/_site/tutorial/index.html` が生成される
- generated local HTMLの relative link欠損なし
- `https://podhmo.github.io/gom/` と `https://podhmo.github.io/gom/tutorial/` は両方HTTP 200
- `README.md`、`examples/module-layout/README.md`、`docs/ja/release-runbook.md` の relative markdown link欠損なし

## 直したbrokenness

`docs/ja/release-runbook.md` の冒頭が「利用者向け docs への最終配置は D-3/D-4 で決める」のまま残り、wave74 lane D完了後の状態と矛盾していた。READMEと v0.1.0 project template decisionへ確定済みとして参照する文面へ修正した。

## 判断

tag前に残る consumer path brokennessは今回の確認範囲では見つからなかった。post-tag proxy反映、`go install github.com/podhmo/gom/cmd/gom@v0.1.0`、release binaryでの exact version/no replace/checksum smokeは podhmoの release gateとして未実行のまま残す。

## checks

- `gofmt -l .` 出力なし
- `go vet ./...` pass
- `go test ./...` pass
- `sh scripts/check-sumtype.sh` pass
- `sh scripts/check-staticcheck.sh` pass
