# Gom の公開シンボル制御を模索する

- 日付: 2026-12-17
- 状態: 調査・検討メモ。規範ではない
- 観点: (1) 言語仕様を private 寄りへ寄せる、(2) 不要な公開に気づけるようにする、(3) 言語機構を変えずに運用規約を決める。あわせて generated Go から利用する視点も入れる

## 短い結論

現行の **言語意味自体はすでに private-by-default** である。公開されるのは `.gomi` に書いた定義だけで、`.gom` 側に `pub` はない。ただし、**`gom info` が作る draft の既定は部分的に public-by-default** なので、運用ではこちらが事故経路になる。

特に重要な現行挙動は次の通り。

- `.gomi` がない初回 draft は、全トップレベル定義を公開する maximal seed
- 再生成では新規 `fn` / 単一名 `let` は private claim になるが、**型宣言と複数名 `let` は公開面へ出る**
- 一度 `.gomi` に入った public member は、helper だったとしても explicit public intent として残る
- `.gomi` にない宣言の package-level Go symbol は generated Go でも小文字始まりになる。ただし `@method` implementation は generated Go method として exported に残ることがあり、public record の field も exported field である。abstract type も Go 側の表現隠蔽にはならない
- `.gomi` は visibility list であると同時に Gom importer の型情報 oracle なので、method を外すと generated Go method が残っていても Gom consumer 側の interface satisfaction を壊しうる

したがって、主な問題は「言語の公開規則」そのものより、

1. `gom info` の draft 生成が positive interface を勝手に広げること
2. private claim が増えると `.gomi` が公開 API 一覧として読めなくなること
3. Gom 側の abstract/transparent 境界と generated Go の公開面がずれること

に分かれる。言語仕様を大きく変える前に、**positive interface model に近い再生成規則**と、**公開面を観測する tooling**を試す価値が高い。

## 現行仕様の確認

### Gom 側の公開規則

spec 5 章・7 章の現行モデルは次の通り（[spec](../../spec.md)）。

| 対象 | Gom の公開規則 | generated Go |
| --- | --- | --- |
| `fn` / `let` | `.gomi` に書いたものだけ公開 | package-level symbol は公開なら PascalCase export、未記載なら lowercase private。ただし `@method` implementation の Go method は `.gomi` から外れても export されうる |
| 型 | `.gomi` に書いたものだけ公開 | 公開なら exported type、未記載なら package-private type |
| transparent sum | constructor まで `.gomi` に書くと公開 | variant struct も exported |
| abstract sum | 型名だけ公開 | variant struct は package-private |
| record | transparent/abstract は `.gomi` が決める | 複数 field record は field が exported。1 field record は defined type になり conversion で中身へ到達できる |
| public `let` | Gom では不変な束縛 | Go では exported `var` として見える。書き込みは契約違反だが compiler では防げない |

ここでいう「private-by-default」は、`.gomi` という positive list に載らなければ公開されないという意味である。OCaml の `.mli` に近い。

一方で、これはあくまで Gom consumer の境界である。spec 8.7 も generated Go は普通の Go パッケージとして import できると定めており、Go 側の書き込みや mutation までは防がない。Go consumer まで含めた encapsulation としては弱い。

### `gom info` の draft 規則

`gom info` は interface authoring tool であり、言語意味とは別の既定を持つ。

| 状況 | 現行挙動 |
| --- | --- |
| 初回 draft | 全トップレベル定義を公開する maximal seed |
| 再生成で新規 lowercase `fn` / 単一名 `let` を見つけた | 公開面へ足さず exact `//gom:private <declaration>` を書く |
| 再生成で新規型を見つけた | 公開面へ出す |
| 再生成で複数名 `let` を見つけた | member ごとの `let` として公開面へ出る。new-member private default の対象外 |
| exact private claim が drift した | fail-open で公開 draft へ戻し、W0005 |
| public declaration と private claim が矛盾 | public を優先し、W0006 |
| 新規 public type が private type を参照する | invalid interface になるため draft 抑制、W0007 |
| 既存 public member が private type を参照する | regeneration error、E0006 |

この構造から分かるのは、`//gom:private` claim の多くが compile-time visibility のためではなく、**`gom info` が自動的に公開面を広げるのを止めるための再生成 seed** だということである。absence それ自体はすでに private を意味するので、positive-only な再生成にすれば「公開へ戻すのを止める」ためだけなら claim は要らない。ただし後述のように、「審査済み hidden」と「新規 candidate」を区別する negative cache としては別途必要になりうる。

