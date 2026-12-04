# wave89 prompts

- 日付: 2026-12-04
- 状態: 採択済み（2026-12-05、podhmoインタビュー）
- 入力: [wave88 round](2026-12-04-wave88-round.md)、TODO、open-questions

実行順: A → B → C → D（podhmo確定）。wave88 closeoutが未mergeなら従来どおりchainする。

## lanes候補

- A. `gom explain` concept catalog/searchを実装する（中）: wave88 lane B decisionの`--concept`/`--search`/`--concepts`、kind `concept`、小さいseed catalogを実装する。guide長文の複製はせず、spec/guide/error codeへのpointer中心にする
- B. match narrowingへroot-level `as` aliasを載せる（小）: wave88 lane C decision。root-level `pat as name`と`x as y`だけを対象にし、or-pattern内部やpayload内binderは対象外。E0301 root columnのみ
- C. `FuzzCompilePackageContext`を追加する（中）: wave88 lane D decision。sibling/dependency/externのimmutable context modeを別fuzz targetとして追加する。sibling modeから分割してよい
- D. stdlib `str`操作面拡張の採否を調査する（中・調査）: wave88では不採用だった候補。中間Listを作らない走査/fold系とpanicしないslice/range操作の需要を調べ、採用なら最小関数一覧/signature/安全性境界を設計する。実装しない

## 明示的な見送り候補

- guard条件解析、literal/field path narrowing、複数partial payload合成、interprocedural narrowing（wave88 lane Cで不採用）
- compile error textからのconcept自動提示（concept catalog実装後に個別評価）
