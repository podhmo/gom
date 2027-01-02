# wave125 lane A handwritten surface capture検証

- 日付: 2027-01-02
- lane: wave125 lane A
- TODO: `GOSURFACE-HANDWRITTEN-CAPTURE-1`
- 入力: [wave125 prompts](2027-01-02-wave125-prompts.md)、[wave124 lane A audit](2027-01-02-wave124-lane-a-handwritten-surface-audit.md)
- 状態: prototype実装済み、検証pass

## 実施内容

`gom surface -check-generated`のhandwritten additive scanを拡張した。

- exported owner typeを持つexported handwritten methodを`member_kind=method`でinventoryへ追加
- `owner.go`へreceiver base owner、`go.method.receiver`へphysical oracleと同じ正規化receiver spellingを保持
- exported type / function / methodへ`logical`のAST-rendered shapeを追加
- type parameterを`logical.type_params`へ追加
- current build contextに合わないfileを`go/build.Context.MatchFile`で除外
- handwritten methodのdiff keyを`member:method:go:<owner>.<name>`へowner-qualified化

unexported wholesale scan、全build configuration網羅、Go type checker完全移行、handwritten-only Go package対応はscope外のままである。

## red確認

実装前に追加したtestは期待どおりredだった。

- `TestCheckGeneratedAddsExportedHandwrittenSurface`: `ShimType.AdditiveMethod`が`method` rowとして出ない
- `TestCheckGeneratedCapturesHandwrittenShape`: inactive build-tag fileの`InactiveAdditive`が漏れ、`logical` shapeもない
- `TestDiffInventoriesKeysHandwrittenMethodsByOwner`: owner違いの同名methodがどちらも`member:method:go:M`になりduplicate key
- `TestSurfaceCheckGeneratedOracle`: fixtureの`ShimType.Extra`が`method` rowとして出ない

redを再現できなかった項目はない。

## unit / integration検証

追加・更新したtestは次を確認する。

- `internal/surface/oracle_test.go`
  - exported method `ShimType.AdditiveMethod`だけが出て、`hiddenMethod`と`hiddenType.ExportedOnHiddenOwner`は出ない
  - function arity、struct field、interface method / sealing method、generic type parameter、pointer receiverの正規化spellingをcaptureする
  - multi-line function signatureとone-line signatureが同じcomparison stringへ正規化される
  - inactive build-tag fileが出ない
- `internal/surface/diff_test.go`
  - owner違いの同名methodが`member:method:go:A.M` / `member:method:go:B.M`で区別され、A側だけのsignature変更が`logical.type`差分になる
- `cmd/gom/surface_test.go`
  - `testdata/surfacematrix`で`ShimType.Extra`が`method` row、`Shim` / `ShimType` / `Extra`が`logical` shapeを持つ

## controlled fixture

`testdata/surfacematrix`を`/tmp`へ複製してbaseline snapshotを作り、current側だけを変えた4ケースで`gom surface diff -include-handwritten`を実行した。いずれもexit 1 / `status=changed`で、必要な差分だけが出た。

| case | 結果 |
| --- | --- |
| method追加 | `added member:method:go:ShimType.Added` |
| receiver owner誤り | `added member:method:go:OtherType.Extra` / `removed member:method:go:ShimType.Extra` |
| exported function arity変更 | `changed member:function:go:Shim`、`logical.type: func() string -> func(x int) string` |
| exported record field変更 | `changed member:type:go:ShimType`、`logical.type: struct{} -> struct{ X int }` |

baseline excerptでは、handwritten methodが次の形で出ることを確認した。

```json
{
  "kind": "member",
  "member_kind": "method",
  "origin": "handwritten",
  "owner": { "go": "ShimType", "exported": true },
  "go": { "method": { "name": "Extra", "exported": true, "receiver": "ShimType" } },
  "logical": { "type": "func() string" }
}
```

## repo checks

- `gofmt -l .`: 出力なし
- `git diff --check`: pass
- `go vet ./...`: pass
- `sh scripts/check-sumtype.sh`: pass（既知のcanary出力あり）
- `go test ./...`: pass

## 残件・境界

- `logical`はAST-rendered comparison stringであって、canonical type identityではない。alias spellingやimport qualifier解決はしない
- build constraintはcurrent build contextだけを見る。multi-GOOS / custom build tag surfaceは別decision
- handwritten-only Go packageは`gom surface`のGom package unit入力modelへ入らない。別decisionが必要
- unexported symbolはtop-level scanしない。exported type shape内部のunexported field / sealing methodだけをrepresentation detailとして保持する
