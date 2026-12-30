# generated Go reparseを`gom surface -check-generated`のintegration oracleにする

- 状態: 採用（wave115 lane B prototype、[検証](../sketch/2026-12-30-wave115-lane-b-reparse-oracle-verify.md)）
- 日付: 2026-12-30

## 文脈

wave115 lane Aはcompiler-owned inventoryを`gom.surface.v1`として実装した。ただし、そのinventoryが実際のgenerated Go物理surfaceと一致するかは、compiler内部データをもう一度出力しただけでは検証できない。wave113 lane Aのauditは、generated Go再解析を一次情報ではなくintegration oracleとhandwritten additive検出に限定すると整理した。

wave115 lane Bのscopeはintegration oracleと最小handwritten additive検出に限る。handwritten Goの型推論、public API compatibility判定、reverse-reference / impact analysisは入れない。

## 決定

`gom surface`にopt-in flag `-check-generated`を追加する。指定時はlane Aのinventoryを返す前に、codegenが生成したin-memory generated Go sourceを`go/parser`で再解析し、inventory rowと物理surfaceを突合する。stdoutは`gom.surface.v1`のままとし、top-levelへ`oracle` objectを追加する。

```json
{
  "oracle": {
    "status": "match",
    "missing": [],
    "unexpected": []
  }
}
```

`missing`はinventoryにあるがgenerated Goへ出ない物理surface、`unexpected`はgenerated Goにあるがinventory rowへ載らない物理surfaceである。両方が空なら`status=match`、どちらかがあれば`status=mismatch`で、JSON出力後にexit 1を返す。compile diagnosticと同じmessage streamへは混ぜず、mismatch件数だけをstderrへ出す。

突合対象はtype / package-level function / package-level variable / receiver method / struct fieldとする。sum sealing methodはvariant structごとの物理methodだが、inventoryではowner typeのlogical role rowなので、全variant structへ対応するmethod existenceとして検査する。`@extern` backingはgenerated outputが宣言を持たない契約名なので、generated outputに宣言がないことをmissing扱いしない。

同時に、package directory直下のhandwritten production `.go` fileを走査し、inventoryのcompiler-owned rowに対応しないexported package-level symbolだけを`kind=member`、`origin=handwritten`のrowとして追加する。`gom` fieldはGom declarationがないため省略する。対象はexported package-level type / function / variable / constantに限定し、unexported symbol、handwritten method、build tag評価、型情報joinは行わない。`@extern` backingやinventoryが既に主張する名前はadditiveへ重複計上しない。generated fileは入力`.gom`の対応`.go`とgenerated markerで除外し、`_test.go`はproduction surfaceではないため対象外とする。

## 理由

compiler inventoryを正としつつ、Go syntax levelの物理surfaceへ一度落とすことで、owner joinやcollision suffixのbugをcompiler内部データの再出力と独立に検出できる。in-memory outputを使うのは、disk上のstale generated fileではなく、そのcompileが実際に書くはずのsurfaceを検査するためである。

handwritten additiveは完全なGo surface joinを始めるとscopeが大きくなる。exported package-level symbolだけに限定すれば、shim/facadeのreview漏れという主要な需要を、型推論やpublic API互換判定へ踏み込まずに検出できる。

## 却下案

- **generated Go再解析をcanonical inventoryの一次情報にする**: `.gomi` visibilityとmethod oracleを再構成できない
- **disk上のgenerated fileを読む**: stale fileとcompile結果がずれる。oracleは今回のcompile outputを検査する必要がある
- **mismatchをcompile diagnosticにする**: inventory/reporting層の不整合であり、user sourceの型検査エラーではない
- **handwritten methodやunexported symbolまで初回でjoinする**: owner resolutionとbuild-tag評価が必要になりscope外の型情報joinへ近づく

## 影響

flagなしの`gom surface`出力はlane Aのcompiler-owned inventoryのままである。`-check-generated`はread-onlyで、generated fileや`.gomi`を書かない。`oracle` objectは`gom.surface.v1`内のadditive fieldとし、flag指定時だけ出す。

## 検証観点

- synthetic matrixでinventoryとgenerated Goが一致し、`missing` / `unexpected`が空
- 人工的なphysical surfaceでmissing functionとunexpected functionを検出できる
- handwritten exported package-level symbolが`origin=handwritten`で出る
- `@extern` backingはhandwritten additiveへ重複計上されない
- 同一入力でdeterministic outputを維持する
