# dependency `.gomi` diagnostic path: module-relative 化は採用しない

- 状態: 採用（現行の host path を維持）
- 日付: 2026-11-28

## 決定

dependency `.gomi` の declaration span に出る `span.file` は、compiler が実際に読んだ host path のままにする。module-relative な正規化は internal span・JSON・text のいずれにも入れない。fixture portability は wave57 lane D2 の harness 側修正（`-update` が absolute foreign span file を書き戻さない）で扱う問題であり、diagnostic path の意味を変える理由にはしない。

## 理由

`span.file` は表示文字列である前に、diagnostic resolver が source snippet を読み、`gom fix`・`gom test`・将来の editor integration が位置を辿るための identity である。dependency `.gomi` を module-relative にすると、どの module を基準にした相対パスかを別途伝えなければ解決できない。main module 内なら `<modroot>/lib/lib.gomi` → `lib/lib.gomi` と読めるが、外部 module では `lib/lib.gomi` だけでは owning module path/version/replace/workspace 解決が失われる。module path や version を含む portable URI を新設すると、wire format の互換性と resolver の責務が大きく変わる。

diagnostic output は通常、compile を実行した machine / working tree で即時に consumer が使う。editor や script が必要とするのは portable な論理名よりも、その環境で開ける実 path である。checkout 移動後に古い diagnostic JSON を再解釈する用途は、positions 自体も stale になるため path だけ portable にしても成立しない。

## text/JSON の責任分界

text renderer と JSON で `span.file` の path 解釈を分けない。`span.file` を JSON では実 path、text では module-relative に読み替える split は入れない。text 側だけ cwd-relative 表示にするような presentation 改善は将来独立に検討できるが、dependency module の owner を失わない範囲に限り、semantic な path 正規化とは別問題とする。

## 対象外

- fixture `-update` の portability harness。wave57 lane D2 で解決済み
- LSP 固有の URI 表現。LSP 実装時に LSP protocol の責務として設計する
- module identity を含む portable diagnostic artifact format。cross-machine artifact exchange が必要になったときに別途設計する

検証記録: [sketch/2026-11-28-wave58-lane-c-gomi-diagnostic-path-verify](../sketch/2026-11-28-wave58-lane-c-gomi-diagnostic-path-verify.md)。
