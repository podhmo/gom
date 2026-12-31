# 仕様・実装の整合性と実装自信度の監査

- 日付: 2026-12-31
- 状態: 調査メモ（規範ではない）
- 対象: 現行 `main`（`c4203bc1` 時点）の `docs/spec.md` / `docs/design.md` / `docs/grammar.ebnf` / compiler implementation

## 目的と範囲

TODO・open questions・roadmap に既に載っている項目をなぞるのではなく、仕様・実装・生成物・検証ツールの間で「意味論上の前提がずれている」「実装が生成物の正しさを十分に保証していない」箇所を探した。`docs/problems` にある未解決事項自体は新規発見として扱わず、実装側が事実上決定済みになっているなど、台帳との関係が変わっているものだけを取り上げる。

これは網羅的な形式検証ではなく、コードリーディングと小さい reproducer による監査である。

## サマリ

| 優先度 | 論点 | 評価 |
| --- | --- | --- |
| 高 | record field / variant payload / `@method` の型メンバ名前空間で Go 名衝突を検出できず、コンパイル不能な generated Go を成功扱いで出す | 実装上の欠陥。reproduced |
| 高 | build cache の環境 key がモジュールコンテキストを持たず、rt/stdlib ABI の解釈を呼び出し cwd 由来の 1 値に潰している | 実装上の欠陥の可能性が高い。コード上は明確 |
| 中 | `@method` 境界の `Int`/`Uint` が戻り値で `int`/`uint` へ narrowing され、32-bit target では値が変わりうるが、意味論が spec にない | 仕様の穴 / 設計緊張 |
| 中 | panic policy は「goroutine 起動前 install」が前提だが、spec から時制約が読み取りにくく、遅れ install は silent に観測対象外になる | 契約表示不足 |
| 中〜低 | grammar / problems / internal docs の「正」が実装や spec の後続決定へ追従していない | 文書整合性の問題 |
| 低 | cache hit は generated output の存在だけを見て内容を見ず、warning diagnostics も replay しない | 一部は既知。信頼モデルを明示すべき |

## 1. 型メンバ名前空間の Go 名衝突で invalid Go が出る

### 事実

`core.ExportName` は underscore 区切りを camelize して先頭を大文字にするため、Gom 上は別名でも Go 上は同名になりうる。例えば `foo_bar` と `fooBar` はどちらも `FooBar` になる。

codegen の collision ledger は package-scope の型・変数・関数を対象にしている。`internal/codegen/gen.go` は「Every package-scope value symbol ... distinct Gom names map to the same emitted base (`my_fn` vs `myFn`)」と package scope の衝突だけを扱う。一方、次の型メンバ名前空間は対象外である。

- record field 名
- variant payload の named/labeled field 名
- receiver ごとの `@method` 名
- record field と `@method` の衝突

`internal/check/method.go` も `@method` を receiver ごとの slice に append するだけで、同一 receiver 上の emitted method name の重複を検査していない。

### 最小 reproducer

```gom
package main

type R = { foo_bar: Int, fooBar: Int }

fn main () -> Unit = ()
```

これは `gom check` が exit 0、`gom build` も成功するが、generated Go は次の形になる。

```go
type r struct {
	FooBar int64
	FooBar int64
}
```

sum variant の named payload でも同じである。

```gom
type S =
  | C (foo_bar: Int) (fooBar: Int)
```

generated `s_C` に `FooBar` が 2 つ出る。

`@method` でも明示名だけでなく、default の exported method name 変換で衝突する。

```gom
package main

type W = { x: Int, y: Int }

@method
fn (w: W) foo_bar () -> Int = 1

@method
fn (w: W) fooBar () -> Int = 2

fn main () -> Unit = ()
```

generated Go は同一 receiver に `func (w1 w) FooBar() int` を 2 回出力する。`gom check` は exit 0 だった。

さらに field と method の名前空間は Go では同じ型メンバ名前空間なので、次も invalid Go になる。

