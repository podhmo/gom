# generated code benchmark の次 workload は match constructor matrix

- 状態: 採用
- 日付: 2026-11-29

## 文脈

wave62 lane E の `bench/` は generated/handwritten pair を同一マシンで比較する小さい基盤だけを持つ。wave63 lane E では最初の baseline を取り、dispatch/match/allocation のどの generated shape を次に広げるか決める。

baseline では allocation は ns/op ratio 1.02x、memory/allocation count ratio 1.00x、dispatch は 1.09x / memory 1.00x、match は 1.32x / memory 0 同士で ratio なしだった。match の絶対時間は約 1.4–2.0 ns/op と小さく、単一計測だけでは生成差の原因を断言できない。一方、現行 generated match は payload 取り出しを 1 つずつ temporary へ置き、handwritten type switch と形が違う。constructor 数や payload shape を変えなければ、この差が type switch 自体か payload lowering かを分けられない。

## 決定

次に測る generated shape は **match constructor matrix** にする。constructor 数（2/4/8 程度）、payload 数（0/1/2）、nested match の有無を小さい matrix で測り、generated type switch + payload extraction が constructor 数や payload 形に比例して handwritten Go とどう離れるかを見る。

dispatch と allocation の workload 拡張は今回入れない。allocation は baseline でほぼ一致し、dispatch は generated curried alias の二重 closure が既知の構造差として読める。match は ratio が最大で、生成形のどこに差があるか未分離なため優先する。

CI 実行・閾値 failure・大型 performance suite の恒久化はこの decision に含めない。matrix を測った後に、match lowering の最適化が要るか、より大きい workload へ進むかを分ける。

## 検証

baseline 記録: [wave63 lane E benchmark baseline verify](../sketch/2026-11-29-wave63-lane-e-benchmark-baseline-verify.md)。
