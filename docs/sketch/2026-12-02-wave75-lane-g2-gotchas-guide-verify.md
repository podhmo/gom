# wave75 lane G2 gotchas導線修整とW0501 precision 検証

## 実施

- application+selectorの罠をguideへ明確化: `use (Ptr.get p).x` は `(use (Ptr.get p)).x` と読まれ、`use ((Ptr.get p).x)` が必要
- list rest wildcard `.._`、string concatenationがなくinterpolationを使う入口、error nil boundaryのextern-backed `Option GoError` recipe、`.gomi` regenerate後のdiff確認をguideへ追加
- `token.Pos`どうし比較はgotchaではないことを確認済みのため conversion recipeは追加しない
- W0501について `Ref (List Int)` + 分岐内 `Ref.set` の最小再現を確認し、`rt.RefSet` はcopied sliceをin-place mutateしないcompiler-known helperなのでlint対象外へ修正
- positive spec fixture `ok_ref_list_set_no_w0501` を追加し、W0501が出ないことを固定

## 判断

W0501の`Ref.set`警告は意図的warningではなくprecision false positive。外部Unit-result calleeへのcopied-list warningは維持し、compiler-owned non-mutating helperだけ除外する。

## checks

- fixture追加前の最小reproでは `rt.RefSet` copied `[]T` W0501を確認
- `go test ./internal/build -run 'TestSpec/ok_ref_list_set_no_w0501' -count=1` pass
- `gofmt -l .` 出力なし
- `go vet ./...` pass
- `go test ./...` pass
- `sh scripts/check-sumtype.sh` pass
- `sh scripts/check-staticcheck.sh` pass
