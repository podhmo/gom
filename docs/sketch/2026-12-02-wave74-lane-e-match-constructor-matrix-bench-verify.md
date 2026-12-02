# wave74 lane E match constructor matrix benchmark 検証

## 対象と前提

wave74 lane Eは measurement-onlyである。generated matchの constructor数・payload数・nested match有無で generated/handwritten ratioを測り、結果と「最適化を次wave以降へ進めるか」の判断記録まで行う。wave74内では悪化が見えても tuning実装、CI閾値、大規模suite恒久化、memory profile整備をしない。

## 実行環境と方法

- branch/HEAD: `devin/1796209779-wave74-lane-e-match-bench` / `b6a5be2cc9a386a7935a4fe76e53e5301dfaadd7`（lane G HEAD。bench入力差分なし）
- `go version go1.27.1 linux/amd64`
- command: `COUNT=5 BENCHTIME=0.5s sh scripts/bench-generated.sh /tmp/gom-wave74-bench-c5.txt`
- ratio: `python3 scripts/bench-ratio.py /tmp/gom-wave74-bench-c5.txt`、median ns/op
- `gom info` / `gom build` による bench artifact regeneration後も `bench/bench.go` / `bench/bench.gomi` に差分なし

比較用に default `COUNT=3 BENCHTIME=0.2s` でも実行したが、同じcellで ratioが大きく動いた（例: `f4p2` 0.57x → 0.75x、`n8p1` 1.27x → 1.31x）。以下は count=5 の medianを主結果とする。

## MatchMatrix primary results

labelは `f`=flat match / `n`=nested match、数字は constructor数、`p`はpayload数。

| label | gom ns/op | handwritten ns/op | ns/op ratio |
| --- | ---: | ---: | ---: |
| f2p0 | 1.489 | 1.229 | 1.21x |
| f2p1 | 2.037 | 2.240 | 0.91x |
| f2p2 | 1.611 | 1.575 | 1.02x |
| f4p0 | 2.008 | 2.068 | 0.97x |
| f4p1 | 1.791 | 1.497 | 1.20x |
| f4p2 | 1.457 | 1.934 | 0.75x |
| f8p0 | 2.078 | 2.025 | 1.03x |
| f8p1 | 1.826 | 2.073 | 0.88x |
| f8p2 | 2.072 | 2.040 | 1.02x |
| n2p0 | 2.260 | 2.046 | 1.10x |
| n2p1 | 1.839 | 2.228 | 0.83x |
| n2p2 | 1.860 | 1.873 | 0.99x |
| n4p0 | 2.237 | 2.978 | 0.75x |
| n4p1 | 2.165 | 2.590 | 0.84x |
| n4p2 | 2.521 | 2.112 | 1.19x |
| n8p0 | 2.524 | 2.621 | 0.96x |
| n8p1 | 2.823 | 2.161 | 1.31x |
| n8p2 | 2.040 | 2.499 | 0.82x |

参考ratio（同じrunの他pair）: allocation/8 0.99x、allocation/64 1.01x、dispatch 1.09x、match 0.51x、inline boundary direct 1.18x / opaque 0.99x。B/op・allocs/opはmatrixでは両側0のため ratio n/a。

## 観察

- constructor数 2/4/8、payload数 0/1/2、nested有無に単調な悪化傾向は見えない
- 1.20x前後のcell（`f2p0` 1.21x、`f4p1` 1.20x、`n4p2` 1.19x、`n8p1` 1.31x）がある一方、同じshape群に 0.75x〜1.03x のcellも混在する
- 対象は 1.2〜3.0 ns/op と小さく、count=3→5でもcellごとの順位が安定しない。現時点の差は codegen上の構造的退行というより測定/inline境界のノイズを分離できていない可能性が高い
- nested match有無だけで一貫した悪化は見えない。payload数増加でも一貫した悪化は見えない

## 判断

wave75へ match codegen tuning laneを進めない。理由は、matrixが示す worst cellでも 1.31x / 2.823ns対2.161ns程度で、全cellに再現する構造的悪化として確認できていないためである。最適化前に必要なのは tuningではなく measurement methodologyの改善と判断する。

## 次に拡張する方向

拡張するのは constructor/payload matrixの段数ではなく、**測定が意味を持つかを確認する方向**である。次の順で進めるのがよい。

1. **noise floorを確定する**: 現行cellのうち代表3〜4cellだけに絞り、`benchtime` を長くし、複数runで中央値だけでなくばらつきを記録する。1.2〜3.0 ns/opで再現しない差は最適化対象にしない
2. **input case固定効果を分離する**: constructorごとの分岐予測やpayload参照パターンがcell差を作っていないか、同一shape内で入力caseを固定/シャッフルしたvariantを比較する
3. **inline境界を分離する**: direct callとopaque callを別labelで残し、generated/handwritten両側でinline有無の寄与を見る。現行のopaque化はhandwritten側だけを不利/有利にしていないかを確認する
4. **allocation-sensitiveなmatch workloadを1本足す**: 現行matrixは両側0 allocで、小さなscalar dispatchしか見ていない。payload extractionが allocationやcopyへ効くshapeだけを別benchmarkとして足し、ns/op以外のsignalを取る

この拡張で安定した構造的退行が見えた場合だけ、そのshapeへ限定した tuning laneを立てる。逆にnoise floor以下かcell間で符号が入れ替わるなら、generated match最適化は引き続き行わず、benchmark suiteは実利用に近いallocation/dispatch workloadへ重心を移すべきである。CI閾値・大規模suite恒久化・memory profile整備はこの判断ができるまで追加しない。

## open question更新

generated-code performance suiteの項目へ、matrix測定済み・tuning見送り・次は測定方法の安定化を先に判断する旨を反映する。

## checks

measurementのみで source変更なし。bench regenerationは byte-freshを確認したが差分なし。`git diff --check` pass。
