# wave118 lane D verification — stdlib surface labels

## 結論

stdlibの公開面から内部helper 7個を外し、non-leading label規範に照らした公開signature migrationを実施した。`str.slice` / `List.range` / `List.fold` / `cmp.member` / 辞書合成関数群は規範形へ移行し、`List.append`は同格引数のためall-labeled API、`List.rev_append`はaccumulator `onto`を末尾positionalに残す現行shapeを維持する。

## decision

[docs/decisions/2027-01-01-stdlib-surface-labels.md](../decisions/2027-01-01-stdlib-surface-labels.md)

採用内容:

- `length_go` / `sum_go` / `sumi_go` / `fold_min` / `fold_max` / `list_eq_loop` / `list_lt_loop`を`.gomi`から外し、generated Goでもunexportedにする
- `str.slice ~hi`、`List.range ~hi`、`List.fold ~acc`、`cmp.member ~x`、`pair_eq ~eb`、`pair_ord ~ob`、`result_eq ~ee`、`result_ord ~oe`へ移行する
- `List.append`は`~prefix` / `~suffix`を必須にし、pipeline対象にしない
- `List.rev_append xs onto`は`onto`がaccumulatorのprincipal dataなので変更しない

## red-first

signature変更後、repo内consumerを直す前に既存fixtureを実行し、label不足が従来callを通さないことを確認した。

```text
TestSpec/W0801_quadratic_accum: expected W0801, got E0401
TestSpec/ok_array_ops: expected 0 diagnostics, got E0401
TestSpec/ok_import_stdlib_cmp: expected 0 diagnostics, got E0401
TestSpec/ok_import_stdlib_string: expected 0 diagnostics, got E0401
TestSpec/ok_record_context_list_fold_acc: expected 0 diagnostics, got E0401/E0407
```

`List.append`をall-labeledへ変えた後も、`ok_stdlib_partial`の旧pipeline callが次のとおり失敗することを確認した。

```text
diagnostic count: expected 0, got 2
E0407 type annotation required: the type argument for `a` could not be determined
E0401 type mismatch: expected List ?1, got List ?2 -> ?3
```

hidden helper fixture `testdata/spec/E0201_stdlib_private_helpers.gom`は、7個すべてがE0201になることを期待して追加し、implementation後に`-update`で診断を固定した。helper削除前はこれらの名前が見えたため、このfixture自体はimplementation前には通らない。

## 実装後の検証

```sh
go test ./internal/build -run 'TestSpec/E0201_stdlib_private_helpers' -update -count=1
go test ./internal/build -run 'TestSpec/E0201_stdlib_private_helpers' -count=1
go test ./internal/build -run 'TestSpec/(ok_import_stdlib_string|ok_import_stdlib_cmp|ok_record_context_list_fold_acc|W0801_quadratic_accum|ok_array_ops|E0407_record_context_no_backward|ok_lambda_meta_callee_fold|ok_stdlib_partial)' -count=1
go run ./cmd/gom test stdlib/list
go run ./cmd/gom test stdlib/cmp
go run ./cmd/gom test stdlib/str
go run ./cmd/gom info -o - stdlib/list
go run ./cmd/gom info -o - stdlib/cmp
go run ./cmd/gom check experiments/dmmf-fit/main
go run ./cmd/gom check experiments/dmmf-order-taking/domain
go run ./cmd/gom check experiments/w23/noncons-accum
go run ./cmd/gom check examples/linkcheck
go test ./skills -run TestSkillSnippets -count=1
go test ./cmd/gom -run TestEndToEnd_GoCallsGom -count=1
```

ここまでのtargeted検証はpass。`gom info -o -`のpositive-only regenerationでも`length_go` / `sum_go` / `sumi_go` / `fold_min` / `fold_max` / `list_eq_loop` / `list_lt_loop`は再追加されず、新しいlabel付きsignatureが出ることを確認した。

full verification:

- `gofmt -l .` — pass（出力なし）
- `go vet ./...` — pass
- `go test ./...` — pass
- `sh scripts/check-sumtype.sh` — pass（nonexhaustive fixture出力はcanary確認でexit 0）


## 検証した振る舞い

- `testdata/spec/E0201_stdlib_private_helpers`で7個のhelper参照がすべてE0201になる
- generated `stdlib/list/list.go`では`length_go` / `sum_go` / `sumi_go`がlowercase Go symbolになり、generated `stdlib/cmp/cmp.go`でもloop helperがlowercase Go symbolになる
- stdlib自体、repo内spec fixture、tutorial、example、experimentのcall siteは新しいlabel付きsignatureでcompileする
- `ok_stdlib_partial`は`List.cons`でdata-last pipeline partial applicationを固定し、`List.append`がpipeline dataを持たないことを回避する
- `W0801_quadratic_accum`はlabeled `List.append`でもwarningが出る

## 残件・限界

- v0.2.0公開面に対するbreaking changeである。Gom consumerはE0201 / E0401系のcompile error、generated Go packageを直接使うGo consumerはexported symbol消失またはsignature読み替えを受ける
- label不足はmissing-argument errorではなくpartial applicationになりうるため、consumer migrationではcompiler diagnosticsを機械的に読む必要がある。自動migrate toolはscope外
- `List.append`はall-labeledなので`|`>へ乗らない。これはpipeline orientationの誤読を避ける意図した制約である
- `List.rev_append`は変更しない。`onto`をaccumulatorと見なす判断はrepo内実利用に基づく
