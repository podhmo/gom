# wave64 prompts（草案）

状態: 草案（未採択。wave63 closeout で作成）

根拠: [wave63 round](2026-11-29-wave63-round.md)

候補順:

1. **lane A: EXTERN-1 `@extern` backing type witness を実装する** — non-embed extern ごとに generated witness を emit し、unused backing の missing/signature drift を Go compile で検出する。generic/Unit/collision suffix/embed 除外/golden を固定
2. **lane B: compile fuzz の mutation-time `@extern` input を skip する** — wave62 lane B review で確認された false positive。小さい bug fix
3. **lane C: BENCH-2 match constructor matrix benchmark を追加する** — constructor 数・payload 数・nested match を測り、match overhead の分離材料を作る。CI/threshold は入れない
4. **lane D: D-5 tutorial static HTML generator を実装する** — comment extraction 規則と navigation acceptance test を先に決め、index/prev/next/mobile/keyboard を満たす
5. **lane E: Go 式 case-based visibility を調査する** — `.gomi` 所有モデルとの関係、既存 lowercase public API、移行規則、`gom fmt/fix` 支援を調査。実装しない
6. **lane F: library/module boundary example を調査する** — lane B placement decision を前提に、external module から使う library example を examples/tutorial/testdata のどこへ置くか調査。実装しない

候補外:

- D-3 README / D-4 module 配置最終整理: D-5 と module boundary example の後
- 大規模 generated-code performance suite: BENCH-2 結果が出るまで保留
- case-based visibility 実装: lane E の調査採択なしには入れない