```gom
type R = { foo_bar: Int, other: Int }

@method
fn (r: R) fooBar () -> Int = 1
```

### 検証 oracle もこの種の invalidity を見えない

`gom surface -check-generated` は duplicate field reproducer に対して `oracle.status = "match"` を返した。oracle は field/method を map/set で表し、期待側・実体側とも multiplicity を落とすため、「1 個以上ある」ことは検査できるが「2 個あってはいけない」ことは検査できない。

### なぜ整合性上重要か

spec §5 の Go 名衝突規則は package-level の型・値を中心に書かれているが、利用者から見ると compiler は「正しい Gom からコンパイル可能な Go を出す」ことを暗黙の前提にしている。少なくとも `gom check` / `gom build` が成功し、生成物だけが Go compiler で落ちるのは、E0420 や E0608 のような前段診断を設けた既存方針と矛盾する。

また generated surface inventory は信頼できる inventory を目指すが、現状は invalid physical surface を match と判定しうる。

### 提案

1. 型メンバ名前空間の衝突規則を spec/design に明示する。
   - record field 同士
   - 同一 variant 内 payload field 同士
   - 同一 receiver の `@method` 同士
   - record field と `@method`
2. 原則として suffix rename ではなく compile error にするのがよさそう。field/method 名は Go API・reflection・struct tag・interface 実装に直接効くため、黙って rename すると ABI が読みにくい。
3. checker または interface/collision pass で emitted member name を検査する。codegen 後では遅い。
4. surface oracle は少なくとも duplicate declaration を unexpected/mismatch として扱うか、go/types 相当の validity oracle と役割を分けて明記する。

## 2. build cache key がモジュールコンテキストを失っている

### 事実

`cmd/gom/buildcache.go` の `cacheKey()` は rt/stdlib ABI を次のように集める。

```go
exec.Command(gobin, "list", "-f", "{{.Dir}}",
  "github.com/podhmo/gom/rt", "github.com/podhmo/gom/stdlib/...")
```

直前のコメントは「`go list` resolves them in the importing module's build list」と言うが、`cmd.Dir` は設定されていない。したがって実際には `gom build` を起動した process cwd の module context で解決する。

さらに `cacheKey()` は invocation ごとに 1 回だけ lazy compute され、全 package manifest で共有される。一方 compile 側の Go import loader は `compileInputs` 内で dir/module ごとに pool され、module-aware に解決している。cache key だけが module-aware でない。

### 影響

- `gom build /path/to/project` を別 module の cwd から実行すると、対象 project の replace/work の rt/stdlib ではなく cwd 側の rt/stdlib を hash する。
- 1 回の `gom build` が複数 module の dir を入力に取る場合、module ごとに異なる toolchain replacement を 1 つの key へ潰す。
- cwd で `go list` が失敗すると rt/stdlib stat が key に入らず、環境差分がさらに広く共有される。
- `go env` も cwd で実行される。`GOFLAGS` や `GOWORK` の解釈が module/cwd に依存しうるので、これも per-package context ではない。

replace や go.work の stat は package dir から別途記録されているため全てが常に壊れるわけではないが、「その module context で rt/stdlib がどこへ解決されたか」は go.mod/go.work の stat からは分からない。特に workspace 外 cwd からの実行、複数 module 入力、同じ stat を持つ別内容の module ファイル、GOWORK/GOFLAGS の切り替えで誤 hit / 不要 miss の余地がある。

### 提案

1. ABI key を global な `cacheKey()` から分離し、package dir または module pool key ごとに計算する。
2. `go list` / `go env` には `cmd.Dir = dir`（少なくとも module root を決めた dir）を設定する。
3. rt/stdlib resolution failure を「何も hash しない」ではなく key へ明示的に fold する。
4. 2 つの temp module が異なる `replace github.com/podhmo/gom => ...` を持つ regression test を追加する。

### 関連する既知の cache 信頼性論点

