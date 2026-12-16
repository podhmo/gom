# newline-and-block-separationをrecord-spread-argumentsと入れ替えてconcept catalogへ入れる

- 状態: 採用（wave106 lane E実装、[検証](../sketch/2026-12-16-wave106-lane-e-newline-concept-verify.md)）
- 日付: 2026-12-16

## 文脈

concept catalogは`nil-and-empty-values`追加で上限20件に達した。既存の[concept discovery基準](2026-12-05-concept-discovery-evidence-criteria.md)は、次候補を`newline-and-block-separation`、上限超過時の最初の比較対象を`record-spread-arguments`と決めていた。

## 比較

frequency evidenceでは、wave92 lane Aのgo/ast rewrite系9 session集計でE0101が9 events / 21 occurrences観測され、代表messageは`expected a newline, ";" or "}" between match arms`と`between block items`だった。同じ集計でE0418 record spreadは0件だった。occurrenceは再compileの重複を含む下限集計だが、少なくともparser-heavy workloadではnewline/block区切りの需要が直接見える。

structural coverageでは、newline/block separationはspec 1.5のtoken-driven newline ruleであり、block、match arm、top-level declarationなど広い構文面に効く中核規則である。一方`record-spread-arguments`はspec 2のlabeled callのnarrow featureで、guideのmajor chapter入口ではない。wave105 lane Aではrecord spreadがdiagnostic hint implementationの境界条件として観測されたが、それはcompiler実装の複雑さのevidenceであり、利用者がconcept cardを引く頻度需要ではない。

## 決定

catalog上限20を維持し、`record-spread-arguments`を外して`newline-and-block-separation`を同じsyntax位置へ入れる。cardはE0101、spec 1.5、guideのnewline/block規則へpointerを持たせる。search algorithm変更やdiagnosticへのconcept自動提示は行わない。

`record-spread-arguments`のcard removalはfeature自体やguide/error explanationの removalではない。`~..record`の構文、E0418 explanation、language guideの記述は残る。

## 適用範囲

追加するcardの検索語は`newline`、`block item`、`match arm`、`newline between match arms`を含める。複数語queryのtoken化やranking変更は既存decisionどおり行わない。`match arm`では既存`match-patterns`もhitし、catalog順ではそちらが先に返り得るが、これはalgorithm変更で解決しない。

## 却下した形

- **上限を21件へ増やす**: 20件のcurated capはcatalogを短く保つ制約なので維持する。
- **`record-spread-arguments`を残して見送る**: frequency evidenceとstructural coverageの両方でnewline/block separationが上回る。
- **frequencyだけで他のentryも入れ替える**: sampleはgo/ast parser workloadに偏るため、`concurrency-primitives`のようなmajor guide章入口は落とさない。
