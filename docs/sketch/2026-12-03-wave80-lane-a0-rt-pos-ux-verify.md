# wave80 lane A0 RT-POS-UX 検証

- 日付: 2026-12-03
- lane: wave80 A0
- decision: [runtime panic 表示の `.gom` file:line:col 化](../decisions/2026-12-03-runtime-panic-position-display.md)

## 調査結果: 具体 gap

eval 側の E90xx は `failData(...).At(sp)` を通る span 付き診断であり、既に file:line:col を表示する。compiled binary 側は生成 Go の `//line` で traceback に `.gom` file:line が出るが、Go runtime の traceback 表示形式に列がない。`//line file:line:col` を生成しても runtime traceback は列を落とすことを Go probe で確認した。

したがって lane A0 で現実的に閉じられる gap は次の 2 つに限定した。

1. `gom run` / `gom test` という compiler が stderr/output を仲介できる経路で、source map を使って解決可能な frame を best effort に `file:line:col` 表示へ寄せる
2. compiler 自身が panic payload を生成できる `todo ()` では、stack frame 逆引きに依存せず panic message 本体へ正確な `.gom` file:line:col を入れる

除算ゼロ・nil dereference・index out of range など Go runtime 自身が出す panic への explicit check 生成は、意味・性能・inline 化への影響と全 runtime error の列挙コストが大きいため scope 外とした。compiled binary を `gom run` なしで直接実行した場合の standard traceback に列を出せない制約も残る。

## 実装

- `gom run` は普通の stderr を streaming のまま通し、`panic:` / `fatal error:` 以降だけを process 終了時に `RenderStackInPlace` で書き換える。PC offset は残す
- `gom test` の rendered trace でも source-map mapped frame を `file:line:col` にする。raw trace は従来どおり残る
- `todo ()` の生成コードは `rt.Todo[T]("FILE:LINE:COL")` を出し、panic message は `gom: todo at FILE:LINE:COL` になる
- ambiguous（同じ `.gom` line を複数 construct が主張する）/ unmapped frame は生の `file:line` のまま残す。列を推測しない

## 検証

### `gom run` の除算ゼロ

入力:

```gom
package main

fn main () -> Unit = {
  let x = 0
  ignore (1 / x)
  ()
}
```

出力（stderr、終了コード 2）:

```text
panic: runtime error: integer divide by zero

goroutine 1 [running]:
main.main()
	/tmp/gomrtp/pan.gom:5:11 +0x9
```

`m.gom:5` ではなく `m.gom:5:11` になり、PC offset `+0x9` が残る。stdout に compiler の message stream は混ざらない。

### `todo ()` の panic message

入力:

```gom
package main

fn boom () -> Int = todo ()

fn main () -> Unit = {
  ignore (boom ())
  ()
}
```

出力（stderr、終了コード 2）:

```text
panic: gom: todo at pan.gom:3:21

goroutine 1 [running]:
github.com/podhmo/gom/rt.Todo[...](...)
	/home/ubuntu/repos/gom/rt/rt.go:39
main.boom(...)
	/tmp/gomrtp/pan.gom:3
main.main()
	/tmp/gomrtp/pan.gom:6:11 +0x45
```

一行関数では `main.boom` frame の line 逆引きが ambiguous なので stack 上は `file:line` のままだが、panic message 本体が hole の正確な `file:line:col` を持つ。これは `gom run` を介さない直接実行でも残る。

### automated tests

- `TestPanicTraceWriterStreamsOrdinaryStderr`: panic 前の通常 stderr が byte-identical に streaming される
- `TestPanicTraceWriterRewritesOnlyCrashOutput`: `panic:` 以降だけが capture/render される
- `TestRenderStackInPlace`: source-map mapped frame は列付き、ambiguous/unmapped frame は据え置き、PC offset が残る
- `TestRenderStackDrift` / `TestRenderStackAmbiguous`: `gom test` 側 rendered trace の列表示と ambiguous 据え置き
- `TestRunPanicRewriteAddsGomColumn`: 実際の `gom run` で `m.gom:5:11 +0x...` を確認
- `TestRunTodoPanicMessageIncludesPosition`: 実際の `gom run` で `gom: todo at ...m.gom:3:21` を確認
- `TestTodoPanicCarriesGomPosition`: `rt.Todo` の payload 契約
- codegen golden / stdlib generated output: `rt.Todo[...]("...")` の生成を pin

### repo gates

- `gofmt -l .`: empty
- `go vet ./...`: pass
- `sh scripts/check-sumtype.sh`: pass（canary の missing-variant detection 確認を含む）
- `go test ./...`: pass

## 残る制約

- Go runtime traceback 自体に列表示がないため、`gom run` / `gom test` を介さない直接実行では runtime frame の列は出ない
- runtime が印字するのは file:line だけなので、同じ `.gom` line に複数 construct がある frame は列を安全に選べない。ambiguous frame は生の `file:line` を残す
- panic header が行頭の `panic:` / `fatal error:` で始まらない異常出力（runtime が別形式で出す致命的エラー）は rewrite 対象外
- 除算などの operator 位置を panic message 本体へ入れるには explicit check が必要であり、本 lane では採用しなかった
