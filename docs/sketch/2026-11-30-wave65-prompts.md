# wave65 prompts

状態: 採択済み（2026-11-30。wave64 closeout インタビューで lane A–F をすべて採用。採用順は推奨どおり A → B → C → D → E → F）

根拠: [wave64 round](2026-11-30-wave64-round.md)

推奨順: A → B → C → D → E → F

## lane A: GOMI-FMT-1 `gom info` / `gom fmt` serialization mismatch を直す

wave64 lane C で登録した implementation gap。`gom info` の生成する `.gomi` が `gom fmt --check` を通らず、`gom info` 再生成と手動 `gom fmt -w` の間で出力が往復する。canonical serialization の正を決め、private claim 間の空行・`let x : T` spacing を含む round-trip fixture で固定する。scope は formatting/serialization に限定し、visibility policy は変えない。

## lane B: MODLIB-1 module-layout example を実装する

wave64 lane F の調査採択候補。`examples/module-layout/`（仮称）に、publishable Gom library（`.gomi` + committed generated `.go`）、Gom consumer module、handwritten Go consumer module、最小 `@extern` shim を持つ project-template example を 1 つ追加する。third-party dependency と multi-package Gom application は入れない。nested module test harness と generated artifact freshness validation を先に決める。

## lane C: BENCH-3 direct/opaque inline boundary benchmark を記録する

wave64 lane C の次計測。`bench/` に deliberate direct/opaque pair を追加し、same function body で direct call・opaque call・handwritten direct inlining の差を分離する。CI 実行や閾値 failure は入れない。結果から次に見る codegen shape を 1 件選ぶだけにし、最適化実装は別 lane に分ける。

## lane D: TUTHTML-2 tutorial HTML の使用導線を整える

wave64 lane D follow-up。generator はできたが、利用者がいつ `scripts/tutorial-html.sh` を呼び、output をどう見るかは README/guide に未反映。generated HTML の実画面を desktop/mobile 幅で確認し、必要な CSS/accessibility 修正だけを行う。external hosting や permanent web dependency は入れない。生成 HTML は commit しない。

## lane E: case-based visibility open question を不採用 close する

wave64 lane E の調査結果を採否確定する候補。推奨は不採用 close。採用する場合は、open questions を close し、`.gomi` が visibility list だけでなく transparent/abstract type・metadata・interface hash・conformance boundaryである説明を spec/guide に補強する。言語変更はしない。

## lane F: D-3/D-4 の分割境界を調査する（実装しない）

README 最終化と module 配置最終整理は long-standing TODO だが、MODLIB-1 の結果が出るまでは実装しない。module-layout example の有無を前提に、README/quick start/`gom init`/tutorial/examples/module publish のどこを D-3 に入れ、どこを D-4 に残すかだけを調査する。全面 rewrite はしない。

## 候補外

- case-based visibility の実装: lane E の不採用提案と矛盾
- third-party dependency example / multi-package Gom application template: MODLIB-1 の主題と混ぜない
- generated-code optimization: BENCH-3 の direct/opaque 分離結果が出るまで保留
- external hosting / static site dependency: tutorial HTML decision の範囲外