以前の `docs/sketch/ja/2026-11-26-buildcache-quint.md` でも指摘されているが、cache hit は recorded output の content hash ではなく存在だけを見る。手で壊した generated file は cache hit では修復されない。現在は compile-time observation と commit-time revalidation が入っているため dependency race はかなり狭められているが、output artifact trust は別論点として残っている。

また cache hit は compile を skip するため warning diagnostics を replay しない。`--strict` で cache を外している実装からは、この非対称を少なくとも運用上認識していることが読み取れる。非 strict の通常利用でも lint warning が初回だけ出て 2 回目で消える挙動は、spec に説明がなく、cache correctness ではなく UX/診断一貫性の論点として整理したほうがよい。

## 3. `@method` の整数幅境界は target-dependent narrowing を隠している

### 事実

spec §3.1 は `Int` / `Uint` を 64-bit integer / unsigned integer と説明する。一方 spec §8.9 は method boundary で root position の `Int`→`int`、`Uint`→`uint` を規定する。

codegen はこの写像に従い、parameter 側では raw machine type から 64-bit internal representation へ widening する。

```go
int64(name)
uint64(name)
```

しかし result 側では逆向きに narrowing する。

```go
int(v)
uint(v)
```

64-bit platform では `int` / `uint` が 64-bit なので多くの場合問題にならない。32-bit platform では `Int` の全値域を `int` に入れられず、Go conversion 規則で値が変わる。`GOOS`/`GOARCH` は build cache key に入っているので、cross-compile は少なくとも実装上は意識されている。

### 問題意識

これは実装が spec に違反しているというより、spec が重要な意味論を書いていない状態である。

- `Int` の通常値表現は 64-bit。
- method boundary では `Int` は `int`。
- result では hidden conversion が入る。
- その conversion は target width dependent に narrowing しうる。

parameter 側は widening なので losslessだが、result 側は lossyである。`Go.Int` は boundary-only として explicit に扱う設計が入った一方で、`@method` の `Int` は raw machine width を暗に引き受ける。interface を実装するために必要とはいえ、「`Int` は常に 64-bit」という利用者モデルとずれる。

### 提案

少なくとも次のどれかを決める必要がある。

1. spec §8.9 に「`Int`/`Uint` result は Go conversion として narrowing され、target width に依存する」と明記する。
2. `Int`/`Uint` を method result の raw machine position に使わせず、`Go.Int`/`Go.Uint` を使う方向へ移行する。
3. 32-bit target で lossy conversion を含む `@method` を reject する。
4. あるいは target-independent を優先し、`Int` result interface 適合を諦めて `int64` を要求する。

現行実装を残すなら 1 が最小修正だが、言語の分かりやすさでは 2 のほうが一貫している。breaking change であるため採否は別 decision が必要である。

## 4. panic policy の install 時制約が利用者契約として弱い

### 事実

spec §10 は `Panic.install` を「プロセス全体で 1 つの同期 observer を初期化時に登録する」と説明する。runtime の Go doc はより強く、「program initialization, before spawning goroutines」と要求する。

generated `go { ... }` root は次の形で、goroutine 開始時点に policy が install されている場合だけ `defer rt.ObservePanic(...)` を置く。

```go
go func() {
	if rt.PanicPolicyInstalled() {
		defer rt.ObservePanic("...")
	}
	// body
}()
```

したがって `go { ... }` では、goroutine 開始後に `Panic.install` してもその goroutine の panic は観測されない。逆に install 後に uninstall/clear した場合でも、開始時に defer 済みなら `ObservePanic` は呼ばれ、その時点の policy を見る。

`Task.spawn` は panic を `await` へ運ぶため常に recover し、報告時に `reportPanic` が現在の policy を読む。したがって spawn 後・panic 前の install でも報告は出るが、spawn 時に policy がなかったため `spawn` 位置は空になる。つまり契約外の timing では `go` と `Task.spawn` で observable behavior が異なり、install/uninstall の timing semantics も対称ではない。

### 問題意識

