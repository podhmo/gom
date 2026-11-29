# wave64 lane C 検証: match constructor matrix benchmark

## 結果

`bench/` に constructor 数（2/4/8）・payload 数（0/1/2）・nested match の有無を変える full-factorial の generated/handwritten pair `BenchmarkMatchMatrix` を追加した。label は `f2p0`（flat / 2 constructors / payload 0）から `n8p2`（nested / 8 constructors / payload 2）までの 18 case。CI 実行や閾値 failure は入れていない。

matrix の呼び出しは opaque function value 経由にした。また、各 case の入力は source order 最後の constructor に固定し、nested input は `Nest1` に固定した。direct call にすると handwritten の小さい type switch だけが inline され、generated 側は payload extraction の temporary  chain による inline cost で inline されず、type switch / payload lowering 本体の比較ではなく call boundary の比較になるためである。なお、既存の `BenchmarkMatch` は従来どおり direct call の baseline として残してある。

`gom info bench` / `gom build bench/bench.gom` で `bench.gomi` / `bench.go` を再生成し、matrix helper は private claim 側へ出ることを確認した。`scripts/bench-ratio.py` は `BenchmarkMatchMatrix/gom/<label>` 形を ratio table へ拾うように更新した。

## 実行条件

- branch: `devin/1795980000-wave64-lane-c-match-bench`
- measurement commit: 未 commit working tree（lane C head の実装内容。commit 後の正確な commit は PR で確認）
- `go version go1.27.1 linux/amd64`
- `go env GOOS GOARCH` = `linux amd64`
- command: `COUNT=3 BENCHTIME=0.2s sh scripts/bench-generated.sh bench/results/wave64-match-matrix.txt`
- ratio command: `python3 scripts/bench-ratio.py bench/results/wave64-match-matrix.txt`
- raw output は gitignored な `bench/results/wave64-match-matrix.txt`

## Ratio

| benchmark | ns/op ratio | B/op ratio | allocs/op ratio |
| --- | ---: | ---: | ---: |
| BenchmarkAllocation/64 | 1.02x | 1.00x | 1.00x |
| BenchmarkAllocation/8 | 0.99x | 1.00x | 1.00x |
| BenchmarkDispatch | 1.07x | 1.00x | 1.00x |
| BenchmarkMatch | 1.08x | n/a | n/a |
| BenchmarkMatchMatrix/f2p0 | 1.10x | n/a | n/a |
| BenchmarkMatchMatrix/f2p1 | 1.03x | n/a | n/a |
| BenchmarkMatchMatrix/f2p2 | 1.14x | n/a | n/a |
| BenchmarkMatchMatrix/f4p0 | 1.06x | n/a | n/a |
| BenchmarkMatchMatrix/f4p1 | 1.11x | n/a | n/a |
| BenchmarkMatchMatrix/f4p2 | 0.90x | n/a | n/a |
| BenchmarkMatchMatrix/f8p0 | 1.03x | n/a | n/a |
| BenchmarkMatchMatrix/f8p1 | 1.12x | n/a | n/a |
| BenchmarkMatchMatrix/f8p2 | 1.05x | n/a | n/a |
| BenchmarkMatchMatrix/n2p0 | 1.00x | n/a | n/a |
| BenchmarkMatchMatrix/n2p1 | 1.05x | n/a | n/a |
| BenchmarkMatchMatrix/n2p2 | 1.03x | n/a | n/a |
| BenchmarkMatchMatrix/n4p0 | 0.92x | n/a | n/a |
| BenchmarkMatchMatrix/n4p1 | 1.05x | n/a | n/a |
| BenchmarkMatchMatrix/n4p2 | 1.12x | n/a | n/a |
| BenchmarkMatchMatrix/n8p0 | 1.01x | n/a | n/a |
| BenchmarkMatchMatrix/n8p1 | 1.00x | n/a | n/a |
| BenchmarkMatchMatrix/n8p2 | 1.01x | n/a | n/a |

すべての matrix case で B/op・allocs/op は generated/handwritten とも 0 で差分はない。table の `n/a` は zero denominator の表示規則による。

## 読み方

- opaque call 経由では flat case の ns/op ratio はおおよそ 0.90x–1.14x、nested case は 0.92x–1.12x で、payload 数や constructor 数に比例した generated-only の大きな悪化は見えない
- constructor 数 2→4→8 で単調な ratio 増加も見えない。Go の type switch 本体と generated payload extraction の temporary は、この計測粒度ではほぼ handwritten mirror と同じ cost に圧縮されているように見える
- nested match を足すと両側の absolute time が増えるが、generated/handwritten ratio は大きく変わらない。nested lowering 自体が generated-only の律速という信号は出なかった
- 一方で `go test ./bench -run '^$' -gcflags='-m=2'` では generated `scoref2p1` が inline cost 104 で inline 不可、handwritten `handScoreF2P1` が cost 23 で inline 可能だった。wave63 baseline の direct-call 1.32x は、type switch や payload extraction の実行本体より、temporary chain が作る inline boundary / call overhead に寄る可能性が高い
- 同じ working tree で再測した従来 `BenchmarkMatch` は 1.08x で、wave63 baseline の 1.32x をそのまま安定値として扱うべきではない。matrix の絶対差も 0.2–0.4 ns/op 級なので machine variance を考慮する

## 発見したずれ

`gom info` が再生成した `.gomi` は `gom fmt --check` と一致しないことを確認した。この lane では generated artifact を `gom info` 出力のまま残し、[implementation-gaps](../implementation-gaps.md) へ登録した。canonical serialization 側の修正は lane scope 外。

## 次の分離に必要なもの

type switch 本体や payload extraction を最適化対象へ確定する根拠は今回出なかった。次は direct call / opaque call の pair を意図的に分けて記録し、generated temporary chain が作る inline cost を独立して測るのがよい。それまでは match lowering の局所最適化より、inline boundary を含む codegen shape の整理を先に評価する。

## 検証

- `COUNT=3 BENCHTIME=0.2s sh scripts/bench-generated.sh bench/results/wave64-match-matrix.txt` — pass（34.55s の bounded local run）
- `python3 scripts/bench-ratio.py bench/results/wave64-match-matrix.txt` — matrix 18 case を含む ratio table を生成
- `go test ./bench -run '^$' -count=1` — pass
- `go test ./...` — pass

残件なし。raw benchmark output は gitignored のため commit しない。
