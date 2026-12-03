# wave84 lane A: error recovery suppression matrix prototype検証

- 日付: 2026-12-04
- lane: wave84 A
- 設計材料: [wave83 lane D suppression matrix](2026-12-04-wave83-lane-d-suppression-matrix-design.md)
- decision: [error-recovery-suppression-matrix](../decisions/2026-12-04-error-recovery-suppression-matrix.md)

## 目的

wave83 lane Dのsuppression matrixから2〜3件をprototype fixtureで実装し、独立性原則が観測可能か確かめる。併せてDMG-D本体check、DMG-TV implicit typevar fallback、usefulness skip宣言のlower通過を観測する。

## prototype fixture

`testdata/spec/recovery_*.gom` として5件を追加した。いずれも fixture先行でredを確認してから実装した。

| fixture | 損傷 | 独立診断 | 観測 |
| --- | --- | --- | --- |
| `recovery_value_independent_match.gom` | DMG-V: 未定義value `missing_name` | 別fnのE0301 | E0201と独立E0301が両方出る |
| `recovery_ctor_unknown.gom` | DMG-C: 未定義constructor `Unknown` | 別fnのE0401 | E0201と独立E0401が両方出る。unknown arm由来のE0301/E0302やpayload binder経由の二次mismatchは出ない |
| `recovery_record_independent_match.gom` | DMG-R: record typeを引けないliteral | 別fnのE0301 | E0401と独立E0301が両方出る |
| `recovery_duplicate_independent_match.gom` | DMG-D: duplicate `let x` | 別fnのE0301 | E0202と独立E0301が両方出る |
| `recovery_typevar_independent_match.gom` | DMG-TV: type declaration内の未宣言type variable | 別fnのE0301 | E0201と独立E0301が両方出る。`{ value = 1 }` へimplicit typevar `a`のconstraint mismatchが連鎖しない |

実装前はいずれも最初のresolve/check errorだけで止まり、独立診断は出なかった。

## 実装した抑止

- build driverはresolve error後もcheckへ、check error後もpatternへ進める。parse errorは従来どおりgateし、lower/codegenはupstream error時にgateする
- `dedupDiagnostics` はresolve/checkが同じnamespace errorを報告したときの完全重複（code・severity・message・span）を除く。checker側の診断はhand-built入力用に残す
- 未解決module memberとnamespace operation table memberはquiet metaで回復する。qualified type member missもresolver所有としてchecker側の`unknown type`を抑える
- unknown constructor/record fieldのpayload binderは`Unit`ではなくquiet metaにする。`Unit` recoveryはarm bodyへ偽のmismatchを連鎖させた
- pattern側の`damagedPat`はunknown constructor、owner typeが合わないconstructor、shadowed `Unit`上のunit literalを損傷入力としてusefulness matrixから除外する。全armが損傷ならE0301を出さない（absence of judgment）
- type declarationのtype variable scopeをclosedにし、宣言されていない`a`をimplicit signature相当へfallbackしない。quiet metaへ落とす

## 既存fixtureへの影響

既存`testdata/spec`は全件passした。cross-phaseで新たに見えるようになった診断のうち、次は二次noiseとして抑止した。

- `Option.Som x`のbinder `x`が`Unit`になり、arm本体へE0401として連鎖する
- `Go.Map.bogus` / `Shape.Circl`の結果がE0407化する
- `fmt.Stringe`のようなqualified type missでE0401 `unknown type`とE0201 member missが二重になる
- tuple scrutineeへ`Some`/`None`を書った入力で、constructor mismatchに加えて偽のE0301 `(_, _) missing`が出る
- file-local `type Unit`があると、unit literal parameterのE0415に加えて偽のE0303が出る
- `Go.Any`/`Go.Slice`のtype-in-value-positionでresolve/checkが同一E0201を二重に出す
- typed artifactがbest-effortで残るようになったため、compile error済みpackageへmissing interfaceのE0601が二次診断として出る。interface gateはgroup errored時にはE0601/E0603を出さない

## DMG-D: duplicate宣言本体をcheckするか

probeで重複する2件目の本体へ独立したtype errorを入れるとE0401が観測できた。現行checkerは敗北側宣言本体もcheckする。この挙動を維持する。重複宣言の型が矛盾することで出るnoiseはfixtureでは増えず、独立errorを落とすほうが情報損失として大きいと判断した。

## DMG-TV: implicit typevar fallback

`type Bad = { value: a }`では、resolverは`a`をE0201とするが、checkerは従来のimplicit scope fallbackで刚性type variable `a`を作っていた。その結果`{ value = 1 }`に`expected a numeric type, got a`という二次mismatchが出た。type declarationのscopeをclosedへ分離し、未宣言変数はquiet metaへ落とすことで、この連鎖を抑えた。fn signature/top-level letのimplicit typevar規約は変更していない。

## lower通過の観測

upstream errorがあってもlower/codegenへ進める実験を行った。`recovery_ctor_unknown.gom`では独立E0401に加えて、errorを含むtyped ASTがCore IR残余型契約を満たさずE0901 `body type String differs from residual type Int`が出た。unknown ctorを含む宣言のtyped ASTはlowerの正式入力として成立していない。

宣言依存graphなしに独立宣言だけlowerする境界は今回作らず、lower/codegenは従来どおりerror時にgateする。usefulness skipはerrorではないが、一次errorを持つunitではlowerへ進まないため、現行採用範囲で「skip宣言をlowerへ通す」問題は発生しない。

## 採否

採用。独立性原則は5件のfixtureで観測可能になり、一次診断所有原則も既存spec suiteを壊さず実装できた。採用範囲はresolve/check→patternまでの診断回復に限定し、lower/codegenは対象外とする。詳細な決定と却下案はdecisionへ記録した。

## 検証コマンド

- `go test ./internal/build -run TestSpec -count=1`
- `go test ./internal/check ./internal/pattern ./internal/build -count=1`

全wave完了前の一式（gofmt/vet/test/sumtype/staticcheck）はlane PR作成前に再実行する。
