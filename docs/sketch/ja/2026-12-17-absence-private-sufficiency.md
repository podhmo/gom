# 「.gomi 未記載は private」で十分か

- 日付: 2026-12-17
- 状態: 調査・検討メモ。規範ではない
- 前提: [公開シンボル制御を模索する](2026-12-17-visibility-control-exploration.md) の続き。あちらは 3 方向を広く比較し、こちらは「未記載 private だけでよいのではないか」を絞って考える

## 短い結論

**Gom consumer に対する compile-time visibility としては十分である。というより、現行仕様がすでにそのものである。** `.gomi` に書かれていない型・関数・値は package 外から参照できず、exact `//gom:private` claim を置いても診断は変わらなかった。

したがって、core language に新しい `pub` / case-based visibility / compile-time `@private` を足す方向は要らない、というのが現時点の答えである。公開の正は `.gomi` の positive list でよい。

一方、**公開面管理の全体としてはそれだけでは足りない**。不足しているのは visibility 意味論ではなく、次の 3 点である。

1. `gom info` が absence を壊して `.gomi` へ公開候補を書き戻すことがある
2. `.gomi` は generated Go method や record field までそのまま制御するわけではない
3. `.gomi` は Go interop の型情報 oracle でもあるため、単純な export list としてだけは扱えない

つまり、「未記載 private」は正しい core rule だが、**その rule を崩さない tooling と、Go surface を観測する tooling** が別に要る。

## 小さい検証: absence と private claim は consumer から同じに見える

`examples/module-layout` を `/tmp` へ copy し、`textkit` の `normalize` について 3 パターンを試した。consumer の `gom-app/main.gom` から `textkit.normalize` を参照する。

| `.gomi` の状態 | `gom check` の結果 |
| --- | --- |
| `normalize` の宣言を完全に書かない | E0201 `` `textkit` has no member `normalize` `` |
| exact `//gom:private fn normalize ...` を書く | 同じ E0201 |
| public declaration として `fn normalize ...` を書く | check 通過 |

この結果から、少なくとも cross-package の Gom consumer に対しては、**absence と exact private claim の意味論上の差はない**。private claim は compiler visibility を強めるものではなく、現行では主として `gom info` regeneration へ「公開へ戻すな」と伝える seed である。

## 十分な部分

### 1. Gom package boundary は positive list で閉じられる

`.gomi` に書かれていない member は import 側の member table に入らない。これは simple で、OCaml `.mli` に近い。利用者が公開 API を見る場所も 1 つに定まる。

この意味では、現在の core rule を変える必要はない。むしろ「private-by-default へ寄せる言語仕様変更」はすでに済んでいる、と考えるべきである。

### 2. package-level generated Go symbol もおおむね追随する

`.gomi` にない関数・型は、generated Go の package-level symbol も lowercase 始まりになる。単純な helper function / internal type については、Gom visibility と Go package visibility が自然に揃う。

したがって、多くのアプリケーション内部コードでは「`.gomi` に書かない」だけで十分である。

### 3. positive interface は review artifact として強い

公開 API は「書いたものだけ」。この性質は、PR diff で API 追加を見る用途に向いている。API を増やす操作が explicit になるのは利点である。

## 十分でない部分

### 1. 「書かれていなければ private」は、書かれてしまったものを防がない

事故の主経路は compiler が hidden member を勝手に公開することではない。`gom info` が `.gomi` へ書くことである。

- 初回 draft は maximal seed で全 member を書く
- regeneration では新規 `fn` / 単一名 `let` は private claim になるが、型と複数名 `let` は public draft へ出る
- 一度 public declaration として入ったものは explicit intent とみなされて残る

つまり、absence-private は正しいが、**authoring tool が absence を維持してくれない**のが問題である。ここは言語意味論ではなく `gom info` の生成規則を変えるべき場所である。

### 2. private claim を残す必然性は薄いが、今すぐ消せるわけではない

compile-time には absence と private claim が同じなら、理想形では private claim は要らない。positive-only regeneration にすれば、hidden member は何も書かなくてよい。

ただし現行の `gom info` はまだ type / multi-name `let` を public draft へ戻す。したがって移行前に private claim を消すと誤公開が増える。順序は次であるべきである。

1. `gom info` に positive-only regeneration（または opt-in flag）を入れる
2. private claim を regeneration から emit しない
3. 既存 claim は migration input として読み、新規には書かない
4. application repository 側で claim を整理する

