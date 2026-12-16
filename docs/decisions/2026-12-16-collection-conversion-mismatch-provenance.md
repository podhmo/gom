# collection conversion mismatch で外側 collection pair を診断へ残す

- 状態: 採用（wave104 lane B実装、[検証](../sketch/2026-12-16-wave104-lane-b-collection-provenance-verify.md)）
- 日付: 2026-12-16
- 関連: [named-collection-implicit-conversion](2026-12-16-named-collection-implicit-conversion.md)

## 文脈

wave103 lane C1でraw unnamed `Go.Slice` / `Go.Map`とnamed Go collection typeのimplicit conversionを入れた。checkerは値位置でnamed/raw pairをunderlyingのraw collectionへ展開してstructuralに比較するため、要素が invariant に合わない場合のE0401は`type mismatch: expected Float, got Int`のように内側の要素型だけをmain messageと`data.expected` / `data.actual`へ出す。これは実際に失敗した型として正確だが、利用者が書いたconversion全体（例: `Go.Slice Int`を`sort.Float64Slice`が必要な位置へ渡した）がmain diagnosticから落ち、何のconversionが拒否されたかを辿りにくい。

## 決定

E0401のmain messageと既存の`data.expected` / `data.actual`は、失敗した最小の型pairのままにする。named/raw collection conversionの展開内でmismatchが起きたときだけ、外側pairを次の形で同じdiagnosticへ追加する。

- `data.expected_collection`: expected側の元のcollection type
- `data.actual_collection`: actual側の元のcollection type
- `notes`: `collection conversion context: expected <expected_collection>, got <actual_collection>`

messageへ長いcollection pairを入れ直さない。内側の失敗箇所はそのまま短く読め、machine consumerは構造化dataで外側pairを優先的に使える。text outputでは`data`をrenderしないため、同じpairをnoteにも置く。

## 境界

1. 対象はnamed Go collection typeとraw `Go.Slice` / `Go.Map`のimplicit conversion比較に限る。genericな入れ子型すべてに親子provenanceを付ける設計へは広げない。
2. `List`からnamed Go sliceへのchain conversionで要素が合わない場合は、このdecisionのnested mismatchではなく、lane A1どおり外側collection pair自体の通常E0401を出す。
3. conversionが成立しないconstructor kind mismatch（例: sliceとmap）でも、このcontextが付くことがある。これはconversion成立を意味せず、比較がどのcollection pairの展開から来たかだけを示す。
4. spanは従来どおりmismatchを起こした式を指す。collection conversion専用の新しいerror codeは増やさない。

## 実装方針

checkerはraw↔named collection pairをraw underlyingへ展開して`unifySub`へ入るとき、元のwant/got pairをtransientなdiagnostic context stackへ積む。`mismatch`はstackのinnermost entryを読み、同じmeta namerで外側pairをrenderしてdataとnoteへ追加する。contextはconversionの意味判定には使わず、展開比較が終わればpopする。

## 却下した形

- **main messageをcollection pairに置き換える**: `expected Float, got Int`のような失敗した内側型が落ち、map valueのslice elementのような深い位置で原因が分かりにくい。
- **新しいerror codeを割り当てる**: 失敗の意味は通常のE0401と同じ型不一致であり、collection conversionはcontextであって別のエラー種別ではない。
- **すべてのnested type mismatchに親型contextを付ける**: tuple/record/Optionなどへ広げるとdata schemaとnote noiseが大きく増える。wave104ではimplicit conversionによって外側pairが完全に消えるcollectionだけを対象にする。
