# wave91 lane D: concept catalog coverage 検証

## Correction（wave92 closeout二次 pass）

当初「20件」と記録したのは誤りで、実際の`conceptTable`と`gom explain --concepts -format text`は19件だった。上限20は変わらないが、wave91 lane D時点では1件余裕が残っていた。

## dogfood観察

`gom explain --concepts` の seed catalog は syntax/type/Go interop/package/tooling の入口を持つ一方、利用者が guide や error code から辿りたい次の頻出領域が欠けていた:

- labeled call の record spread（E0418）
- structural equality と explicit comparator（E0409）
- copied `List` / shared `Go.Slice` ownership（W0501）
- concurrency guide章の入口（E0701/E0703-E0705/W0701/W0702）
- test/assertionの入口（E0801-E0803/E9005）

## 追加

5件を追加し、catalog sizeを上限20のちょうど20へした。各entryは short summary と pointer中心で、guide/specの長文は複製していない。

- `record-spread-arguments`
- `structural-equality`
- `go-slice-ownership`
- `concurrency-primitives`
- `tests-and-assertions`

concurrency は既存 guide章が独立しているため controlled categoryへ1件だけ追加した。

## 過剰拡張しない基準

- catalogは20件を上限とする現行testを維持する。新規追加は「利用者がerror codeまたはguide章から名前を思い出せないconcept」に限る
- 1error codeの細かい手直しごとにconceptを作らない。broad diagnosticの直接修正は error explanation が持つ
- concept cardには1-2文のsummaryとcanonical docs/error code/exampleへのpointerだけを置き、guide本文や長いrecipeを複製しない
- categoryはguideの大きな章に対応する場合だけ増やす。今回は concurrency のみ追加し、test/assertionは既存 tooling に留めた
- 自動提示（lane Cで不採用）を前提にcoverageを増やさない。明示的な `--concept` / `--search` / `--concepts` で見つかることを基準にする

## 結果

- `go test ./internal/diag ./cmd/gom -run 'TestConcept|TestExplainConcept' -count=1`: pass
- spec §12 の concept category controlled vocabulary に `concurrency` を同期
- `gom explain --concepts -format text` で20件がstable orderで一覧されることを確認

## 残件

利用頻度の実データがないため、catalog entryの入替基準は今後のdogfoodで再評価する。
