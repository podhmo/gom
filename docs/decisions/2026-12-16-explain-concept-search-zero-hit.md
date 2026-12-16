# concept search zero-hitをsummary拡張とtext stderrで表す

- 状態: 採用（wave106 lane D実装、[検証](../sketch/2026-12-16-wave106-lane-d-concept-zero-hit-verify.md)）
- 日付: 2026-12-16

## 文脈

`gom explain --search QUERY`はconcept catalogを検索するsuccessful queryだが、0件のときJSON Linesではconcept objectがないままsummaryだけが返り、textではstdout/stderrとも無言で終了していた。利用者は未知語なのか検索語のミスなのかを区別できず、machine consumerもsummaryだけから0件だったことを読み取れなかった。

wave106 lane Dの選択肢はwarning diagnostic、summary拡張、text stderrだった。zero-hitは検索自体が成功した結果であって診断ではないため、diagnostic streamへwarningを増やすと`ok`やwarning countの意味を歪める。一方、JSONではconcept objectが0件であることを機械可読に残す必要がある。

## 決定

`gom explain --search`のJSON summaryへoptionalな`concept_search` objectを追加する。

```json
"concept_search": {"queries": ["QUERY"], "results": 0}
```

`queries`はcommand-line orderの`--search`文字列、`results`はdedupe後にemitされたconcept object数とする。`--concept`や`--concepts`では付けない。zero-hitでもexit codeは0のままとする。

`--format text`では、検索結果が0件のときだけstderrへ次を出す。

```text
gom explain: no matching concepts
```

stdoutにはconcept本文がないため何も出さない。text stderrは人間向けの状態表示であり、usage errorではないので終了コードは0のままである。

## 適用範囲

search algorithm、catalog本体、concept cardのmatching規則は変えない。複数`--search`ではdedupe後の合計件数を`results`に入れ、一部のqueryだけがhitしたかどうかは表さない。warning diagnosticは追加しない。

## 却下した形

- **warning diagnosticを出す**: zero-hitは失敗ではなく、warning countと`--strict`の意味を検索UXへ持ち込む。diagnostic codeの新規割り当ても必要になり、この小さいUX gapに対して重い。
- **text stderrだけにする**: 人間には見えるが、JSON consumerは0件とempty stream失敗を区別できない。
- **summaryを`ok:false`にする**: queryは成功しているため、message streamの成功/失敗意味を壊す。
