# wave91 prompts

- 日付: 2026-12-05
- 状態: 採択済み（2026-12-05、podhmoインタビュー）
- 入力: [wave90 round](2026-12-05-wave90-round.md)、TODO、open-questions、implementation-gaps、problems棚卸し、wave90で見送ったE/F/H、podhmoのdocument responsibility指摘

実行順: A → B → C → D（podhmo確定）。採用: A/B/C/D。見送り: E。

## lanes

### A. stdlib generated test artifact名を `__internal_test.go` 規約へ揃える（小）

wave80でcompiler-internal test halfは `<base>__internal_test.go` と決まったが、`internal/stdlib/fresh_test.go` は `<base>_test.go` を比較し、stdlibには旧名artifactが残る。wave90 lane Gでは `gom test stdlib/option` が新名を出力し、旧名と二重testになるのを手作業で避けた。TODO `STDLIB-TEST-ARTIFACT-1` として、freshness harnessとcommitted artifactを decision の正へ寄せる。生成物 migration は機械的に行い、テスト名衝突や stale artifact cleanup の回帰を確認する。

### B. spec / design / idiomatic-gom のdocument responsibilityを棚卸しする（中・docs）

podhmo指摘: spec.mdやdesign.mdには、規範やcompiler architectureではなくidiomatic-gomで足りる利用者向け記述が混ざっている可能性がある。wave90 closeoutではScope/`|?>`文言・DMMF boundary guideへの言及だけを最小移動した。wave91では3文書の責務を監査し、「意味規則はspec、compiler内部はdesign、書き方/設計判断はidiomatic-gom」の境界で残る違反を移す。移動は内容保全優先で、規範の意味変更はしない。idiomatic-gom内では広域設計（boundary/ownership/error flow）を先、局所パターンを後に並べる。

### C. compile error textからconcept自動提示を行うか調査する（小・調査）

wave90で見送ったE。`gom explain --concept/--search/--concepts`が入った現在、compiler diagnostic textや`gom explain CODE`出力からrelated conceptへ自動誘導する価値・noise・表示位置を調べる。採用なら最小表示契約だけ設計し、実装は次laneへ分けてよい。diagnostic schema拡張や全errorへの一律表示は対象外。

### D. concept catalogのcoverageをdogfoodして拡張する（中）

wave90で見送ったF。現行seed catalogを`gom explain`利用者視点で点検し、頻出error code/既存guide chapterから不足conceptを追加する。guide長文の複製はせず、spec/guide/error codeへのpointer中心を維持する。catalogの件数や分類を増やしすぎない判定基準も記録する。

### E. `gom install`の設計調査を行う（中・調査、見送り）

wave90で見送ったH。module-local dependency emitは解消済みなので、外部module/install先/cache/Go module version解決の境界を調べ、v1に入れるかどうかの判断材料を作る。実装しない。`go install`互換をどこまで目指すか、Gom package artifactとgenerated `.go`の扱い、stdlib/toolchain version一致性を論点に含める。

採否結果: A/B/C/Dを採用、Eは見送り。Aは既決仕様の修正、Bはpodhmo指摘の整理、C/Dは関連するconcept導線として扱う。

## 台帳同期メモ

- lane AはTODO `STDLIB-TEST-ARTIFACT-1` に対応する確定済み実作業。scopeは本ファイルのAどおり、freshness harnessとcommitted artifactを `<base>__internal_test.go` 規約へ揃えることに固定する
- lane B/C/Dは採否・配置の判断を含むため、採択時点では追加TODOなし。実作業が確定した時点で通常どおりTODOへ同期する
- lane Eは未採択。再検討するときはmodule/install/cache/version解決の境界から始める

## 明示的な見送り候補

- labeled runのreorder/E0401 wording — wave90 closeout棚卸しで現行spec/fixture済みと確認
- test performanceの継続プログラム — 単一laneではなく継続改善対象
- stdlib `str`の走査/fold系・panicしないslice/range操作 — wave89で現時点不採用
- Unicode一般処理 — string byte surface decisionで対象外のまま
- `gom inspect` reference index/rename/workspace fuzzy search — wave82で現行forward navigation scope維持
- `FuzzCompilePackageContext`長時間soak基盤変更 — findingが出たら通常のfuzz finding triage
