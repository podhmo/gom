# wave74 lane G goast/parser探索 gotchas 分類

## 対象と方法

対象は wave74 prompts に列挙された goast/parser探索のgotcha群。experiment branchやコミット済みmemoのauditは行わず、current branch上の `docs/spec.md` / `skills/gom-agent-guide` / diagnostics catalogの記述から分類した。compiler実装・production統合は行わない。

## 分類結果

| gotcha | 分類 | 根拠・判断 |
| --- | --- | --- |
| `f ((Ptr.get x).field)` の二重括弧 | 導線不足（小） | precedence自体は guide/spec にあるが、「application引数にfield accessを置く」形の具体例は散在する。機能不足ではない |
| record values/updates は `=`、functional update、`Ptr.make`/`Ptr.get` | モデル理解の誤り | guideに record literal/updateとPtr操作の明示例がある |
| bitwise OR/AND `|||`/`&&&`、`token.Pos`比較は `Go.conv pos : Int` | bitwiseはモデル理解の誤り + 導線不足（小）。**token.Pos比較はgotcha自体が誤り** | bitwise spellingはspec/guide済み。`token.Pos`どうしの`==` / `<`は直接通る。conversionが必要なのは`Int`変数など別型と混ぜる場合だけ |
| `@extern fn ... -> Unit` は Go実装が `struct{}`、snake_caseはlower camel | モデル理解の誤り | extern backing規則と命名規則はspec/guide済み |
| `Ref` に `List`、分岐内 `Ref.set` でW0501。tuple返しに寄せる | **診断precision候補（観測確認済み）** | 最小reproで`rt.RefSet`へのcopied `[]T`としてW0501が出る。`Ref.set`自体はmutating slice consumerではないがwarning precision上は出る。tuple返しは妥当な回避 |
| cross-package importはfull path、`.gomi` regenerate後はdiffを見る | モデル理解の誤り | interface-file guide済み。workflow注意であり機能不足ではない |
| `Ptr` equalityはidentity、`gom fmt -w`のgenerated churnは許容 | モデル理解の誤り | identity比較とcanonical formatter規則はguide/spec済み |
| multiline applicationは括弧、match arm複数式はblock、mid-block非Unitは`ignore` | モデル理解の誤り | guideに警告付きで明示済み |
| `Go.Slice.to_list` / `Go.Slice.length`、`Go.len`/`Go.index`はない | モデル理解の誤り | Go interop guide済み。slice操作はnamespace helperが正 |
| Go error値のnil checkパターンがない。extern helperが薄い | モデル理解の誤り（ただし導線改善余地あり） | 現行モデルはbare `GoError`をnever-nil、nilable errorを`Option GoError`で表す。Go側 `err != nil` をGomへ露出するより境界で`Option`へ写すのが正。extern helperは workaroundではなく境界分離として妥当 |
| `String + String`は使えないが interpolationは使える | モデル理解の誤り / feature gap非確定 | interpolationはspec/guide済み。文字列連結演算子の欠如を直ちに機能不足とは判断しない。頻出するなら別途需要観測 |
| list pattern rest wildcardは `[x, .._]` | モデル理解の誤り + discoverability gap | 構文は有効だが、spec/guideに`.._`の明示例がない |


## 発見経路の整理

「利用者が迷ったとき、どこを見れば自力で辿り着けるか」を分けると、gotchaの多くは知識が無いのではなく入口が散在している。

