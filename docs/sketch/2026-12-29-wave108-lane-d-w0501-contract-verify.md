# wave108 lane D: W0501 callee contractの検証

- 日付: 2026-12-29
- lane: wave108 lane D（`W0501-CALLEE-CONTRACT-1`）
- decision: [w0501-slice-nonmutating-contract](../decisions/2026-12-29-w0501-slice-nonmutating-contract.md)

## 採用案

Go関数・methodのdoc commentにある`//gom:slice-nonmutating <param>...`をcallee側契約として読み、指定parameterへcopied sliceが渡るW0501だけを抑制する。parameterは名前指定とし、index指定やcallee全体のnon-mutating宣言は採用しない。`.gomi`側directiveとownership transfer一般契約はscope外とし、third-partyやcopy mutationが意図の場合は従来どおりcaller側`//gom:allow W0501`を使う。

## red-first

laneのfixtureを先に追加した。`testdata/goiface/fixture.go`の`StoreItems` / `StoreParts` / `ItemStore.Set`にはdirectiveを書き、`ok_w0501_slice_nonmutating.gom`から呼んだ。implementation前はdirectiveを読む経路がないため、contract付き3か所を含めて4件のW0501が出た。

- `goiface.StoreItems [1, 2]`
- `goiface.StoreParts`の第1引数
- `goiface.StoreParts`の第2引数
- `s.Set [3]`

これは「callee側に書かれたcontractがlintへ届かない」現行制限のredである。implementation後はcontractのない`StoreParts`第2引数だけが残ることを期待し、実際に1件へ減った。

実施コマンド:

```console
go test ./internal/build -run 'TestSpec/ok_w0501_slice_nonmutating$' -count=1
```

## fixtureと単位テスト

- `ok_w0501_slice_nonmutating.gom`は、contract付きfunction、contract付きmethod、1つのfunction内でcontract付き/なしparameterが混ざる形を通す。期待はunmarked parameterの1件だけである
- `internal/goimport/nonmutating_test.go`は、複数parameter名、method、generic receiver、declarationから離れたdirective、line-leadingでないdirective、unknown parameter名、無名parameterを固定する。unknown/malformed/無名/非line-leadingは契約を作らずfail-closedである

実施コマンド:

```console
go test ./internal/goimport -run TestScanSliceNonmutating -count=1
go test ./internal/build -run 'TestSpec/ok_w0501_slice_nonmutating$' -count=1
```

結果: pass。

## module probe

一時module `example.com/w0501probe`にmethod付きGo bridgeを作り、`Set`へだけ次のcontractを書いた。

```go
// Set stores items without mutating the backing array.
//
//gom:slice-nonmutating items
func (s *Store) Set(items []int64) { s.items = items }
```

Gom側では同じstoreへ`Set`とcontractのない`Replace`を呼んだ。`gom check`は`Set`へ警告せず、`Replace`だけへ次のW0501を出した。

```text
`bridge.Replace` returns Unit and receives its `List Int` argument as a copied []T — a callee that mutates the slice in place has no effect on the Gom value
```

実施コマンド（probeディレクトリ内）:

```console
GOTOOLCHAIN=go1.27.5 /tmp/gom-wave108 check main.gom
```

結果: exit 0、warning 1件（`Replace`のみ）。

## 境界確認

- export dataにcommentは残らないため、loaderは`go list -export`が返すpackage source dirからdirective付きfileだけをparseする
- parameter名をindexへ写像した後、loaded signatureのarityへalignする。receiverはparameterに含めない
- checkerは`resolve.Symbol`上のaligned contractだけを読む。Go ASTやsource位置へ依存しない
- 抑制はW0501 precisionだけで、boundary copy・生成Go・型検査・`Go.Slice` verbatim規則へ影響しない
- caller側`//gom:allow W0501`は残る。third-party packageや、calleeがcopyをmutateすること自体が意図の呼び出しでは従来どおり使う

## 全体検証

```console
gofmt -l .
go vet ./...
go test ./...
```

結果: `gofmt -l .`出力なし、`go vet` pass、`go test` pass。

## 残件

- `.gomi`側contractは今回入れない。Gom extern interfaceへ同じ契約を置く場合は、interface artifactのcanonical formと`gom info`再生成でのcarry規則を別途決める必要がある
- interface method宣言へのcontract継承は入れない。dynamic dispatch先の実装が契約を守るかはsignatureだけでは分からず、interface契約と実装契約の優先順位は別設計が必要である
- contractはcallee作者の申告で、compilerは実装を解析して証明しない。誤った宣言はそのcalleeの警告を隠し得る。W0501はheuristicなので、このriskはopt-in precisionのcostとして受け入れる
- custom build tagsを使うpackageでは、go/buildのfile選択と実際の`go list`選択がずれるとdirectiveを読めないことがある。通常のGOOS/GOARCH選択は`MatchFile`で扱う
