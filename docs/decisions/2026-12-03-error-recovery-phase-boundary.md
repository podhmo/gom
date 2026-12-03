# resolve/type error後のcross-phase recoveryは広げずphase-local recoveryを維持する

- 状態: 採用（調査済み、検証: [sketch](../sketch/2026-12-03-wave82-lane-d-error-recovery-verify.md)）
- 日付: 2026-12-03

## Problem

未定義名をerror typeとしてcheckへ通したり、type error後もpattern checkを宣言単位で走らせたりすると、1回の `gom check` で見える情報は増える。一方で、連鎖診断やrecovery noiseが増え、fixture設計と診断抑止の境界が未決だった。

## Decision

resolve errorからcheck/pattern、type errorからpatternというphase境界をまたぐ回復は現時点で広げない。現行どおり、phase内では複数診断を集めるが、errorのあるphaseの出力は後続phaseへ渡さない。

未定義名・parse hole・quiet recovery metaを扱うchecker内部の局所recoveryは残す。それは正しい入力の推論規則を変えず、すでに報告済みの失敗を二重報告しないための内部機構と位置づける。cross-phase recoveryを将来再評価する場合は、先にdiagnostic suppression matrixとfixture規約をdecision化する。

## 採らなかった案

### driverでerrorを無視して後続phaseへ進める

調査prototypeでは、resolve error後にdriverだけを通しても独立したtype errorやpattern errorは安定して出なかった。checkerはunresolved symbolを局所的に吸収するためのquiet recoveryを持つが、宣言登録・shared package scope・pattern usefulness入力が欠けたtyped ASTをそのまま後続phaseの正式入力にする設計ではない。driverを緩めるだけでは目的の情報が増えず、欠損依存のpanicや診断欠落を抱える。

### error typeを正式なtyped AST contractへ広げる

resolve errorをerror typeとしてcheckへ通すには、unresolved identのkind別扱い、cross-file共有scope、constructor/type/record field表、generalized let、import surfaceを欠損つきで表現する必要がある。type error後にpattern checkへ進める場合も、usefulnessが依存するconstructor owner/scrutinee typeの欠損を宣言単位で切り分ける必要がある。fixtureと抑止matrixなしに入れると、一次エラーより二次エラーの方が利用者に見える危険が高い。

## 影響

- resolve/type/patternの各phase内で複数診断を集める現行挙動は維持する
- resolve errorは後続のtype/pattern診断を隠し、type errorはpattern診断を隠す。これは仕様化された最終形ではなく、診断品質優先の保守的な境界とする
- 実装は行わない。error recoveryを広げる提案は、quiet meta、declaration dependency graph、diagnostic suppression matrixを含む別laneで再評価する

## Verification

同一fileにtype error・resolve error・non-exhaustive matchを置くと、現行driverはresolve errorだけを返す。resolve errorを除くとtype errorだけ、type errorも除くとpattern errorが返る。phase内の独立した2件のtype error、2件のresolve errorは両方報告される。driverだけを緩めるprototypeではcross-phase情報が増えなかった。詳細は [検証レポート](../sketch/2026-12-03-wave82-lane-d-error-recovery-verify.md)。
