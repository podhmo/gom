# Go type aliasのcanonical identityとemission spellingを分ける

- 状態: 採用（wave110 lane A prototype、[検証](../sketch/2026-12-29-wave110-lane-a-alias-emission-spelling-verify.md)）
- 日付: 2026-12-29
- Supersedes: [go-generic-named-use](2026-12-29-go-generic-named-use.md) のうち「per-use spelling preservationは行わない」という制限（target occurrenceのfirst-alias spelling規則とmethod/boundary oracleは維持する）

## 文脈

`style.Attr = internal/styleattr.Attr`のようなnon-generic aliasを関数戻り値へ注釈すると、生成Goが外部moduleからimportできない`internal/styleattr.Attr`を参照し、consumer側の`go build`が失敗していた。wave107 lane Mではgeneric alias re-exportについてpublic alias spellingを保持したが、non-generic aliasは従来どおりtarget名へ正規化して表示していた。

一方、Goのaliasは型identity上targetへ透過的である。spellingを直すためにaliasをcanonical type identityへ昇格させると、alias transparency、method lookup、extern signature照合、`.gomi`の公開API同一性比較まで意味が変わる。generated Go修正と公開面canonicalizationを分ける必要がある。

## 決定

imported Go named typeのtype handleは、canonical identity用のtarget `(package path, declaration name)`と、生成・表示用のoptionalなpublic spellingを分けて持つ。型引数は従来どおりcanonical identityへ含める。`Spell`はtype equality、instantiation identity、method/boundary oracle、extern signature照合、`.gomi`の公開API同一性比較へ影響しない。これらの比較はcanonical targetとtype argumentsだけを見る。

generated Go、診断の型表示、`.gomi` draftの型表示はemission spellingを使う。exported aliasがGo signatureやsource annotation上で直接使われた場合は、generic/non-genericを問わずそのalias spellingを保持する。target occurrenceがunexported typeまたは`internal` path要素を持つpackageにあり、consumerがtarget名をimportできない場合だけ、import sessionで最初に見たpublic alias spellingへ表示を寄せる。exported targetが直接現れた場合はtarget spellingを保持し、`os.FileMode`の存在だけでsource annotation上の`fs.FileMode`を書き換えたりはしない。

この規則はimported Go typeに限る。Gom側`type alias`の意味、Go alias transparency、method lookupに使う`go/types.Named`、型引数をidentityへ含める規則は変えない。

## 理由

generated Goがcompileできないのはconsumer correctnessの問題であり、internal target re-exportではpublic aliasしか安定したspellingがない。かといってaliasをcanonical identityにすると、Goでは同じ型であるtarget occurrenceとalias occurrenceをGomが別型へ分けてしまう。identityとemission spellingを分ければ、Goのtransparent alias規則を保ったまま、生成物と人間向け表示だけをimport可能な公開名へ寄せられる。

直接書かれたpublic aliasをper-useに保持するのは、Go側のpublic APIがaliasを入り口として設計していることが多いためである。逆にpublic target occurrenceまでfirst public aliasへ寄せると、`io/fs.FileMode`を意図的に使った表示が`os.FileMode`へ変わり、既存のtarget-normalized表示より説明しにくいglobal canonicalizationになる。spellingの寄せは「targetが外部から綴れない場合」に限定する。

## 適用範囲と制限

- target occurrenceが複数のpublic aliasを持つ場合、target名から逆引きするspellingはimport sessionで最初に見たaliasである。直接使われたaliasはそのuseのspellingを保持するが、target occurrenceのcanonical displayを全alias関係から一意に選ぶ一般解は実装しない
- alias packageより先にtarget occurrenceのtype handleが作られていた場合、既存handleへ遡ってspellingを付けない。directにaliasを注釈したuseと、alias package読み込み後に作られるtarget occurrenceはpublic spellingを得る
- alias経由でもtarget経由でも、type identityとmethod/boundary解決は同じである。spelling差はAPI同一性の差分として扱わない
- `.gomi` draftはimport可能なemission spellingを書く。読み込み側は`.gomi`内の`import go`経由で同じGo aliasを解決し、canonical target identityへ戻す
- alias targetがmethod-less func typeへFuncN写像される場合など、従来からnamed handleを持たない写像にはspellingを付けない
- cyclic aliasやnamedでないtargetへのaliasは従来どおりtarget mappingへfall backする

## 却下した形

- **aliasをcanonical identityにする**: Goのalias transparencyを壊し、target occurrenceとalias occurrenceを別型にする
- **常にtarget spellingへ正規化する**: type identityとしては自然だが、internal targetを生成Goへ出してconsumer buildを壊す
- **public target occurrenceもfirst public aliasへ寄せる**: `fs.FileMode` / `os.FileMode`や`net.Error` / package-local aliasのような併存spellingをimport順依存で書き換え、不要なgolden/spec diffと説明コストを生む
- **`.gomi`へcanonical targetを書く**: canonical identityとしては正しくても、internal package pathをinterface artifactへ出し、consumerがそのままcompileできない
