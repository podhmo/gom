# wave76 lane G2 Go primitive surface 検証

- 日付: 2026-12-03
- lane: wave76 G2

## 結論

Go primitive surface は 4 層に分ける。

| 層 | 採用対象 |
| --- | --- |
| compiler-owned conversion | 浅い `List T` ↔ `Go.Slice T`。T が Gom宣言型 / `Ptr <Gom type>` でも要素型同一ならcopyする |
| compiler-owned `Go.Slice` / `Go.Map` 操作 | `Go.Slice.append`、`Go.Map.entries` |
| stdlib / direct Go API + adapter | Unicode/string/strconv。包括的面は作らず、繰り返しと命名が安定したものだけ `str` へ |
| adapter/extern | `strip_cr`、`go_build_version`、`scanner_panic_size` など領域固有合成 |

実装はこの lane では行わない。`Go.conv` の Gom宣言要素対応は型表現とcopy loweringをまたぐため小修正ではなく、`Go.Slice.append` / `Go.Map.entries` も runtime supportとspec fixtureを伴う。作業は TODO へ落とした。

## 監査入力

lane G1の shim inventoryを使った。`slice_of_list` が ast/parser に重複している点、`slice_append`・`map_string_entries` が generic runtime operation である点、Unicode/strconv shimが directive/scanner領域に閉じている点を確認済み。

## checks

調査/decisionのみ。docs更新後に repo 共通の `gofmt -l .` / `go vet ./...` / `go test ./...` を実施する。
