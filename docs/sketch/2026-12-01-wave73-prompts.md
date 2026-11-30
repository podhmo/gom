# wave73 prompts

- 日付: 2026-12-01
- 状態: lane R/A/B/E 採択済み（2026-12-01、実行順 R → A → B → E）。lane C/D は v0.1.0 readiness優先のため今回見送り
- 入力: [wave72 round](2026-12-01-wave72-round.md)

## R. v0.1.0 release readiness sweepを行う（中）

初回release前に、新機能拡張ではなく壊れているもの・連携していないものを潰す。[release runbook](../ja/release-runbook.md)の pre-release 観点を使い、clean/consumer導線、artifact freshness、CLI help/discovery、既知bug/gapを release blocker / non-blocker に分ける。明らかな brokenness や docs/artifact不整合は lane内で小さく直す。D-3 `README.md` は v0.1.0向け最小版の仮置き、D-4 module配置は最終整理ではなく tutorial/examples/module配置の仮置き判断と blocker抽出までを lane内に含める。大きな設計変更・拡張機能・tag/publishは入れない。

## A. post-instantiation nilable payload validationを実装する（中）

TODO W72-A。wave72 lane Aで採用した provenance-based validationを `checkGoFuncCall` へ実装する。`Option` payload位置の記録、generic Go callee type argumentの結果露出判定、intentional bare payload / concrete conversion / consume-only type parameterの positive fixtureを含める。direct `T` / trailing-error `Result` payloadをまず対象にし、nested shapeは実装中の観測を残す。

## B. docs-only変更のCIを軽量化するか決める（小）

現行CIには path filterがなく、docs-only PRでも `check` / `fuzz` が走る。一方 `docs/error-codes.md` と `docs/decisions/README.md` には生成sync testがある。full test省略、docs-syncだけの軽量job、現状維持のどれにするかを決める。

## C. `gom ide` の次の拡張境界を決める（小〜中）

wave73では見送り。wave72 lane Bは single-unit exact-position inspectionに限定した。unit外 definition、cross-package jump、references、rename、workspace fuzzy search、registry doc searchのどれを需要ベースで進めるか、あるいは dogfoodで不足を集める段階かを決める。

## D. match constructor matrix benchmarkを実測する（小〜中）

wave72/73では見送り。generated matchの constructor数・payload数・nested match有無で generated/handwritten ratioを測り、payload extraction loweringを最適化するか、performance suite拡張を保留するかを分ける。

## E. goimport cold export-data costの扱いを決める（中）

wave72では見送り。`go list -export` は cold build cache時に依存 package compileを伴う。Go build cache前提で許容するか、prefetch/並列化/利用範囲縮小/別 loading 経路を設計するかを調べる。subprocess batching、file cache、decoded type共有との境界を分ける。
