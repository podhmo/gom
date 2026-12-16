# wave102 lane B verification — Gom package import未解決E0203のloader context

- 日付: 2026-12-16
- lane: [wave102 prompts](2026-12-16-wave102-prompts.md) B
- 対象: plain `import "path"` のE0203へ `.gomi` / module graph の失敗原因と次アクションを出す（DIAG-E0203-2）

## red-first

`cmd/gom` のCLI testを先に追加し、5状態で現行出力を確認した。いずれもmessageは `cannot resolve import "..."` のみで、dataは `go` / `path` / `reason` だけだった。

- missing `.gomi`: `reason` は `no .gomi interface file in <dir>`。main module内でも `gom info` への導線はない
- unreadable `.gomi`: `reason` は `read <dir>/lib.gomi: is a directory`。missingとの区別は文字列を読むだけ
- not in module graph: `reason` は `no module in the build list provides it`
- broken go.mod: `go list -m` stderrが複数行の `reason` に入るが、classや次アクションはない
- no go.mod: `go list -m` failureとbroken go.modの区別が付かない

unreadable fixtureは `.gomi` の位置へdirectoryを置く形にし、permission bitやOS依存のowner権限に寄らず `os.ReadFile` を deterministic に失敗させた。

## 実装

- `resolve.ImportResolutionError` に `next_action` / `package_dir` を追加し、Gom loader専用のclassを追加した
  - `missing_gomi`
  - `unreadable_gomi`
  - `not_in_module_graph`
  - `module_graph_unavailable`
  - `no_go_module`（`import go`側と同じ失敗原因なので再利用）
- `gomimport` はloader errorの `Reason` を従来どおり保持しつつ、module identity (`module_root` / `module_path`)、対象package directory、raw underlying error、次アクションを構造化dataへ載せる
- main module内に `.gom` sourceがある missing `.gomi` だけは concrete な `fix_command` として `gom info <module-relative-dir>` を出す。external module cacheを直接編集させる提案や、`.gom` のないdirectoryへの効かない提案はしない
- unreadable `.gomi` は `make the .gomi interface readable`、not in module graph は `require` / `replace` / workspace `use` への追加、broken graph は `go list -m` が報告した graph の修正、no go.mod は intended rootでの `gom init` を `next_action` に出す
- `go list -m` failureはstderrを `underlying_error` に残し、`go.mod file not found` を含むexact shapeだけを `no_go_module` に分類する。それ以外のtoolchain出力は `module_graph_unavailable` に留める
- dependency resolutionの探索順、module graphの解釈、workspace/vendor/replaceのfallbackは変更していない
- spec harnessはrepo checkout pathを `<repo>` へ正規化するようにした。production diagnosticはmodule rootを出せる一方、spec fixtureへ machine-specific pathを焼き込まないため
- E0203 explanation、spec §8、agent guideのinterface-file referenceを同期した

## 検証

```sh
go test ./cmd/gom -run TestCheckGomImportDiagnostics -count=1
go test ./cmd/gom -run 'TestCheckGomImportDiagnostics|TestCheckGoImportDiagnostics' -count=1
go test ./internal/build -run 'TestSpec/E0203_import_missing' -count=1
go test ./internal/gomimport -count=1
go test ./internal/resolve -count=1
go test ./internal/diag -run TestErrorCodesDocInSync -count=1
gofmt -l .
go vet ./...
go test ./... -count=1
```

manual scratch verification（main module内missing `.gomi`）のJSON diagnostic message:

```text
cannot resolve import "example.com/e0203gommanual/lib" (missing .gomi interface); run `gom info lib` in module example.com/e0203gommanual
```

dataには `class=missing_gomi`、`fix_command=gom info lib`、`module_path=example.com/e0203gommanual`、`module_root` / `package_dir`、rawな `reason` が出ることを確認した。

## 残件・scope外

- dependency resolution自体は変えていない。`go mod download` failureや複数 `.gomi` はこのlaneの分類対象外で、従来どおりraw errorが `reason` に出る
- `next_action` は人向けの最短アクションであり、shellでそのまま実行できるとは限らない。実行可能なcommandが確実な場合だけ `fix_command` を使う
- workspace/replace/module cache差によるtoolchain outputの揺れを過度に読み分けない。no go.modだけexact shapeで分類し、それ以外はgraph unavailableに留める
