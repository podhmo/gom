# generic record field の E0401 provenance

- 状態: 不採用（現時点。複合 provenance は将来の条件付き方向）
- 日付: 2026-11-29

## 決定

type parameter を含む record field には、現行の単一 `expected type declared here` label を付けない。provenance を将来追加するなら、次の 2 か所を併記する複合 provenance に限定する。

1. field declaration（例: `vs: List a`）— expected type の形と type parameter の使われ方を宣言している
2. type argument の出現位置（例: `ListBox Int` の `Int`、alias 宣言内の `Box Int`、callee parameter annotation 内の `Box Int`）— type parameter を concrete type へ instantiate している

record literal の field use site（`{ vs = "bad" }`）は mismatch の主 span であり、provenance としては付けない。field declaration だけ、type argument だけ、use site だけの単一 label はいずれも採用しない。

現時点では実装も採用しない。`types.Type` は type argument の出現 span を保持せず、alias expansion・type-prefixed record literal・call boundary をまたぐ substitution provenance を表す層がないため、direct annotation だけに絞った partial implementation は同じ意味の mismatch で label の有無が揺れる。複合 provenance を正しく表す型注釈 provenance model を先に設計する。

## fixture からの判断

| fixture 形 | mismatch | 単一 label の評価 |
| --- | --- | --- |
| `type Box a = { v: a }` / `let x : Box Int = { v = "bad" }` | `expected Int, got String` | type argument `Int` は concrete type を示すが、なぜ field `v` に効くかは示せない。field declaration `v: a` は `Int` を宣言していない |
| `fn prefixed () -> Box Int = Box { v = "bad" }` | 同上 | type-prefixed literal `Box { ... }` は type argument を書かず、concrete type は return annotation にある。use site に provenance はない |
| `type ListBox a = { vs: List a }` / `ListBox Int` | `expected List Int, got String` | field declaration は `List` の形、type argument は `Int` を分担する。どちらか一方では `List Int` の provenance として不完全 |
| `type alias IntBox = Box Int` / `IntBox { v = "bad" }` | `expected Int, got String` | concrete type argument は use site ではなく alias declaration にある |
| `fn takes_box (x: Box Int)` / `takes_box (Box { v = "bad" })` | `expected Int, got String` | concrete type argument は call site ではなく callee parameter annotation にある |

## 非目標

- 現行の monomorphic record field provenance の変更
- diagnostic label の複数対応そのものの新設（wire/renderer は既に複数 label を持てる）
- type argument や alias 展開の意味論変更
- use site への `expected type declared here` label

## 将来の実装条件

実装するなら、少なくとも次を満たす必要がある。

- type parameter の substitution ごとに、宣言側 parameter と concrete argument の出現 span を追跡できる
- alias expansion をまたいだ chain（例: `PairBox a = Box (a, a)`）を省略せず説明できるか、説明できない chain では label を付けないと判断できる
- type-prefixed record literal・call boundary・imported `.gomi` で同じ規則になる
- independent constraint mismatch へ伝播しない

調査記録: [sketch/2026-11-29-wave60-lane-c-generic-record-provenance-verify](../sketch/2026-11-29-wave60-lane-c-generic-record-provenance-verify.md)。
