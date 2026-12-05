# compile error textからconcept自動提示は行わず `gom explain` のcurated説明に留める

- 状態: 採用（wave91 lane C調査 — 実装なし、[検証](../sketch/2026-12-05-wave91-lane-c-concept-auto-guidance-verify.md)）
- 日付: 2026-12-05

## Context

`gom explain --concept/--search/--concepts` が concept catalog を返すようになった一方、compile error を受けた利用者が関連 concept へ辿る導線はない。text diagnostic は既に `gom explain CODE` への誘導を出し、error explanation には code ごとの curated な修正指針と `gom inspect` 案内が入っている。

## Investigation

seed catalog の `related_codes` を reverse lookup すれば機械的には concept を引ける。しかし coverage は catalog seed に依存して疎で、同じ error code でも concept が primary な原因とは限らない。例えば E0407 では type-prefixed record literal が直接の escape hatch だが、E0401 は pipe・Go boundary・通常の型不一致を跨ぐ汎用診断で、`pipe-operators` や `result-type` を自動提示すると誤誘導になりうる。E0407 explanation は既に direct escape hatch を本文で教え、E0401 explanation には inspect の curated 案内がある。

text diagnostic に別行を足すと、既存の `gom explain CODE` trailer に続く2行目の誘導になり、multiple diagnostics では同じ concept 行が繰り返される。JSON diagnostic に schema 拡張で載せても、machine consumer は error code から concept catalogを reverse lookupできるため新情報は少ない。

## Decision

compile error text・JSON diagnostic・`gom explain CODE` output へ concept を自動提示する仕組みは現時点では追加しない。concept への誘導は、error code explanation 内の curated な本文と、利用者が明示する `gom explain --search/--concept` に留める。

将来必要が具体化した場合の最小表示契約は次に限定する:

1. diagnostic stream には出さず、`gom explain CODE` にだけ出す
2. message text からの推測はせず、code ごとの curated な primary concept だけを使う
3. 1 code につき最大1件。`E0401` のような broad diagnostic には出さない
4. concept catalog側の `related_codes` 逆向き推測だけで表示しない
5. JSON schema を変える場合は additive な optional field に留める

## Alternatives

- **compiler diagnostic textへ1行足す**: 発見性は高いが noise と重複が大きい。error countが多いほど同じ行が増える。
- **diagnostic JSONへ related conceptsを入れる**: schema/fixture費が大きく、codeからreverse lookupできるconsumerには重複情報。
- **全codeへ一律表示する**: conceptが関係ないparse/package/runtime errorまで誤誘導する。
- **`gom explain CODE`へ即時に reverse linkを足す**: 実装は小さいが、catalog seedのcoverageが疎で、出る/出ないの差がentry品質ではなくcatalog登録漏れを意味してしまう。

## Consequences

- compiler diagnostic format、JSON schema、`gom explain CODE` outputは変わらない
- concept catalog拡充（wave91 lane D）は自動提示を前提にせず、明示search/lookupで見つかることを評価基準にする
- 自動提示の要否は、curated explanationでは不足する具体例が出てから再検討する
