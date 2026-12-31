> 転記元: [PR #667](https://github.com/podhmo/gom/pull/667) の `sandbox/findings.md`（sandbox 探索 run 3）

# sandbox run 3 findings — v0.1.0 clean consumer

観測元: PR #667 の `log.md` / `recheck.md` / 各 tool と probe。compiler は module proxy から入れた `github.com/podhmo/gom/cmd/gom@v0.1.0`。local replace なし、`GOPATH`/`GOMODCACHE` も新規。

## 明らかな不具合

### 1. `\$` escape が check を通るのに generated Go を壊す

- probe: `probes/string_escape_dollar.gom`
- 現象: `gom check` success。`gom build` は generated Go に `"\$"` を出し、`unknown escape sequence` で失敗する。test-only の文字列でも同じ。
- 期待: guide が `\$` escape を示す以上 `$` に lowering される。未対応なら check 時点で拒否する。
- 性質: compiler bug。implementation-gaps 登録候補というより TODO/bug 修正候補。

### 2. clean module 初回の `gom test` が go-cmp checksum で止まる

- 現象: `gom init` 直後の module で test を足して `gom test` すると、`github.com/google/go-cmp/cmp` の go.sum entry 不足 E0001。
- 回避: `go get github.com/podhmo/gom/rt/testutil@v0.1.0` 後は成功。
- 不備: diagnostic の `to add:` 行は空で、解決コマンドは details 側にだけ出る。初回 consumer の自然な操作で止まる。
- 候補: `gom init` が test 依存まで用意する、`gom test` が不足依存を解決する、または diagnostic の先頭行にコマンドを出す。design 上 testutil を分けた意図はあるので、依存を増やさない diagnostic/UX 修正が最小。

## 次期ロードマップの新機能候補

### 1. `gom version` / `gom --version`

- `gom version` は unknown command。現在は `go version -m $(command -v gom)` でしか release version を確認できない。
- release 後は consumer が compiler version を報告する場面（bug report、guide同期、CI cache）で毎回必要。優先度は高め。

### 2. OS fd / narrow unsigned integer の橋渡し

- `os.Stdin.Fd()` は result `uintptr` で E0501。`syscall.Open` は parameter `uint32` で E0501。
- `syscall.Stdin` は見えるので stdin tty 限定の raw terminal は作れたが、pipe 候補入力 + `/dev/tty` 操作という通常の interactive CLI 形には届かない。
- `uint32`/`uintptr` 非公開は decision どおり。ただし今回 concrete demand が出たので、全面公開ではなく `Fd`/`Open` のための狭い bridge（extern helper、fd 専用型、変換 builtin）を検討する価値がある。

### 3. Byte の ergonomics

- Byte literal や比較・算術がないため、Enter/Backspace/Ctrl-C や tabwriter padchar を `str.get`/`Go.conv` で作る。
- `Go.conv 97 : Byte` は decision どおり使える。ただし terminal input では ASCII 判定や定数表が頻出し、記述が迂遠。
- 候補: byte literal、`<` 比較、`Byte <-> Int` のより短い構文、または stdlib `byte`/`ascii` helper。全面 integer 化までは不要。

### 4. 診断の原因特定（application precedence / negative literal）

- `Err e.Error ()` は E0407/E0401 となり、本当の原因が application/field access precedence だと分かりにくい。
- `assert_eq ... -1` は E0801「test body must have type Unit or Result Unit e」と E0401になり、`(-1)` が必要なことへ辿り着きにくい。
- いずれも guide 既知だが、初回記述で踏みやすい。E0401 call argument provenance の方向に乗せて diagnostic hint を足す価値がある。

### 5. format/string assembly の導線

- interpolation 済み文字列を `fmt.Fprintf` に渡すと go vet 由来 E0001 `non-constant format string` になる。`fmt.Fprint` で回避できるが、Go 習慣からは踏みやすい。
- `String + String` がなく、長い文字列構築は interpolation か外部 builder 頼み。
- 言語機能としては、format helper、string builder 操作面、または guide の printf 注意喚起が候補。仕様を広げるかは未決事項向き。

### 6. compiler intrinsic の inspection surface

- `gom info Go.Map` / `Ptr` / `Chan` / `Task` は読める。一方 `Go` / `Go.Func1` は `stat ... no such file or directory`。
- `Go.funcN`/`Go.fnN` は interop で重要なので、capitalized intrinsic と同じように inspection か `gom explain --concept` への導線があると consumer で迷いにくい。

## 解消を確認した過去の不備

- stdlib surface を clone なしで引けない → `gom info str/list/cmp` で解消。
- `text/tabwriter` が使えない → Uint 対応で解消。実際に整形出力を確認。
- gom 依存を `gom run` が推移的に build しない → lib の `.go` なしで `gom run` 成功。
- external Go dependency は consumer module で普通に使える（`golang.org/x/term`）。

## 仕様どおり／Gom 側の不具合ではないもの

- `fmt.Println` など `any` 境界へ関数値を渡しても警告しないのは decision 済み。ただし partial application 事故は `0x...` と出るので、教程上の注意は残る。
- `uint32`/`uintptr` 非公開、Byte literal なしは decision どおり。上記は「決定違反」ではなく concrete demand の報告。
- `os.Expand` が `$$` を literal dollar にしないのは Go 側の semantics。envsub ツールの制限であって Gom の不具合ではない。

## 推奨順

1. `\$` generated-code bug を直す（再現 probe あり、危険度が高い）
2. 初回 `gom test` の diagnostic/bootstrap を直す（clean consumer の最初の失敗）
3. `gom version` を足す（release 後の基本 UX）
4. precedence/negative literal の diagnostic hint を足す
5. fd/uint32/uintptr bridge と Byte ergonomics を concrete demand 付きで再検討する
