# wave74 lane G goast/parser探索 gotchas 分類

## 対象と方法

対象は wave74 prompts に列挙された goast/parser探索のgotcha群。experiment branchやコミット済みmemoのauditは行わず、current branch上の `docs/spec.md` / `skills/gom-agent-guide` / diagnostics catalogの記述から分類した。compiler実装・production統合は行わない。

## 分類結果

| gotcha | 分類 | 根拠・判断 |
| --- | --- | --- |
| `f ((Ptr.get x).field)` の二重括弧 | 導線不足（小） | precedence自体は guide/spec にあるが、「application引数にfield accessを置く」形の具体例は散在する。機能不足ではない |
| record values/updates は `=`、functional update、`Ptr.make`/`Ptr.get` | モデル理解の誤り | guideに record literal/updateとPtr操作の明示例がある |
| bitwise OR/AND `|||`/`&&&`、`token.Pos`比較は `Go.conv pos : Int` | モデル理解の誤り + 導線不足（小） | bitwise spellingはspec/guide済み。`token.Pos`はGo named integerなので conversion規則の適用例だが、goast用途のrecipe例はない |
| `@extern fn ... -> Unit` は Go実装が `struct{}`、snake_caseはlower camel | モデル理解の誤り | extern backing規則と命名規則はspec/guide済み |
| `Ref` に `List`、分岐内 `Ref.set` でW0501。tuple返しに寄せる | 要観測の診断精度候補 | W0501はcopied Listをmutating Go callへ渡す警告。`Ref.set` まで同じ警告になるならcallee-identity/flow precisionの可能性があるが、今回は再現auditしない。設計回避としてtuple返しは妥当 |
| cross-package importはfull path、`.gomi` regenerate後はdiffを見る | モデル理解の誤り | interface-file guide済み。workflow注意であり機能不足ではない |
| `Ptr` equalityはidentity、`gom fmt -w`のgenerated churnは許容 | モデル理解の誤り | identity比較とcanonical formatter規則はguide/spec済み |
| multiline applicationは括弧、match arm複数式はblock、mid-block非Unitは`ignore` | モデル理解の誤り | guideに警告付きで明示済み |
| `Go.Slice.to_list` / `Go.Slice.length`、`Go.len`/`Go.index`はない | モデル理解の誤り | Go interop guide済み。slice操作はnamespace helperが正 |
| Go error値のnil checkパターンがない。extern helperが薄い | モデル理解の誤り（ただし導線改善余地あり） | 現行モデルはbare `GoError`をnever-nil、nilable errorを`Option GoError`で表す。Go側 `err != nil` をGomへ露出するより境界で`Option`へ写すのが正。extern helperは workaroundではなく境界分離として妥当 |
| `String + String`は使えないが interpolationは使える | モデル理解の誤り / feature gap非確定 | interpolationはspec/guide済み。文字列連結演算子の欠如を直ちに機能不足とは判断しない。頻出するなら別途需要観測 |
| list pattern rest wildcardは `[x, .._]` | モデル理解の誤り | pattern構文として確立済み |


## 発見経路の整理

「利用者が迷ったとき、どこを見れば自力で辿り着けるか」を分けると、gotchaの多くは知識が無いのではなく入口が散在している。