ここで前回のメモより少し修正したいのは、**negative cache を必ずしも永続 artifact として保存する必要はない**という点である。hidden intent を `.gomhidden` のような別ファイルへ移す案もあったが、candidate report が「公開 API diff」ではなく「implementation-only inventory + 参照情報」を出すなら、審査済みかどうかを言語 artifact に保存しなくても運用できる可能性が高い。特に application layer では、VCS diff 上の新規 member と参照元が分かれば足りる。

ただし、positive-only regeneration が入った後でも、既存 private claim を tool が勝手に消すのは避けるべきである。「新しく negative cache 機構を作る必要があるか」と「既存の記録を無断削除してよいか」は別問題である。compile-time には消しても同じでも、現行では regeneration input であり、人間または前回の migration が残した hidden intent の記録でもある。特に `@method` のように「Gom consumer には見せないが Go interop のためには必要な実装」を示す材料になりうる。削除するなら `gom info --drop-private-claims` のような explicit migration command、または repository ごとの明示的な移行作業にすべきである。通常の regeneration で黙って消すものではない。

### 3. public signature が hidden type を参照すると interface が成立しない

absence-private は、hidden type を public signature から隠す魔法ではない。public `fn` が hidden type を引数・戻り値に使うなら、その型も公開か抽象公開するか、関数自体を公開しないかを選ぶ必要がある。

これは制限というより positive interface の当然の帰結である。W0007/E0006 系の repair は残る。つまり、absence-private で十分なのは visibility 判定だけで、**公開 API の依存閉包を設計する作業**までは消えない。

### 4. `.gomi` は Go interop の型情報 oracle でもある

