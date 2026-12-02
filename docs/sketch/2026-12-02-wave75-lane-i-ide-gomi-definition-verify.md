# wave75 lane I `gom ide` unit外 `.gomi` definition 検証

## 実装

`gom ide hover/peek-def` が imported Gom package memberの definition spanを dependency `.gomi` まで返すようにした。`compileInputs` が返す invocation-scoped `gomiSourceCache`を `diskFallbackResolver`へ渡し、unit inputのresolverへfallbackさせる。読めないdependency fileでは従来どおり definitionを省略する。

## 検証

- regression test: `TestIDEHoverDependencyGomiDefinition` が temp app/dep moduleで `dep.add` の hover definitionが `dep/dep.gomi:3:4` になることを確認
- 既存 `TestIDE*` pass
- manual: `examples/module-layout/gom-app/main.gom` の `textkit.make_slug` hoverが `examples/module-layout/textkit/textkit.gomi:12:4-13` を返す

scope外は変えない: `.gom` implementation jump、references、rename、workspace fuzzy search、registry doc search。

## checks

- `go test ./cmd/gom -run TestIDE -count=1` pass
- `gofmt -l .` 出力なし
- `go vet ./...` pass
- `go test ./...` pass
- `sh scripts/check-sumtype.sh` pass
- `sh scripts/check-staticcheck.sh` pass
