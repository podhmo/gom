# wave59 lane E: constructor shadowing metadata 調査

## fixture 例での比較

| 例 | 現在の候補収集 | owner filter の結果 |
| --- | --- | --- |
| shadowing なしで `Som` | builtin `Some` が距離 1 | visible owner なので `Some` を残す |
| local `type Option` が builtin を隠し `Som` | builtin `Some` が残りうる | visible type `Option` は local type、builtin owner と不一致なので隠す |
| local `type Shape = \| Circle` で `Circl` | local `Circle` が距離 1 | owner `Shape` は visible なので残す |
| `Option.Som` / `Shape.Circl` | wave59 lane B が owner constructor table から候補を取る | 追加 filter 不要。bare filter と責任を分ける |
| module member `Option.som` 相当 | module member table が主で constructor fallback は lane B の merge 規則 | bare owner metadata は使わない |

## 共有可否

wave59 lane B の `memberTypoCandidatesForUseAll`、距離 1、sort、最大 3 件の規則は再利用できる。一方、bare candidate は lexical scope chain の dedup/shadowing を処理する `valueTypoCandidates` に owner visibility を足す形がよい。lane B の module/constructor table merge をそのまま使うと、bare constructor の owner shadowing を表現できず、責任分界も曖昧になる。

## 結論

constructor symbol への owner type symbol 参照を最小 metadata として採用する。実装は次の実装 lane で行う。詳細は [decision](../decisions/2026-11-28-bare-constructor-shadowing.md)。
