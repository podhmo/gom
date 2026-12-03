# error recovery suppression matrixを採用しresolve/checkからpatternまで回復する

- 状態: 採用（prototype検証済み、検証: [sketch](../sketch/2026-12-04-wave84-lane-a-error-recovery-verify.md)）
- 日付: 2026-12-04
- Supersedes: [error-recovery-phase-boundary](2026-12-03-error-recovery-phase-boundary.md) のうち cross-phase recovery を行わない部分

## Problem

wave82まではresolve errorでcheck/pattern、check errorでpatternを止めていたため、1回の `gom check` で見える独立した診断が欠けていた。一方、driver gateを緩めるだけでは、未解決member・constructorのquiet recovery不足、usefulness入力の欠損、二重診断によって二次noiseが出ることが分かっていた。wave83 lane Dは損傷分類とsuppression matrixを設計したが、独立性原則が実装可能かは未検証だった。

## 調査結果

matrixの代表5件をspec fixture化したprototypeでは、次を両立できた。

- 損傷の一次診断（E0201/E0202/E0401）を残す
- 構造的に独立した別宣言のtype/pattern診断（E0401/E0301）を同じcompileで残す
- 未解決constructor・record field・type variableに起因する二次mismatch/E0407/usefulness noiseを出さない

lower/codegenへそのまま進める実験では、errorを含むtyped ASTがCore IRの残余型契約を満たさずE0901を出した。宣言単位の依存解析なしに「独立宣言だけlowerする」境界は作れず、lower通過は今回の採用範囲に入らない。

## Decision

suppression matrixの一次診断所有原則と独立性原則を採用し、phase境界を次の形へ変更する。

1. parse errorは従来どおり後続phaseへ進めない
2. resolve errorがあってもbest-effort resolved ASTをcheckへ渡し、check errorがあってもbest-effort typed ASTをpatternへ渡す
3. resolve/check/patternのいずれかにerrorがある限りlower/codegenへ進めず、生成outputは出さない
4. 損傷に依存する診断は一次診断が所有する。未解決member/constructor/field/type variableはquiet recovery typeにし、unknown constructor armはcoverage matrixへ入れない。constructor ownerがscrutinee typeと合わないarm、shadowed `Unit`上のunit literal patternもusefulness判定をskipする
5. 損傷に依存しない宣言の診断は落とさない
6. resolve/checkの両方が同じnamespace errorを報告しうる経路では、code・severity・message・spanが同一の重複診断をdriverで1件にする
7. type declarationの型パラメータscopeはclosedとする。宣言されていない型変数をimplicit signatureの規約で勝手に量化せず、resolverのE0201を一次診断としてquiet recoveryへ落とす

duplicate definition（DMG-D）では、重複した宣言本体もcheckする現行挙動を維持する。prototypeでは重複本体の独立したtype errorが観測でき、スキップによる情報損失より二重報告抑制のほうが小さく済んだ。

## 採らなかった案

### driver gateだけを緩める

wave82の結論どおり不採用。未解決namespace memberのE0407、unknown ctor payload binder経由のE0401、subject mismatch後のE0301、qualified type missの二重診断が出た。suppression側の入力contractなしには採用できない。

### lower/codegenまで常に通す

不採用。errorを含むtyped ASTはCore IRの型契約を満たさず、lower invariant（E0901）が利用者向けnoiseになる。宣言依存graphで損傷宣言だけ除外する設計は今回のprototype範囲を超える。error時に生成outputは不要なので、まず診断回復に限定する。

### unknown constructor armをwildcard相当にする

不採用。未知のconstructorを網羅済みとみなすと真のmissing patternを隠す。coverage matrixから除外し、判断できないときはabsence of judgmentとする。

## 影響

- 未定義名・未定義constructor・record解決失敗・duplicate definition・type declaration内の未定義type variableがあっても、独立したtype/pattern診断が同じcompileで見える
- `gom check` / `gom build` / `gom test` の診断件数は増えることがあるが、一次エラーに依存する二次診断は増やさない
- 正しい入力の型推論・生成コード・output gateは変わらない

## Verification

wave84 lane Aとして実装し、5件のrecovery spec fixtureと既存spec suiteで確認した。lower/codegenへ進める反証実験、DMG-D duplicate本体checkの観測、DMG-TVのimplicit typevar fallback分離を含めて [検証レポート](../sketch/2026-12-04-wave84-lane-a-error-recovery-verify.md) に記録した。
