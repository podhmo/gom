# wave102 lane E1 verification — 空で非nilな`Go.Slice`生成API

- 日付: 2026-12-16
- lane: [wave102 prompts](2026-12-16-wave102-prompts.md) E1
- 対象: `Go.Slice.empty ()` を実装し、nilとの意味差・`len`/`cap`・JSON `[]`・type inference失敗を固定する（GOSLICE-EMPTY-1）

## red-first

実装前にrt/spec fixtureを追加して確認した。

- `go test ./rt -run TestSliceEmpty -count=1` は `undefined: rt.SliceEmpty` でcompile failure
- `go test ./internal/build -run 'TestSpec/(ok_go_slice_empty|E0407_go_slice_empty)' -count=1` は `Go.Slice` has no member `empty` のE0201でfailure。代表出力:

```text
`Go.Slice` has no member `empty`
```

gocall fixtureの `empty_slice` / Go consumer assertionsも実装前に追加したが、個別のred runはrt/spec fixtureで確認した。

## surface decision

[decision](../decisions/2026-12-16-go-slice-empty.md) のとおり、`Go.Slice.empty ()` を採用した。

- element typeは `Go.Map.make ()` / `Ptr.new ()` と同じく期待型から推論する
- capacity指定は持たない
- empty literal構文や型をtermとして渡すexplicit type構文は追加しない

## 実装

- `rt.SliceEmpty[T]() []T { return []T{} }` を追加
- compiler-owned `Go.Slice` member tableへ `empty` を追加し、`rt.SliceEmpty[T]()` へinstantiateしてlowerする
- spec fixture:
  - `ok_go_slice_empty`: return type、local type annotation、Go.Slice parameterへのargument expectationでtype argumentが解ける
  - `E0407_go_slice_empty`: 期待型なしの `let xs = Go.Slice.empty ()` が通常のopen-meta診断になる
- golden fixture `go_slice_empty`: generated Goが `rt.SliceEmpty[string]()` / `rt.SliceEmpty[int64]()` を呼ぶ
- spec/golden fixture `go_slice_empty_named_conv`: raw constructor結果を `sort.Float64Slice` / `net/http.Header` へ `Go.conv` する、named collection向けの現行patternを固定
- gocall `nilable.empty_slice`: Go consumerから `EmptySlice` を呼び、non-nil、len/cap 0、JSON `[]` を確認
- spec §8.5/§8.6、agent guideのGo interop reference、open questions live/archiveを同期

## 検証

```sh
go test ./rt -run TestSliceEmpty -count=1
go test ./internal/build -run 'TestSpec/(ok_go_slice_empty|E0407_go_slice_empty)' -count=1
go test ./internal/build -run 'TestGolden/(go_slice_empty|go_slice_empty_named_conv)' -count=1
go test ./cmd/gom -run TestEndToEnd_GoCallsGom -count=1
go test ./skills -count=1
go run ./cmd/gom info Go.Slice
```

`gom info Go.Slice` の synthetic inspectionに次が現れることを確認した。

```text
fn empty [a any] () -> Go.Slice a
```

最後にrepo全体で `gofmt -l .`（空）、`go vet ./...`、`go test ./... -count=1` を通す。

## review follow-up: JSON nil形状

`encoding/json` ではnil slice/mapは `null`、empty non-nil slice/mapは `[]`/`{}` で、named typeもunderlyingの形状を引き継ぐ。nil pointerとnil interfaceも `null` になる。nil func/channelは `null` ではなくunsupported type errorになる。raw mapは既存の `Go.Map.make ()` がnon-nil empty mapを返す。pointerは `Ptr.new ()` / `Ptr.make` でnon-nilを作れるが、これはempty containerではなくzero value/pointeeの話なので本laneの対象外とする。interfaceはdynamic typeがJSON形状を決めるためgenericなempty constructorを持たない。

## 残件・scope外

- capacity付きslice builder（Goの`make([]T, 0, cap)`相当）はscope外。需要があればempty constructorとは別に設計する
- named Go collection typeを期待型にしたconstructor inferenceやimplicit conversionはscope外。`Go.Slice a` / `Go.Map k v` のanonymous collectionだけを対象にし、named typeではraw constructor結果へ `Go.conv` する。unnamed compositeからnamed collectionへのimplicit conversion一般は別decisionとする
- `for x in gs`やboundary copy規則は変更していない
