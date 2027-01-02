# impact mutation DSLはbaseline `.gomi`の最小byte rewriteとして実装する

- 状態: 採用（wave128 lane A prototype、[検証](../sketch/2027-01-02-wave128-lane-a-impact-mutation-verify.md)）
- 日付: 2027-01-02
- Supersedes: なし

## 文脈

wave125 lane Cの`impactaudit`はhand-edited hypothetical `.gomi`だけを入力に取る。wave127 lane Cのauditでは、非公開化・抽象化のsimulationを手で書くとboilerplateが大きい一方、自由なrewrite DSLやdependency closure連鎖はscopeを広げすぎると整理した。wave128 lane Aでは、baseline `.gomi`を正として`-hide` / `-abstract`からhypothetical bytesを生成する最小prototypeへ進める。入力modelは[impact scan root discovery](2027-01-02-impact-scan-root-discovery.md)を拡張する。

## 決定

`impactaudit`は次のmutation flagを持つ。

```text
-hide IMPORTPATH.MEMBER       （repeatable）
-abstract IMPORTPATH.TYPE     （repeatable）
```

同一runの複数mutationは1つのgenerated hypotheticalへ同時に適用する。`-hypothetical`との併用はerrorとし、hand-edited hypotheticalへの合成は入れない。generated hypotheticalは`<generated-mutation>.gomi`というpseudo pathでcompileされ、hand-edited入力と同じread-only overlay経路でconsumer compileへ使われる。

target prefixは`target + "."`の完全一致で検証する。最後のdotで分割しないため、`example.com/m/library.member`はtarget `example.com/m/lib`のmutationとして受理されず、`example.com/m.lib.member`はtarget `example.com/m.lib`へ対応する。

`hide`はpositive-only `.gomi`の独立declarationだけを対象にする。

- `fn` / 単一binding `let` / `type`: declaration全体を消す
- constructor / record field: 独立declarationではないのでerror
- multi-binding `let`内の1名前: 部分削除になるのでerror
- `@method` function: package-level visibilityとreceiver method contractを同時に消す。role-methodを残すoperationは別途必要であり、初版には入れない

byte rewriteではdeclaration spanだけでなく、直前へ接続したdoc comment、`//gom:` directive、`@method` attributeも一緒に消す。attached directiveが残るとgenerated `.gomi`だけが意味を失うため、free commentを消しすぎる危険よりもdangling directiveを優先して避ける。

`abstract`はtransparent sum / recordだけを対象にする。型名とtype parameter列は残し、`=`以降のrepresentationだけを消してabstract typeへする。signature上でその型を使うdeclaration自体はvalidなままである。transparent aliasのabstract化はnominal identityを変えるのでerrorとし、already abstract typeもerrorとする。

baseline `.gomi` AST上でtype / fn / letのdependency scanを行う。`hide type`後に残るpublic declarationがその型を参照する場合、reportのtop-level `interface_dependents`へ次の形で出す。

```json
"interface_dependents": {
  "Slug": ["make_slug", "slug_text"]
}
```

dependent declaration自身も同じrunでhideされた場合はinvalid interfaceの説明対象から外す。type自身へのrecursive参照も他declarationの説明には使わない。scan対象はunqualifiedでlocal type declarationへ対応する名前だけであり、type parameter、builtin type、qualified imported typeは数えない。

## 却下案

- **hand-edited hypotheticalへmutationを合成する**: baselineとの差分や二重適用の意味が曖昧になる。初版は`-hypothetical`と排他にする
- **constructor / record fieldの個別hide**: positive-only `.gomi`では独立declarationではなく、consumer-facing surfaceとしても型全体のrepresentation契約である
- **multi-binding `let`の部分削除**: `.gomi`ではconstant signatureは単一bindingが正だが、parser AST上では多binding形を識別できる。prototypeでは部分rewriteを入れずerrorにする
- **transparent aliasのabstract化**: representationを隠すのではなくnominal type identityを変えるため、impact simulationとして別種のbreaking changeになる
- **dependency closureの自動連鎖hide**: `hide type`だけで依存fnを黙って消すと、simulationしたい公開面が曖昧になる。invalid interfaceとしてreportし、利用者が同時hideを明示する
- **`//gom:role-method`追加operation**: `@method`を消してpackage-level functionへ降格する設計はvisibility metadataの検討が別途必要である

## 影響

- experimentalな`gom.impact.v1`は`hypothetical.mutations`とtop-level `interface_dependents`を持つことがある。既存のhand-edited入力ではこれらは出ない
- `interface_dependents`はcompiler diagnosticの再分類ではなく、positive-only `.gomi` AST上の依存説明である
- rewrite対象はcanonicalな1 declaration 1 blockの`.gomi`を想定する。generated hypotheticalは再配布するartifactではなく、その場でcompileするためのbytesである

## 後段の論点

- batch candidate列挙と`gom.impact.batch.v1`（wave128 lane B）
- interface satisfaction lossの診断dataと高確度分類（wave128 lane C）
- `@method` dual visibilityをsafeに変えるmetadata / operation
- hand-edited hypotheticalとの合成が必要かどうか
