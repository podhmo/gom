# non-constant format stringのE0001へfmt.Fprint/constant format noteを付ける

- 状態: adopted
- 日付: 2026-12-16

## 文脈

Gomのstring interpolationで組み立てた文字列を`fmt.Fprintf`のformat argumentへ渡すと、生成Goに対するgo vetが`non-constant format string in call to fmt.Fprintf`を報告し、gomではE0001になる。E0001はGo toolchain全般の診断なので、利用者がGom interpolationとGo format string contractの違いへ辿りにくい。

## 決定

go toolchain diagnosticのmessageがexactly `non-constant format string in call to fmt.Fprintf`の場合に限り、E0001へ次のnoteを付ける。

```text
use fmt.Fprint for an already-assembled string, or keep the format string constant and pass values as arguments
```

agent guideには同じ2路のcanonical recipeを書く。interpolation済みの文字列は`fmt.Fprint`で出力し、formatを使うときはformat stringをconstantにしてdynamic valueをargsへ渡す。言語側format機能、`String + String`演算子、printf-like stdlib helperは追加しない。

## 適用範囲

対象は`fmt.Fprintf`のexact messageだけとする。`fmt.Printf` / `fmt.Sprintf`やcustom printf wrapperにも同種の問題はあるが、non-format counterpartやwriterの有無が違うため、このlaneではnoteを広げない。Go toolのmessage変更でnoteが出なくなることはあっても、違う診断へ誤って付けることは避ける。

## 却下した形

- **すべての`non-constant format string`へ付ける**: custom printf wrapperでは`fmt.Fprint`が対応策にならないことがある。
- **E0001 explanationだけへ書く**: E0001はgo build/vet/test全般の診断なので、format問題以外へnoiseになる。exact shapeのnoteだけを付ける。
- **言語側format機能やprintf-like helperを足す**: string assembly設計全体を必要し、このlaneの観測需要を超える。
