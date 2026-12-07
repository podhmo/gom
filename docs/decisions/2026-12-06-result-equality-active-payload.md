# Result equalityはtagとactive payloadだけで比較する

- 状態: 採用（wave99 lane E review修正）
- 日付: 2026-12-06
- Supersedes: [generated equality comparators](2026-11-05-generated-equality-comparators.md)の「all-nativeな`Result`は`EqNative`」部分

## Problem

`Result`のGo表現はflat structで、`Value`と`Error`の両方を保持する。inactive側のfieldは意味を持たないがexportedなので、Go callerは次のようにvalidな`Ok`を作ってinactive fieldだけを変えられる。

```go
x := result.Ok[time.Duration, string](1)
y := result.Ok[time.Duration, string](1)
x.Error = "noise"
```

`x`と`y`はGomの値として同じ`Ok 1`だが、struct-wideなGo native `==`はinactiveな`Error`まで比較してfalseになる。all-native payloadの`Result`を`EqNative`へ寄せる限り、この差が見える。

## Decision

builtin `Result`はpayloadが全てnativeでも`EqNative`へ寄せず、常にgenerated comparator（`EqResult`）で比較する。comparatorは`Tag()`が同じときだけ、Okなら`Value`、Errなら`Error`だけを比較する。`Option`と通常のsum typeはinactive payload fieldを持たないsealed interface表現なので、従来どおりall-nativeならnative `==`を使える。

## Consequences

- `Result Int String`のような従来caseでもinactive field差を無視する
- `Result time.Duration String`のようにwave99 lane Eでpayloadがnative化したtypeでも同じsemanticを保つ
- all-native `Result`はgenerated comparator callになり、struct-wide `==`より少し遅いがcorrectnessを優先する
