# stdlib public surface migrationの有限codemod

- 状態: 採用（wave119 lane A prototype、[検証](../sketch/2027-01-01-wave119-lane-a-migration-codemod-verify.md)）
- 日付: 2027-01-01

## Context

[stdlib surface labels](2027-01-01-stdlib-surface-labels.md)はv0.2.0の公開signatureをnon-leading label規範へ移行した。旧positional callは新signatureのもとでtype errorになるとは限らず、positional argumentが後ろのpositional parameterへ滑り込み、label付きparameterだけが未供給のpartial applicationとして残りうる。たとえば旧`str.slice lo hi s`は新しい型環境では`lo`と`s`だけを供給したpartial applicationに見える。consumer migrationをcompile errorの手作業だけに頼ると、この形は原因が分かりにくい。

一方で、label規範全般を対象にする一般codemodは意味を読む書き換えになり、partial application、pipeline、alias、shadowingを安全に扱えない。対象はwave118 lane Dで変更した有限のstdlib関数集合に限定できる。

## Decision

有限migrationは専用commandではなく、`gom fix`のopt-in modeとして提供する。

```sh
gom fix -migration=stdlib-labels FILE|DIR...
```

このmodeは通常のdiagnostic-carried safe fixに加えて、typed AST上でresolved calleeが対象stdlib symbolそのものと分かるsimple positional applicationへsafe fixを合成する。合成fixはargument本体の直前へlabelを挿入するだけであり、argumentの順序・評価回数・calleeは変えない。applied messageのcodeはW0012とする。

対象とrewrite ruleは次の集合に限る。

| 対象 | 旧positional位置への挿入 |
| --- | --- |
| `str.slice lo hi s` | 第2引数へ`~hi:` |
| `List.range lo hi` | 第2引数へ`~hi:` |
| `List.fold f acc xs` | 第2引数へ`~acc:` |
| `cmp.member e x xs` | 第2引数へ`~x:` |
| `cmp.pair_eq ea eb` | 第2引数へ`~eb:` |
| `cmp.pair_ord oa ob` | 第2引数へ`~ob:` |
| `cmp.result_eq ea ee` | 第2引数へ`~ee:` |
| `cmp.result_ord oa oe` | 第2引数へ`~oe:` |
| `List.append prefix suffix` | 第1引数へ`~prefix:`、第2引数へ`~suffix:` |

安全性の境界は次のとおり。

- resolved symbolの定義packageと名前が対象stdlib symbolへ一致する場合だけ書き換える。local declarationやalias変数へのshadowingは書き換えない。module import alias（例: `import l "list"`の`l.append`）は同一symbolなので書き換える。
- 明示的に書かれたargumentがすべてpositionalの場合だけ書き換える。既にlabelを含むcall、spread、hole、arity超過は対象外。parenthesized curried chainでは、callee側の括弧内にある旧positional位置だけを書き換え、括弧の外側へ続く引数は対象外。
- partial applicationでも、旧positional位置へexplicit argumentがある場合はその位置だけlabelを挿入する。たとえば旧`str.slice lo hi`は`str.slice lo ~hi: hi`になる。label対象位置のargumentをそもそも書いていないpartial applicationは変更不要なので触らない。
- `xs |> List.append ys`は対象外。旧意味は`List.append ys xs`であり、all-labeled APIではpipe dataを`~suffix`へ入れる式再構成が必要になる。有限なlabel挿入では扱わず、upgrade guideで`List.append ~prefix: ys ~suffix: xs`への手動migrationを示す。
- `gom fix`の既存方針は変えない。single pass、overlap時skip、explicit input fileのみ書き込み、通常diagnosticのsafe fixも同じrunで適用する。

## 却下した案

- **upgrade guideだけにする**: compile errorにならずpartial applicationとして残る形を利用者が自力で見分ける必要がある。対象関数集合は有限なので、誤変換境界を固定した機械rewriteのほうが移行costを下げる。
- **専用commandにする**: やっていることはsource editのsafe fix適用であり、atomic edit・explicit input allowlist・applied streamを再実装する必要はない。`gom fix`のopt-in migration setにすると、通常fixとの併用も既存意味で説明できる。
- **一般label migration toolにする**: 任意関数のlabel追加や意味を保つ手動rewrite全般はscopeが広く、partial applicationやpipeline orientationを誤る危険がある。対象はwave118 lane Dのpublic surface migrationに限定する。
- **pipeline `List.append`も自動再構成する**: pipe operand全体の構文再構成が必要で、source順を組み替えると呼び出し側左から右の評価順も変わりうる。nested pipe、parentheses、formatting、pipe data内のmigration順序まで含むsafeな挿入fixの枠を超えるため今回は対象外とし、guideへ書く。

## Consequences

- `gom fix -migration=stdlib-labels`はwave118以前のsimple positional callを1 passで新signatureへ移せる。nested callのinsertionは互いにoverlapしないため同じpassで適用される。
- 新signature基準では既にtype errorになっている入力でも、typed ASTが残る限りmigration fixを適用できる。`gom fix`はcompile diagnosticsを`applied` streamへ出さないので、残ったerrorは後続の`gom check`で確認する。
- 対象外の形は無改変のまま残る。利用者はupgrade guideに従ってpipeline `List.append`、alias経由call、mixed label callを手動で直す。
- このmigrationは`stdlib-labels`という名前のfinite setとして公開する。将来のsurface migrationが同じ機構を使うかどうかは個別に決める。
