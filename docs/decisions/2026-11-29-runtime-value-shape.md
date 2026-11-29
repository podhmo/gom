# 値表示・幅丸め・structural equality を rt.Shape へ集約する

- 状態: 採用
- 日付: 2026-11-29

## 文脈

wave47 lane A は type-erased composite の compiled 側表示を `rt.ShowRuntime` へ寄せた。ただし renderer 本体は reflection 専用で、evaluator oracle は `internal/eval.Value.String`、operand 括弧、整数の width/signedness、float32 丸め、structural equality を別実装で持っていた。static type を使う typed display も区切り文字と括弧書きを eval 側で組み立てていたため、compiled fallback と oracle が同じ canonical を二度実装していた（wave62 lane D）。

## 決定

representation-independent な `rt.Shape` を公開し、値の表示・operand 括弧のレイアウト・structural equality は rt 側の単一実装にする。

- `rt.Shape` は unit/bool/int/float/char/string/tuple/list/record/variant/error/opaque/function の structural view を持つ。record field、variant constructor identity、float width、unsigned interpretation、opaque host object、function identityだけを保持し、評価環境や pattern 情報は持たない
- `rt.ShowShape` / `rt.DisplayShape` / `rt.WriteShapeOperand` が comparison display、root splice の裸 scalar 表示、operand 括弧を出す。renderer は 1 つの `strings.Builder` へ直接書き、区切りと括弧だけを共通実装が担う。`Shape.OperandParen` は typed display の静的型駆動な括弧決定だけを運ぶ override で、区切り文字自体は rt が書く
- `rt.EqualShape` が structural equality を実装する。float width と unsigned bit interpretationは display/canonicalization metadata であり、直接の数値 equality の型 identity にはしない。type-erased opaque box の nominal type 区別は `OpaqueTypeKey` が保持する
- integer width narrowing は `rt.WrapInt`、float32 canonical image は `rt.RoundFloat32` / `rt.RoundFloat`、scalar formattingは `rt.FormatBool` / `rt.FormatInt` / `rt.FormatFloat` に置く
- compiled runtime rendererは reflection で representation shape だけを `rt.Shape` へ変換し、rendering rules を持たない。list/array は lazy sequence view とし、renderer が要素を順に要求したときだけ子を変換する。scalar element は parent sequence の borrowed scratch slot を使い、全要素分の `Shape` tree を materialize しない。evaluatorは eval.Value を `rt.Shape` へ変換し、comparison display と structural equality を同じ実装へ委譲する
- evaluator が残すのは evaluation order、pattern dispatch、partial application、static type の instantiation/substitution、host value の boxingなど semantics oracle 側の判断である。typed display が record/constructor field type を instantiateする責務は残るが、delimiter/operand rendering は rt に委譲する

ユーザーから見える表示・equality の意味は変えない。`rt.Equal` の generated-code fallback recipe と per-type generated comparators の境界も変えない。

## 却下した案

- `internal/eval.Value` を rt へ移す → evaluator の環境・constructor symbol・host boxing まで runtime public API へ漏れる。shape だけを共有する方が境界が小さい
- reflection renderer を eval.Value へ変換する → rt が internal compiler package へ依存し、generated code の runtime leaf 境界を壊す
- typed display まで全て型なし `ShowShape` に寄せる → static type の substitution と defined record の復元は evaluator/type oracle の情報で、rt の runtime representation だけでは再現できない。型駆動判断は operand override として渡す

## 検証

prototype 記録: [wave62 lane D runtime value shape verify](../sketch/2026-11-29-wave62-lane-d-runtime-value-shape-verify.md)。
