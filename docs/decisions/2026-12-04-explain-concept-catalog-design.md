# `gom explain` に小さい concept catalog/search を追加する

- 状態: 採用（調査済み。実装は次wave以降 — [検証](../sketch/2026-12-04-wave88-lane-b-explain-concept-search-investigation.md)）
- 日付: 2026-12-04

## Context

`gom explain`はerror code catalogだけを返し、構文conceptをidや関連error codeから引くmachine-readableな面はない。`gom guide`はinstalled binaryと同じ版の長文Markdownをofflineで返せるが、LLM/agentが不確かな用語からcanonical conceptへ跳ぶには構造化されたentryが不足している。wave69ではtype-prefixed record literalの発見をE0407のnoteで閉じたが、errorを踏む前にconceptを引く用途は残っていた。

## Decision

小さいconcept catalog/searchを`gom explain`へ additive に追加する方向を採用する。wave88では実装しない。実装時は次の最小設計に従う。

- positional引数は従来どおりerror codeだけにし、`gom explain foo`のmalformed code契約を変えない
- concept参照は明示flagに分ける: `--concept`（exact lookup）、`--search`（concept検索）、`--concepts`（index）
- JSONでは新しい`kind:"concept"` objectを返し、既存`kind:"explanation"`は変えない
- concept entryは長文docを複製しない。id/title/category/summaryと、spec/guide/related error code/exampleへのpointerを持つカードに限定する
- categoryはcontrolled vocabularyにし、初回は複数diagnosticやguideのmistake sectionから参照されるconceptだけを10件前後seedする
- compile error textや`gom inspect`からconceptを自動提示する仕組みは初回のscopeに入れない

## 理由

- LLM/agentはGomの事前知識を持たず、guideのlong-form Markdownだけでは、用語やerror codeからcanonical conceptへ跳ぶ構造化導線が弱い
- `gom explain`は既にofflineでversion一致のmachine-readable surfaceであり、error codeとは別kindを足せば既存利用者を壊さず拡張できる
- concept cardをpointer中心にすれば、spec/guideと二重管理になる主なcostを避けられる
- exact lookupとdeterministic substring searchだけならcompiler semanticsに触れず、実装面も小さい

## 採らなかった案

### `gom guide`だけを改善する

不採用。guideはcanonicalな長文sourceとして残すべきだが、concept id/alias/related codeからのlookup面ではない。

### positional引数をconceptにも広げる

不採用。非code文字列をmalformed errorにする現行contractを壊し、codeとconcept idの衝突・誤判定を持ち込む。

### error code explanationへconcept fieldを最初から追加する

不採用。schemaと全entryの維持費が大きい。初回はconcept側の`related_codes`だけを持ち、逆向き参照は必要になってから足す。

### spec/guide本文をconcept objectへ収録する

不採用。二重管理になりdriftする。cardはsummaryとpointerに留める。

## 影響

実装は次wave以降である。実装時には`docs/spec.md`の`gom explain`説明とmessage schema、`gom schema`、必要ならgenerated concept doc/indexを同期する。`gom guide`の責務は変えず、長文referenceを残す。`gom inspect`のexact-position inspectionとは独立に保つ。

## Verification

wave88 lane Bとして現行`gom explain`/`gom guide`/error code explanationの責務と、wave69のtype-prefixed literal導線を調査した。実装は行っていない。詳細は[調査レポート](../sketch/2026-12-04-wave88-lane-b-explain-concept-search-investigation.md)。
