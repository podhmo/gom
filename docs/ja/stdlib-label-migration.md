# stdlib label migrationガイド

wave118のstdlib公開面migration（[decision](../decisions/2027-01-01-stdlib-surface-labels.md)）より前に書かれたコードは、`gom fix`のopt-in migrationで多くのcall siteを機械的に更新できる。対象は有限のstdlib関数集合だけであり、一般的なlabel migration toolではない。

```sh
gom fix -migration=stdlib-labels FILE|DIR...
gom check FILE|DIR...
```

`gom fix`はsingle passでsourceを書き換える。migration対象の編集は`applied` messageの`code: "W0012"`で報告される。通常のdiagnosticが持つsafe fixも同じrunで適用されるため、先にdiffを取り、適用結果を確認する。migration後に残った型エラーは`gom fix`の出力ではなく`gom check`で見る。

## 機械的に書き換わる形

resolved calleeがstdlibの対象symbolそのものであり、明示的に書かれたargumentがすべてpositionalの場合だけ、argumentの直前へlabelを挿入する。評価順やargument自体は変えない。

| 旧形 | 新形 |
| --- | --- |
| `str.slice lo hi s` | `str.slice lo ~hi: hi s` |
| `List.range lo hi` | `List.range lo ~hi: hi` |
| `List.fold f acc xs` | `List.fold f ~acc: acc xs` |
| `cmp.member e x xs` | `cmp.member e ~x: x xs` |
| `cmp.pair_eq ea eb` | `cmp.pair_eq ea ~eb: eb` |
| `cmp.pair_ord oa ob` | `cmp.pair_ord oa ~ob: ob` |
| `cmp.result_eq ea ee` | `cmp.result_eq ea ~ee: ee` |
| `cmp.result_ord oa oe` | `cmp.result_ord oa ~oe: oe` |
| `List.append prefix suffix` | `List.append ~prefix: prefix ~suffix: suffix` |

pipeline中の`List.fold`や`cmp.member`も、明示argumentに対する挿入で済むなら書き換わる。

```gom
// before
xs |> List.fold (fn acc x -> acc + x) 0
xs |> cmp.member cmp.int_eq 2

// after
xs |> List.fold (fn acc x -> acc + x) ~acc: 0
xs |> cmp.member cmp.int_eq ~x: 2
```

partial applicationでも、旧positional位置へexplicit argumentがあればその位置へlabelを挿入する。たとえば旧`str.slice lo hi`は`str.slice lo ~hi: hi`になる。label対象位置のargumentを書いていない`str.slice lo`は触らない。

module import aliasは同じstdlib symbolへ解決されるため書き換え対象である。たとえば`import l "list"`の`l.append xs ys`は`l.append ~prefix: xs ~suffix: ys`になる。

## 手動で直す形

### pipelineの`List.append`

`xs |> List.append ys`はmigration対象外である。旧意味は`List.append ys xs`、つまり`ys ++ xs`なので、pipeを外して次のように書く。

```gom
List.append ~prefix: ys ~suffix: xs
```

`List.append`は両引数が同格のためall-labeled APIになり、新しいsignatureではpipelineへ直接乗らない。

### alias変数・shadowing・混在したcall

`let append = List.append`のようなalias変数経由のcallは、resolved calleeがstdlib symbolそのものではないため書き換えない。local functionで名前をshadowしている場合も書き換えない。直接の`List.append` / `str.slice` / `cmp.member`等のcallへ戻すか、新しいlabel付きsignatureへ手動で合わせる。

既にlabelとpositional argumentが混ざるcall、spread、hole、arity超過も対象外である。parenthesized curried chainでは、`(str.slice lo) hi s`のようにlabel対象がcallee側の括弧の外へ出ている形は対象外だが、`(str.slice lo hi) s`の括弧内にある`hi`は挿入対象である。これらは意味の推測が必要なので、新しいsignatureを`gom info list` / `gom info cmp` / `gom info str`で確認して手動で直す。

## 確認

```sh
gom check FILE|DIR...
gom test FILE|DIR...
```

`gom check`が通らない場合、特に`unfilled_labels`を含むE0401は旧positional argumentが後ろのpositional parameterへ滑り込んだ可能性がある。migration対象位置へpositional argumentがあるsimple positional callでは、application/argument位置の最初のE0401へ`gom fix -migration=stdlib-labels FILE|DIR...`を示すnoteと`data.migration` / `data.function`が付く。noteがない場合でも、pipelineの`List.append`やalias変数経由などrewrite対象外の形は残る。migration modeはtyped ASTが得られる限りtype errorのある入力にも適用できるが、全ての意味的migrationを完了させるものではない。diffを確認し、対象外の形を上記の手動migrationで直す。