| gotcha | 現在の発見経路 | 経路不足の洗い出し |
| --- | --- | --- |
| `f ((Ptr.get x).field)` | `language-fundamentals` の演算子優先順位表、SKILLのapplication誤用例、spec 8.1のselector結合規則 | 規則はあるが「関数適用の引数にfield access結果を置く」具体形へ辿る入口が弱い。代表例1つで足りる |
| record/update/Ptr | `language-fundamentals` のrecord literal/update、spec 8.3 `Ptr`操作、SKILLのrecord例 | 経路はある。探索時に `=` / `:` / `:=` のGo/ML混同が起きただけで、追加機能は不要 |
| bitwiseと`token.Pos` conversion | SKILLのbitwise spelling警告、spec 1.4 bitwise表、go-interopの`Go.conv`規則 | bitwise単体は辿れる。`token.Pos`のような named integerを比較へ使うrecipeはなく、2つの知識を利用者が合成する必要がある |
| extern Unit backing / lower camel | go-interopのextern backing規則、UnitがGo empty struct parameterになる説明、spec 8.4/8.5 | 規則はある。ただしsignature driftがGomではなく`go build`側で出る点は、初回debug時の発見経路として弱い |
| `Ref List` + W0501 | `docs/error-codes.md` W0501のcopied-list mutation警告、specのList/Go.Slice copy境界 | W0501の説明はあるが、`Ptr.set`や分岐内flowへどこまで適用されるかは読み取れない。観測fixtureがないため経路不足かprecision問題か未分離 |
| import full path / `.gomi` diff | `interface-files` reference、spec module/interface規則 | 利用者向けの規則はある。「regenerate後はdiffを見る」運用習慣はworkflow知識で、guideのどこに置くかは未整理 |
| `Ptr` equality / fmt churn | spec 8.3 `Ptr`同一性比較、`gom fmt` canonical formatting規則 | 経路はある。churn許容はformatterの仕様理解であってgotcha側の機能不足ではない |
| multiline/block/ignore | SKILLのmulti-line application警告、spec 1.5改行規則、diagnosticsの`ignore`/block説明 | 経路は比較的強い。長い探索になるのはML/Goのindentation習慣が先に効くためで、例の不足より注意喚起の問題 |
| `Go.Slice` helpers | spec 8.3 `Go.Slice`メンバー表、go-interop reference | 経路は明確。`Go.len`/`Go.index`を探すのはGo習慣による誤探索 |
| Go error nil boundary | spec 8.3/8.4 result view、go-interop standard bindings、SKILLの`GoError`/`Option GoError`例 | 情報はあるがresult table・standard binding・extern recipeへ分散している。1つのboundary recipeへ集約する価値がある |
| string interpolation / `+`非対応 | spec 1.4 interpolation、SKILLのscalar/interpolation説明 | interpolation自体は辿れる。「連結したいときにまず何を使うか」の入口が弱い。演算子追加の要否とは別にguide recipe候補 |
| list rest pattern `[x, .._]` | spec pattern table、`language-fundamentals` pattern tableと例 | 経路はある。`..rest`がliteral spreadとpatternで同じ綴りな点を一度示せば十分 |

## 経路不足の判定

明確な経路不足は3種に絞れる。

1. **合成recipe不足**: selector resultをapplication引数へ置く例、Go named integer conversionを比較へ使う例、error nil boundaryの1例。これらは規則の追加ではなくcross-reference/recipeで埋められる
2. **運用習慣の置き場不足**: `.gomi` regenerate後のdiff確認のようなworkflow知識。user guideへ全面展開するか、repo開発guideへ留めるかは対象読者を分けて決める必要がある
3. **観測不足**: W0501 `Ref List` は現行文書の説明だけでは、warningが意図どおりかprecision過剰かを判断できない。まずcurrent toolchainの最小再現を作るべきで、guide追加より先に観測が必要

それ以外は既存のspec/guide/error catalogに発見経路があり、探索が長くなった理由は主にGo/ML習慣による誤探索である。したがってcompiler機能追加ではなく、合成recipeと観測fixtureの整備が次の一手になる。

## guide候補の整理

今すぐcompiler機能やTODOへ起こさず、次のguide改善候補だけを残す。

1. `skills/gom-agent-guide` の Go interop / common mistakesに「selector resultを関数引数へ渡す括弧」「Go named integerの比較conversion」「list rest pattern」「文字列連結したいときの入口」の短いcross-reference例を足す
2. error nilの扱いは、「bare `GoError`はnever-nil、nilableは`Option GoError`、Go側nil判定はextern backingに閉じ込める」という1例に集約する
3. W0501の`Ref List`ケースだけは、実際の再現fixtureを伴うprecision調査へ分けるべき可能性がある。ただしwave74 lane Gではexperiment内容をauditしないため open question/TODOへは登録しない。次にgoast/parser作業を再開したとき、current toolchainで最小再現を作ってから判断する

## 結論

対象gotchasの多くは機能不足ではなく、ML/Go習慣から来るモデル理解の誤りか、既存規則の発見しにくさである。発見経路を洗うと、欠けているのは個別規則ではなく、2つの規則を合成するrecipeとW0501の観測fixtureである。v0.1.0前にcompiler実装を増やす根拠は今回の分類からは出ない。導線改善はguideのcross-reference強化として小さく扱い、W0501だけは先に最小再現でprecisionを観測するのがよい。

## checks

調査のみでcompiler/source変更なし。branch上の既存checksを流用し、docs-only差分として `git diff --check` を確認する。
