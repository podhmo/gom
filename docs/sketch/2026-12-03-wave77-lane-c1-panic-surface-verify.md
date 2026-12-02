# wave77 lane C1 panic送出surface 検証

- 日付: 2026-12-03
- lane: wave77 C1
- 対象: invariant violation / unreachable を formatted panicで落とす最小surfaceの採否

## 観測

### goast側の需要

`experiments/goast` では panic送出shimは `scanner_panic_size` だけだった。

```go
func scannerPanicSize(fileSize, srcSize int64) struct{} {
	panic(fmt.Sprintf("file size (%d) does not match src len (%d)", fileSize, srcSize))
}
```

利用は scanner invariant `file.Size() != str.length src` の1箇所。parser bailoutは panic/recoverではなく explicit stateへ写されており、recover需要とは分離できている。

### 既存surface

- `todo ()` は generic `a` を返す穴で、generated Goは `rt.Todo[T]()`、runtime panic messageは `gom: todo` 固定
- `Panic.install` は uncaught panic observerで、raise/capture APIではない
- 言語本体に `recover` はなく、Go panicは伝播させる方針
- [panic-capture-boundary-adapter](../decisions/2026-11-30-panic-capture-boundary-adapter.md) は panic capture を project-local `@extern` adapterの正とし、toolchain/stdlibの汎用adapterを置かない決定済み

## 候補評価

| candidate | 評価 |
| --- | --- |
| `Panic.raise` / `Panic.fail` を追加 | 現時点では不採用。goast需要1箇所に対し、payload型・generic return・observer表示・escape semanticsをcompiler contractへ入れる割に利得が小さい |
| variadic format / invariant専用API | 不採用。string interpolationがあるGomでformat APIを複製し、用途をpanicへ固定しすぎる |
| project-local `@extern` | **採用**。数行で足り、signature driftはextern検査とgenerated Go compileが見る。goast現行形が既にこの形 |
| recoverやcaptureと抱き合わせる | 不採用。既存decisionどおりrecoverは入れず、raise需要とは分ける |

## 決定

[panic-raising-surface-not-adopted](../decisions/2026-12-03-panic-raising-surface-not-adopted.md) として、formatted panic送出surfaceは需要不足のため採用しないことにした。`Panic.install` と `recover`非採用方針は変えない。

## 残件

compiler実装の残件なし。複数projectで同種shimが再発した場合だけ、decisionに書いた再検討条件で戻す。

## checks

調査 lane。docs以外のcompiler実装変更なし。PR作成前に repo 全体の `gofmt -l .` / `go vet ./...` / `go test ./...` を実施する。