## 小さい probe

`/tmp` に次の形の package を作り、current main（commit `a4820c8208b3f85ba852d3e52bfa5f4bed10bebb`）の `gom` で確認した。

```gom
package lib

type Hidden = { x: Int }
type UsesHidden = { hidden: Hidden }
type Public = { value: Int }

fn public_api (x: Int) -> Int = helper x
fn helper (x: Int) -> Int = x + 1
let single = 1
let (multi_a, multi_b) = (1, 2)
```

### 初回 draft

`gom info -o -` は `Hidden`、`UsesHidden`、`Public`、`helper`、`single`、`multi_a`、`multi_b` をすべて公開面へ出した。つまり初回は maximal seed である。

### 再生成

その draft を `.gomi` として保存し、新しい `fn new_helper` を足すと、次だけが private claim になった。

```gomi
//gom:private fn new_helper (x: Int) -> Int
```

一方、初回で public になった `helper` は public のまま残った。これは「新規 lowercase helper は private default」でも、初回 seed に入った helper は救えないことを示す。

### 型の隠蔽と generated Go

`.gomi` へ次を書くと、型は generated Go でも package-private になった。

```gomi
//gom:private type Hidden
//gom:private type UsesHidden
```

実際の generated Go では `hidden` / `usesHidden` が小文字始まりになり、`.gomi` に残した `Public` / `PublicApi` / `Helper` / `MultiA` は exported、`new_helper` は `newHelper` になった。

### abstract record は Go 側では opaque ではない

さらに次のような実装型を用意し、`.gomi` では abstract にした。

```gom
type Secret = { token: String, rotation: Int }
fn make_secret (token: String) -> Secret = { token = token, rotation = 0 }
```

```gomi
//gom:abstract Secret
type Secret
fn make_secret (token: String) -> Secret
```

generated Go は次の形になり、`go doc -all` でも `Token` / `Rotation` が見えた。

```go
type Secret struct {
    Token string
    Rotation int64
}
```

つまり abstract は **Gom import 側から constructor/field を隠す仕組み**であって、generated Go の struct field まで隠す仕組みではない。1 field record の defined type も `string(s)` のような conversion で中身へ到達できる。smart constructor や invariant を Go consumer に対しても強制したいなら、現行では generated package を直接 public API にしないか、handwritten Go adapter を置く必要がある。

## アプリケーション側の観察

### selfish: type が再生成で公開面へ戻る例

