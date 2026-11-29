# wave63 lane D — `@extern` backing validation boundary 調査

2026-11-29。scope は調査のみで、compiler 実装は行わない。正本 prompts: `docs/sketch/2026-11-29-wave63-prompts.md` lane D。

## 現行の到達範囲

実測は repository root の module 内に `tmp-extern-probe` を一時作成して行った。

1. `main.gom` 側が `hash_string` を参照し、handwritten backing だけを `hash_string` へ変えた場合:
   - `/tmp/gom check tmp-extern-probe` は exit 0
   - `/tmp/gom test tmp-extern-probe` は exit 1 で、`undefined: hashString` を `.gom` の呼出し位置へ source-map した `E0001` を返す
2. backing を持たない未使用 `@extern fn unused_helper` だけを置いた場合:
   - `/tmp/gom check` は exit 0
   - `/tmp/gom test` も exit 0。generated caller がないため Go compiler も backing を参照しない

実装上も、`@extern fn` は Core IR に `Extern: true` の宣言として残るが codegen は body を emit しない。backing の expected surface は export state と collision suffix を含む generated-name 規則に依存する。

## 比較

| 案 | 検出できるもの | 主な欠点 | 判定 |
| --- | --- | --- | --- |
| existence-only warning | missing backing、単純な name drift | signature drift なし。build tags/test-only file/collision suffix の近似が要る | 不採用 |
| 隣接 `.go` の `go/types` optional check | 正確な signature に近い | generated+handwritten package loading、imports、module/workspace/build tags を複製。依存と保守負荷が大きい | 不採用 |
| generated caller/type witness | unused backing を含む missing/signature drift | エラー時刻は Go compile のまま。generated output が少し増える | 採用（将来実装） |
| 現行 Go compiler boundary 維持 | referenced backing の missing/signature drift | unused backing は package compile を通過する | 現行のままでは不採用 |

`extern go "path"` の loader 側 validation は既にあるが、あれは foreign Go package の公開面を読む仕組みである。same-package backing は generated output と handwritten file が混ざり、validation の owner が違うため、そのまま reuse できない。

## 結論と残件

decision は [extern-backing-validation-boundary](../decisions/2026-11-29-extern-backing-validation-boundary.md)。

残件は generated type witness の実装。wave63 lane D では実装しない。実装時は generic backing、Unit パラメータ、emit-name collision suffix、`//gom:embed` 除外、generated output golden を確認する。
