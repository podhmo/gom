# required labeled argumentsの言語価値はdocs/why.mdへ書く

- 状態: 採用（doc反映済み、検証: [sketch](../sketch/2026-12-04-wave85-lane-e-required-labeled-args-docs.md)）
- 日付: 2026-12-04

## Problem

Gomのrequired labeled arguments（`~name`）は、Goのpositional引数や省略可能なstruct fieldと比較したときの言語価値がある。しかしspec 2章は構文と型規則の説明であり、guideも「どう書くか」の説明が中心で、「なぜGomを選ぶか」の文脈には明示されていなかった。

## Decision

この価値は `docs/why.md` に書く。`skills/gom-agent-guide` / `skills/idiomatic-gom` へは移さない。

理由:

- `docs/why.md` はGoとの比較で採用価値を説明する場所で、positional引数・struct field省略との対比がそのまま置ける
- spec 2章は normative な構文・型規則を持つ場所であり、動機付けの重複を置く必要はない
- guideは書き方と落とし穴の参照であり、採用判断の説明を増やすと責務が混ざる

記述は構文規則を新たに変えるものではなく、Goではpositional引数の意味がcall siteに現れず、struct literalがrequired相当のfieldを省略できてしまう一方、Gomでは `~name` とtotal record constructionがchecked interface factsになることを説明する。

## 採らなかった案

### guideへ書く

不採用。guideは利用中の構文参照で、読者は既にGomを使っている。採用前またはboundary設計を考える読者への説明としては `docs/why.md` のほうが自然である。

### specへ書く

不採用。specは規則の正であり、比較上の動機を置く場所ではない。

## 影響

`docs/why.md` がrequired labeled argumentsとtotal record constructionを採用価値として説明する。言語仕様・構文・診断は変わらない。

## Verification

wave85 lane Eとして、`docs/why.md` の比較表と補足文に反映した。詳細は [検証レポート](../sketch/2026-12-04-wave85-lane-e-required-labeled-args-docs.md)。