[selfish internal.gomi](https://github.com/podhmo/selfish/blob/main/internal/internal.gomi) には現在 `//gom:private` / `//gom:abstract` がない（観察 commit: `05ee7ad58d5c0cfd0d08312a6666391fe1412190`）。`scripts/verify-gom.sh` は `gom fmt` / `check` / `test` と generated Go freshness を見るが、`gom info` による `.gomi` 再生成はしていない。

current main の `gom info -o - ./internal` を試すと、implementation にはあるが `.gomi` にはない lowercase helper は private claim になった。しかし `type FakeTransport` は public declaration として draft に現れた。

```gomi
type FakeTransport = { w: io.Writer, marker: Bool }
```

`FakeTransport` は test helper 的な内部型に見えるが、型は private default の対象外なので、再生成をそのまま commit すると公開 API に入る。これは wave66 で「型を private default にするには type reference closure が要る」と保留された問題が、実アプリでそのまま現れた例である。

なお、今回の probe で使った current main には W0007/E0006 の hidden type reference 解析がすでに入っている。wave66 当時の技術的障害は一部解消されているので、型の private default は再評価できる状態になっている。

### selfish #52: privatize は tool と build だけでは完結しなかった例

[selfish#52](https://github.com/podhmo/selfish/pull/52) の「公開面を整理する」では、実際に `.gomi` を狭めたうえで、作業が tool と build だけでは完結しなかったと報告されている。`gom info -o -` は private claim を含む draft を出し、`gom check` / `gom build` / `gom test` は変更後の整合を検査できた。一方、次は人手の読解が必要だった。

- public member の逆参照ツールがなく、package 外利用を grep と読解で追った
- `gom info` は外部 package の alias spelling を保持しない。意味が同じでも、公開面で意図した名前かどうかは diff を読んで判断した
- 「使えるが公開意図がないもの」と「旧 Go API として意図的に公開していたもの」の区別は tool 出力にない
- `.gomi` の private claim は Gom の公開面を隠すが、implementation に残った `@method` は generated Go method を export し続ける。generated Go を見ないと全体の export surface が分からない
- selfish の abstract `App` では `@method` 公開との組み合わせが E0420 になり、ordinary function signature への書き換えが必要だった
- `UnmarshalText` / `MarshalText` を private claim 側へ移すと、generated Go method が残っていても importer 側の型検査で interface satisfaction を失い E0401 になった。Go interface 経由で使う method は `.gomi` の公開面へ残す必要がある

最後の 2 点は重要である。`.gomi` は単なる generated Go export list ではなく、**Gom importer へ供給する型情報の oracle** でもある。逆に generated Go method は `@method` implementation から物理的に生えるため、`.gomi` だけを見ても Go surface は決まらない。privatize は「compile が通るまで減らす」作業ではなく、Gom consumer・Go consumer・Go interface satisfaction・旧 API 互換意図を別々に確認する semantic operation だった。

また、method を `.gomi` へ公開すると package-level function と Go method の両方が見える。Go interface のために method だけを公開する指定は現状ない。これは「公開する/しない」の boolean だけでは表せない公開面設計の例である。

### goparser: private claim が公開面を埋める例

[gom-usecases/goparser](https://github.com/podhmo/gom-usecases) では逆の問題が見える。2026-12-17 時点の shallow clone（commit `a54803921a64164d6e4560f65c89b1b6f0b442d7`）で粗く数えると:

| file | lines | private claims | public `fn` | public `type` |
| --- | ---: | ---: | ---: | ---: |
| `goparser/ast/ast.gomi` | 648 | 255 | 28 | 72 |
| `goparser/parser/parser.gomi` | 415 | 387 | 2 | 4 |
| `goparser/scanner/scanner.gomi` | 67 | 44 | 5 | 4 |
| 合計 | 1130 | 686 | 35 | 80 |

private claim が全行の約 61% を占める。これらは不要な行ではなく、現行の再生成規則の下では公開へ戻さないための seed である。ただし、`.gomi` が「何を公開するか」の一覧として読みにくくなるのは確かである。

この 2 例は、現行機構がアプリケーション層で相反する負荷を持つことを示している。

- selfish 型: claim を書いていない内部型が再生成で公開へ出る
- goparser 型: claim だらけになり、public API review が埋もれる

## 3 つの方向を比較する

## 方向 1: private 寄りの言語仕様・生成規則

### 案 1A: positive-interface regeneration（最有力）

`gom info` の再生成で、明示的に公開へ追加された member だけを `.gomi` の公開面へ残す。新規 member は public draft へも private claim へも書かず、compiler diagnostics や別出力の candidate report へ出す。

イメージ:

```text
$ gom info --audit ./internal
candidate fn app_client (app: Ptr App) -> Ptr Client
candidate type FakeTransport = { w: io.Writer, marker: Bool }
```

公開したいものだけを author が `.gomi` へ足す。assist を強めるなら `gom info --publish app_client ./internal` のような explicit command も考えられる。初回 bootstrap だけは `gom info --seed-public` のような明示モードで maximal seed を残せる。

効果:

- absence がそのまま private なので、多数の `//gom:private` が定常状態では不要になる
- 型・複数名 `let`・value の区別による事故が減る
- goparser のように private claim が `.gomi` を埋める問題を大きく減らせる
- public API を広げる操作が diff 上も operation 上も explicit になる

cost / risk:

- 新規公開を足し忘れる under-export が増える。ただし公開しすぎより後から広げやすい
- `gom info` の役割が「interface を自動更新する tool」から「candidate を提案する tool」へ変わる
- 既存の private claim をどう migration するか決めが要る。互換のため読み続けても、再生成では emit しない方向が自然
- candidate report がないと author experience が悪い。まず report を作るのが前提になる
- positive-only artifact には「以前から意図して隠している member」と「今回新しく現れた未審査 member」の区別が残らない。公開へ戻さないだけなら区別は不要だが、candidate report を実用化すると全 hidden member が毎回並び、goparser ではノイズになる。ここには別途の設計が要る

最後の点がこの案の中心的な tradeoff である。`//gom:private` は公開面 artifact を汚す一方、「審査済みの hidden intent」を記録する negative cache でもある。positive-interface regeneration を採るなら、次のどれかが要る。

1. hidden intent を `.gomi` とは別の machine-facing file（例: `.gomhidden` / `.gomignore`）へ分離する
2. implementation 側の軽い annotation だけを candidate suppression hint として読む
3. baseline なしの hidden inventory とし、kind/type usage/diff で絞れる report にする
4. 現在の private claim を残すが、`.gomi` の表示・diff から分離する

つまり、この案は「private claim を消す」というより、**negative cache を public API artifact から分離する**設計として考えるのがよい。

これは厳密には core language の visibility 変更ではなく、`gom info` の spec 変更である。ただし言語仕様の private-by-default 原則に最も素直に沿う。既存 public member の signature 更新は従来どおり regeneration が担い、public signature が hidden type を参照する衝突は W0007/E0006 系の explicit repair が必要になる。

### 案 1B: `.gom` 側の visibility annotation

`@public` / `@private` / `@internal` のような attribute を実装宣言へ置く方法。少なくとも内部型だけ `@private type` にできれば、型が再生成で公開へ出る事故は減る。

利点:

- 実装のそばに visibility intent を書ける
- 大規模移植で `.gomi` だけを編集し続ける必要が減る
- `FakeTransport` のような局所 helper type の意図が読みやすい

問題:

- `.gomi` と `.gom` の二箇所が公開面の意思表示を持ち、矛盾解決が要る
- 公開の正を `.gomi` に置く決定（[gomi interface files](../../decisions/2026-11-01-gomi-interface-files.md)）を実質的に揺らがせる
- annotation が単なる `gom info` への hint なのか compile-time visibility なのかで大きく意味が変わる
- hint にすれば被害は小さいが、author は「書いたのに公開された/されない」に混乱しやすい

したがって、全面導入よりも、まず positive-interface regeneration を試す方がよい。どうしても colocation が必要なら、「`.gom` annotation は `gom info` の seed であり、公開の正は `.gomi`」という弱い形に限定する案はある。ただし二重所有の説明 cost は残る。

### 案 1C: case-based visibility

Go のように uppercase export / lowercase unexported とする案は、すでに詳細調査のうえ不採用になっている（[wave64 lane E](../2026-11-30-wave64-lane-e-case-visibility-verify.md)、[decision](../../decisions/2026-11-30-case-based-visibility-not-adopted.md)）。理由は依然強い。

- `.gomi` は visibility 以外に transparent/abstract、metadata、interface hash、conformance を持つ
- uppercase は constructor/type の語彙で、pattern/namespace resolution と衝突する
- `List.map` など lowercase public API が normal で、移行 cost が大きい

再検討する意味は薄い。

### 案 1D: generated Go の representation opacity

これは公開シンボル数の問題ではなく、公開した型の表現を Go 側でも隠す問題である。orthogonal だが、Go から利用するなら重要である。

候補:

- abstract record の field を unexported にする mode を持つ
- 1 field record の defined type collapse をやめる opaque mode を持つ
- JSON/tags のために explicit marshal adapter を生成する
- generated packageを `internal/` に置き、handwritten Go facade だけを公開する

ただし Go の struct tag/reflection、`encoding/json`、exact 1-field representation、go/ast 互換などと衝突する。既存の [Go互換宣言面 decision](../../decisions/2026-12-03-go-compatible-declaration-surface.md) は、exact Go API compatibility が必要な境界では Gom core と handwritten/generated Go adapter を分ける方針である。強い Go opacity が必要なら、当面は言語機構より adapter/facade の方が現実的である。

## 方向 2: 不要な公開に気づけるようにする

アプリケーション層では、言語意味を変えなくても「気づく」仕組みの価値が大きい。候補を優先度順に並べる。

### 案 2A: public surface report を machine-readable にする

`gom info` または新しい `gom api` で、少なくとも次を JSON で出す。

- `.gomi` の public members（kind、signature、transparent/abstract）
- implementation-only members（candidate/hidden）
- private claim の状態（active/stale/contradictory）
- generated Go の exported names
- `@method` から生える Go method 名と package-level function の有無
- Go interface satisfaction に関わる method かどうか
- exported record fields / variant constructors

現状でも `gom dump -phase=emit` は emitted package-scope names を出す。probe では次が見えた。

```text
type    Public      Public
type    Secret      Secret
type    Hidden      hidden
func    helper      Helper
var     multi_a     MultiA
func    new_helper  newHelper
```

ただし internal temporary も出るし、record field までは出ない。公開面 audit 用には専用の安定した output が欲しい。

### 案 2B: API diff gate

committed `.gomi` どうし、または git baseline と working tree の public API を比較し、次を分類する。

- public member added / removed / changed
- transparent → abstract / abstract → transparent
- type exported / unexported
- generated Go exported name added / removed
- Go method / package-level function の surface added / removed
- record field exposure added / removed
- private claim noise（public surface ではない）

「public API が増えたら fail」にすると過剰だが、少なくとも CI で分類付き report を出せば、application layer の review はかなり楽になる。publish library では additive change を許し、internal application package では addition も要確認、という policy を分けられる。

Go 側は `.gomi` だけでは表れないので、generated `.go` の API diff も必要である。既成では `go doc -all` の出力差分や `golang.org/x/exp/cmd/gorelease` が候補になる。`gorelease` は experimental なので、採用前に generated Go に対する適合度を試す必要がある。

### 案 2C: `gom info --check` / strict mode

再生成結果を書かずに比較し、committed `.gomi` が stale なら failする mode。さらに W0005/W0006/W0007 を warning ではなく failure にできると、repair忘れを CI で止められる。

ただし現行の再生成結果には private claim noise が含まれるため、単純な byte diff は「curated `.gomi`」運用と相性が悪い。必要なのは少なくとも 2 種類の比較である。

- positive public surface が一致するか
- private claim / metadata を含む full regeneration が一致するか

既存 open question の「`.gomi` diff の public/private noise 分離」と同じ問題である。

### 案 2D: usage analysis

MoonBit の `moon ide analyze` には public API ごとの dependent 内 usage count がある（[調査](../2026-12-01-wave71-lane-d-moon-ide-survey.md)）。同じ発想で、module 内の package から見た public member の利用数を出す。

- `internal/` package なら module 外利用がないため、internal zero-use public API はかなり強い hidden candidate
- publish library では外部 consumer を見えないので、zero-use は証拠であって判定ではない
- Go consumer の利用は `.gomi` を通らないので、Gom usage と Go usage を分ける必要がある

selfish#52 では逆参照の欠如が主要な手作業だった。したがって full usage analysis までは後回しにできても、package 内の公開 member から参照元 file/line へ引ける粗い reverse-reference index は surface report と同じくらい優先度が高い。初版は型精度を下げた syntactic scan でも、privatize の候補出しには役立つ。

## 方向 3: 言語機構を変えずに決める運用

現行仕様のまま可能な運用はある。アプリケーション層向けには、次の **curated positive interface workflow** を第一候補にしたい。

### 推奨 workflow（curated positive interface）

1. `.gomi` は generated artifact ではなく hand-curated API contract として扱う
2. `gom info` は `-o -` で candidate を見るためだけに使い、そのまま上書き commit しない
3. 公開する member だけを `.gomi` へ明示的に移す
4. implementation-only type は、将来 `gom info` regeneration を使う可能性があるなら先に `//gom:private type T` を書く
5. library package のトップレベルで複数名 `let` を避ける。どうしても使うなら member ごとの visibility を review する
6. transparent/abstract を API design として決める。consumer に construct/match させたいときだけ transparent にする
7. `.gomi` または record/type を変えた PR では、`go doc -all <pkg>` か `gom dump -phase=emit` の公開面も確認する
8. method を private 側へ移す前に、Go interface satisfaction と package 外からの利用を確認する。generated Go method が残っていても、`.gomi` から外すと Gom importer 側の型情報は失われる
9. Go consumer に invariant まで強制したい場合は、abstract `.gomi` に頼らず、generated packageを internal 側へ置いて handwritten Go facade/adapterを公開する
10. test のためだけに公開しない。同じ package の `_test.gom` は `.gomi` にない定義も呼べる
11. `*.gomi` への変更は CODEOWNERS か review checklist で API owner review にする

### regeneration workflow を選ぶ場合

大規模移植や generated code に近い開発では、`.gomi` を常に `gom info` で再生成したい場合もある。その場合は逆に次を徹底する必要がある。

- 内部型は追加時に durable `//gom:private type T` を書く
- W0005 が出たら `--repair-private` を explicit に使い、public block を残さない
- public/private contradiction の W0006 は warning のまま放置しない
- 再生成 diff を public surface と private claim に分けて review する
- type / 複数名 `let` は private default 対象外なので必ず目視する

この workflow は一貫性はあるが、goparser の例のように claim が増えやすい。長期的には positive-interface regeneration か public/private 分離表示が欲しい。

## 比較表

| 案 | 誤公開を減らす | under-export risk | 実装cost | 主な問題 |
| --- | --- | --- | --- | --- |
| positive-interface regeneration | 高い | 増える | 中 | candidate UX、migration |
| `.gom` visibility annotation | 中〜高 | 低〜中 | 中〜高 | `.gomi` との二重所有 |
| case-based visibility | 中 | 低 | 高 | constructor/namespace/移行。既に不採用 |
| generated Go opacity | 表現漏れのみ | なし | 高 | JSON/tags/1-field representation |
| surface report | 直接は減らないが気づける | なし | 小〜中 | output design が要る |
| API diff gate | 高い（review経由） | なし | 中 | noisy diff の分類が前提 |
| usage / reverse-reference analysis | 高い（privatize 判断を支援） | なし | 中〜高 | 外部 consumer・Go consumer が見えない |
| curated workflow | 中〜高 | 増える | なし | 人の運用に依存する |

## 提案する次の一手

まず言語仕様を大きく変えるより、次の順で検証するのがよい。

1. **運用規約を先に書く**: application layer では curated positive interface workflow を使う。特に「`gom info` の出力をそのまま commit しない」「内部型は durable claim」「Go surface と Go interface method も見る」を明文化する
2. **surface report + reverse-reference prototype**: public/hidden/candidate、generated Go export、`@method` surface、参照元 file/line が見える最小 JSON を作る。selfish#52 が示すように、surface 一覧だけでは privatize の判断材料が足りない
3. **positive-interface regeneration prototype**: `gom info --private-default` のような opt-in flag で試し、selfish と goparser に適用して diffを比較する
4. **API diff gate prototype**: public surface の追加/削除/transparent変更だけを分類し、private claim noiseと分ける
5. Go opacity が本当に必要な事例を集めてから、representation mode を設計する。それまでは adapter/facade を正規 workaround とする

特に 3 は、wave66 で保留された「型の private default」を現実のアプリケーションデータで再評価できる。W0007/E0006 の reference analysis が入った今、当時より実装可能性は上がっている。

## 残る問い

- 初回 draft も private-only にするか、explicit `--seed-public` を残すか
- 既存 `//gom:private` を永久に読むだけにするか、deprecated migration 期間を設けるか
- candidate report を diagnostics、stdout artifact、別ファイルのどれにするか
- `.gomi` の public declaration と generated Go exported surface の差をどこまで 1 つの API diff に統合するか
- Go interface satisfaction のための method を、package-level function と分けて公開する手段が要るか
- `@method` implementation が残っているときの「Gom consumer には見せないが generated Go method は export される」状態を許容設計とみなすか、warning/制御対象にするか
- abstract record の Go field exposure を「仕様どおりの FFI リスク」として document 強化で止めるか、opt-in opacity を設けるか

## 関連

- [spec](../../spec.md) 5 章、7 章、8.7 節
- [gom info private default decision](../../decisions/2026-11-29-gom-info-new-helper-private-default.md)
- [type export visibility decision](../../decisions/2026-11-30-gomi-type-export-visibility.md)
- [info default scope unchanged decision](../../decisions/2026-11-30-gom-info-default-scope-unchanged.md)
- [durable private type claim decision](../../decisions/2026-12-04-gomi-durable-private-type-claim.md)
- [existing public/private reference error decision](../../decisions/2026-12-06-gomi-existing-public-private-reference-error.md)
- [case-based visibility 調査](../2026-11-30-wave64-lane-e-case-visibility-verify.md)
- [moon ide 調査](../2026-12-01-wave71-lane-d-moon-ide-survey.md)
- 既存 open question: `.gomi` diff の public/private noise 分離（[open-questions](../../open-questions.md)）