[selfish#52](https://github.com/podhmo/selfish/pull/52) で見えたように、`.gomi` から method を外すと generated Go method が残っていても、Gom importer 側の interface satisfaction を失いうる。

これは「公開する/しない」の話に見えて、実際には importer が receiver type の method set を知っているかの話である。absence-private は名前を隠せるが、Go interface 経由で使うべき method まで隠すと、consumer 側の型検査が壊れる。

したがって method については、少なくとも次を分けて考える必要がある。

- package-level function として見せるか
- Gom importer の method set へ入れるか
- generated Go method として物理的に emit するか

現行はこの 3 つが 1 つの `@method` + `.gomi` declaration に潰れている。absence-private だけでは、この分解を表現できない。

なお `@method` の名前指定は、現状「Go 側の公開/非公開を選ぶ機能」ではない。`@method(GoName)` の引数は uppercase identifier だけを受け、lowercase は E0101 である。引数を省略した場合も `ExportName` 由来の exported method 名になる。つまり `@method` を付けた時点で、generated Go method は exported 前提である。`.gomi` 側に宣言された method 名と実装の emit 名がずれる場合も、すでに E0609 で検査される。

ただし、この uppercase 限定は Go interface の全対象をカバーしない。Go には unexported method を持つ interface があり、現行の `@method` ではそれを実装できない。小さい Go probe では次を確認した。

| interface の宣言場所と実装場所 | 結果 |
| --- | --- |
| 同じ package で `type I interface { m() }` / `func (T) m()` | 適合する |
| 別 package の `p.I` に対して consumer package で `func (T) m()` | 適合しない。`T does not implement p.I (unexported method m)` |

Go では unexported method 名が package identity を持つため、別 package の unexported method はそもそも実装できない。これは sealing のための Go 側の仕組みである。したがって uppercase 限定で困るのは、**handwritten Go interface と generated Gom 実装を同じ Go package に混ぜる場合**にほぼ限定される。外部 dependency が unexported method を要求するなら、Gom 以前に Go でも実装できない。

この用途を言語で受けるなら、lowercase の verbatim name を明示指定だけ許す形が考えられる。例えば `@method(m)` のような implementation-only な指定で、default は従来どおり exported `ExportName` にする。`.gomi` に書く意味は薄い。unexported method は cross-package contract にならず、same-package の Go compiler が最終検査をする境界だからである。一方、現行でも同じ package にある handwritten Go shim へ method 自体か forwarding wrapper を書けば回避できる。頻度が低ければ compiler feature より shim workaround で十分である。

実装上の注意もある。現在の interface conformance は method name を文字列で照合している。lowercase method を足すなら、unexported method の package identity まで見ないと、外部 package が sealing のために持つ `m()` を同名の local `m()` で満たしたかのような false positive になりうる。external interface の unexported method は常に適合不可、same-package handwritten interface は Gom の oracle 対象外で Go compiler に委ねる、という分離が必要である。

さらに、interface 実装とは独立した問題がある。**公開された型の helper method を隠せない**ことである。Go では、exported type に対してでも、同一パッケージ内の実装詳細でしか使わない手続きを unexported method にしておくことが普通にある。これは cross-package interface の話ではなく、単に Go の公開 API を汚さないための定石である。現行の `@method` は uppercase 限定なので、Gom で書かれた公開型の method は Go 側ではすべて exported になり、この選択肢がない。

ただし、この問題は Gom の構造上、緩和要因がある。`@method` implementation は必ず package-level function を伴うので、helper の処理本体は method ではなく `.gomi` に書かない private な package-level function に置けば、Gom/Go 両側で隠せる。困るのは「method 呼び出し構文で書きたい」「receiver の内部状態へ触る手続きを method として生やしたい」という表現上の要請であり、helper ロジックそのものを公開せざるを得ないわけではない。それでも、method として書けることが Go の読み味に直結するなら、lowercase method emit の動機は interface 適合よりもこちらの方が強いかもしれない。

つまり lowercase method emit の需要は 2 層ある。

1. same-package の handwritten Go interface（unexported method 持ち）への適合 — 稀、shim workaround あり
2. exported type の helper method を Go の公開 API から外す — Go の定石に沿った日常的な需要、現行は method を諦めて private function に下ろす workaround しかない

2 を取るなら、interface 適合の議論とは独立に feature 化の価値がある。一方で 2 だけなら「package-level function で十分」と割り切る言語設計もあり得る。実際、same-package 混在で method 構文が要る場面を仮定しなければ、引数ですべてを受け取る unexported function で足りる。receiver を先頭引数として明示的に渡すだけで、隠蔽性は変わらない。つまり lowercase method emit の価値は隠蔽そのものではなく、**method 構文の表現力（dot call、receiver ベースの読み味）を private な手続きにも使いたいか**という一点に収斂する。これは言語の表現方針の問題であり、visibility 機構の欠陥ではない。実害の大きさで見れば、exported method が増える影響は主に `go doc -all` の見た目と公開面レビューのノイズであり、機能的な欠落ではない。優先度は高くなく、surface report があれば「意図しない exported method」を検出する側で吸収できる可能性もある。

したがって「シンボル名のチェックを足す」だけでは公開面の問題は解けない。必要なのは名前の正誤ではなく、surface policy の確認である。例えば hidden receiver の exported method は、外部から直接型名を書けなくても、public function 経由で値が出れば method call できるし、Go interface へ適合させるために intentional な場合もある。`http.RoundTripper` のような標準 interface へ内部実装を適合させる case では、receiver type を隠したまま exported method が必要になる。だから blanket に warning/error にするのではなく、少なくとも次の matrix を report して review できる形がよい。

- receiver type が `.gomi` に公開されているか
- package-level function が `.gomi` に公開されているか
- method が `.gomi` の method set へ入っているか
- generated Go method が emit されるか、その名前は何か

### 5. generated Go surface は `.gomi` だけでは決まらない

前回のメモと重複するが、Go consumer まで含めるなら次の差が残る。

- `@method` implementation は `.gomi` から外れても generated Go method を emit しうる
- public record の field は exported field である
- public `let` は Go では mutable exported `var` に見える
- abstract record は Gom consumer には表現を隠しても、Go consumer には表現を隠さない

このため、「`.gomi` 未記載は private で十分」は **Gom package boundary の話としては yes** だが、**Go API encapsulation の話としては no** である。Go 側まで厳密に隠したいなら、generated package を内部側へ置くか、handwritten/generated Go facade を別に置く必要がある。

### 6. Go surface inventory は generated Go を parse しなくても compiler が出せる

`go doc -all` 相当のことを generated `.go` だけから行うなら、Go source の parse / package loading が必要である。特に method と struct field は package-level identifier ではないので、単純なトップレベル名の scan では取れない。

ただし、主データ source を generated Go の再解析にする必要はない。compiler/codegen は `@method` による method emit、record field、variant constructor、one-field record collapse をすでに知っている。現行の `gom dump -phase=emit` は package-scope identifier の ledger なので method/field が出ないが、これは「情報がない」というより「inventory の粒度が package-scope だけ」という問題である。

したがって surface report は、generated Go を parse する external tool より先に、compiler 側の emit inventory を拡張する形がよい。少なくとも次の階層を出せるとよい。

```text
type Secret (exported, abstract-in-gomi)
  field Token string (exported)
  field Rotation int64 (exported)
  method Validate() error (exported; from @method)
fn make_secret ... -> Secret (exported)
```

generated Go の parse/typecheck は、compiler inventory の oracle/integration test としては有用である。ただし一次情報は compiler が持っている。

## 設計上の整理

ここまでを踏えると、visibility に関する責務は 3 層に分けた方がよい。

| 層 | 正となるもの | absence-private で足りるか |
| --- | --- | --- |
| Gom import visibility | `.gomi` positive list | 足りる。現行どおり |
| interface/type oracle | `.gomi` の signature、transparent/abstract、`@method` | visibility だけでは足りない |
| generated Go physical surface | codegen と package layout | `.gomi` だけでは足りない |

この整理を受け入れると、やるべきことはかなり絞られる。

## 提案

### 採るもの

1. **compile-time visibility は現行のまま固定する**: `.gomi` 未記載は private。新しい visibility keyword は足さない
2. **`gom info` を positive-only regeneration へ寄せる**: 新規 member を勝手に public draft へ出さない。private claim も新規 emit しない
3. **surface report / reverse-reference index を作る**: public/hidden/candidate、generated Go export、`@method` surface、参照元 file/line を見る。method/field を含む nested emit inventory は generated Go の再解析ではなく compiler から出す
4. **method surface を明示する**: `.gomi` method contract、generated Go method、package-level function の対応を report し、必要なら将来の制御構文を分離する。lowercase method emit は same-package 混在用途に限定されるので、まず handwritten Go shim workaround で様子を見る
5. **Go encapsulation が必要な箇所は facade/adapter にする**: abstract `.gomi` を Go 側の information hiding と混同しない

### 採らないもの

- `pub` の追加
- uppercase/lowercase による visibility
- compile-time visibility としての `.gom` 側 `@private`
- `.gomhidden` のような恒久的な negative cache の即時導入

最後の negative cache については完全否定ではない。ただ、positive-only regeneration と参照 report があれば、まず不要かを試せる。goparser ほど hidden member が多い repository でノイズが実害になってから分離を考えるのでよい。

## 残る問い

- positive-only regeneration で既存 public member の signature 更新をどこまで自動化するか
- private claim を読む互換期間をどれくらい置くか。削除は explicit migration にするか、読み続けて diff から隠すだけにするか
- candidate report は compiler が VCS diff を知らなくても useful に作れるか
- `@method` の「Gom importer の method set」「package-level function」「Go method emit」を分ける必要があるか
- lowercase の Go method emit を implementation-only で許すか。用途は same-package の handwritten Go interface との混在に限定され、現行は handwritten Go shim で回避できる
- `.gomi` から外した `@method` が generated Go method を export し続ける現行挙動を、仕様として固定するか warning にするか

## セカンドオピニオンの評価(2026-12-17 追記)

別系統のレビューで「#733/#738 の方向を採用し、`.gomi` は公開契約だけを記述し、`gom info` の再生成は公開集合を保存する、を正式な設計判断にする」という提案があった。内容は本メモの方向と大部分で一致するが、事実関係の修正が要る点と、トレードオフが隠れている点がある。

### 同意できる点

1. `.gomi` positive contract に固定し、`pub` / case visibility / `@private` を導入しない — probe 結果と一致する
2. 「公開契約に影響しない内部リファクタリングでは `.gomi` に一切差分が生じない」を原則にする — positive-only regeneration の success criterion として明確でよい。ただし適用範囲は implementation-only の変更であり、公開関数のシグネチャ変更や abstract/transparent の切替は公開契約の変更なので `.gomi` に現れて当然である
3. private claim の段階的廃止(読み込み継続 → 新規生成停止 → explicit migration → API 同一性検査) — 本メモの無断削除禁止と整合し、終着点まで決めるならこの形が自然である
4. `gom api impact` の発想、つまり仮の `.gomi` で consumer を再型検査して影響を調べる方式 — reverse-reference の文字列検索より強く、abstract 化の影響(field access / record construction の壊れ)まで取れる。`.gomi` が oracle であることを活かす Gom 独自の開発体験になりうる、提案中で最も価値が高いアイデアだと考える
5. Go surface を独立した問題として分離し、lowercase method と強い隠蔽を保留する — 本メモと一致する

### 批判・見落とし

1. **事実関係: 「自動公開」は部分的にはすでに廃止済みである**。現行 `gom info` は、公開宣言にも private claim にもない新規 lowercase `fn` / 単一名 `let` を private 側へ置く(decisions 2026-11-29/2026-11-30)。残る gap は型宣言・複数名 `let`・初回の maximal seed だけである。「廃止」ではなく「残り 3 経路を塞ぐ」が正確な作業量である
2. **型の private default には既存 decision で明示的に先送りされた難しさがある**。公開 signature が参照する型を隠すと interface が壊れるので、closure 解析が要る。オピニオンの「非公開型が必要になったら診断を出して更新を止める」はこの closure 問題への一つの答えだが、その代償として author が公開連鎖を手で辿る運用負荷が生じる。採用するなら 2026-11-30 の decision を supersede する形で、このトレードオフを明示すべきである
3. **初回公開集合を空にするのは破壊的な UX 変更である**。新規プロジェクトで `.gomi` が空だと cross-package からは何も見えず、tutorial とオンボーディング導線の再設計が必要になる。`--all` で全部出せるなら実害は小さいかもしれないが、「空が default」にするかは別途検証が要る
4. **CLI 再編は breaking change である**。現行の bare `gom info` は `.gomi` を再生成して書き込むのが default の動作である。read-only 表示に変えると、agent-guide が案内する既存の再生成ワークフロー全般が壊れる(なお、具体例として当初挙げた selfish の `verify-gom.sh` は `gom info` を直接呼んでいなかった。fmt/check/test/build と生成物の再現性検査だけであり、この例は不正確だった)。flag 追加ではなく意味の入れ替えなので、意味を変えるなら移行期間または新サブコマンド名が必要である
5. **「`.gomi` は公開契約だけを記述する」はやや強すぎる**。`.gomi` は importer の型検査 oracle でもある。Gom consumer については visibility と oracle は一致するが、selfish#52 のように「Go interop のため method 契約が必要だが、人には見せたくない」ケースでは両者が分かれる。positive-only 原則を取る以上、そのような method は「書けば公開される」か「書かなければ Gom 側の interface satisfaction が壊れる」の二者択一になる。この帰結を受け入れるのか、method 契約に oracle-only の区別を設けるのかは、オピニオンが触れていない論点である
6. **impact 分析は workspace 内の consumer しか見えない**。module proxy 経由の外部 consumer は原理的に未知であり、library 用途では「No affected consumers」は既知 consumer に限る保証である。オピニオンも注意書きしているが、合格条件にするならスコープを明記すべきである

### 総評

方向性は同意できるし、特に positive-only regeneration を「内部リファクタで `.gomi` が無変更」という検査可能な原則に落とした点と、仮 `.gomi` 再型検査の impact 分析は採用価値が高い。ただし decision 化するなら、上記 1-5 の事実修正とトレードオフを decision 本文に織り込むべきである。特に 2(型の closure)と 5(oracle との分離)は、一文の原則では隠れてしまう設計上の中核である。

追記(2026-12-17): 2 回目の往復で、初回 maximal seed の維持・bare `gom info` の役割維持(変更対象外)、stale claim からの再公開(W0005 経路)の防止、検証条件への method 契約と型の抽象性の包含、`.gomi` の定義の修正(「公開契約だけ」ではなく「利用と型検査に必要な契約」)に絞り込まれた。これらは [draft decision](../../decisions/2026-12-17-gomi-positive-only-regeneration.md) に反映済みである。

## 関連

- [公開シンボル制御を模索する](2026-12-17-visibility-control-exploration.md)
- [selfish#52](https://github.com/podhmo/selfish/pull/52)
- [gom interface files decision](../../decisions/2026-11-01-gomi-interface-files.md)
- [gom info private default decision](../../decisions/2026-11-29-gom-info-new-helper-private-default.md)
- [type export visibility decision](../../decisions/2026-11-30-gomi-type-export-visibility.md)
