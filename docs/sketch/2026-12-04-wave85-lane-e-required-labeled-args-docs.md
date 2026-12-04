# wave85 lane E: required labeled argumentsの言語価値の記載場所

- 日付: 2026-12-04
- 対象: wave85 lane E
- 結論: `docs/why.md` に書く

## 配置の判断

対象は「なぜGomにこの機能があると価値があるか」であって、構文規則の追加ではない。

- `docs/spec.md` 2章はrequired labeled argumentsのnormativeな規則を既に持つ
- `skills/gom-agent-guide` / `skills/idiomatic-gom` は使い方・設計の参照であり、採用前のGo比較を置く中心ではない
- `docs/why.md` はGoとの比較でGomの採用価値を説明する文書であり、positional引数・struct field省略との対比が自然に置ける

したがって `docs/why.md` に反映した。

## 反映内容

比較表に、positional argumentsやomitted struct fieldsがconvention依存なのに対し、required labeled argumentsとtotal record constructionがchecked interface factsになることを追加した。あわせて、Goのpositional parameterはcall siteで役割を説明できず、struct literalは設計上requiredなfieldを省略できる一方、Gomでは `~name` とrecordのtotal constructionがAPI変更時の検査点になることを補足した。

## 非目標の確認

specの構文・型規則、guideの書き方説明、診断文言は変更していない。
