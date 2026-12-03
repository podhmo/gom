# wave81 lane C generalized let implementation jump 検証

- 日付: 2026-12-03
- lane: wave81 C（function-valued / generalized `let` のimplementation jump対応）

## 方法

先に `TestInspectHoverGeneralizedLetImplementationJump` を追加した。dependency `.gomi` では `fn twice`、implementation `.gom` では `let twice = fn f x -> ...` という generalized function value を置き、`dep.twice` の hover が `.gom` implementationへjumpすることを期待した。実装前は `.gomi` の `fn twice` spanへfallbackしてredになった。

実装では `matchImplDecl` の `resolve.KindFunc` 分岐で、`fn` declarationだけでなく同名の variable-pattern `let` declarationもimplementation jump候補にした。spec §12がjump対象に `let` を含める現行仕様への bug fixであり、利用者向け仕様の変更や新しいdecisionはない。

## 検証

- red確認: 実装前 testは definition file `dep.gomi` で失敗
- green確認: `go test ./cmd/gom -run 'TestInspectHover(GeneralizedLetImplementationJump|DependencyImplementationJump|BuiltinImplementationJumpIsCwdIndependent)' -count=1` pass
- manual dogfood: `testdata/multifile` から `shapes.twice` が `shapes/ops.gom:20:5`、`shapes.empty` が `ops.gom:24:5`、`shapes.ident` が `ops.gom:28:5` へjumpすることを確認

## 残件・scope外

- type annotation / constructor pattern位置のhit modelはwave81 lane D
- 非variable patternの `let` はexport memberとして現れないため対象外
- checks: `gofmt -l .`（空）、`go vet ./...`、`go test ./...`、`sh scripts/check-sumtype.sh`、`sh scripts/check-staticcheck.sh` をlane PR作成前に実施
