# wave126 lane B: import diagnostic cascade audit

- 日付: 2027-01-02
- lane: wave126 lane B
- 入力: [wave126 prompts](2027-01-02-wave126-prompts.md)、[gom#853](https://github.com/podhmo/gom/issues/853)
- 状態: audit完了。implementationはしない

## 結論

export data version mismatchに特有の問題ではなく、**imported packageのmember tableが取れないと、member signatureに依存するtype inferenceが未知のまま進む**ことがcascadeの本体である。missing packageでも同じE0407/E0510連鎖を再現できた。

無条件にファイル単位で後続type inference errorを止めるのはfalse negativeが大きい。import失敗とは無関係な`fn independent_bad () -> Int = "x"`のE0401まで隠れる。一方、root cause強調だけでは54件規模のnoiseは残る。

推奨は**両方**だが、summaryへ因果関係を入れるのではなく、次の形にする。

1. compiler内部でimport-unavailable provenanceを追い、signatureなしには確定できないdownstream inference diagnosticsだけを抑制する
2. import diagnostic自体に`dependent_inference="unavailable"`のstructured dataと、textでも読めるnoteを付けてroot causeを先頭で明示する
3. summaryは従来どおり「emitされた診断のcount」に留める

## controlled fixture再現

Go 1.27.1でbuildしたgomと、`go 1.27.3`のmoduleを使って次の最小fixtureを作った。

```go
// lib/lib.go
package lib

type Item struct{ Title string }
func NewItem(title string) *Item { return &Item{Title: title} }
func Titles(item *Item, f func(*Item) string) string { return f(item) }

type Builder struct{}
func NewBuilder() *Builder { return &Builder{} }
func (b *Builder) Name(string) *Builder { return b }
func (b *Builder) Child(func()) *Builder { return b }
```

```gom
package main

import go "example.com/cascade/lib"

fn render (title: String) -> String = (lib.NewItem title).Title

fn main () -> Unit = {
  ignore (((lib.NewBuilder ()).Name "x").Child (Go.func0 (fn () -> ())))
  ignore (lib.Titles (lib.NewItem "x") (Go.func1 (fn it -> it.Title)))
}
```

結果は1件のE0203に対して4件のE0407と1件のE0510だった。

| code | 件数 | 内容 |
| --- | ---: | --- |
| E0203 | 1 | `export_data_version_mismatch`、next action付き |
| E0407 | 4 | deferred call result 2件、lambda return / parameter |
| E0510 | 1 | `Go.func1`のparameter typeが未確定 |

同じfixtureをGo 1.27.3でbuildしたgomでcheckするとexit 0、errors 0だった。したがってこのfixtureではdownstream diagnosticsはすべてimport解決失敗のfalloutである。

`go 1.27.1`へ変えて存在しないpackageをimportしたvariantでも、同じ4件のE0407と1件のE0510が出た。fatalnessは`export_data_version_mismatch`ではなく「package load失敗でmember tableがない」ことに紐付けるべきである。

mygo実fixtureでも、Go 1.27.1 buildのgomでは6件のE0203に対し30件のE0407、3件のE0510、2件のE0401が出た（合計41 errors）。E0401にはstdlib migration前の`List.append` / `List.fold`も混じる。これらはimport失敗のfalloutではなく、wave126 lane Aのmigration note対象でもある独立した既存errorなので、cascade抑制の対象はE0401全般ではなくE0407/E0510中心に絞るべきである。

## cascadeの発生経路

現状にも一部のcascade抑制はある。resolverはload失敗packageのmember lookupを再診断せず、checkerはunresolved module memberをquiet metaへ落とす。quiet meta自体はE0407を出さず、quiet flagはunificationを通じて内側metaへ伝播する。

それでもnoiseが残るのは、signature未知のapplicationが通常のtype inferenceへ入るためである。

1. `lib.NewBuilder`のようなunresolved module memberはquiet metaになる
2. applicationはcalling conventionが分からないまま、deferred apply / over-application recoveryへ進む
3. deferred call result、over-applied result、callback lambdaのparameter / returnにはordinary metaが作られる
4. method chain側はreceiver metaがquietなままsettleしないため、member lookup失敗として`dropDeferredOn`へ入らず、最後にGom conventionへcommitされる
5. direct call側では`Go.funcN` conversionがeagerに走り、outer callのsignatureがないためinline lambdaへseed typeを渡せない
6. 結果としてE0407のannotation要求とE0510のraw-view conversion失敗が出る

つまり個々のdiagnosticは局所的には正しいが、root cause後にはユーザーが直せない、または直す必要がない。「annotationを足せ」と読める点が特に有害である。

## 選択肢の評価

| 案 | 効果 | false negative risk | 評価 |
| --- | --- | --- | --- |
| import失敗時にファイルのtype checking全体を止める | cascadeは消える | 大きい。独立した型エラー、構文に近い診断、他package依存のないエラーまで隠れる | 不採用 |
| E0203があるファイルのE0407/E0510を出力後に全部落とす | 実装は小さい | 中〜大。独立したannotation不足や本物の`Go.funcN` misuseを隠す | 不採用 |
| summaryでroot causeだけ強調する | 情報は残る。false negativeなし | noiseは残り、agentは結局大量行を読む | 単独では不十分 |
| import-unavailable provenanceを追い、signature依存diagnosticだけ抑制する | noiseの本体を消しつつ、独立errorは残せる | 小〜中。signature不明なargument subtree内の独立errorはimport修復後まで遅れうる | 推奨 |
| provenance抑制 + import diagnosticのdata/note強調 | noise削減とroot cause明示を両立 | 同上 | 推奨 |

false negativeは完全には消せない。例えばunavailable functionへ渡すinline lambda内に、importと無関係な型エラーがあっても、parameter typeがない状態では一部の検査しかできない。ただしこれは恒久的なfalse negativeではなく、importを直した次回compileで出る**staged diagnostic**である。逆に現状の「 annotationを足せ」は存在しないsignatureから逆推させるため、誤った修正方向へ誘導する。

## JSON Lines / text / summaryの責務

- **JSON Lines diagnostic**: 正本。renderer側で後付けfilterせず、suppressするならcompilerがdiagnosticを作らないところまで責任を持つ。structured dataは機械可読の正とする
- **text diagnostic**: 同じdiagnosticの人間向け描画。`data`をコード別解釈して意味を発明しない。root causeの説明はdiagnostic note / detailsへ入れる
- **summary**: emitされた診断数、files、outputs、test countsの集計。因果関係の説明や初発errorの再説明は持たせない

summaryへ`root_cause`や`suppressed` countを入れる案は初回実装では採らない。特にsuppressed countは「作られなかったdiagnosticの件数」を正直に数えられない。poisoned applicationやquiet metaの個数はユーザーが期待するdiagnostic件数と一致しないため、かえって嘘になる。必要なら後続laneで、actualにwithholdしたprovisional unit数として別schemaを設計すべきである。

## import failureのfatalnessを表す最小data

`fatal: true`は曖昧なので採らない。process fatalでもfile fatalでもなく、「このimportに依存するtype inferenceが得られない」ことだけを表す。

推奨する最小追加は次の1鍵である。

```json
"dependent_inference": "unavailable"
```

対象はexport data version mismatchだけではなく、member tableを返せなかったpackage load failure全般である。E0203が中心だが、実装上はloader failureの内部事実に紐付けるため、同じunavailable状態を作るimport cycle系にも自然に適用できる。`path` / `class` / `next_action`は既存dataを使う。

人間向けには、少なくとも最初のimport diagnosticへ次系のnoteを付ける。

```text
type inference depending on this import is unavailable; fix this import before reading downstream type errors
```

## decision候補

**import-unavailable provenanceによる限定抑制 + import diagnostic強化**を採用候補とする。

1. resolverがload失敗したmodule symbolを`Resolved`のside tableでcheckerへ公開する
2. checkerはunavailable module memberのrecovery metaへ`importUnavailable` provenanceを付ける。quietと同じくunification / meta mergeで伝播させる
3. unavailable module memberのapplicationは、存在しないsignatureへ合わせてeagerにcurried application reconstructionしない。argumentの独立した構文・型検査は続けつつ、signature-dependentなconformance、`Go.funcN` conversion seed、deferred call resultはprovisional扱いにする
4. poisoned receiver上のmember chainは最後にGom conventionへcommitせず、provisional debrisをquiet/dropする
5. poisonに依存するE0407/E0510は出さない。独立したE0401、E0201、構文エラー、importと無関係な確定済み型のE0510は従来どおり出す
6. import diagnosticへ`dependent_inference="unavailable"`とnoteを付ける
7. summary schemaは初回変更しない

## prototype patch概算

中規模lane。主なpatchは次の程度と見積もる。

| 部分 | 概算 |
| --- | --- |
| `internal/resolve`: unavailable module side tableとテスト | 30〜60行 |
| `internal/check`: meta provenance、unavailable applicationのprovisional化、poisoned chain drop、E0407/E0510抑制 | 180〜300行 |
| import diagnostic data/note、error catalog / spec / fixture | 80〜140行 |
| controlled fixture相当のCLI / checker regression test | 100〜180行 |

合計400〜680行程度。大きさの主因はAST walkではなく、deferred applyと`Go.funcN` conversionの既存resume機構へ、import-unavailableをcalling convention不明の一種として安全に載せる点である。

小さい代替patchとして「E0203のあるfile内で、failed import application spanに含まれるE0407/E0510だけを後から落とす」案もある。こちらは100〜180行程度で作れるが、span内の独立したannotation不足まで隠す。prototypeとしては早いものの、製品挙動には上記provenance案を選びたい。

## 検証すべきfixture

implementation laneへ進める場合の最低fixtureは次の4件である。

1. 上記controlled export mismatch: E0203 + import diagnostic data/noteだけになり、E0407/E0510が消える
2. missing package variant: classが違っても同じ抑制が効く
3. `fn independent_bad () -> Int = "x"`を同じfileへ入れたvariant: 独立E0401は残る
4. lambda本体内にimportと無関係な確定的errorがあるvariant: 少なくともsignatureに依存しないerrorが残るか、残らない場合はstaged diagnosticであることをdecisionへ明記する

## 残る論点

- inline lambda / callback本体の独立errorを、signatureなしでもどこまで検査するか。provisional conversionを完全にdropするとimport修復後まで遅れるerrorが増える
- import cycle E0606も同じunavailable provenanceへ載せるか。実装は自然でも、user-facing説明はE0203中心になる
- suppressed unit数をsummaryへ出す需要が本当にあるか。出すなら「diagnostic件数」ではなくmachine meaningfulなunit定義が必要である
