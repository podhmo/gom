# wave62 lane E: generated-code benchmark foundation 検証

- 日付: 2026-11-29
- 状態: 検証記録（規範ではない）
- lane scope: ローカル実行専用 benchmark と結果記録方法の導入。CI 実行・閾値 failure は入れない

## 変更

- `bench/` を追加
  - `bench.gom`: 小さい dispatch / allocation / match workload
  - `bench.gomi` / `bench.go`: 測定対象の interface と generated artifact（どちらも commit し、script が再生成する）
  - `handwritten.go`: 比較用 handwritten Go
  - `bench_test.go`: `gom` / `handwritten` subbenchmark pair
  - `README.md`: 実行方法、ratio の出し方、`docs/sketch` への記録項目
- `scripts/bench-generated.sh`
  - `gom info bench` と `gom build bench/bench.gom` で artifact を更新してから `go test ./bench -run '^$' -bench . -benchmem` を実行
  - default は `COUNT=3` / `BENCHTIME=0.2s`。出力先 default は gitignored な `bench/results/latest.txt`
- `scripts/bench-ratio.py`
  - raw benchmark output から workload ごとの ns/op・B/op・allocs/op ratio を Markdown table で出力
- `docs/decisions/2026-11-29-generated-code-bench-pairs.md`
  - P5-3 の三分類のうち恒常 pair benchmark の置き場を `bench/` に partial supersede
- `docs/design.md` の directory layout に `bench/` を追加

## 確認

- smoke 実行: `COUNT=1 BENCHTIME=1000x sh scripts/bench-generated.sh /tmp/gom-bench.txt` — pass
- ratio parser: `python3 scripts/bench-ratio.py /tmp/gom-bench.txt` が次の形を出力することを確認

```md
| benchmark | ns/op ratio | B/op ratio | allocs/op ratio |
| --- | ---: | ---: | ---: |
| BenchmarkAllocation/64 | ... | 1.00x | 1.00x |
| BenchmarkAllocation/8 | ... | 1.00x | 1.00x |
| BenchmarkDispatch | ... | 1.00x | 1.00x |
| BenchmarkMatch | ... | n/a | n/a |
```

smoke run は benchtime 1000 回だけの確認なので ns/op ratio は性能結論に使わない。 allocation count が pair で一致すること、zero/zero の memory ratio は `n/a` になることを確認した。

- `go test ./bench -run '^$' -bench . -benchmem -count=1 -benchtime=1000x` — pass
- CI 設定ファイルは変更していない。閾値 failure も追加していない

## review follow-up

- `scripts/bench-generated.sh` は `go test` の exit status を pipeline 経由で落とさず、失敗時も stderr/stdout partial を見せて非零終了する
- `gom info` / `gom build` の stdout を捨てない。regeneration failure の diagnostic が見える
- `scripts/bench-ratio.py` は repeated benchmark sample を metric ごとの median へ集約し、CPU suffix のない `GOMAXPROCS=1` output も読む
- 確認: `COUNT=1 BENCHTIME=0.01s sh scripts/bench-generated.sh /tmp/gom-bench-test.txt` pass、`python3 scripts/bench-ratio.py /tmp/gom-bench-test.txt` pass、`COUNT=bad ...` は status 2

## 残件

- workload は lane scope どおり小さい dispatch/allocation/match のみ。より大きい generated-code performance suite は別途設計する
- `bench-parallel.sh` は compile driver の測定 script であり役割が違うため統合していない
- ratio は同一マシン・同一 count の before/after 比較用。hosted CI 上の絶対閾値には使わない
