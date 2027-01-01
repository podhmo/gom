# wave119 lane B: generated Go surface diff / compatibility gate検証

- 日付: 2027-01-01
- 対象: `GOSURFACE-DIFF-GATE-1`
- decision: [generated Go surface diff / compatibility gate](../decisions/2027-01-01-go-surface-diff-gate.md)

## 実施内容

`gom surface diff BASELINE.json CURRENT.json`を実装した。入力は`gom surface`の`gom.surface.v1` snapshotで、出力は`gom.surface.diff.v1`のdeterministic JSONである。`same`ならexit 0、`changed`ならexit 1、usage/input errorならexit 2を返す。

row identityは`kind`とsemantic owner/nameから作り、`file`はidentity・比較対象から外した。したがって直接package sibling間のdeclaration移動はsurface差分にならない。changed rowはbase/current両方のrowと、差分のあったfield path（例: `visibility`、`go.name`、`logical.type`）を出す。

inventory側にはadditiveな`logical` fieldを追加した。

- function / method implementation: labelを含むcanonical signature
- package-level variable: 宣言型またはinitializer型
- record field / variant payload: field型
- alias type: alias target
- type declaration: `logical.type_params`

`generated_internal`と`origin=handwritten`はdefaultでは比較せず、`-include-internal` / `-include-handwritten`でopt-inする。

## テスト

`internal/surface/diff_test.go`で次を固定した。

- 同一rowのfile移動は`same`
- added / removed / changed件数と、visibility・`logical.type`のfield差分
- `generated_internal` / handwritten additiveのdefault除外とflag opt-in
- package mismatchとschema mismatchのerror

`cmd/gom/surface_test.go`で次を固定した。

- `testdata/surfacematrix`へgeneric record、package-level variable、labeled functionを追加し、`logical.type_params` / variable type / `Int -> ~times: Int -> Int`がinventoryへ出る
- 同一snapshotでexit 0、`status=same`、`changes`が空array
- baseline側だけ`labeled_scale`のlogical signatureを旧positional形`Int -> Int -> Int`へ変えたdiffでexit 1になり、generated Go名が同じまま`logical.type`差分だけが出る
- `gom.surface.v2` inputをexit 2で拒否する

手動確認では`stdlib/cmp`のinventoryで`member`のsignatureが`Eq a -> ~x: a -> List a -> Bool`と出ること、同一snapshot diffがexit 0で`status=same`になることを確認した。

## 境界

- exit 1はbreaking判定ではない。added / removed / changedのfactをCI gate signalとして返すだけである
- handwritten比較はpartial scanなのでopt-inであり、baseline/currentの両方を`gom surface -check-generated`から作る運用を前提にする
- `logical.type`はcanonical textの比較であり、意味的な型同等性やversion採番は判定しない
- baseline discoveryや`--update`は入れない。どのsnapshotを正とするかはrelease/review運用が決める

## 検証コマンド

最終結果はすべてpass。

```sh
gofmt -l .                    # 出力なし
git diff --check              # pass
go vet ./...                  # pass
sh scripts/check-sumtype.sh   # pass
go test ./...                 # pass
```
