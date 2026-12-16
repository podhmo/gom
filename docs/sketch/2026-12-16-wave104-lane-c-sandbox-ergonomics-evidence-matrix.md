# wave104 lane C evidence matrix — sandbox run 3 language ergonomics

- 日付: 2026-12-16
- lane: [wave104 prompts](2026-12-16-wave104-prompts.md) C
- 性質: audit-only。言語機能・spec・diagnostic behaviorは変えない
- 入力: [sandbox run 3 findings](ja/2026-12-16-sandbox-explorer3-findings.md)、[run 3 log](ja/2026-12-16-sandbox-explorer3-log.md)、[run 3 recheck](ja/2026-12-16-sandbox-explorer3-recheck.md)、[v0.1.0 clean consumer inventory](2026-12-16-sandbox-v010-clean-consumer-inventory.md)、[wave74 gotcha分類](2026-12-02-wave74-lane-g-goast-gotchas-verify.md)、[named-int-arith decision](../decisions/2026-11-17-named-int-arith.md)

## 集約表

頻度は統計ではなく観測の粗さを示す。run 3の対象toolはenvsub/urlx/diffstat/semverx/pathx/percolの6件だが、探索課題が独立样本ではないため分母は参考値である。

| 項目 | 再現probe（current compiler） | 頻度・需要の観測 | 現行workaround | workaround cost | 言語変更の複雑性 | diagnostic/guideで済む範囲 | 独立decision候補と優先順位 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| fd / narrow unsigned integer bridge | `os.Stdin.Fd ()`はE0501`result 0: uintptr is not supported yet`。`syscall.Open`はE0501`parameter perm: uint32 is not supported yet`。`syscall.Stdin`と`os.OpenFile`はpass | percol 1件で致命的。terminal UI / `/dev/tty` / low-level syscall adapterでは高いが、一般CLI全体では niche | stdin tty限定なら`syscall.Stdin`。file read/writeだけなら`os.OpenFile`で`/dev/tty`を開ける。raw terminal fdが必要ならGom内workaroundはなくGo adapterを書く | 高。`extern`もhidden symbolを参照できずE0509。用途を削れば回避できるが、percol本来形は作れない | 中〜高。`uintptr`はmachine-widthだがfdはsmall integer handle。`uint32` permissionも幅・range・target exactnessを決める必要がある。全面公開でなくfd/file-mode専用bridgeに絞れる | 小さい。現行制約と`os.OpenFile`までの到達範囲はdocs化できるが、raw terminal fdの欠落はdocsでは消えない | **bridge decision候補: 優先度2**。`Fd`専用型/helperまたはfile-mode専用変換を認めるかを1件に絞る。全面`uintptr`公開は別扱い |
| Byte ergonomics | `str.get`/`Go.conv 97 : Byte`はpass。`a < b`はE0401`expected an ordered type, got Byte`、`b + 1`と`-> Byte = 97`はE0401`expected a numeric type, got Byte` | percolのEnter/Backspace/Ctrl-Cとtabwriter padcharで観測。raw terminal/binary protocolでは中。通常text CLIでは低い | `str.get 0 "\r"`から取る、`Go.conv 97 : Byte`、比較/算術は`Go.conv b : Int`へ一度 widen する | 中。正しく動くがASCII制御文字の意図が読みにくく、頻出するとnoiseが大きい | 中。ASCII helperや`Byte` comparisonだけなら小〜中。byte literal/general arithmeticはinteger modelと`Char`境界を含むため中 | 中。guideへcontrol-byte recipeを足せば発見性は改善する。ただし記述noise自体は残る | **Byte ergonomics decision候補: 優先度3**。byte literal/ordering/arithmeticを一括せず、ASCII/control constant helperまたは`Byte`の`ord`許可のどちらか最小scopeで決める |
| application precedence / negative literal diagnostic hint | `Err e.Error ()`はE0407`type argument for a could not be determined` + E0401`expected Result ?1 (-> String), got Unit -> ?2`。`assert_eq (const_neg ()) -1`はE0801`test body must have type Unit or Result Unit e, got Int -> Unit` + E0401。括弧版はpass | run 3でurlxとsemverxの2件。初心者がGo/ML習慣で書く形なのでconsumer頻度は高め。wave74でもselector/application括弧はguide gapと分類済み | `(Err (e.Error ()))`、`(-1)`。一度知ればcostは低い | 低いが、初回failureの原因特定costが高い | 中。parse形状とtype errorの結合を慎重に限定しないとfalse positive/noiseになる。E0401 provenanceやE0801と重複しない設計が要る | 中〜大。guideには既に規則があるが、エラー時のhintはguideでは補えない。tutorial/common mistake強化は有効だが完全ではない | **diagnostic hint decision候補: 優先度1**。1つのlaneでもよいが、application-selectorとnegative literalの2 patternを別fixtureで限定する |
| format/string assembly | interpolation済み文字列を`fmt.Fprintf`へ渡すと`gom check`はpass、`gom test`ではgo test/vet由来E0001`non-constant format string in call to fmt.Fprintf`。`fmt.Fprint`版はisolated probeでpass | percolで観測。printf-style logging/CLI renderingでは中〜高。ただし初回のつまずき以外は`fmt.Fprint`/`fmt.Sprintf`で進める | `fmt.Fprint`、またはformat stringとargsを分けて`fmt.Fprintf`をGo本来の形で使う。長いassemblyはinterpolationかGo builder | 低〜中。回避は短いが、Go習慣からの移行で気付きにくい | 言語format機能は中〜高。printf-like stdlib helperは中。vet診断の説明/hintは低〜中 | 大きい。guideに「interpolation済み文字列はformat stringへ渡さない」recipeを足せば多くは済む。E0001翻訳へ限定的なnoteを足す余地はある | **guide-first / diagnostic-note候補: 優先度4**。言語側format機能のdecisionは需要観測が増えるまで開かない |
| imported Go named scalar operator/conversion ergonomics | `token.Pos`どうしの`<`・`+`、`token.Pos + 1`、`Go.conv`双方向はすべてpass。`token.Pos + Int`はE0401`expected go/token.Pos, got Int` | sandbox run 3では直接観測なし。gom-usecases goparserではposition-heavy codeの存在がknownだが、現在のconversion noise頻度は未計測 | 同じnamed type同士とuntyped literalは変換不要。`Int`など別型と混ぜる場合だけ`Go.conv` | 低〜中。Goと同じ型境界であり、必要な箇所では明示変換できる | 現状を広げる場合は中。named×builtinの混在を許すとGo assignabilityを超え、暗黙数値幅変換やnominal erosionへ入る | 大きい。guideのtype mappingには同型operator/untyped literal/mixingはE0401と既に明記済み。wave74でも`token.Pos`どうし比較は直接通ることを確認済み | **implementation候補は作らない。優先度5/close候補**。open questionの前提「大小比較や算術に`Go.conv`が必要」はcurrent compilerでは誤り。混在conversionだけに絞るなら別需要を観測し直す |

