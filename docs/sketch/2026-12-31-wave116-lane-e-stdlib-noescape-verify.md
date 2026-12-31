# wave116 lane E検証 — stdlib extern高階関数のnoescape注釈漏れを直す

- 日付: 2026-12-31
- lane: [wave116 prompts](2026-12-30-wave116-prompts.md) E
- 状態: 検証メモ（規範ではない）

## 問い

`List.map` / `List.filter` / `cmp.sort_by` の handwritten Go implementationはcallbackを返却後も保持するか。保持しないなら、`.gomi` のinterface metadataへ `//gom:noescape <name> 0` を足し、Scope capture closureの自然な利用を通せるか。

## red 確認

実装前に `testdata/spec/ok_scope_stdlib_callback.gom` へ3件の利用を追加し、期待0件に対して `E0419` が3件出ることを確認した。

## 実装確認

- `stdlib/list/impl.go` の `Map` / `Filter` はcallbackを各要素へ適用するだけで、返却後に保持しない。
- `stdlib/cmp/impl.go` の `SortBy` は `lt` をcaptureするcomparator closureを `slices.SortFunc` へ渡すが、sort呼び出し中だけの利用であり、返却後に保持しない。

この契約を `.gomi` へ明示した。

- `stdlib/list/list.gomi`: `//gom:noescape map 0`、`//gom:noescape filter 0`
- `stdlib/cmp/cmp.gomi`: `//gom:noescape sort_by 0`

regression fixtureでは、Scope capture closureを `List.map` / `List.filter` / `cmp.sort_by` へ渡し、結果をscope内だけで消費する形を固定する。fixture内のコメントも、`noescape`（callback closure自体を保持しない）と `result-notaint`（callbackの生産物が結果へ載らない）の区別へ合わせた。

## 検証

- `go test ./internal/build -run 'TestSpec/ok_scope_stdlib_callback' -count=1`
- `gofmt -l .`（出力なし）
- `go vet ./...`
- `go test ./...`

## 残件・scope外

- handwritten implementationが将来callbackを保持する形へ変わった場合、directiveはstaleになりうる。これはextern implementationの人間レビュー契約であり、自動検証はscope外。
- Scope capture closureをconstructorへ入れるbatch pattern、through-constructor escape analysis、`result-notaint` output正規化は別laneまたは未解決項目のまま。