| gotcha | 現在の発見経路 | 経路不足の洗い出し |
| --- | --- | --- |
| `f ((Ptr.get x).field)` | `language-fundamentals` の演算子優先順位表、SKILLのapplication誤用例、spec 8.1のselector結合規則 | 規則はあるが「関数適用の引数にfield access結果を置く」具体形へ辿る入口が弱い。代表例1つで足りる |
| record/update/Ptr | `language-fundamentals` のrecord literal/update、spec 8.3 `Ptr`操作、SKILLのrecord例 | 経路はある。探索時に `=` / `:` / `:=` のGo/ML混同が起きただけで、追加機能は不要 |
| bitwiseと`token.Pos` conversion | SKILLのbitwise spelling警告、spec 1.4 bitwise表、go-interopの`Go.conv`規則 | bitwise単体は辿れる。`token.Pos`どうしの比較は直接通るためconversion recipeは不要。別型と混ぜた場合だけ`Go.conv`が要る |
| extern Unit backing / lower camel | go-interopのextern backing規則、UnitがGo empty struct parameterになる説明、spec 8.4/8.5 | 規則はある。ただしsignature driftがGomではなく`go build`側で出る点は、初回debug時の発見経路として弱い |
| `Ref List` + W0501 | `docs/error-codes.md` W0501のcopied-list mutation警告、specのList/Go.Slice copy境界 | current toolchainの最小reproでもwarningを確認済み。次はfixtureをrepoへ残してprecision問題として分類するかを決める段階 |
| import full path / `.gomi` diff | `interface-files` reference、spec module/interface規則 | 利用者向けの規則はある。「regenerate後はdiffを見る」運用習慣はworkflow知識で、guideのどこに置くかは未整理 |
| `Ptr` equality / fmt churn | spec 8.3 `Ptr`同一性比較、`gom fmt` canonical formatting規則 | 経路はある。churn許容はformatterの仕様理解であってgotcha側の機能不足ではない |
| multiline/block/ignore | SKILLのmulti-line application警告、spec 1.5改行規則、diagnosticsの`ignore`/block説明 | 経路は比較的強い。長い探索になるのはML/Goのindentation習慣が先に効くためで、例の不足より注意喚起の問題 |
| `Go.Slice` helpers | spec 8.3 `Go.Slice`メンバー表、go-interop reference | 経路は明確。`Go.len`/`Go.index`を探すのはGo習慣による誤探索 |
| Go error nil boundary | spec 8.3/8.4 result view、go-interop standard bindings、SKILLの`GoError`/`Option GoError`例 | 情報はあるがresult table・standard binding・extern recipeへ分散している。1つのboundary recipeへ集約する価値がある |
| string interpolation / `+`非対応 | spec 1.4 interpolation、SKILLのscalar/interpolation説明 | interpolation自体は辿れる。「連結したいときにまず何を使うか」の入口が弱い。演算子追加の要否とは別にguide recipe候補 |
| list rest pattern `[x, .._]` | spec pattern table、`language-fundamentals` pattern tableと例 | `..rest`例はあるがwildcard `.._`の明示例がない。一行足すべきdiscoverability gap |

## 経路不足の判定

明確な経路不足は3種に絞れる。

1. **明確なguide gap / 合成recipe不足**: selector resultをapplication引数へ置く例、error nil boundaryの1例、list rest wildcard `.._`の例。これらは規則の追加ではなくcross-reference/recipeで埋められる。Go named integer conversionは`token.Pos`どうし比較には不要で、別型と混ぜる場合だけ説明すればよい
2. **運用習慣の置き場不足**: `.gomi` regenerate後のdiff確認のようなworkflow知識。user guideへ全面展開するか、repo開発guideへ留めるかは対象読者を分けて決める必要がある
3. **precision分類の確定**: W0501 `Ref List` はcurrent toolchainの最小reproでwarning自体を確認済み。次はそのreproをrepo fixtureとして残し、lint precision bugとして扱うか意図的warningかをdecisionする

それ以外は既存のspec/guide/error catalogに発見経路があり、探索が長くなった理由は主にGo/ML習慣による誤探索である。したがってcompiler機能追加ではなく、合成recipeと観測fixtureの整備が次の一手になる。

## guide候補の整理

今すぐcompiler機能やTODOへ起こさず、次のguide改善候補だけを残す。

1. `skills/gom-agent-guide` の Go interop / common mistakesに「selector resultを関数引数へ渡す括弧」「Go named integerの比較conversion」「list rest pattern」「文字列連結したいときの入口」の短いcross-reference例を足す
2. error nilの扱いは、「bare `GoError`はnever-nil、nilableは`Option GoError`、Go側nil判定はextern backingに閉じ込める」という1例に集約する
3. W0501の`Ref List`ケースは、current toolchainの最小reproで`rt.RefSet`へのcopied `[]T` warningを確認済み。次waveではfixture化とprecision decisionを行う

## 結論

対象gotchasの多くは機能不足ではなく、ML/Go習慣から来るモデル理解の誤りか、既存規則の発見しにくさである。発見経路を洗うと、欠けているのは個別規則ではなく、明確なguide gap（application+selector）、小さなdiscoverability例（`.._`）、合成recipe、W0501のprecision decisionである。`token.Pos`どうし比較はgotchaではなく誤りだった。v0.1.0前にcompiler機能を増やす根拠は今回の分類からは出ないが、W0501 precisionだけはfixture化して判断する価値がある。

## checks

調査のみでcompiler/source変更なし。review後に current toolchainで確認した点:

- `token.Pos`どうしの `<` / `==` は`go/token` importを使う最小fileで`gom check` pass。`Int`と混ぜる場合だけ`Go.conv`が必要
- `use (Ptr.get p).x` は`R`を`use`へ渡したあとUnitへ`.x`する読みになりE0401。`use ((Ptr.get p).x)` はpass
- `Ref (List Int)`へ分岐内`Ref.set`する最小fileで`rt.RefSet`へのcopied `[]T` W0501が出る
- `.._`の明示例は`skills/gom-agent-guide` / `docs/spec.md`にない

branch上の既存checksを流用し、docs-only差分として `git diff --check` を確認する。
