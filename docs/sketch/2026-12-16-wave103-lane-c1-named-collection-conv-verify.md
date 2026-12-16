# wave103 lane C1 verification — named collection conversion

- 日付: 2026-12-16
- lane: [wave103 prompts](2026-12-16-wave103-prompts.md) C1
- 対象: unnamed `Go.Slice` / `Go.Map` と named Go collection type の implicit conversion（NAMED-COLLECTION-CONV-1）

## red-first

実装前の `ok_go_named_collection_implicit` は 14 件の診断で失敗した。代表は次のとおり。

- `type mismatch: expected sort.Float64Slice, got Go.Slice ?1`
- `type mismatch: expected net/http.Header, got Go.Map ?1 ?2`
- `Go.Slice.empty ()` / `Go.Map.make ()` の type argument に対するE0407
- reverse directionの `type mismatch: expected Go.Slice Float, got sort.Float64Slice`

`E0401_named_collection_element_invariant` は、実装前に意図どおり `expected sort.Float64Slice, got Go.Slice Int` で失敗することも確認した。実装後はinvariantな要素 mismatch を保ち、diagnosticは `expected Float, got Int` になる。

## 決定した境界

[decision](../decisions/2026-12-16-named-collection-implicit-conversion.md)のとおり。

- raw unnamed `Go.Slice T` / `Go.Map K V` と、underlying全体の一致する named slice/map typeを両方向へ値位置で適合させる
- `sort.Float64Slice` / `net/http.Header` が主たる利用例なので、method-bearing named collectionも対象とする
- container covarianceや数値幅変換は入れない
- interface expected typeへの変換は連鎖しない（raw `Go.Slice Float` は `sort.Interface`へ直接行かない）
- generic named collection typeは対象外

## fixture / generated evidence

- `testdata/spec/ok_go_named_collection_implicit.gom`: method-less named slice/map、method-bearing `sort.Float64Slice` / `http.Header`、return・annotation・Gom call・Go call argument、`Go.Slice.empty ()` / `Go.Map.make ()` のdirect inference、reverse direction
- `testdata/spec/E0401_named_collection_element_invariant.gom`: `Go.Slice Int` は `sort.Float64Slice`へ行かない（covariance/数値変換なし）
- `testdata/spec/E0401_named_collection_interface_no_chain.gom`: raw `Go.Slice Float` は `sort.Interface`へ連鎖しない
- `testdata/golden/go_named_collection_implicit.golden.go`: `sort.Float64Slice(tmp)`、`http.Header(tmp)`、`[]float64(xs)`、`map[string][]string(h)`、Go call argument側のnamed conversionを固定
- `internal/build/namedcollection_test.go`: 生成Goをcompile/runし、non-nil empty、`sort.Sort`のmethod利用、raw reverse conversion、Go call boundary、`http.Header`のmethod/参照共有を確認

## 検証

```sh
go test ./internal/goimport ./internal/check ./internal/lower ./internal/build -count=1
go test ./internal/build -run 'TestSpec/(ok_go_named_collection_implicit|E0401_named_collection_element_invariant|E0401_named_collection_interface_no_chain)' -count=1
go test ./internal/build -run 'TestGolden/go_named_collection_implicit' -count=1
go test ./internal/build -run 'TestNamedCollectionImplicitConversionRuns' -count=1
go generate ./internal/tool/decisionsdoc
gofmt -l .
go vet ./...
sh scripts/check-sumtype.sh
go test ./... -count=1
```

repo全体の `gofmt`（空）、`go vet`、`check-sumtype`、`go test` は通った。`check-sumtype` の `missing cases for Shape_Rect` は意図したcanaryで、直後の detection confirmed が成功条件である。

## 同期した文書

- spec §8.3: named collection conversionとinvariance、method-bearing collection、interface非連鎖を明記
- design: loader oracle、checker `Ascribe`、lower `core.ConvNamed`、Go call boundaryの扱いを明記
- guide `go-interop`: 利用者向けの変換規則と境界を同期
- TODO/open questions live/archiveを同期

## 残件・scope外

- generic named collection typeは対象外。generic Go typeの公開自体が限られており、type argument再構成まで含めて別途設計する
- imported Go functionがreturnするtop-level unnamed sliceは従来どおりGom viewでは`List`に読まれる。このlaneは`List`→named collectionのchain conversionを追加しない。unnamed `Go.Map`や、既に`Go.Slice`として型付いた値が対象である
- 不一致時のE0401はinvariant mismatchの要素型を指しうる（`expected Float, got Int`）。collection名を主diagnosticへ残す改善は、このlaneでは入れていない
