# wave105 lane E verification — format/string assembly guide and E0001 note

- 日付: 2026-12-16
- lane: [wave105 prompts](2026-12-16-wave105-prompts.md) E
- 対象: FORMAT-E0001-GUIDE-1。interpolation済み文字列を`fmt.Fprintf`へ渡したときのvet由来E0001

## red-first

実装前に`TestGoToolDiagnosticsNonConstantFormatNote`を追加し、exact message `non-constant format string in call to fmt.Fprintf`にnoteが付くことを期待した。実装前は次のとおりnoteなしで失敗した。

```text
fmt.Fprintf notes = []string(nil)
```

同じテストでは`non-constant format string in call to fmt.Printf`にはnoteを付けないことも固定した。このlaneではwriter付き`fmt.Fprintf`のexact shapeだけを対象にする。

## decision

[decision](../decisions/2026-12-16-nonconstant-format-e0001-note.md)のとおり、E0001のmessageがexactly `non-constant format string in call to fmt.Fprintf`の場合に限り、次のnoteを付ける。

```text
use fmt.Fprint for an already-assembled string, or keep the format string constant and pass values as arguments
```

`fmt.Printf` / `fmt.Sprintf` / custom printf wrapperへは広げない。non-format counterpartやwriterの有無が違うためで、exact shapeを外れるmessage変更でも誤ったnoteを出さない。

## implementation / end-to-end evidence

Go toolchain output foldingの`GoToolDiagnostics`で、go build/go vet/go test共通のE0001変換後にexact messageを見てnoteを足す。format string APIの解釈や新しい診断codeは入れない。

interpolation済み文字列をformat argumentへ渡す再現projectで`gom build -vet`を実行すると、E0001にnoteが付いた。

```text
message: non-constant format string in call to fmt.Fprintf
notes: ['use fmt.Fprint for an already-assembled string, or keep the format string constant and pass values as arguments']
source: go
tool: go vet
```

canonical recipe側へ書き換えた形（`fmt.Fprint`とconstant format+args）は同じprojectで`gom build -vet`がexit 0になり、diagnosticなしのsummaryだけを返した。

## guide recipe

`skills/gom-agent-guide/references/language-fundamentals.md`へ`String assembly and fmt`を追加した。

- interpolation済みの文字列は`fmt.Fprint`で出力する
- formatを使うときはformat stringをconstantにしてdynamic valueをargsへ渡す
- 言語側format機能、`String + String`演算子、printf-like stdlib helperは追加しない

guide内のcode blockは`TestSkillSnippets`でcompile確認される。

## 検証

lane固有のテスト:

```sh
go test ./internal/build -run 'TestGoToolDiagnostics' -count=1
go test ./skills -run 'TestSkillSnippets|TestSkillSymlinks' -count=1
```

repo全体では次をすべて通した。

```sh
gofmt -l .   # 出力なし
go vet ./...
sh scripts/check-sumtype.sh
go test ./... -count=1
```

## 同期した文書

- decision追加: exact shapeへのE0001 noteとguide recipeの方針
- spec §12 item 6: exact shapeにnoteが付くことを明記
- design: `GoToolDiagnostics`のfoldでnoteを足すことを明記
- `gom explain E0001`（`internal/diag/codes.go`）と生成物`docs/error-codes.md`を同期
- `docs/decisions/README.md`を`go generate ./internal/tool/decisionsdoc`で同期

## 残件・scope外

- `fmt.Printf` / `fmt.Sprintf` / custom printf wrapperへのnote拡大はしない。利用観測が揃ったら別laneでcounterpartごとの文面を決める
- 言語側format機能、`String + String`演算子、printf-like stdlib helperは入れない
- format/string assembly一般の設計（logging、structured output、percent escapeなど）は解決しない
