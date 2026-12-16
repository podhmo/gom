# wave104 lane B verification — collection conversion mismatch provenance

- 日付: 2026-12-16
- lane: [wave104 prompts](2026-12-16-wave104-prompts.md) B
- 対象: collection conversion mismatchで外側collection pairがmain diagnosticから落ちる問題（COLLECTION-CONV-DIAG-1）

## red-first

`testdata/spec/E0401_named_collection_element_invariant.expected.json`を、leaf mismatchの`expected Float, got Int`は保ったまま外側pair`sort.Float64Slice` / `Go.Slice Int`を`data`とnoteへ要求する形へ先に更新した。実装前は意図どおり次の不足で失敗した。

```text
diagnostics[0].data["expected_collection"]: key missing from actual data
diagnostics[0].data["actual_collection"]: key missing from actual data
diagnostics[0].notes[0]: expected note not found: "collection conversion context: expected sort.Float64Slice, got Go.Slice Int"
```

実装後は同じfixtureが通る。

## 決定した出力形

[decision](../decisions/2026-12-16-collection-conversion-mismatch-provenance.md)のとおり。

- E0401のmain messageと既存`data.expected` / `data.actual`は、失敗した内側pairのままにする
- named/raw collection conversionの比較内で起きたmismatchにだけ、外側pairを`data.expected_collection` / `data.actual_collection`へ入れる
- text outputでは`data`をrenderしないため、同じpairを`collection conversion context: expected ..., got ...` noteにも出す
- genericなnested type mismatch全体へ広げず、error codeも増やさない

## fixture / output evidence

- `testdata/spec/E0401_named_collection_element_invariant.gom`: 既存のraw slice→named slice mismatchで、leaf pair `expected Float, got Int`とcollection pair `expected sort.Float64Slice, got Go.Slice Int`の両方を固定
- `testdata/spec/E0401_named_collection_conversion_context.gom`: reverse direction（`sort.IntSlice`→`Go.Slice Float`）とnested map value（`Go.Map String (Go.Slice Int)`→`http.Header`）を固定。mapではleafが`expected String, got Int`まで落ちても、note/dataが`net/http.Header`と`Go.Map String (Go.Slice Int)`へ戻す
- CLI text outputを`go run ./cmd/gom check --format text testdata/spec/E0401_named_collection_conversion_context.gom`で確認し、noteがsnippetのあとに出ることを確認した

## 検証

```sh
go test ./internal/build -run 'TestSpec/(E0401_named_collection_element_invariant|E0401_named_collection_conversion_context)' -count=1
go test ./internal/diag ./internal/check -count=1
go generate ./internal/diag
go test ./internal/diag -count=1
```

`go generate ./internal/diag`前は`docs/error-codes.md`未同期で`internal/diag`だけが失敗した。生成後はpassし、repo全体の`gofmt`（空）、`go vet`、`check-sumtype`、`go test ./... -count=1`もすべて通った。

## 同期した文書

- spec §12: collection conversion mismatchでの`message` / leaf data / collection data / noteの役割分担を明記
- design: raw↔named展開時のtransient diagnostic contextを明記
- `gom explain E0401`（`internal/diag/codes.go`）と生成物`docs/error-codes.md`を同期
- decision追加: collection conversion mismatchで外側collection pairを診断へ残す

## 残件・scope外

- tuple/record/Optionなど一般的なnested type mismatchへの親型provenance拡張は入れない。noiseとschema surfaceが大きいため、implicit conversionで外側pairが消えるcollectionに限定した
- `net/http.Header`のようなtype displayをsource alias spelling（例では`http.Header`）へ戻す話題はこのlaneの対象外。従来のtype display規則を変えていない
- constructor kind自体が合わない場合にもcontext noteが付くことがある。これはconversion成立を意味せず、比較の由来だけを示す
