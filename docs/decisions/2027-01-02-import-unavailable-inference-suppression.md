# import-unavailable provenanceでsignature依存の推論診断だけを抑止する

- 状態: 採用（wave127 lane A prototype、[検証](../sketch/2027-01-02-wave127-lane-a-import-unavailable-verify.md)）
- 日付: 2027-01-02

## 文脈

`import go`のexport data version mismatchやmissing packageでpackageのmember tableを得られない場合、import位置のE0203だけでなく、member signatureを持たない呼び出しからE0407 / E0510が連鎖していた。export mismatch特有の問題ではなく、member table unavailableが原因であることはwave126 lane Bのauditでmissing package variantでも再現した。

従来のquiet metaは重複するmismatchやE0407を広く抑える一方、deferred applicationは最後にGom calling conventionへcommitし、存在しないsignatureから`Unit -> ?r`のような形を仮定していた。`Go.funcN` conversionも、callee signatureがあれば得られたはずのseedがないためにE0510を出した。

## 決定

1. `resolve`はmember tableを得られなかったmodule symbolを`Resolved.UnavailableModules`で`check`へ公開する。E0203とE0606には`data.dependent_inference = "unavailable"`と、`type inference depending on this import is unavailable; fix this import before reading downstream type errors`のnoteを付ける。
2. unavailable module memberの型はimport-unavailable provenanceを持つquiet metaとする。quiet / silentと同様にunification、meta merge、solution bindingを通してprovenanceを伝播させる。
3. provenanceを持つcalleeのapplicationでは、存在しないsignatureへ合わせたcurried application reconstructionをしない。引数は独立した診断を集めるため検査するが、parameter conformance、deferred applicationのGom convention commit、conversion seed、result shape、`_` / `..e`の可否はsignatureやmember kindがない限り仮のままにする。
4. import-unavailable provenanceだけに依存するE0407 / E0510は出さない。`_` / `..e`のE0504 / E0505もcalleeのkindやvariadic shapeが分からない間は出さない。独立したE0201 / E0401や、型が確定しているconversionのE0510は従来どおり出す。
5. import cycle E0606もmember tableを順序付けてloadできない失敗なので、同じunavailable provenanceへ含める。
6. summary schemaとcountは変えない。renderer postfilterやfile-wide suppressionは行わない。

## 境界

unavailable calleeの引数subtree内で残る未解決metaは、import修正後に再検査されるstaged diagnosticとして扱い、その場のE0407は抑制する。引数positionで使われた外部letの型に残る未解決metaも、そのuseがmissing signatureから制約を得られなかった同じ欠損なのでstagedとする。inline lambda本体の具象的なE0401や未定義名E0201は抑制しない。`Go.funcN`のinline lambdaでは、arity・label・確定した非表現型などsignatureなしでも決まるE0510だけを通常どおり出す。`_`と`..e`はmember kindやvariadic shapeが未確定なのでE0504 / E0505を出さず、typed AST上のmarkerとして残す。

`want`や注釈などimport signature以外の情報で型が確定した場合は、provenanceは残っていても通常の推論へ戻る。これはsignature依存の欠損ではなく、利用者が与えた独立した型情報であるためである。

## 却下案

- **file-wide suppression**: 同じfile内の独立したE0201 / E0401まで消える
- **renderer postfilter**: compiler内部ではcascadeを作ったままになり、JSON / text以外のconsumerや後続phaseへ同じnoiseが残る
- **summaryへのcausal count追加**: 「作られなかったdiagnostic」を正直に数えられず、emit済み件数の意味を曖昧にする
- **import失敗をfatalにしてcheckを止める**: 1ファイルで独立した診断を一括収集するerror recovery方針と衝突する
- **missing member全体を同じ扱いにする**: packageがloadできてmemberだけがない場合はE0201が正確なroot causeであり、signature unavailableではない

## 影響

- export data version mismatchとmissing packageのどちらでも、import diagnosticがroot causeとして先頭に残り、member signatureへ依存するE0407 / E0510は出ない
- 同じfile内の独立した型エラーは従来どおり出る
- import cycleでも同じnoteとsuppressionが効く
- summaryはemitされた診断だけを数える従来意味のままである

## 検証観点

- controlled missing package fixtureでmethod chain、`Go.funcN` conversion、inline lambda、独立errorを確認する
- controlled export data version mismatch fixtureでも同じ suppressionを確認する
- independent E0201 / E0401と、型が確定しているE0510が残る
- package compilation unitで`UnavailableModules`がfile merge後も保持される
