# v0.1.0 clean consumer sandbox inventory

- 日付: 2026-12-16
- 目的: sandbox 探索 run 3 の観測から、次期 post-release wave / roadmap に入れる新機能候補と機能の不備を整理する
- 関連: [wave101 prompts](2026-12-15-wave101-prompts.md) lane D、探索 archive [PR #667](https://github.com/podhmo/gom/pull/667)、[run 3 log](ja/2026-12-16-sandbox-explorer3-log.md)、[run 3 recheck](ja/2026-12-16-sandbox-explorer3-recheck.md)、[run 3 findings](ja/2026-12-16-sandbox-explorer3-findings.md)

## 結論

run 3 は wave101 候補 D「v0.1.0 consumer dogfoodで最初の壁を分類する」の先行観測として使える。compiler は module proxy の v0.1.0、local replace なし、新規 `GOPATH`/`GOMODCACHE` で検証した。

優先度の高い順:

1. `\$` escape の generated-code bug — 明確な compiler bug
2. clean module 初回 `gom test` の go-cmp checksum / diagnostic UX — 新規 consumer が最初に踏む壁
3. `gom version` — release 後の基本 UX
4. application precedence / negative literal の diagnostic hint — 探索中に実際に踏んだ
5. fd / `uint32` / `uintptr` bridge、Byte ergonomics — decision はあるが concrete demand を観測

## tracker への振り分け

| 項目 | 観測と再現 | 回避策 | 影響する Go 慣用句 | 対応先 |
| --- | --- | --- | --- | --- |
| `\$` escape が generated Go を壊す | `sandbox/probes/string_escape_dollar.gom` は `gom check` success、`gom build` で generated Go `"\$"` が `unknown escape sequence` | `let d = '$'` と interpolation で埋める | shell変数展開、regex replacement、template literal を扱う文字列 | implementation-gaps + TODO（明確な bug） |
| 初回 `gom test` が go-cmp checksum で止まる | `gom init` 直後の module で test追加後 `gom test` → E0001。`go get github.com/podhmo/gom/rt/testutil@v0.1.0` で解消 | migration guideどおり先に `go get` する | Go test/generate後に `go mod tidy` する通常 workflow | TODO（diagnostic UX）。依存自動解決や init 同梱は open question |
| `gom version` がない | `gom version` は unknown command。`go version -m` では `mod github.com/podhmo/gom v0.1.0` を確認できる | `go version -m` | released CLI の bug report / CI cache / guide同期 | TODO（小さい新機能） |
| fd / narrow unsigned integer が足りない | `os.Stdin.Fd()` は `uintptr` で E0501、`syscall.Open` は `uint32` で E0501。`syscall.Stdin` は使える | stdin tty 限定にし、候補入力を file argument にする | terminal UI、`/dev/tty`、低級 syscall adapter | open-questions（全面公開ではなく狭い bridge の設計） |
| Byte ergonomics が低い | Enter/Backspace/tabwriter padcharを `str.get`/`Go.conv`で作る。`Go.conv 97 : Byte` は動く | `Go.conv` / `str.get` | raw terminal input、binary protocol、tabwriter padding | open-questions（Byte literal/ascii helper/比較の要不要） |
| precedence/negative literal の診断が遠い | `Err e.Error ()` は E0407/E0401、`assert_eq ... -1` は E0801/E0401。括弧が必要 | `(e.Error ())`、`(-1)` | Go/ML 習慣の method chain、負数リテラル引数 | open-questions（diagnostic hint。E0401 provenanceとの関係を決める） |
| format/string assembly の導線 | interpolation 済み文字列を `fmt.Fprintf` に渡すと vet 由来 E0001。`fmt.Fprint` で回避 | `fmt.Fprint`、format stringとargsを分ける | printf-style logging / CLI rendering | open-questions（言語機能か guide 修正か） |
| intrinsic inspection が不均一 | `gom info Go.Map` 等は出るが `gom info Go` / `Go.Func1` は `stat ... no such file or directory` | guide/reference を読む | `Go.funcN`/`Go.fnN` adapter の discovery | open-questions（inspection surfaceの設計） |

## tracker に載せないもの

- `fmt.Println` など `any` 境界へ関数値を渡しても警告しないこと — [any-partial-application-lint](../decisions/2026-12-01-any-partial-application-lint.md) で決定済み。観測は `recheck/printfn` に残るが、decision違反ではない
- `uint32`/`uintptr` 非公開、Byte literal なし — それぞれ [uint-first-class](../decisions/2026-11-25-uint-first-class.md) / [byte-type](../decisions/2026-11-17-byte-type.md) どおり。今回は再検討材料として open question にだけ残す
- `os.Expand` が `$$` を literal dollar にしないこと — Go semantics。envsub 側の制限であり、Gom bug ではない

## 解消確認

- stdlib inspection: `gom info str/list/cmp` が consumer module から使える。run 2 gotcha 1は解消
- `text/tabwriter`: Uint 対応で実際に整形出力できた。`sandbox-attempts.md` の `tabl` は run 3 recheck 成功へ更新する
- gom 依存の推移 build: lib の generated `.go` がない状態で `gom run recheck/transbuild/app` が `42` を出した。run 2 の大きな摩擦は解消
- external Go dependency: `golang.org/x/term` を `go get` して利用でき、`go mod tidy` で direct require になった

## 次期 roadmap への提案

wave101 prompts lane D は既にほぼ同じ探索を意図している。次回 wave を組むときは lane D を「済・先行観測あり」として扱い、結果を次の lane に分けるとよい。

- bug fix lane: `\$` escape（spec fixture/golden を追加）
- consumer UX lane: 初回 `gom test` diagnostic + `gom version`
- diagnostics lane: precedence/negative literal の hint 改善
- 設計 lane: fd bridge / Byte ergonomics（decision を再検討するかどうか）
- documentation lane: printf-style formatting と `any` partial application の注意喚起

E（gom-usecases corpus再評価）や F/G は今回の観測では優先度を変える材料が出ていない。D の後続としては、まず clean consumer の最初の壁を潰す修正 lane が価値が高い。
