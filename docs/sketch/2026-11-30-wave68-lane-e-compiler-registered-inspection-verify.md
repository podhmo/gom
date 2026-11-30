# wave68 lane E: compiler-registered member inspection の検証

- 日付: 2026-11-30
- lane: E（`gom info` に compiler-registered member inspection を実装する）
- 対応 decision: [dist guide と compiler-registered member index](../decisions/2026-11-30-dist-guide-and-builtin-index.md)
- prompts: [2026-11-30-wave68-prompts.md](2026-11-30-wave68-prompts.md)

## 実施

- `internal/stdlib` に compiler-owned module member の synthetic renderer を追加。compiler が実際に使う member table / signature から deterministic に出力する
- inspection 対象は `Chan` / `Task` / `Panic` / `Ptr` / `Ref` / `Array` / `View` / `Scope` / `Go.Map` / `Go.Slice`。`List` / `Option` / `Result` では `.gomi` 由来メンバを複写せず、`List.view` / `List.slice` / `Result.to_option` / `Result.sequence` / `Option.to_list` のような compiler-registered conversion/forwarding member だけを出す
- 出力には backing Go symbol、型パラメータと `comparable` などの constraint を注記する。先頭に read-only synthetic rendering であり valid な `.gomi` seed ではないことを明記する
- `gom info Chan` / `gom info Go.Map` のような capitalized module 名で stdout へ出す。lowercase stdlib short name（例: `gom info list`）は従来どおり exact `.gomi` artifact を出す。同名 file/dir が working directory にある場合は従来どおり path 入力を優先する
- compiler-registered inspection では `-o FILE` を拒否し、`-o` 省略または `-o -` のみを認める。`gom info -h` に対象名と synthetic であることを出す
- spec §12、`gom-agent-guide` の tool inventory / stdlib discovery 説明、`language-fundamentals` / `project-layout` reference を同期
- `Go.conv` は conversion operator/special form であり member table に無理に載せない decision を維持した。許容変換は reference semantics 側に残す

## 検証

```sh
go test ./internal/stdlib ./cmd/gom -run 'TestRenderCompiler|TestCompilerRegistered|TestInfoCompilerRegistered' -count=1
go run ./cmd/gom info Chan
go run ./cmd/gom info Go.Map
go test ./...
git diff --check
```

pass。最終 commit 前に `gofmt -l .`、`go vet ./...`、`sh scripts/check-sumtype.sh` も確認する。

## 残件・境界

- rendering は `.gomi` として再投入できない inspection format。parameter 名は compiler table に無いため `p0` / `p1` の synthetic 名を使う
- `.gomi` を持つ mixed module の ordinary member inventory は lowercase short name 側に残る。capitalized inspection は compiler-added member の重複を避ける
- escape/noescape や implicit boundary conversion の全事実は signature rendering に埋め込まず、header の注記と reference semantics に委ねる
