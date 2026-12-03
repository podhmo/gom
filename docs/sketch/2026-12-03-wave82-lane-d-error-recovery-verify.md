# wave82 lane D: resolve/type error後の回復幅

- 日付: 2026-12-03
- lane: wave82 D
- decision: [error-recovery-phase-boundary](../decisions/2026-12-03-error-recovery-phase-boundary.md)

## 現行挙動fixture

1つの `main.gom` に次を置いた。

- `fn bad_type () -> Int = "x"`
- `fn bad_resolve () -> Int = missing_name`
- `None` armがない `match x`（`x: Option Int`）

結果:

| fixture | 報告 |
| --- | --- |
| 3種類を同時に含む | `E0201 undefined name missing_name` のみ |
| resolve errorを除く | `E0401 type mismatch` のみ |
| type errorも除く | `E0301 non-exhaustive match` |
| 独立したtype errorを2件置く | 両方の `E0401` |
| 独立したresolve errorを2件置く | 両方の `E0201` |

つまりphase内では複数診断が集まるが、phase境界では前のerrorが後続phaseの診断を隠す。

## prototype観測

driverのresolve/check error gateだけを外し、typed ASTを後続へ通す最小prototypeを試した。3種類fixtureでは出力は従来どおりresolve errorだけで、独立したtype errorやpattern errorは増えなかった。これはcheckerのquiet recoveryが unresolved symbolを局所的に吸収するためで、driverを緩めるだけではcross-phase回復にならない。

正式に広げるには、少なくとも次が要る。

- unresolved value/type/constructor/fieldをkind別に表すerror typeまたはhole contract
- shared package scopeで宣言登録に失敗したときの依存宣言の切り分け
- usefulnessに必要なowner/scrutinee typeが欠けたときの宣言単位skip規則
- 一次error由来のquiet metaが二度報告されないことのsuppression matrix
- 上記をphase別に固定するspec fixture / meta-test分類

## 評価

利用者が1回のcheckで得られる情報は増える可能性があるが、現行でもphase内の独立errorは列挙される。一方、cross-phase回復はcompiler内部の中間表現contractを変える大きさがあり、noise抑止のfixture設計が先決となる。driverだけの小さい実装では効果がないことが確認できたため、このlaneでは実装しない。

## 結論

cross-phase recoveryは広げず、phase-local recoveryを維持する。将来再評価する場合はdiagnostic suppression matrixとfixture規約を先に決める。詳細は [decision](../decisions/2026-12-03-error-recovery-phase-boundary.md)。
