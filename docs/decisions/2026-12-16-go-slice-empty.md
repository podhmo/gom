# `Go.Slice.empty ()` を空で非nilなslice constructorにする

- 状態: 採用（wave102 lane E1実装、[検証](../sketch/2026-12-16-wave102-lane-e1-go-slice-empty-verify.md)）
- 日付: 2026-12-16

## 文脈

`Go.Slice` は nil を `Go.nil ()` で作れるが、空で非nilな Go sliceを作る面がなかった。Goでは nil sliceとempty sliceは `len`/`cap` だけでは区別できないが、`encoding/json` では `null` と `[]` に分かれる。selfish移行ではJSON形状を保つ必要があり、dummy elementを `append` して `0 0` にsliceするworkaroundが使われた（[gom#670](https://github.com/podhmo/gom/issues/670)、[evidence matrix](../sketch/2026-12-16-wave101-lane-h-go-interop-evidence-matrix.md)）。

wave102ではE1（生成API実装）が採択され、surfaceはlane内で確定することになっていた。

## 決定

`Go.Slice` の型メンバーに `empty`を追加する。

```gom
let xs: Go.Slice String = Go.Slice.empty ()
```

1. `xs` は Go の `[]string{}` に相当する空で非nilなsliceである。`len` と `cap` は0で、`encoding/json`では `[]` にmarshalされる。nilが必要な場合は従来どおり `Go.nil ()` を使う。
2. element typeの明示構文は追加しない。`Go.Map.make ()` や `Ptr.new ()` と同じく、型注釈・戻り値・呼出し引数などの期待型からgeneric type argumentを推論する。期待型から決まらない場合は通常のE0407になる。
3. capacity指定は持たない。empty constructionがこのAPIの全scopeであり、capacity付きslice builderが必要な場合は別の需要として設計する。
4. 実装はcompiler-owned member tableに載るrt-backedな `rt.SliceEmpty[T]()` とし、dependency resolutionや `List` ↔ `Go.Slice` boundary copyの規則は変えない。
5. constructorの結果型はrawでunnamedな `Go.Slice T` のままとする。`type S []T` / `type M map[K]V` のようなnamed Go collection typeを期待型にした推論やimplicit conversionはこのAPIのscope外で、rawなempty collectionを作ってから `Go.conv` する。これはunnamed compositeからnamed collectionへのimplicit conversion一般を認める決定ではない。

## 却下した形

- **`Go.Slice.make`にcapacity/lengthを載せる**: Goの`make([]T, len, cap)`のどの引数を露出するか、fill値を要求するか、capacityだけの形を安全に読めるかの設計が要る。empty非nilを作りたい需要に対してsurfaceが大きい。`make String 0`のようなexplicit type形は、Gomに型をtermとして渡す構文がなく、そのためだけにintrinsic構文を増やすことになる。
- **empty literal構文を追加する**: `[]` はGomの`List` literalと衝突し、別記法を足すとtype inferenceとparser surfaceの双方が大きくなる。小さいconstructor APIで足りる。
- **dummy element workaroundをcanonicalにする**: 動くが意図が読めず、ADTや外部型のdummy zero valueを要素型ごとに用意する。JSON `[]`が必要な通常操作としては不適切。

## 影響

`gom info Go.Slice` の inspection surfaceに `empty`が現れる。既存の `append`/`length`/`get`/`slice`/`fold`/`to_list`、nil semantics、boundary copy規則は変わらない。曖昧な利用では `Go.Map.make ()`と同じくtype annotationが必要である。
