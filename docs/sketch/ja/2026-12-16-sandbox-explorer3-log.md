> 転記元: [PR #667](https://github.com/podhmo/gom/pull/667) の `sandbox/log.md`（sandbox 探索 run 3）

# sandbox run 3 log

クリーン環境: `GOPATH=/tmp/gom-v010-clean/gopath`、`GOMODCACHE` も同じ場所。compiler は `go install github.com/podhmo/gom/cmd/gom@v0.1.0` で module proxy から入れた `/tmp/gom-v010-clean/bin/gom`。local replace なし。

## 2026-12-16T00:59+09:00 初期化

- `gom init -dir sandbox example.com/gom-sandbox` は `go.mod` / `main.gom` を作った。`go.mod` は exact `github.com/podhmo/gom v0.1.0`、replace なし。
- 生成された `main.gom` は guide の例と書き味が違い、`let _ = fmt.Println("hello")` だった。`ignore` ではない。
- `gom run main.gom` は success。出力 `hello`。
- init/run 後の `go.sum` は `github.com/podhmo/gom v0.1.0` の 2 行だけ。

## 2026-12-16T01:00+09:00 `gom test` 初回依存

- 何も足さず `gom test main.gom` を実行すると E0001。`github.com/google/go-cmp/cmp` の go.sum entry がない。メッセージ中の `to add:` は空行で終わり、詳細側に `go get github.com/podhmo/gom/rt/testutil@v0.1.0` がある。初見だと「空の指示」に見える。
- `go get github.com/podhmo/gom/rt/testutil@v0.1.0` 後は `gom test` success。`github.com/google/go-cmp v0.7.0 // indirect` が go.mod に入る。
- 再現は確実。consumer UX の不備候補: init 時に test 依存まで入れる、`gom test` が自動で依存解決する、または diagnostic の `to add:` 行にコマンドを直接出す。

## 2026-12-16T01:03+09:00 dedupe

- stdin を行単位で読み、出現済み行を `Go.Map String Bool` で落とす `dedupe` を作成。
- `gom check -format text` 一発 success。`bufio.Scanner` の `Scan`/`Text`/`Err` は実例どおり直接使えた。
- `printf 'a\nb\na\nc\nb\n' | gom run dedupe/main.gom` は `a b c` を出力。すんなり書けた。
- `os.Exit 1` の戻りを `ignore` している点は少し奇妙（Go では戻らない関数）だが、実害はなかった。

## 2026-12-16T01:07+09:00 envsub / dollar escape

- `os.Expand` に `Go.func1 lookup` を渡す形で callback adapter はすんなり使えた。これは便利。
- テスト文字列に `$NAME` を書くと Gom の interpolation と衝突し E0201。`\$` は lexer 的には受理される。
- しかし production probe `probes/string_escape_dollar.gom` は `gom check` success なのに `gom build` で generated Go が `"\$"` を出し、`unknown escape sequence` で codegen 自体が失敗。明確な compiler bug。test-only の文字列でも同じ失敗が出た。
- 回避: `let d = '$'` として interpolation で `$` を埋め込むと `\$` を source に書かずに済む。
- `os.Expand` 自体は shell の envsubst と違い `$$` を literal dollar にせず空文字にした。tool としては一部迂回（`$$` 非対応）とする。
- workaround 後 `gom test envsub/main.gom` は success。

## 2026-12-16T01:10+09:00 urlx

- `net/url` で encode/decode/describe/set-query を作った。`url.Parse` の `Ptr url.URL`、exported field write (`u.RawQuery = ...`)、`url.Values` method call がそのまま使えた。
- 最初 `Err e.Error ()` と書いて E0407/E0401。guide 既知の罠どおり `(Err (e.Error ()))` が必要。エラーメッセージは「型が決まらない」中心で、application/field access の優先順位には触れない。初心者には少し遠い。
- `gom test` 2 件 success。CLI も encode/set-query/describe とも期待どおり。`url.Values` の nested slice を意識せず済んだのは大きい。

## 2026-12-16T01:13+09:00 diffstat

- unified diff を読んで file ごとの追加/削除行を数える `diffstat` を作成。`DiffEvent` sum type で行分類し、`Go.Map` + `Ref (List String)` で集計と出現順を持った。
- `gom check` は一発 success。record update、`Ref`、constructor payload 付き `match` はかなり素直。
- `+++` を先に判定して `+` 行と区別するだけの簡易版。sample diff では `a.txt 2 1` / `b.txt 2 1` を出力。テストも success。
- `Ref.set order [path, ..(Ref.get order)]` の spread 周辺では括弧が必要に見える。list 末端追加がないため逆向きに貯めて最後に `List.rev` した。頻度の高いキュー操作には専用 API が欲しい。

## 2026-12-16T01:16+09:00 semverx

- semver 風の strict triple `major.minor.patch` を parse/compare/sort/max する `semverx` を作成。`strings.Split` は List として扱え、`List.traverse_result parse` で一気に parse できた。
- record 型 + `List.sort_by` + sum/record equality で小さなドメインロジックは書きやすい。テストと CLI 両方 success。
- 最初 `assert_eq ... -1` が `Int -> Unit` / E0801 になった。負数リテラルを application 引数に置くには `(-1)` が必要。これは guide 既知だが、エラーは「test body must have type Unit or Result Unit e」で、原因の `-1` には触れない。診断の導線は弱い。
- bare record literal を複数引数に並べた場合も括弧を付けたほうが安全そう。構文上の曖昧さというより読みやすさの問題だが、最初の失敗と重なってデバッグしづらかった。
- pre-release/build metadata 非対応なので semver 厳密版ではない。ここで仕様を広げると parser combinator 的な不足が見えそうだが今回は簡易版に留めた。

## 2026-12-16T01:18+09:00 pathx

- `path/filepath` wrapper を作成。abs/rel/base/dir/ext/clean/join。`filepath.Join(..parts)` の variadic spread は List args からそのまま通った。
- check/test/run すべて一発 success。今回最も摩擦が少なかった。Go stdlib の薄い wrapper はかなり得意。

## 2026-12-16T01:22+09:00 percol / raw terminal / external dependency

- external dependency `golang.org/x/term` を consumer module に `go get` して import できた。module graph 経由の外部 Go package は少なくとも解決できる。
- `os.Stdin.Fd ()` は E0501: `uintptr is not supported yet`。`/dev/tty` を `syscall.Open` で開く方向も `perm: uint32 is not supported yet` で hidden。pipeline 入力の候補と tty 入力を分ける本来の percol 形はかなり苦しい。
- Linux 限定の `syscall.Stdin` は `int` として見え、`term.IsTerminal` / `term.MakeRaw` に渡せた。そこで候補を stdin ではなく file argument から読む形に迂回した。
- Byte は literal/arithmetic がない。Enter/backspace/Ctrl-C の byte は `str.get 0 "\r"` などから取り出す必要があった。`Go.conv b : String` は valid。
- `fmt.Fprintf` に interpolation 済み文字列を渡すと go vet 由来 E0001 `non-constant format string`。ここでは `fmt.Fprint` で回避。複雑な formatting をしたい場合は不便。
- 簡易 `percol` は check/test success。`script` で pty を割り当て `ap\n` を送ると `apple` を選択して exit 0。UI は行を毎回出す簡易版で、矢印キー・画面制御・UTF-8 query は未対応。stdin が tty でない環境では `inappropriate ioctl for device`。

## 2026-12-16T01:31+09:00 領域地図（run 3 / v0.1.0 consumer）

### 得意

- CLI テキスト処理: stdin scanner、行単位変換、重複除去、diff 集計は短く書ける。
- Go stdlib の薄い wrapper: `path/filepath`・`net/url` はほぼそのまま。exported field write と Go method call が効く。
- 小さなドメイン parse/sort: record + sum type + `List.traverse_result` + `List.sort_by` は semverx で快適だった。
- external Go dependency: `golang.org/x/term` を module graph に足して使えた。v0.1.0 consumer でも依存解決は普通の Go module。
- v0.1.0 で改善済み: stdlib inspection (`gom info str`)、`text/tabwriter`、gom 依存の推移 build。

### 不得意

- tty / fd / OS 境界: `os.Stdin.Fd` は uintptr、`syscall.Open` は uint32 で hidden。terminal tool は `syscall.Stdin` 限定の迂回になる。
- byte-level interactive input: Byte literal はない。decision どおり `Go.conv 97 : Byte` は使えるが、定数表や ASCII 判定は書きにくい。
- string formatting: `String + String` も raw string もなく、interpolation 頼み。interpolation 済み文字列を `fmt.Fprintf` に渡すと vet が止める。
- syntax error からの復旧: negative literal や field/method access の precedence を踏んだとき、出る診断が直接原因を示さない。

### 危険

- `\$` は check を通るのに generated Go が invalid になる。check success を信頼して commit すると build/test で初めて壊れる。
- `fmt.Println` など `any` 境界への関数値は deliberate として警告しない decision だが、partial application 事故は `0x...` として静かに出る。少なくとも tutorial 上の注意は必要。
- `gom test` 初回は go-cmp の go.sum 不足で止まる。 diagnostic が解決コマンドを詳細側にしか出さないため、初回 consumer が躓きやすい。

## 2026-12-16T01:32+09:00 最終 validation

- `gom fmt -w` を全 `.gom` に通した。
- `go mod tidy` 後、`golang.org/x/term v0.49.0` は direct require になった。
- `gom check` は dedupe/diffstat/envsub/pathx/percol/semverx/urlx/recheck 各 package で success。
- `gom test` は diffstat/envsub/pathx/percol/semverx/urlx/root で success（計 9 tests）。

## 2026-12-16T01:34+09:00 toolchain UX メモ

- `gom version` は unknown command。`go version -m /tmp/gom-v010-clean/bin/gom` では `mod github.com/podhmo/gom v0.1.0` が読める。release 後の consumer としては `gom version` または `--version` が欲しい。
- `gom guide -o` は embedded guide を offline で展開できた。これは配布物としてかなり便利。
