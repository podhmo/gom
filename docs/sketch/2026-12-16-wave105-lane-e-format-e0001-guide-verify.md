# wave105 lane E verification — format/string assembly guide and E0001 note

- 日付: 2026-12-16
- lane: [wave105 prompts](2026-12-16-wave105-prompts.md) E
- 対象: interpolation済み文字列を`fmt.Fprintf`へ渡すとvet由来E0001になる初回つまずき（FORMAT-E0001-GUIDE-1）

## red-first

実装前に`internal/build/gopos_test.go`へ`GoToolDiagnostics`のテストを追加し、vetのexact message `non-constant format string in call to fmt.Fprintf`へだけnoteを要求した。実装前は意図どおり失敗した。

```text
Fprintf notes = []string(nil), want "an interpolated string is already a runtime string value, not a printf format; pass it to fmt.Fprint, or keep the format string constant and pass values as separate fmt.Fprintf arguments"
```

同じテストでは`fmt.Errorf`側にnoteがないことも固定した。実装後は通る。

## 決定した境界

promptsどおり、guide-firstとexact diagnostic noteだけに限定する。

- interpolation済み文字列はruntimeに組み立て済みの値であり、printf format stringではないことをguideへ書く
- すでに組み立てた文字列は`fmt.Fprint`へ渡す recipeをcanonicalにする
- printf-styleのformatが必要なら、format stringをconstantに保ち、値は`fmt.Fprintf`の個別argumentへ渡す
- E0001へのnoteはvet messageがexactly `non-constant format string in call to fmt.Fprintf`のときだけに限定する。`fmt.Errorf`など他calleeや他のgo tool messageには付けない
- 言語側format機能、`String + String`演算子、printf-like stdlib helperは入れない

## 実装

`build.GoToolDiagnostics`がgo tool出力をE0001へ畳む位置で、exact messageだけを判定してnoteを追加する。位置対応やraw output保持、他のE0001翻訳規則は変えない。

## output evidence

一次probeで`fmt.Fprintf (os.Stdout, "hello ${name}\n")`を`gom test -format text`へ通すと、E0001へ次のnoteが出る。

```text
error[E0001]: non-constant format string in call to fmt.Fprintf
  --> ./tmp_e0001probe/probe.gom:7:3
   |
7  |   fmt.Fprintf (os.Stdout, "hello ${name}\n")
   |   ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
   |
   = note: an interpolated string is already a runtime string value, not a printf format; pass it to fmt.Fprint, or keep the format string constant and pass values as separate fmt.Fprintf arguments
```

同じprobeを`fmt.Fprint`へ変えた形は`gom test -format text`でsuccessになる。guideの`fmt.Fprint` / constant-format `fmt.Fprintf`例は`gom check`でも通ることを確認した。

## 検証

```sh
go test ./internal/build -run TestGoToolDiagnosticsNonConstantFprintfNote -count=1
go test ./internal/build -run TestGoToolDiagnostics -count=1
go test ./internal/diag -count=1
go test ./skills -count=1
go generate ./internal/diag
gofmt -l .
go vet ./...
sh scripts/check-sumtype.sh
go test ./... -count=1
```

最終状態では`gofmt`は空、`go vet`、`check-sumtype`、`go test ./... -count=1`はすべてpass。`check-sumtype`の`missing cases for Shape_Rect`は意図したcanaryで、直後のdetection confirmedが成功条件である。

## 同期した文書

- guide `gom-agent-guide/SKILL.md`のStrings and interpolation節に、`fmt.Fprint`とconstant format+argsのrecipeを追加
- spec §12 item 6に、exact shapeへだけE0001 noteを付ける規則を追加
- `gom explain E0001`（`internal/diag/codes.go`）と生成物`docs/error-codes.md`を同期

## 残件・scope外

- `fmt.Printf`には`fmt.Print`、`fmt.Sprintf`には組み立て済み文字列そのもの、という対応はguideの一般則から分かるが、E0001 noteは`fmt.Fprintf`だけに限定した
- `fmt.Errorf`のnon-constant formatにはnoteを付けない。`errors.New`やconstant format+argsの選択は別の文脈で説明済み
- 言語側のformat機能、文字列結合演算子、printf-like stdlib helper、string assembly設計全般は未採択のまま
