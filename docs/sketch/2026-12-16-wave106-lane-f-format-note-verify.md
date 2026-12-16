# wave106 lane F verification — non-constant format note expansion

- 日付: 2026-12-16
- lane: [wave106 prompts](2026-12-16-wave106-prompts.md) F
- 対象: non-constant format stringのE0001 noteを`fmt.Printf` / `fmt.Sprintf`へ拡大するか決める

## red-first

実装前、`go test ./internal/build -run 'TestGoToolDiagnosticsNonConstantFormatNote' -count=1` は`fmt.Printf` / `fmt.Sprintf`のnotesがemptyで失敗した。実際のgo vet出力を使う`TestGoToolDiagnosticsNonConstantFormatNoteRealVet`も同じ2件で失敗した。

```text
non-constant format string in call to fmt.Printf notes = []string(nil), want "use fmt.Print for an already-assembled string, or keep the format string constant and pass values as arguments"
non-constant format string in call to fmt.Sprintf notes = []string(nil), want "use fmt.Sprint for an already-assembled string, or keep the format string constant and pass values as arguments"
```

## go vet実出力

Go 1.27の`go vet`をtemp moduleで実行し、次のmessage shapeを確認した。

```text
main.go:15:13: non-constant format string in call to fmt.Printf
main.go:16:14: non-constant format string in call to fmt.Sprintf
main.go:17:26: non-constant format string in call to fmt.Fprintf
main.go:18:7: non-constant format string in call to example.com/nonconst.logf
main.go:16:2: result of fmt.Sprintf call not used
```

行番号はfixtureのsource layoutによる。固定したいのはexact message shapeであり、位置や付随するunused-result diagnosticではない。

## 採択した lane 内 decision

[non-constant format noteをfmt.Printf/fmt.Sprintfへcounterpart付きで拡大する](../decisions/2026-12-16-nonconstant-format-note-expansion.md)を採用した。

- `fmt.Fprintf` → `fmt.Fprint`
- `fmt.Printf` → `fmt.Print`
- `fmt.Sprintf` → `fmt.Sprint`
- note文言はcounterpartごとに分ける
- custom printf wrapperにはnoteを付けない

## fixture / test evidence

- `internal/build/gopos_test.go`の`TestGoToolDiagnosticsNonConstantFormatNote`: 3つのstd `fmt` exact messageにcounterpart別noteが付き、`example.com/p.logf`のcustom wrapper shapeには付かないことを固定
- 同じfileの`TestGoToolDiagnosticsNonConstantFormatNoteRealVet`: installed `go vet`の実出力を生成し、std `fmt` 3件とmodule-local wrapperのmessage shapeが現行Goと一致することを確認したうえで、同じnote規則を固定。child processは`testbin.GoCommand`経由にし、temp module inputをGo test cacheへ追跡させる

## 検証

```sh
go test ./internal/build -run 'TestGoToolDiagnosticsNonConstantFormatNote' -count=1
gofmt -l .
go vet ./internal/build ./internal/diag ./skills
go test ./internal/build -run 'TestGoToolDiagnostics' -count=1
go test ./internal/diag ./skills -count=1
go generate ./internal/diag
go generate ./internal/tool/decisionsdoc
```

いずれも通った。repo全体のfmt/vet/sumtype/testはwave106 stack末尾で実行する。

## 同期した文書

- spec §12 item 6: `fmt.Fprintf` / `fmt.Printf` / `fmt.Sprintf`のexact messageとcounterpart別note、custom wrapper除外を明記
- E0001 explanationとgenerated `docs/error-codes.md`を同期
- guide `references/language-fundamentals.md`: `fmt.Fprint` / `fmt.Print` / `fmt.Sprint`の対応を同期

## 残件・scope外

- custom printf wrapperへはnoteを付けない。writer有無、戻り値、logging/error semanticが一意でないため、機械的なcounterpart推測をしない
- `fmt.Errorf`や`fmt.Fscan`など、non-format counterpartが単純に対応しないAPIは対象外
- Go toolchainがmessage shapeを変えた場合はnoteが出なくなる。誤ったAPIへnoteを付けないことを優先し、prefix matchやwrapper名推測はしない
- 言語側format機能、`String + String`演算子、printf-like stdlib helperは引き続き追加しない
