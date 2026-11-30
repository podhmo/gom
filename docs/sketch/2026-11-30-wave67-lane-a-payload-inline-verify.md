# wave67 lane A: payload extraction inline cost 検証

- 日付: 2026-11-30
- lane scope: generated match の payload extraction inline cost を調べる。小さい修正なら benchmark before/after 付きで入れる。match lowering 全面や benchmark suite 拡張は入れない

## 調査

wave66 後の `scoref2p1` は次の形だった。

```go
switch v2 := v.(type) {
case F2P1_F2P1C0:
	tmp11 := v2
	tmp12 := tmp11.X
	return tmp12 + 0
...
}
```

最小の Go fixture で形だけを変えて inline cost を比較すると、narrowed subject の copy（`tmp11 := v2`）で約 10、payload の一時変数（`tmp12 := tmp11.X`）でさらに約 10 増えていた。accessor 自体（`v2.X`）は handwritten と同じで、残差の主因は field read ではなく 2 段の copy emission だった。`rt.InvalidVariant` call を含む default fallback は lazy error 化後も inline cost を持ち、generated/handwritten の残差として残る。

## 実装

- codegen が `SwitchType` case の narrowed subject を type-switch guard へ render-time substitution し、`tmp := v` の copy を出さないようにした
- narrowed subject からの直接 payload projection で、かつ binder が 1 回だけ使われるものは use site へ inline するようにした。複数参照では従来どおり一時変数へ読む
- Core IR・評価順・型付けは変えず、emission-time copy elision に閉じた。設計を design 4.2 へ同期した
- 既存 golden を更新し、`bench/bench.go` と stdlib generated artifact も再生成した

## 計測

- `go version go1.27.1 linux/amd64`
- allocation はすべて `0 B/op`, `0 allocs/op`
- before/after command: `go test ./bench -run '^$' -bench '^BenchmarkInlineBoundary/' -benchmem -count=5 -benchtime=0.3s`
- before は変更前の committed `bench/bench.go`、after は再生成後の `bench/bench.go`

median ns/op:

| benchmark | before | after |
| --- | ---: | ---: |
| gom/direct | 1.208 | 1.167 |
| handwritten/direct | 1.121 | 1.089 |
| gom/handwritten direct ratio | 1.08x | 1.07x |
| gom/opaque | 2.158 | 2.165 |
| handwritten/opaque | 2.334 | 2.076 |

`go test ./bench -run '^$' -gcflags=-m=2` の inline cost:

| function | before | after |
| --- | ---: | ---: |
| `scoref2p1` | 54 | 34 |
| `scoref2p2` | 80 | 50 |
| `handScoreF2P1` | 23 | 23 |
| `handScoreF2P2` | 29 | 29 |

## 読み取り

copy emission を除くと generated `scoref2p1` は `return v2.X + 0` 形になり、handwritten の `return v.X + 0` とほぼ同じになった。inline cost は 54→34（`scoref2p2` は 80→50）へ下がった。handwritten との残差 11 は payload extraction ではなく、`panic(rt.InvalidVariant(...))` fallback 側の cost である。direct ratio は wave66 時点で既に 1x 前後だったため、ns/op には大きな差が出ていない。今回の効果は主に inline budget の余裕と生成コードの簡潔さである。

## 残件

- VM 上の short benchmark であり absolute value は環境依存。before/after は同じ VM・同じ count で比較した
- 複数参照される payload projection は inline しない。nested projection や type assertion を伴う read、1 回参照でも narrowed subject 直下ではない read は対象外
- inline cost の残差は invalid variant fallback 由来だが、wave66 で lazy error 化済みの範囲をさらに削るかは別論点
- CI benchmark 実行と regression threshold は引き続き入れていない
