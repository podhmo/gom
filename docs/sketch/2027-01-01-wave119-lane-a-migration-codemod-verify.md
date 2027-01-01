# wave119 lane A verification — stdlib migration codemod

## 結論

wave118のstdlib public surface migrationに対して、専用commandではなく`gom fix -migration=stdlib-labels`のopt-in finite migrationを実装した。upgrade guideだけにはせず、resolved callee identityに基づく安全なlabel挿入だけを機械化し、pipeline `List.append`やalias変数経由callなどの意味再構成が必要な形はguideでの手動migrationに残す。

## decision

[docs/decisions/2027-01-01-stdlib-migration-codemod.md](../decisions/2027-01-01-stdlib-migration-codemod.md)

採用内容:

- `gom fix -migration=stdlib-labels FILE|DIR...`を追加する
- 対象は`str.slice` / `List.range` / `List.fold` / `cmp.member` / `cmp.pair_eq` / `cmp.pair_ord` / `cmp.result_eq` / `cmp.result_ord` / `List.append`の有限集合に限る
- typed ASTの`Call.Callee`が対象stdlib symbolそのものと分かるsimple positional applicationへだけlabel挿入fixを合成する
- partial applicationでも旧positional位置のexplicit argumentへlabelを挿入する
- local shadowing、alias変数、mixed label call、spread、hole、arity超過、pipeline `List.append`は対象外
- migration editはW0012の`applied` messageとして報告する

## 実装メモ

- `internal/migrate`がtyped ASTを走査し、argument本体の直前へ`~label: `を挿入するsafe fixを作る。引数順・callee・評価回数は変えない
- grouping parenthesesはtyped ASTへ残らないため、`syntax.GroupingStarts`がlexer token列からoutermost opening parenを引く。これにより`List.append (List.append xs ys) ys`のouter argumentへ`~prefix: (List.append ...)`の形で挿入できる
- pipe calleeはtyped `Binary`のpipe operandから識別し、`List.append`に限って自動rewriteを止める。`xs |> List.append ys`の保存的rewriteは評価順を保つ式再構成が必要なため、insert-only fixでは行わない
- `gom fix`のsingle pass / overlap skip / explicit input allowlist / 通常safe fix併用の方針は変えていない

## 検証した振る舞い

`cmd/gom` integration testで検証した。

- `TestFixStdlibLabelsMigration`:
  - 対象9関数すべての旧positional callが期待どおりlabel付きになる
  - `str.slice 1 2`のpartial applicationが`str.slice 1 ~hi: 2`になる
  - `(str.slice 1 2) s`の括弧内positional位置が`(str.slice 1 ~hi: 2) s`になる
  - `xs |> List.fold f 0` / `xs |> cmp.member cmp.int_eq 2`がpipeを保ったまま`~acc:` / `~x:`付きになる
  - `List.append` direct callが`~prefix:` / `~suffix:`付きになり、nested parenthesized callでもouter labelが開き括弧の外へ入る
  - `import l "list"`のmodule alias経由callも同一stdlib symbolとしてrewriteされる
  - migration後のfileが`gom check`を通る
  - 2回目のmigration runはsummaryのみで再rewriteしない
- `TestFixStdlibLabelsMigrationBoundaries`:
  - file-localな`fn append`によるshadowingはrewriteしない
  - `xs |> List.append ys` / `List.append ys <| xs`はrewriteしない
  - 既に`~prefix:` / `~suffix:`付きのcallは変更しない
- `TestFixStdlibLabelsMigrationIsOptIn`: plain `gom fix`はmigration rewriteを適用せず、`-migration=stdlib-labels`でのみ適用する
- `TestFixRejectsUnknownMigration`: unknown migration setはexit 2のusage error
- `internal/syntax.TestGroupingStartsNestedWithComment`: commentを挟んだnested groupingでもoutermost opening parenを引ける

manual probeでも次を確認した。

```gom
let xs = List.append [1] [2]
let ys = [1, 2] |> List.fold (fn acc x -> acc + x) 0
```

が次へ書き換わり、`gom check`が通る。

```gom
let xs = List.append ~prefix: [1] ~suffix: [2]
let ys = [1, 2] |> List.fold (fn acc x -> acc + x) ~acc: 0
```

## full verification

- `gofmt -l .` — pass（出力なし）
- `git diff --check` — pass
- `go vet ./...` — pass
- `go test ./...` — pass
- `sh scripts/check-sumtype.sh` — pass（nonexhaustive fixture出力はcanary確認でexit 0）

## 残件・限界

- `xs |> List.append ys`は自動rewriteしない。旧意味は`List.append ys xs`であり、評価順を保った式再構成が必要なので、guideの`List.append ~prefix: ys ~suffix: xs`へ手動で直す
- `let append = List.append`のようなalias変数経由callはrewriteしない。直接のstdlib member callへ戻すか手動でlabelを付ける
- mixed label call、spread、hole、arity超過は意味推測が必要なため対象外
- migration modeは新signature基準でtype errorになっている入力にもtyped ASTが残る限り適用できるが、`gom fix`はcompile diagnosticsを出力しない。残件は`gom check`で確認する
