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

## guide候補の整理

今すぐcompiler機能やTODOへ起こさず、次のguide改善候補だけを残す。

1. `skills/gom-agent-guide` の Go interop / common mistakesに「selector resultを関数引数へ渡す括弧」「Go named integerの比較conversion」「list rest pattern」の短いcross-reference例を足す
2. error nilの扱いは、「bare `GoError`はnever-nil、nilableは`Option GoError`、Go側nil判定はextern backingに閉じ込める」という1例に集約する
3. W0501の`Ref List`ケースだけは、実際の再現fixtureを伴うprecision調査へ分けるべき可能性がある。ただしwave74 lane Gではexperiment内容をauditしないため open question/TODOへは登録しない。次にgoast/parser作業を再開したとき、current toolchainで最小再現を作ってから判断する

## 結論

対象gotchasの多くは機能不足ではなく、ML/Go習慣から来るモデル理解の誤りか、既存規則の発見しにくさである。v0.1.0前にcompiler実装を増やす根拠は今回の分類からは出ない。導線改善はguideのcross-reference強化として小さく扱うのがよい。

## checks

調査のみでcompiler/source変更なし。branch上の既存checksを流用し、docs-only差分として `git diff --check` を確認する。
