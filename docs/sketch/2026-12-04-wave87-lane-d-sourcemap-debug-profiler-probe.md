# wave87 lane D: debugger/profilerでのsource map活用probe

- 日付: 2026-12-04
- 対象: wave87 lane D（中・調査）
- 結論decision: [debugger-profiler-source-map-usefulness](../decisions/2026-12-04-debugger-profiler-source-map-usefulness.md)

## 結論

現行のper-line re-pinされた`//line`は、追加toolingなしでもDelveと`go tool pprof`で実用になる。breakpoint/source listing/stepping/局所変数表示、CPU profileの`.gom`行帰属を確認した。wave87で追加実装はしない。

## probe環境

- Go 1.27.1
- Delve 1.25.2（Go 1.27未対応警告あり。基本操作は動いたが、version skewの caveat として扱う）
- `/tmp/gom-dbgprobe` / `/tmp/gom-profprobe`のscratch module
- debugger用binaryは`go build -gcflags=all='-N -l'`

## probe入力

debugger probe:

```gom
package main

import go "fmt"

fn add (x: Int) -> Int = x + 1

fn main () -> Unit = {
  let a = add 1
  ignore fmt.Println a
  ()
}
```

profiler probe:

```gom
package main

import go "fmt"

fn fib (n: Int) -> Int =
  if n < 2 { n } else { fib (n - 1) + fib (n - 2) }

fn main () -> Unit = {
  ignore fmt.Println (fib 30)
  ()
}
```

生成Goでは各statementが`//line main.gom:N`でre-pinされていた。例:

```go
//line main.gom:8
	a := add(1)
//line main.gom:9
	tmp1 := int64(a)
```

## Delve probe

unoptimized binaryで次を実行した。

```text
break main.main
continue
list
next
list
next
list
```

観測:

- breakpointは`main.main() ./main.gom:7`に置かれた
- `list`は`.gom` sourceを表示した
- `next`は`main.gom:7` → `main.gom:8` → `main.gom:9`へ進んだ
- さらに`break main.gom:9`がそのまま受理された
- `main.gom:9`で`print a`は`a = 2`を返した

したがって、Gom専用debugger adapterなしでも、行単位の停止・source表示・source line breakpoint・Gom変数の観測は既にできる。

制約:

- `let`の右辺や`fmt.Println`の lowering で出る`tmpN`はGo側の一時変数として見える。式内部のsubexpression単位では追えない。
- `()`に対応する`_ = struct{}{}`はruntime codeとして残らず、probeでは`main.gom:10`に止まらなかった。意味を持たないUnit行なので実害は小さいが、全行にbreakpointできるわけではない。
- optimized binaryでは`add`のinlining/定数畳み込みで`next`が`main.gom:8`を飛ばすことがあった。これはGo一般の最適化効果であり、Gomのsource map固有の問題ではない。
- function endは宣言開始行`main.gom:7`へ戻る表示になることがある。per-line re-pinの規則どおりだが、初見ではやや不思議である。

## pprof probe

`fib(33)`を呼ぶGo testをgenerated packageへ足し、`go test -cpuprofile=cpu.pprof`を取った。`go tool pprof -lines`の上位は次だった。

```text
20ms 66.67% 66.67% 30ms 100% dbgprobe.fib /tmp/gom-profprobe/out/main.gom:6
```

`go tool pprof -list=fib`は`.gom` source付きでhot lineを示した。

```text
ROUTINE ======================== dbgprobe.fib in /tmp/gom-profprobe/out/main.gom
      20ms       30ms (flat, cum)   100% of Total
         .          .      5:fn fib (n: Int) -> Int =
      20ms       30ms      6:  if n < 2 { n } else { fib (n - 1) + fib (n - 2) }
```

したがってCPU profileは既に`.gom` file:line帰属で読める。

制約:

- `fib`のような1行再帰式では、base check・両側のrecursive call・加算が全部`main.gom:6`へ畳まれる。Go profileの行粒度なので当然だが、Gomは1行へ多くを書けるぶん粗く見えることがある。
- columnを持つcompiler内部`SourceMap`はexternal profilerの表示にそのまま出ない。subexpression単位が必要ならGom-aware profiler/viewer側の機能になる。

## path依存のprobe

`gom build -o out main.gom`のようにsource treeと別dirへ生成した場合、生成Goのdirectiveは入力spellingどおり`//line main.gom:N`だった。Go toolchainはこれをgenerated `.go`側のdir基準で解決するため、`out/main.gom`がないとDelveの`list`は`open .../out/main.gom: no such file or directory`になった。

`go tool pprof`はcwdに応じたsource検索をするため、偶然parentの`main.gom`を見つける場合もあったが、profileとbinaryだけを孤立dirへコピーすると次のようにsource listingへ落ちた。

```text
Error: open /tmp/gom-profprobe/out/main.gom: no such file or directory
```

absolute pathで入力した場合はdirectiveもabsoluteになった。

```text
//line /tmp/gom-absprobe/main.gom:5
```

つまりsource lookupは入力path spellingと生成物配置に依存する。absolute pathは安定するがmachine-local pathを生成物へ残し、relative pathは生成物と`.gom`の相対配置が必要である。wave87ではこのtrade-offを変えない。

## 判断材料

追加実装の候補はあるが、現時点ではいずれも需要が具体化していない。

- column付き`//line`: compiler diagnosticの列には効くが、Delve breakpointやpprof表示は実質line粒度なのでdebugger/profiler体験の主改善にならない
- `-o`向けpath正規化: 有用だが、reproducibility/privacyと生成物配置のどちらを優先するかの仕様判断が必要
- `gom debug` / `gom profile` wrapper: Go toolのflagsを正しくforwardするだけでも価値はあるが、現状は`go build -gcflags=all='-N -l'`と`go tool pprof`で届く
- Gom-aware debugger adapter: expression/subexpression mappingやlowered temporaryのhidden化が必要になったときの大きめの投資

## 検証コマンド抜粋

```sh
go build -o /tmp/gom ./cmd/gom
/tmp/gom build -o out main.gom
go build -gcflags=all='-N -l' -o dbgprobe .
dlv exec ./dbgprobe --init=/tmp/dlv.init --allow-non-terminal-interactive=true --check-go-version=false
go test -cpuprofile=cpu.pprof
go tool pprof -top -lines cpu.pprof
go tool pprof -list=fib cpu.pprof
```

## scope外

- debugger/profiler向けpath正規化の採否
- column付き`//line`の採否
- Gom-aware debug adapterやprofile viewer
- `gom run/test`へのprofile起動補助
