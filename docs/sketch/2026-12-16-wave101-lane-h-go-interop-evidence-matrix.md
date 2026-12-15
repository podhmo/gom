# wave101 lane H evidence matrix — selfish Go interop open questions

- 日付: 2026-12-16
- lane: [wave101 prompts](2026-12-15-wave101-prompts.md) H
- 性質: audit-only。言語機能・spec・diagnostic behaviorは変えない
- 入力: [gom#668](https://github.com/podhmo/gom/issues/668)、[gom#669](https://github.com/podhmo/gom/issues/669)、[gom#670](https://github.com/podhmo/gom/issues/670)、[gom#671](https://github.com/podhmo/gom/issues/671)、[gom#672](https://github.com/podhmo/gom/issues/672)、[gom#673](https://github.com/podhmo/gom/issues/673)、lane D/F docs

## 集約表

| issue | 現行再現 | 現行 workaround | workaround cost | 言語変更の複雑性 | docsで済む範囲 | 判断材料の要点 |
| --- | --- | --- | --- | --- | --- | --- |
| #668 variadic defined function type | raw funcをvariadic defined func typeへ渡すとE0516 | `Go.conv value : pkg.DefinedFunc` | 低〜中。1行だが発見しにくく繰り返し出る | 中。checkerが通すものをloweringでどこまで暗黙変換するか決める必要がある | 部分。次アクションはdocsで足りるがergonomicsは残る | checker/loweringの不整合を直す意味でも独立decision候補 |
| #669 1-field record `@method` | interface underlyingへ潰れる1-field receiverはE0420 | multi-field wrapper / marker field | 中。公開APIやconstructionにdummy fieldが出る | 中〜高。1-field recordのemit最適化とGo receiver制約が衝突 | 比較的大きい。制約とwrapperは明確に書ける | 需要頻度が分からなければ現行制約維持候補 |
| #670 empty non-nil `Go.Slice` | `Go.nil ()`はJSONで`null`。surfaceに`make`/`empty`なし | dummy elementをappendして`0 0`へslice、またはGo adapter | 低〜中。動くが意図不明・要素型ごとのdummy値が要る | 低〜中。intrinsic追加は小さいが命名・type引数・capacity設計が要る | 部分。回避策は書けるがAPI差は実害 | 小さいfeature decisionとして分割しやすい |
| #671 `@test` helper assertion | helper内`assert_eq`はE0803 | helperは値/Bool/Resultを返し、assertionはtest block | 中。共通assertionを関数化できずtable testが冗長 | 高。testing.T context、helper呼び出し規約、失敗位置の設計が要る | 大きい。多くのtable-driven testは値返しで書ける | 実装するなら失敗位置設計から別decision |
| #672 Go公開API compatibility | generated Goは`GistId`/`Raw`、`Ping(struct{}) result.Result[...]`になる | handwritten Go facade、または互換断念 | 高。厳密互換が必要な移行ではfacade保守が残る | 高。interface宣言、variadic、zero-arg、multi-return、命名制御は別機能 | 小さい。docsではAPI差を消せない | 単一escape hatchにせず個別decisionへ分割が先 |
| #673 cross-package `@method` call | `.gomi`未公開ならconsumerは`no member`。ordinary signatureを公開すると呼べる | `.gomi`に`@method` fnのplain function signatureを書く。必要時だけthin wrapper | 低〜中。明示exportは動く。receiver method syntaxはない | 中〜高。method surfaceを`.gomi`/型システムへ入れるかの設計が要る | 比較的大きい。function-call styleでよければdocsで足りる | 論点を「call不能」から「method syntax/自動exportが要るか」へ絞れる |

## probe evidence

probeは `/tmp/gom-wave101h-probes` の `example.com/wave101h` moduleで、current branch build `gom version v0.1.1-0.20261215182005-301ddef235cd` に対して実行した。`-mod=readonly` を使い、dependency behaviorは変えていない。repo外のscratchなのでfixtureは残さない。

### #668 variadic defined function type

repo内fixtureを再実行した。

```text
/tmp/gom-wave101h build testdata/spec/E0516_variadic_defined_func.gom
=> exit 1
E0516: implicit use of Go.Func1 (Ptr goiface.Client) as defined function type goiface.ClientOptionsFunc is not supported yet; use `Go.conv <value> : goiface.ClientOptionsFunc`
```

lane Dのmanual verificationでは `Go.conv` workaround版がbuildし、generated Goに `goiface.ClientOptionsFunc(tmp1)` が出ることを確認済み（[lane D verify](2026-12-16-wave101-lane-d-e0901-variadic-verify.md)）。現行診断はcore invariantではなくなっているため、ここで残るopen questionは暗黙変換を仕様へ入れるかだけである。

論点:

- Goのassignabilityではunnamed raw func typeからdefined func typeへの代入は自然だが、Gomのnominal表現とcontainer/variadic要素へどこまで適用するかは別問題
- checkerは現在handle/FuncN equivalenceで値を通し、loweringだけが変換nodeを持たない。暗黙変換を入れるならこの不整合をどのscopeで解消するか決める
- `Go.conv` workaroundは1行で済むが、variadic option APIでは利用者が最初に踏みやすい

### #669 1-field record `@method`

最小probe:

```gom
package main

import go "io"

type WriterAdapter = { w: io.Writer }

@method
fn (w: WriterAdapter) string () -> String = "x"

fn main () -> Unit = ()
```

結果:

```text
exit 1
E0420: an "@method" receiver cannot be a one-field record whose emitted underlying type is an interface
```

`type WriterAdapter = { w: io.Writer, marker: Bool }` へ変えると同じprobeは `gom check` exit 0になった。

論点:

- Go側の制約（interface underlyingのdefined typeへmethodを付けられない）に由来し、Gomの1-field record最適化と衝突する
- wrapper workaroundは確実に動くが、transparent recordならgenerated Go APIに意味のないfieldが出る。abstract typeでもconstruction/internal noiseは残る
- `@method`があるときだけstruct wrapperへ変えるとgenerated representationが宣言の有無に左右される。常時wrapper化すると既存の1-field record optimization/APIが変わる
- adapter typeがstateを1つだけ持つのはGoでは常见的だが、観測頻度はselfish 1件だけ。docsで制約が分かれば致命傷ではない

### #670 empty non-nil `Go.Slice`

`gom info Go.Slice` のsurfaceには `append/fold/get/length/slice/to_list` だけで、`make`/`empty`はなかった。

runtime probe:

```gom
fn empty_string_slice () -> Go.Slice String = {
  let seeded: Go.Slice String = Go.Slice.append (Go.nil ()) ""
  Go.Slice.slice seeded 0 0
}
```

`encoding/json`でnil sliceとworkaround sliceをmarshalした出力:

```text
null
[]
```

論点:

- nilとempty non-nilの意味差はGo/JSON/API互換で実害がある
- workaroundは正しく動くが、意図が読み取れず、要素型ごとにdummy値を用意する。`Go.Slice Byte`なら容易だが、構造体や外部型では不要なzero value知識が要る
- feature自体は小さい可能性が高い一方、surfaceは`Go.Slice.make`、`Go.Slice.empty`、empty literalのどれにするか、type argumentとcapacityをどう書くかが未決
- これは大きなlanguage designではなく、小さい独立decisionへ分けやすい

### #671 `@test` helper assertion

最小probe:

```gom
@test
fn check_one () -> Result Unit String = {
  assert_eq 1 1
  Ok ()
}
```

結果:

```text
exit 1
E0803: `assert_eq` may only be used inside a test block
```

値/Bool/Resultを返し、test blockでassertするcanonical patternはprobeでcompile確認した。なお最終lane Fでは、#671を修正候補とする判断によりこの暫定workaroundはdocs化していない。

論点:

- 現行制約の技術的理由はassertionがgenerated test functionの`*testing.T`を必要とすること
- helper内assertionを許すには、helperへtest contextを渡すcalling convention、通常の`Result`返しhelperとの区別、失敗位置をhelper/callerのどう報告するかを設計する必要がある
- table-driven testの多くは値返しhelperで書けるが、複数assertionの束は共通化できず冗長さが残る
- 「許す」実装はsmall fixではない。禁止を維持するならdocsパターン強化で大部分をカバーできる

### #672 Go公開API compatibility escape hatch

最小generated Go probe:

```gom
type CreateResult = {
  gist_id: String,
  raw: String,
}

fn ping () -> Result Unit GoError = Ok ()
```

generated Goの公開形:

```go
type CreateResult struct {
    GistId string
    Raw string
}

func Ping(_ struct{}) result.Result[struct{}, error]
```

したがって少なくとも `GistID`、unexported `raw`、Go zero-arg function、`(T, error)` multi-returnはgenerated public APIとしてそのままでは出ない。issue本文のGo interface宣言・variadic constructorも別の制約だが、今回のprobeでは代表的なnaming/zero-arg/Result surfaceを確認した。

論点:

- これは単一機能ではなく、少なくとも5つの独立要求がある: Go interface宣言、variadic constructor、zero-arg function、package-level multi-return、exact Go naming/visibility
- 厳密な downstream compatibility が必要ならhandwritten Go facadeが確実だが、移行後も二重surfaceを保守する
- 個別opt-inは互換性を助ける一方、Gomの公開API生成規則を複雑にし、generated Goを「読める普通のGo」たらしめる制約と衝突し得る
- まずissueを個別decision候補へ分割し、どの互換性を正式にsupport対象外にするかを決めるべき。単一のescape hatch designにまとめない方がよい

### #673 cross-package `@method` call

probeでは、library側に次を置いた。

```gom
type Config = { name: String }

fn make_config (name: String) -> Ptr Config =
  Ptr.make { name = name }

@method(FilePath)
fn (c: Ptr Config) file_path (name: String) -> Result String GoError = Ok name
```

consumerが `.gomi` に無い `xpkg.file_path` を呼ぶと:

```text
exit 1
E0201: `xpkg` has no member `file_path`
```

`.gomi`にordinary signatureを追加すると同じconsumerはexit 0になった。

```gomi
fn file_path (c: Ptr Config) (name: String) -> Result String GoError
```

generated Goはplain functionとGo methodの両方を出した。

```go
func FilePath(c *Config, name string) result.Result[string, error]
func (c *Config) FilePath(name string) (string, error)
```

`gom info -o -` のdraftはこのmemberを次のようにprivate claimへ入れた。

```gomi
//gom:private @method(FilePath) fn (c: Ptr Config) file_path (name: String) -> Result String GoError
```

この行を、receiver recordをtransparentに公開した `.gomi` surfaceへ置くと公開もできた。ただし `type Config` をabstractに保ったまま `@method`付きで公開するとE0420になる。abstract typeでは、plain `fn` signatureとして公開する形は通った。

論点:

- 「cross-packageから呼ぶ方法がない」は正確ではない。ordinary function signatureを `.gomi` へ明示すれば `pkg.file_path c name` で呼べる
- ただしregeneration draftはprivate claimへ入れるため、利用者がこれを公開面へ移す操作に気付かないとwrapperを量産する。lane Fのdocsはこの点へ修正済み
- receiver expressionに対するmethod call構文、methodの自動export、`.gomi`上のmethod surface表現は依然open question
- 機能要求は「call不能」より「method syntax / 公開面の管理を自然にするか」へ絞れる。function-call styleで十分ならdocsで済む

## 独立decisionへ分ける順序の材料

1. **#672の分割**: 単一escape hatchではなく、各互換性要求のsupport/non-goalを個別に決める。まず分割しないと他issueと複雑性を比較できない
2. **#668のimplicit conversion scope**: checker/lowering不整合の意味もあるため、raw func → defined funcをvariadic限定で許すか、一般assignabilityとして扱うか、現行`Go.conv`必須を明示仕様化するかを決める
3. **#670の小さいconstructor API**: demandと実害は明確。`Go.Slice.empty`/`make`/literalのsurfaceだけ独立して決められる
4. **#669/#671/#673の個別評価**: workaroundは存在する。#669/#673はdocs-firstでよいが、#671はcomplexityが高くても修正需要が強いならimplementation candidateとして扱う。追加実装する場合もそれぞれ別decisionにし、#673はmethod syntaxが必要かどうかへ論点を絞る

この順序は採否決定ではない。evidence matrix化の結果、混在していた要求を独立に判断できる単位へ分けたものである。

## docsで済む残り

- lane Fではcross-package `@method` exportとE0420 workaroundだけをguideへ残し、修正候補である`Go.conv`、nil/empty slice、E0803の暫定workaround docsは外した
- それでも残るのは、strict Go API互換（#672）、empty non-nil constructor不在（#670）、暗黙変換ergonomics（#668）のようなdocsでは消えない差
- #669/#671/#673は現行制約を受け入れるならdocsでかなり進めるが、workaround costを減らすには言語/ツール変更が要る
