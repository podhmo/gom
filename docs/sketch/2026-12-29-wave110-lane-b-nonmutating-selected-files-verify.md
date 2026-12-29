# wave110 lane B: slice-nonmutating scannerのfile選択一致検証

- 日付: 2026-12-29
- lane: wave110 lane B（slice-nonmutating scannerを`go list`の選択fileへ合わせる）
- decision: [w0501-slice-nonmutating-contract](../decisions/2026-12-29-w0501-slice-nonmutating-contract.md)のimplementation修正（directive意味は変更しない）

## 採用案

`go list -export`のtemplateへ`GoFiles`と`CgoFiles`を載せ、hex encodingした選択file名をexport cache entryへ保存する。`//gom:slice-nonmutating` scannerはdirectory内の`.go`を`go/build.Default.MatchFile`で再選択せず、cacheまたはfresh `go list`が返した選択fileだけをparseする。選択file metadataを持たない旧cache entryはmissとして再取得する。

これはdirective意味やW0501 precisionの変更ではなく、wave108 lane Dの「選択済みbuild fileだけを対象とする」実装メモをcustom build tagsでも正しく満たす修正である。`.gomi` contract、interface伝播、directiveの検証強化はscope外のままである。

## red-first

module fixtureへcustom build tag付きfileを追加した。

```go
//go:build gomnonmutatingprobe

package tagcontract

// StoreTagged stores items without mutating the backing array.
//
//gom:slice-nonmutating items
func StoreTagged(items []int64) {}
```

test用のwrapped gobinは`GOFLAGS=-tags=gomnonmutatingprobe`を付ける。lane A HEAD（`84114bfa`）のdetached worktreeへ最終testだけを写して実行すると、tag付きfileはcompile対象なのに`StoreTagged NonMutatingSlices = []`でredになった。

```console
go test ./internal/goimport -run TestSliceNonmutatingUsesGoListSelectedFiles -count=1
```

implementation後は同じtestがgreenになった。test作成中にdirective commentをcolumn 1へ置けていない一時的なfixture誤りがあったが、最終fixtureをlane A HEADへ戻して上記redを再確認したため、implementation差分に対する有効なredとする。

## file選択とcache metadata

`go list` templateは次の形へ拡張した。

```text
{{.ImportPath}}|{{.Export}}|{{.Dir}}|{{range .GoFiles}}{{printf "%x" .}} {{end}}|{{range .CgoFiles}}{{printf "%x" .}} {{end}}
```

file名をhex encodingするのは、空白や`|`を含むfile名がpipe-separated fieldを壊さないようにするためである。loaderは`GoFiles + CgoFiles`を`srcFiles`へ保持し、scannerへ渡す。export cache entryは`selectedFiles`を持ち、cache hit時も同じ一覧をloaderへ戻す。旧entryは`selectedFiles`を持たないためmissになり、推測したfile集合でcontractを読まない。

テスト内容:

- `TestSliceNonmutatingUsesGoListSelectedFiles`: custom tagをGOFLAGSで有効化したpackageについて、fresh loadでcontractが読めること。2つ目のloaderではcache hitで同じcontractが読め、wrapped gobin呼び出しが`go env`+初回`go list`の2回だけに留まること
- `TestScanSliceNonmutatingOnlyReadsSelectedFiles`: scannerがnil/未選択fileを読まず、選択fileだけを読むこと
- `TestExportCacheSelectedFilesRoundTripAndLegacyMiss`: `selectedFiles`のround tripと、metadataを欠く旧entryのmiss
- 既存`TestPrefetchBatchesGoList` / cache invalidation tests: template拡張後もprefetchとcache validationが通ること

実施コマンド:

```console
go test ./internal/goimport -run 'TestScanSliceNonmutating|TestSliceNonmutatingUsesGoListSelectedFiles' -count=1
go test ./internal/goimport -run 'TestExportCacheSelectedFiles|TestPrefetchBatchesGoList|TestExportCacheSecondLoaderSkipsGoList' -count=1
go test ./internal/goimport -count=1
```

結果: いずれもpass。

## 境界確認

- scanner自身はbuild constraintを再評価しない。`go list`が選択したfileを信頼するので、GOOS/GOARCH、cgo、custom tags、GOFLAGSの扱いを二重実装しない
- 非選択fileへdirectiveだけがあっても読まない。これはfail-closedであり、警告が残る方向へ倒れる
- source dirのmtime/count validationは従来どおり全`.go`を見るため、非選択file追加ではover-invalidateし得るが、古い選択file一覧を使い続けることはない
- cache schema変更で旧entryを使い回さない。metadataを欠くentryは常にmissである
- fake gobinを使うexport data version testは新しい5-field template出力へ合わせた

## repo checks

最終確認:

```console
gofmt -l .
go vet ./...
go test ./...
```

結果: `gofmt`出力なし、vet/testともpass。
