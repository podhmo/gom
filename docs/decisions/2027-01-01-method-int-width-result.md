# `@method` resultのmachine-width integer conversionを明示する

- 状態: 採用（wave117 lane B decision、[検証](../sketch/2027-01-01-wave117-lane-b-method-int-width-verify.md)）
- 日付: 2027-01-01

## Context

`@method` の interface 適合では、root positionの`Int` / `Uint`をraw Go `int` / `uint`、`Int64` / `Uint64`を`int64` / `uint64`として比較する。generated method wrapperはparameter側で`int64(x)` / `uint64(x)`へwidenし、result側で`int(v)` / `uint(v)`へconvertする。

specは幅厳密なsignature比較を書いていたが、result側conversionの値意味論を書いていなかった。32-bit targetでは`int` / `uint`が32-bitなので、64-bitの内部表現からのconversionはGo conversion規則により値を変えうる。

## Decision

現行の写像を維持し、result側conversionの意味を仕様化する。

- `@method` declarationでroot resultに`Int` / `Uint`を書いた場合、そのmethod boundaryの型はraw Go `int` / `uint`である
- wrapperはresultをGo conversion `int(v)` / `uint(v)`で返す。このconversionはGoの通常のinteger conversionであり、target widthに依存する。32-bit targetでは64-bit値がnarrowingされうる
- parameter側はraw machine widthから64-bit内部表現へのwideningなのでlosslessである
- fixed widthが必要なmethod signatureでは`Int64` / `Uint64`を書く。それらは`int64` / `uint64`のinterface signatureへ対応する
- `Int` / `Uint` resultをwarningや32-bit target rejectにしない。raw `int` / `uint`を要求するinterfaceへ適合するための意図したboundary conversionであり、正しいsignature実装へ常時warningを出すとnoiseになる
- `Go.Int`系へ全面移行しない。`Int`→`int` mappingをやめると既存のmethod interface実装を大きくbreakingし、`uint`側はpublicな`Go.Uint`がない。width exact decisionが退けた理由は変わらない

## 理由

`@method`のroot width写像はinterface signatureへ正確に適合するための表現選択であり、ordinary valueの既定表現を変えるものではない。`io.Seeker`の`Seek(int64, int)`のように、1つのinterface内に`int64`と`int`が混在するため、利用者は`Int64`と`Int`を書き分ける必要がある。result側も同じcontractの一部として読むべきで、implementation detailとして隠す必要はない。

一方で、machine-width integerの値意味論までGomの`Int`へ紛れ込ませると、integer literal推論や算術幅の前提が揺れる。boundary型としての`Int`だけにraw machine width conversionを閉じ込め、specへ明示するのが最小で一貫した線である。

## Consequences

- 32-bit targetでもgenerated method wrapperはcompileできるが、`Int` / `Uint` resultの値はGo conversionどおりnarrowingしうる
- 値域を落としたくないinterface設計では、Gom側だけでなくGo側interfaceも`int64` / `uint64`を使う必要がある
- compiler implementationは現行の`int(v)` / `uint(v)` emissionを正とする。golden fixtureがこの形を固定している
- このdecisionは`@method` resultだけに適用する。parameter側、general integer inference、`Go.Int` default化、`Go.Uint`公開には適用しない
