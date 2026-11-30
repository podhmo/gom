# wave72 lane C `any` partial application lint 検証

## 結論

raw Go `any` への関数値流入を一律warningにする案は不採用。accidental partial applicationと deliberate type inspectionが同じ静的形になり、false positiveを避ける根拠がない。

## probe

```gom
package ex

import go "fmt"

fn add (x: Int) (y: Int) -> Int = x + y
fn print_partial () -> Unit = ignore (fmt.Println (add 1))
fn print_type () -> Unit = ignore (fmt.Printf("%T\n", add))
```

現行 `gom check` は `ok:true` / errors 0 / warnings 0。`print_partial` は残り適用を忘れた可能性がある一方、`print_type` は `%T` で関数の型を見る正当な形である。どちらも `any` parameterへ関数値を渡している点では同じで、callee側の消費方法は型から分からない。

## 分類

- `fmt.Println (add 1)`: 事故の可能性はあるが、Go的には関数値を印字した正常な呼び出し
- `fmt.Printf("%T\n", add)`: deliberate。関数値そのものが必要
- reflect/type switch/type-erased container: callee内部で関数値を意味ある値として使いうる
- `ignore` / wildcard / match `_`: 値を捨てる面なので既存 W0901の範囲

## 採否

`any` boundaryは受け渡し面であって破棄面ではない。warningを出すと少なくとも `%T` / reflect / debug用途を false positiveにするため不採用。callee名allowlistも保守対象がGo API全体へ広がり、同じ区別不能を解決しない。

## 残件

なし。wave40 decisionの `any` scope外扱いを確定させる。実装変更はしない。

## checks

probeの一時fixtureは削除済み。`git diff --check` pass。文書のみの変更。
