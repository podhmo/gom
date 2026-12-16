# non-constant format noteをfmt.Printf/fmt.Sprintfへcounterpart付きで拡大する

- 状態: 採用（wave106 lane F実装、[検証](../sketch/2026-12-16-wave106-lane-f-format-note-verify.md)）
- 日付: 2026-12-16

## 文脈

wave105 lane Eでは、go vetのmessageがexactly `non-constant format string in call to fmt.Fprintf`のE0001へだけ、`fmt.Fprint`またはconstant format+argsを使うnoteを付けた。同じvet diagnosticは`fmt.Printf`と`fmt.Sprintf`でも出る。writerを取らないためcounterpartはそれぞれ`fmt.Print`と`fmt.Sprint`になる。

wave106 lane Fの範囲では、custom printf wrapperへは広げない。Go 1.27のgo vet実出力では、std `fmt`の3関数に加え、module-localなprintf-like wrapperも`non-constant format string in call to example.com/nonconst.logf`の形で報告される。wrapperではwriter有無や戻り値の用途が一意でないため、汎用のnon-format counterpartを機械的に決められない。

## 決定

E0001 noteの対象を、go vetのexact messageが次の3形の場合へ拡大する。

| go vet message | noteのcounterpart |
| --- | --- |
| `non-constant format string in call to fmt.Fprintf` | `fmt.Fprint` |
| `non-constant format string in call to fmt.Printf` | `fmt.Print` |
| `non-constant format string in call to fmt.Sprintf` | `fmt.Sprint` |

note文言はcounterpartごとに分ける。

```text
use fmt.Fprint for an already-assembled string, or keep the format string constant and pass values as arguments
use fmt.Print for an already-assembled string, or keep the format string constant and pass values as arguments
use fmt.Sprint for an already-assembled string, or keep the format string constant and pass values as arguments
```

custom printf wrapperのmessage shapeにはnoteを付けない。format API名が`fmt.Fprintf` / `fmt.Printf` / `fmt.Sprintf`と完全一致するmessageだけを対象にする。

## 理由

3関数とも同じprintf format contractを持ち、Gom string interpolationで組み立てた文字列をformat argumentへ渡した場合の利用者向け対応策が明確である。counterpartが標準ライブラリに1対1で存在するため、wave105 lane Eと同じ2路（already-assembledならnon-format counterpart、formatを使うならconstant format+args）を保てる。

## 適用範囲

言語側format機能、`String + String`演算子、printf-like stdlib helperは追加しない。custom printf wrapper、Go toolchainが将来出す別message shape、`fmt.Errorf`などcounterpartが単純でないAPIは対象外である。

## 却下した形

- **`fmt.Fprintf`限定を維持する**: `fmt.Printf` / `fmt.Sprintf`でも同じ利用者ミスが起き、counterpartが明確なので、限定のままでは発見済みのgapが残る。
- **すべての`non-constant format string`へ付ける**: custom printf wrapperでは`fmt.Print`/`fmt.Sprint`/`fmt.Fprint`のどれも対応策にならないことがある。
- **API名からcounterpartを推測する**: wrapperのwriterや戻り値を見ずに推測すると誤った修正へ誘導する。exact messageだけへ限定する。
