# W0501 `Ref.set` precision

- 状態: 採用
- 日付: 2026-12-02

## 決定

compiler-owned runtime helper `rt.RefSet` には W0501を出さない。`Ref.set` はcopied list値をcellへ代入するだけで、sliceをin-place mutateするcalleeではないため、genericなUnit-result copied-list heuristicのfalse positiveと判断する。

## 検証

`Ref (List Int)` への分岐内 `Ref.set` で W0501が出ることをcurrent toolchainで再現した後、positive spec fixture `ok_ref_list_set_no_w0501` で警告が出ないことを確認した。`sort.Strings`のような外部Unit-result calleeへの警告は維持する。
