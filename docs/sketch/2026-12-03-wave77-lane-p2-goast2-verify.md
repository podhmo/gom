# wave77 lane P2 shallow `List T` ↔ `Go.Slice T` conversion 検証

- 日付: 2026-12-03
- lane: wave77 P2
- 対象: `GOAST-2`（[go-primitive-surface-ownership](../decisions/2026-12-03-go-primitive-surface-ownership.md)）

## 実施

`Go.conv` の `List T` ↔ `Go.Slice T` 判定を、要素型の Gom 型等価だけを見る浅い境界 copy として扱うようにした。両辺の要素型が同じなら、要素が Gom 宣言型・`Ptr <Gom type>`・ADT・型パラメータでも宣言型 rejection へ落とさない。copy は container 1 段だけで、要素の nested conversion や coercion は行わない。

実装は `internal/check/expr_conv.go` の `sliceListPair` 分岐を、equal なら受理・ mismatch なら拒否する確定分岐へ変えただけ。lowering は既存の `.ToSlice()` / `list.FromSlice` copy を使う。

## red / green

1. `testdata/spec/ok_go_conv_slice_decl_elem.gom` を先に追加し、`go test ./internal/build -run 'TestSpec/ok_go_conv_slice_decl_elem' -count=1` が 6 件の E0507 (`cannot convert List Rec to Go.Slice Rec` など) で fail することを確認した
2. checker の要素 equality 分岐を修正した
3. 同じ test が pass することを確認した。ADT、`Ptr Rec`、型パラメータ `a` の両方向 (`List → Go.Slice` / `Go.Slice → List`) を fixture に含めた

## 生成物と境界の確認

- `testdata/golden/go_conv_slice_decl_elem.gom` / `.golden.go`: 宣言 record、`Ptr Rec`、ADT、型パラメータについて、両方向が `xs.ToSlice()` / `list.FromSlice(xs)` になることを確認
- `gom info` + `gom build` した一時 module を `go build ./...` まで通し、generated Go が Go compiler を通ることを確認
- negative guard: `E0507_go_conv_slice_elem_mismatch.gom` に `List Rec → Go.Slice Other`（要素 coercion なし）と `List (List Int) → Go.Slice (Go.Slice Int)`（nested boundary conversion なし）を追加し、両方が E0507 のままであることを固定

## 検証コマンド

- `go test ./internal/build -run 'TestSpec/ok_go_conv_slice_decl_elem' -count=1`
- `go test ./internal/build -run 'TestSpec/E0507_go_conv_slice_elem_mismatch' -count=1`
- `go test ./internal/build -run 'TestSpec' -count=1`
- `go test ./internal/build -run 'TestGolden' -count=1`
- 一時 module: `gom info`、`gom build`、`go build ./...`
- repo 全体: `gofmt -l .`、`go vet ./...`、`go test ./...`

## 残件

なし。`Go.Slice.append` / `Go.Map.entries` は `GOAST-3`（wave77 lane P3）。
