# wave90 prompts

- 日付: 2026-12-05
- 状態: 草案（採否インタビュー未実施）
- 入力: [wave89 round](2026-12-05-wave89-round.md)、TODO、open-questions

## lanes候補

- A. compile error textからconcept自動提示を行うか調査する（小・調査）: wave89で`gom explain --concept/--search/--concepts`が入った。compiler diagnostic textや`gom explain CODE`出力からrelated conceptへ自動誘導する価値・noise・表示位置を調べる。採用なら最小表示契約だけ設計し、実装は次laneへ分けてよい
- B. concept catalogのcoverageをdogfoodして拡張する（中）: 現行14件のseed catalogを`gom explain`利用者視点で点検し、頻出error code/既存guide chapterから不足conceptを追加する。guide長文の複製はせず、spec/guide/error codeへのpointer中心を維持する
- C. OptionをResultへ畳むtraverse系helperの採否を閉じる（小・調査）: open-questionsに残る唯一の言語機能項目。`List.traverse_result`導入後の実利用と命名需要を再調査し、採用なら最小signatureと配置、不採用なら再検討条件をdecisionへ書く
- D. `gom install`の設計調査を行う（中・調査）: future workのpodhmo要望。module-local dependency emitは解消済みなので、外部module/install先/cache/Go module version解決の境界を調べ、v1に入れるかどうかの判断材料を作る。実装しない

## 明示的な見送り候補

- stdlib `str`の走査/fold系・panicしないslice/range操作（wave89 lane Dで現時点不採用）
- Unicode一般処理（string byte surface decisionで対象外のまま）
- `gom inspect` reference index/rename/workspace fuzzy search（wave82で現行forward navigation scope維持）
- `FuzzCompilePackageContext`の長時間soak基盤変更（findingが出たら通常のfuzz finding triageとして扱う）