## probe evidence

probeは`/tmp/gom-wave104c-probes`の`example.com/wave104c` moduleで、current branch build`gom version v0.1.1-0.20261216064120-dbb0922405f7`（lane B head`dbb09224`）に対して実行した。repo外scratchなのでfixtureは残さない。moduleは`replace github.com/podhmo/gom => /home/ubuntu/repos/gom`を使う。

### fd / narrow unsigned integer bridge

probe:

```gom
import go "os"
import go "syscall"

fn stdin_fd () -> Int = os.Stdin.Fd ()
fn open_tty () -> Result Int GoError = syscall.Open ("/dev/tty", syscall.O_RDWR, 0)
```

結果:

```text
exit 1
E0501: Go symbol `os.Fd` is not exposed: result 0: uintptr is not supported yet
E0501: Go symbol `syscall.Open` is not exposed: parameter perm: uint32 is not supported yet
```

比較probe:

- `fn stdin_fd () -> Int = syscall.Stdin` — pass
- `fn open_tty_file () -> Result (Ptr os.File) GoError = os.OpenFile ("/dev/tty", os.O_RDWR, 0)` — pass
- `extern go "syscall" { fn Open ... (perm: Uint) ... }` — E0509。hidden member自体をextern bindingの参照に使えない

論点:

- `os.OpenFile`がpassするため、「`/dev/tty`へ一切到達できない」は正確ではない。fileとしてread/writeする用途は開ける
- ただしraw terminal制御では`golang.org/x/term`がfd `int`を要求し、`os.File.Fd()`は`uintptr`resultでhidden、`syscall.Open`は`uint32`parameterでhiddenなので、pipe入力とtty入力を分けるpercol形へは届かない
- 全面`uintptr`公開とfd bridgeは分けられる。fdはpointer arithmeticではなくsmall integer handleなので、machine-width integerを言語へ入れなくても専用型/helperで閉じられる可能性がある
- `uint32` permissionについては、named `os.FileMode`は既にliteral conformが効く一方、raw `uint32` parameterだけがhidden。`syscall.Open`を直接開くより、fd取得とfile-mode変換を分けて考える必要がある

### Byte ergonomics

passするworkaround probe:

```gom
import "str"

fn first_byte (s: String) -> Byte = match str.get 0 s {
  Some b -> b
  None -> Go.conv 0 : Byte
}

fn ascii_a () -> Byte = Go.conv 97 : Byte
```

operator/literal probe:

```text
a < b       => E0401: expected an ordered type, got Byte
b + 1       => E0401: expected a numeric type, got Byte
-> Byte = 97 => E0401: expected a numeric type, got Byte
```

論点:

- 現行`Byte`仕様はdecisionどおりで、bugではない。需要はterminal control byteとbinary/protocol paddingという具体的領域で観測された
- `Go.conv 97 : Byte`は短いが、control codeの意味が数値で残る。`str.get 0 "\r"`は意図は読めるが`Option`のunwrapが必要で、定数としては重い
- `Byte`へ`<`だけを足す、ASCII/control constant helperを足す、byte literalを足す、算術まで足すのは別の複雑性を持つ。一括で「Byte ergonomics」を実装しない方がよい
- `Char`との境界やbinary dataでの数値解釈を曖昧にしないため、general integer化は現行decisionの方向と衝突する

### application precedence / negative literal diagnostic hint

application probe:

```gom
fn bad (e: GoError) -> Result Int String = Err e.Error ()
fn good (e: GoError) -> Result Int String = Err (e.Error ())
```

結果（badだけ）:

```text
exit 1
E0407: type annotation required: the type argument for `a` could not be determined
E0401: type mismatch: expected Result ?1 (-> String), got Unit -> ?2
```

negative literal probe:

```gom
test "negative argument" {
  assert_eq (const_neg ()) -1
}
```

結果:

```text
exit 1
E0801: a test body must have type Unit or Result Unit e, got Int -> Unit
E0401: type mismatch: expected a numeric type, got Int -> Unit
```

`assert_eq (const_neg ()) (-1)`はpass。

論点:

- どちらも型システム上は正しい失敗だが、利用者が直すべき編集は括弧1箇所であり、現行messageはその編集へ直接つながらない
- application+selector側はparseが`Err e`へ`.Error`を続けた形になる。negative literal側は`assert_eq x - 1`のbinary minusとして読まれた結果、test bodyが`Int -> Unit`に見える
- hint実装は「型エラー一般へ親型contextを付ける」話ではなく、これらのparse/type shapeをexactに検出する必要がある。lane Bのcollection provenanceとは別問題
- guide改善だけでは、エラーが出た時点で原因を辿るcostは残る。consumer頻度が他項目より高いため、最小diagnostic hintの価値は大きい

### format/string assembly

probe:

```gom
fn print_interpolated (name: String) -> Result Int GoError =
  fmt.Fprintf (os.Stdout, "hello ${name}\n")
```

結果:

- `gom check`: pass
- `gom test`: exit 1、go test/vet由来E0001`non-constant format string in call to fmt.Fprintf`
- `fmt.Fprint (os.Stdout, "hello ${name}\n")`: isolated probeでpass

生成Goではinterpolated文字列が`tmp3 := "hello " + tmp2 + "\n"`となり、その`tmp3`が`fmt.Fprintf`のformat argumentへ入る。したがってvet指摘は正しい。

論点:

- Gomのinterpolationはprintf formatではない。`%`を含まない静的prefixでも結合後はnon-constantなので、go vetのprintf analyzerにはformat stringとして扱えない
- `fmt.Fprint`へ退避するのは正しいが、Go習慣では`Fprintf`へ渡しがち。`fmt.Sprintf`が必要な場合も、format stringとargsを分けるGo本来の形に戻せばよい
- 言語側にformat機能を足す場合、interpolation・printf-style・builder/string concatenationのどの問題を解くかを分ける必要がある。現行観測だけでは大きな言語機能の根拠は弱い
- E0001翻訳では`non-constant format string`をexact shapeだけ分類し、`fmt.Fprint`またはconstant format+argsをnoteで示す余地がある。guide recipeでも多くをカバーできる

### imported Go named scalar operator/conversion ergonomics

probe:

```gom
import go "go/token"

fn pos_lt (a: token.Pos) (b: token.Pos) -> Bool = a < b
fn pos_add (a: token.Pos) (b: token.Pos) -> token.Pos = a + b
fn pos_plus_one (p: token.Pos) -> token.Pos = p + 1
fn pos_to_int (p: token.Pos) -> Int = Go.conv p : Int
fn pos_from_int (n: Int) -> token.Pos = Go.conv n : token.Pos
```

結果: すべてpass。一方、

```gom
fn pos_add_int (p: token.Pos) (n: Int) -> token.Pos = p + n
```

はexit 1で、E0401`expected go/token.Pos, got Int`。

論点:

- これは[2026-11-17 named-int-arith decision](../decisions/2026-11-17-named-int-arith.md)どおりの挙動である。同じnamed type同士の算術・比較とuntyped literalのconformは既に実装済みで、`token.Pos`の`Go.conv`が常に必要という前提はcurrent compilerでは誤り
- 残るのは`Int`のような別な数値型との混在で、これはGoでも型が違えば変換が必要な方向に近い。Gom側だけimplicitにするとnominal boundaryとwidth変換を曖昧にする
- wave99 lane Eの残件記述とopen questionの文言は、少なくとも比較・算術一般については古い。残すなら「named scalarとbuiltin numericの混在conversion noise」へ論点を書き換える必要がある
- sandbox run 3ではこの摩擦は直接観測されていない。gom-usecasesのposition-heavy codeでの頻度はあるはずだが、current compilerでどの程度`Go.conv`が残るかは未計測。新規implementation candidateにする前にcorpus再計測が必要

## 優先順位と最小scope

採否決定ではなく、次wave以降の独立decision候補を比較できる粒度へ分けたものである。

1. **application precedence / negative literal diagnostic hint** — consumer頻度が最も高く、初回つまずきのcostが高い。scopeは2つのexact parse/type shapeに限り、general precedenceエンジンやfixerへ広げない
2. **fd / narrow unsigned integer bridge** — 観測頻度は niche だが、raw terminal用途ではin-language workaroundがない。scopeは`uintptr`/`uint32`全面公開ではなく、fd取得またはfile-mode付きopenのどちらを橋渡しするか1つに絞る
3. **Byte ergonomics** — concrete demandはあるがworkaroundはある。scopeはASCII/control helper、`ord`許可、byte literalのどれか1つに絞り、general arithmetic/integer化は分ける
4. **format/string assembly** — まずguide recipe、必要ならexact shapeのE0001 note。言語format機能や`String + String`はこの観測だけでは採択材料が足りない
5. **imported Go named scalar** — implementation candidateを作らない。open questionの前提をcurrent behaviorへ修正し、残すなら混在conversionに限定して需要を再計測する

## 次の台帳同期へ渡す材料

- application precedence / negative literal、fd bridge、Byte ergonomics、format/string assemblyの4件はopen questionを維持しつつ、本matrixへの参照を足す価値がある
- imported Go named scalarのopen questionは現行記述が誤りなので、closeするか「混在conversionのみ」へnarrowingするのがよい。これは仕様変更ではなく台帳修正である
- fdについては`os.OpenFile`が通る点と、`extern`ではhidden memberを rescue できない点をopen questionへ残すと、次の設計者がworkaround境界を見失わない

## checks

audit-onlyでrepo内compiler/source/fixtureの変更なし。probeは上記のとおりcurrent compilerへ実行し、pass/failと主要diagnosticを確認した。repo全体の`gofmt`（空）、`go vet ./...`、`sh scripts/check-sumtype.sh`、`go test ./... -count=1`はすべてpassした。
