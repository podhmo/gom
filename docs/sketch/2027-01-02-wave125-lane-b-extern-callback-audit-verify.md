# wave125 lane B extern callback AST scanner検証

- 日付: 2027-01-02
- lane: wave125 lane B
- TODO: `EXTERN-NOESCAPE-AST-SCANNER-1`
- 入力: [wave125 prompts](2027-01-02-wave125-prompts.md)、[wave124 lane B audit](2027-01-02-wave124-lane-b-extern-metadata-audit.md)
- 状態: prototype実装済み、検証pass

## 実施内容

repo-internal tool `internal/tool/externaudit`、reviewed registry `scripts/extern-callback-audit.txt`、CI script `scripts/check-extern-callbacks.sh`を追加した。lint jobと`make check`へ配線した。

scannerは`.gom`の`@extern fn`と`.gomi`の`//gom:noescape`をjoinし、`core.ExportName`でbacking functionを解決する。backing Go ASTからcallback parameterのretention signalを検出し、registryの`target` / `allow`と突合する。未登録signal、missing target、stale allowをfailにする。

`result-notaint`、`-gcflags=-m` text解析、whole-program escape analysis、ownership解析はscope外である。

## red確認

実装前に追加した`internal/tool/externaudit/main_test.go`は、`scanReport` / `scan` / `signal`未定義でcompile errorになりredだった。

```text
internal/tool/externaudit/main_test.go:32:41: undefined: scanReport
internal/tool/externaudit/main_test.go:36:14: undefined: scan
internal/tool/externaudit/main_test.go:152:13: undefined: signal
```

scanner未実装のためbehavioral redはcompile errorとして再現した。redを再現できなかった項目はない。

## unit検証

`go test ./internal/tool/externaudit -count=1`はpass。fixtureは`@extern fn keep (f: Int -> Int) -> Int`と`//gom:noescape keep 0`を持つtemporary packageである。

| case | 結果 |
| --- | --- |
| `return f(1)` / `defer f(0)` | signalなし |
| package-level `saved = f` | `package-global-assignment` |
| `return f` | `callback-return` |
| `return Box{fn: f}` | `returned-structure-storage` |
| `ch <- f` | `channel-send` |
| `go func() { f(1) }()` | `detached-goroutine` |
| `return func() int64 { return f(1) }` | `capturing-closure-return` |
| `apply(func() { f(1) })` | `closure-pass` |
| `slices.SortFunc(..., func ... lt ...)` | `closure-pass` / detail `slices.SortFunc` |

registry validationも次を確認した。

- target未登録ではfail
- 検出signalに対応するallowがなければfail
- 現行signalへexact matchするallowがあればpass
- signalが消えたallowはstaleとしてfail

## stdlib現行externへの適用

`go run ./internal/tool/externaudit -root stdlib -registry scripts/extern-callback-audit.txt`はexit 0。targetは7件だった。

| package | target | signal |
| --- | --- | --- |
| `stdlib/list` | `map` / `filter` / `filter_map` / `find_map` / `traverse_result` | none |
| `stdlib/list` | `sort_by` | `closure-pass:slices.SortFunc`（allowed） |
| `stdlib/cmp` | `sort_by` | `closure-pass:slices.SortFunc`（allowed） |

`sh scripts/check-extern-callbacks.sh`もexit 0だった。registryでは、`slices.SortFunc`がcomparatorをsynchronousに使い保持しないというreviewed contractを次のallow entryで明示している。

```text
allow stdlib/list sort_by 0 closure-pass slices.SortFunc slices.SortFunc uses the comparator synchronously and does not retain it
allow stdlib/cmp sort_by 0 closure-pass slices.SortFunc slices.SortFunc uses the comparator synchronously and does not retain it
```

## false positive / false negative境界

このscannerはcorrectness proofではなくtripwireである。

- **保守的なfalse positiveになりうるもの**: unknown calleeへのpass、local alias、container storage、joinするgoroutine、non-retaining closure helper。これらはsilent passにするとhelper変更を取りこぼすためsignal化し、人間がregistry `allow`で理由を書く
- **direct synchronous call / `defer f()`**: retention signalにしない。`defer`はreturn前に実行される
- **false negativeになりうるもの**: reflection、複雑なhelper chain、interface type assertion経由の保持、build tagで無効なimplementation、高度なinterprocedural dataflow
- **build tag**: current build contextだけを見る。multi-GOOS / custom tagの全variant監査は別decision
- **goroutine**: joinしてもASTだけではlifetimeを証明できないためdetached / capture signalにする。join済みparallel workerを`noescape` contractで許すかは別のspec論点
- **`result-notaint`**: このlaneでは扱わない。direct value-flow scannerを後から足しても、安全性証明として扱ってはいけない

## repo checks

- `gofmt -l .`: 出力なし
- `git diff --check`: pass
- `go vet ./...`: pass
- `sh scripts/check-staticcheck.sh`: pass
- `sh scripts/check-sumtype.sh`: pass（既知のcanary出力あり）
- `sh scripts/check-extern-callbacks.sh`: pass
- `go test ./...`: pass

## 残件・境界

- user package向けの`gom extern audit` / `gom check`統合は未決。registry配置とdiagnostic schemaを言語toolingとして設計する必要がある
- non-retaining helperのallowlistは現在project-local registryである。compiler同梱にするかはuser package対応時に決める
- scannerはAST signalを列挙するだけで、runtime behaviorやcallbackの並行実行可否を証明しない
