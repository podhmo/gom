# wave77 lane P3 `Go.Slice.append` / `Go.Map.entries` 検証

- 日付: 2026-12-03
- lane: wave77 P3
- 対象: `GOAST-3`（[go-primitive-surface-ownership](../decisions/2026-12-03-go-primitive-surface-ownership.md)）

## 実施

compiler-owned operation surface に `Go.Slice.append : Go.Slice a -> a -> Go.Slice a` と `Go.Map.entries : Go.Map k v -> List (k, v)` を追加した。`append` は Go builtin `append` そのもので、新しい slice を返し、capacity があるときは backing を共有する。`entries` の順序は Go map に従い unspecified。既存の `Go.Map.to_list` は同じ snapshot 意味を持つ v1 名として残し、`entries` は同じ `rt.MapToList` backing を使う。

spec と `gom-agent-guide` の操作面説明を更新した。`Go.Slice` surface は read-only-only ではなくなったため、rt/builtin table の説明も修正した。

## red / green

1. `ok_go_slice_ops.gom` に `Go.Slice.append`、`ok_go_map_ops.gom` に `Go.Map.entries` を先に追加し、両方が E0201 unknown member で fail することを確認した
2. `rt.SliceAppend`、builtin member table、`Go.Map.entries` alias を追加した
3. 両 fixture が pass することを確認した

## 検証コマンド

- `go test ./internal/build -run 'TestSpec/ok_go_slice_ops|TestSpec/ok_go_map_ops' -count=1`
- `go test ./internal/build -run 'TestGolden/go_slice_ops|TestGolden/ptr_map_ops' -count=1 -update`（generated callは `rt.SliceAppend` / `rt.MapToList`）
- `go test ./internal/stdlib ./cmd/gom -run 'TestInfoGo|TestCompilerRegistered|TestInfo' -count=1`
- repo 全体: `gofmt -l .`、`go vet ./...`、`go test ./...`

## 残件

なし。`entries` / `to_list` の命名重複は v1 surface互換のため残す。後続waveで deprecation を決めるほどの論点にはしていない。
