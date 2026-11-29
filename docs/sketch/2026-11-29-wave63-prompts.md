# wave63 prompts

状態: 採択済み（2026-11-29。wave62 closeout インタビューで lane A–F をすべて採用。採用順は草案どおり A → B → C → D → E → F）

根拠: [wave62 round](2026-11-29-wave62-round.md)、TODO/open-questions/implementation-gaps

採用順: A → B → C → D → E → F

## lane A: examples の `read_all` を stdlib traversal へ寄せる

wave62 lane F の follow-up TODO。`examples/gist-cli/files.gom` と `examples/linkcheck/files.gom` の手書き recursion を、意味を変えず `List.traverse_result` へ寄せる。入力順、first error、Task panic propagation を既存 integration test で固定する。全面改修や concurrency pattern の書き換えは入れない。

## lane B: generated `.go` placement / ephemeral build 境界を調査する

open question。same-module dependency emit が source tree に `.go` を置く現行形、tutorial generated output ignore、clean checkout で handwritten shim だけが見える lint 問題、`gom run` / CI / cache で out-of-tree overlay が要るかを整理する。実装はせず、D-4 module 配置整理の前提 decision にする。

## lane C: `gom info` の新規 helper public default を決める

open question。wave61 lane E で新規 lowercase helper が `.gomi` へ公開 surface として出た。新規 lowercase member を private 寄りに draft する、公開追加 warning、宣言側 annotation、現行 explicit `.gomi` 所有モデル維持のどれにするか調査・決定する。採用時の実装は小さい範囲に限定する。

## lane D: `@extern` backing validation の境界を調査する

open question。`gom check` / `gom build` が signature-only declaration を受け入れ、handwritten Go backing の emitted name / signature drift が `go build` まで遅延する現状を変えるか調査する。existence-only warning、隣接 `.go` の `go/types` optional check、generated caller stub、現行 Go compiler boundary 維持を比較する。実装はしない。

## lane E: generated-code benchmark baseline を記録し、次の workload を決める

wave62 lane E の pair benchmark 基盤を最初に使う lane。同一マシンで baseline ratio を記録し、dispatch/match/allocation の結果から次に測るべき generated shape を 1 つに絞る。CI 実行や閾値 failure は入れない。大規模 performance suite を恒久化するかは open question への入力にする。

## lane F: tutorial HTML 化の方式を調査する

wave62 で見送った候補。実装はしない。依存 footprint、prev/next navigation、theme 候補、peitho / mdBook / small Go generator / Hugo/Zola / VitePress 比較は [wave62 prompts](2026-11-29-wave62-prompts.md) の見送り候補セクションを正本にする。

## 候補外

- D-3 README / D-4 module 配置: lane B の generated output placement decision がない間は着手しない。D-3 と同程度の後の作業という既存方針を維持
- UTF-16 helper の存否: lane C の後で需要がない限り優先しない
- structured package-context fuzz: wave62 lane B で現行 single-file oracle 維持。需要が具体化するまで候補外
- panic capture boundary adapter: observer-only policy と別物。外部 service boundary の需要が具体化するまで戻さない
- match narrowing の残精度化: 大きい仕様変更なので今回の小さい lane 群とは分ける
- examples 全面改修: lane A は localized modernization に限定し、全面改修はしない