`Panic.install` は普通の関数として呼べるため、「初期化時」が強制されていない。spec の語だけでも意図は推測できるが、「goroutine 起動前でなければ対象にならない」という重要な時制約は明示的でない。しかも runtime doc が要求する timing を外した場合の挙動は `go` と `Task.spawn` で揃っていない。observer が呼ばれないだけでプログラムは継続/停止するため、利用者には silent な見落としになる。

### 提案

1. spec §10 に「install はいかなる `go` / `Task.spawn` より前に完了しなければならない。開始済み goroutineには遡及しない」と明記する。
2. runtime に「first gom goroutine start 後の install は panic / warning」という fail-fast guard を入れられないか検討する。
3. guide/examples で install を main 先頭または package init 相当に置く規範を示す。

## 5. 文書の「正」と implementation / spec の drift

### 5.1 grammar の PROVISIONAL コメントが古い

`docs/grammar.ebnf` は冒頭で parser の source of truth を自称する。しかし record 関連には「spec never shows a record type declaration」「spec never defines record type syntax」というコメントが残っている。現行 spec §1.2 / §3 は record literal、field punning、type-prefixed literal、contextual inference、Go struct tag などを既に規定している。

同様に grammar 冒頭・注記には `spec 12.4`、`spec 1.1, 11.4` のような現行 section numbering に合わない参照が残っている。grammar の本文規則そのものより、読者がどちらを信じるかを迷わせる問題である。

### 5.2 anonymous record type は実装上は拒否済みだが、spec/problems が追従していない

`docs/problems/2026-11-01-record-type-syntax.md` は inline record type を使えるか未解決としている。しかし実装は次を既に拒否する。

```gom
fn f (p: { x: Int }) -> Int = p.x
```

診断は `anonymous record types are not supported: declare a named record type` であり、事実上「inline/anonymous record type は非対応」という決定が implementation に入っている。ところが spec にはこの禁止が明文化されず、problem も未解決のままである。

これは未解決事項の存在自体ではなく、「未解決のはずの問いへ実装が先に答えを出し、正の文書へ反映されていない」ことが問題である。spec に制約を書くか、problem を更新して仮決定であることを明示するべきである。

### 5.3 `internal/eval/doc.go` の labeled parameter equality 説明が現行と逆

`internal/eval/doc.go` は「Function type equality allows labeled-parameter runs to reorder (types.Equal)」と説明する。しかし spec §2.1 は labeled parameter 列を名前と宣言順で比較すると定め、`internal/types/equal.go` も `ap[i].Label != bp[i].Label` で不一致にしている。コメントだけが旧仕様を引いている。

implementation bug ではないが、evaluator は semantics oracle なので、この種の stale contract は後続変更者を誤導しやすい。

### 提案

- grammar / problems / internal package docs を対象に「spec で決着した後も PROVISIONAL が残っていないか」を定期的に掃除する。
- `docs/problems` は未解決/解決済みだけでなく「実装は仮決定済みだが spec 未反映」を区別できるとよい。
- spec 節番号参照を機械的に検査するか、節番号ではなく stable anchor 名で参照する。

## 推奨する着手順

1. **型メンバ名衝突の compile-time 診断**: invalid Go を出す具体例があり、最も直接的な compiler correctness 問題。
2. **build cache key の module-context 化**: cache correctness は原因追跡が難しく、後になるほど被害が見えにくい。
3. **`@method` width conversion の意味論 decision**: 実装方針次第で breaking change になりうるため早めに決める。
4. **panic install timing の spec 明文化**: 小さい文書修正で効果が大きい。
5. **文書 drift の一括掃除**: anonymous record、grammar PROVISIONAL、eval doc を同じ lane で処理できる。

## implementation-gaps への登録

この調査で仕様・実装・文書のずれと判断したものは `docs/implementation-gaps.md` に登録する。設計判断が必要な論点（`@method` width、panic policy の enforce 方法、cache output trust model）は、この sketch を参照先として残し、台帳では未確定と明示する。
