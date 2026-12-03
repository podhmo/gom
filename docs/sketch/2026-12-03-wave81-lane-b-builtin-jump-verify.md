# wave81 lane B builtin module implementation jump 検証

- 日付: 2026-12-03
- lane: wave81 B（builtin moduleのimplementation jumpをcwd非依存にする）
- decision: [builtin-inspect-implementation-embedding](../decisions/2026-12-03-builtin-inspect-implementation-embedding.md)

## 方法

先に `TestInspectHoverBuiltinImplementationJumpIsCwdIndependent` を追加し、`List.length` の definition が `stdlib/list/list.gom` へjumpすることを期待した。実装前のredでは `stdlib/list/list.gomi` へfallbackし、wave80 lane Bのcwd依存を再現した。

実装では builtin moduleの `.gom` implementationを `.gomi` と同じくtoolchain binaryへembedし、`stdlib/<pkg>/<pkg>.gomi` からのjumpではdiskではなくembedded sourceをparseするようにした。`stdlib/gomis.go` の embed一覧と `internal/stdlib` のpackages tableの同期 testも追加した。

## 検証

- red確認: 実装前 testは definition file `stdlib/list/list.gomi` で失敗
- green確認: `go test ./cmd/gom -run TestInspectHoverBuiltinImplementationJumpIsCwdIndependent -count=1` pass
- embed sync: `go test ./internal/stdlib -run Embedded -count=1` pass
- manual dogfood: 新しい `/tmp/gom-wave81` を `tutorial/14-stdlib` から実行し、`Option.get` が `stdlib/option/option.gom:19:4` へjumpすることを確認。repo root以外のcwdでも `.gomi` fallbackしない

## 残件・scope外

- generalized `let` fallbackとtype/pattern positionはwave81 lane C/D
- `@extern` backing Go sourceへのjumpは対象外。builtin `List.map` のようなextern declarationは `.gom` のextern宣言までで、handwritten backingには進まない
- checks: `gofmt -l .`（空）、`go vet ./...`、`go test ./...`、`sh scripts/check-sumtype.sh`、`sh scripts/check-staticcheck.sh` をlane PR作成前に実施
