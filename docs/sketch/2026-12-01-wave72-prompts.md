# wave72 prompts

- 日付: 2026-12-01
- 状態: lane A/C/G/E/B 採択済み（2026-12-01、実行順 A → C → G → E → B）。lane D/F は今回見送り
- 入力: [wave71 round](2026-12-01-wave71-round.md)

## A. post-instantiation nilable payload validationを設計する（中）

wave71 lane Aは generic Go calleeの type argumentが未束縛な inference siteだけを拒否した。generic pass-through等で先に束縛済みの type argumentが method-bearing interfaceへ instantiateされる場合も、同じ `Option` 情報落ちを post-instantiation validationで拒否できるか調べる。inference rejectionと何が違うか、false positiveを避ける provenanceを決める。

## B. `gom ide hover/peek-def --loc --json` の single-unit vertical sliceを作る（中）

wave71 lane Dの最小 scope。同一package/unit内で exact source positionから型/docと definition spanを JSONで返す。reference index、rename、workspace fuzzy search、registry doc searchは入れない。

## C. `any` 経由で Goへ渡る関数値の partial application lintを決める（小）

wave40 lintの残問。`fmt.Println f` のような `any` 引数経由は現行対象外。raw Go `any` への関数値流入を warningにすると誤検出がどこまで出るかを probeし、採否を決める。

## D. match constructor matrix benchmarkを実測する（小〜中）

generated matchの constructor数・payload数・nested match有無で generated/handwritten ratioを測る。結果に応じて payload extraction loweringを最適化するか、performance suite拡張を保留するかを分ける。

## E. `gom explain` fragment exampleの検証方針を決める（小）

59件の fragmentを self-contained exampleへ育てるか、fragment種別を formalizeして coverage meta-testの対象外にするか。現行 coverageの意図と保守costを比較する。

## F. goimport cold export-data costの扱いを決める（中）

`go list -export` は cold build cache時に依存 package compileを伴い、大きな依存グラフでは初回 costになる。Go build cache前提で許容するか、prefetch/並列化/利用範囲縮小/別 loading 経路を設計するかを調べる。subprocess batching、file cache、decoded type共有との境界を分ける。

## G. 汎用 error wrapping ergonomicsを決める（小〜中）

wave71 lane Cは stack-carrying constructorを extern recipeへ限定した。`%w` や project独自 frameを扱う wrap/unwrap ergonomicsは別課題として残る。stdlib/helper化するか、Go compositionとextern recipeの併用で十分かを決める。
