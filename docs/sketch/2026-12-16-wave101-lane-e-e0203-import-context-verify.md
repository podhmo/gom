# wave101 lane E verification — import go未解決E0203のmodule context

- 日付: 2026-12-16
- lane: [wave101 prompts](2026-12-15-wave101-prompts.md) E
- 対象: `import go`未解決E0203へmodule contextと次アクションを出す

## red-first

`cmd/gom` のCLI testを先に追加し、3状態で現行出力を確認した。

- missing module: messageは `cannot resolve import "..."` のみ、dataは `reason` のみ
- missing go.sum: 同上。`go mod download ...` は `reason` の改行内に埋もれる
- no such package: 同上。missing moduleとの区別が付かない

なお test binaryのTestMainは `GOFLAGS=-mod=mod` をpinするため、missing module testは `-mod=readonly` を明示した。defaultの `-mod=mod` では `go list` がgo.modへrequireを足し得る（依存解決behaviorはこのlaneでも変えていない）。

## 実装

- `resolve.ImportResolutionError` を追加し、loader errorにclass/context/fix commandを載せる
- `goimport` の `go list -export` failureでraw stderrを `underlying_error` に残しつつ、exactな単一error形状だけを分類する
  - `missing_module` → `go get <package>`
  - `missing_go_sum` → `go mod download <module>`
  - `no_such_package`
  - `no_go_module`
- dataには `class` / `fix_command` / `module_root` / `module_path` / `require_state` / `required_module` / `go_sum_state` / `underlying_error` を出す。従来の `reason` も残す
- messageは1行のまま、分類と実行すべきcommandをinlineへ出す。text formatも同じmessageなので別途parse不要
- go.mod/go.sumはread-onlyにscanする。`go list`の引数・依存解決・module graphは変えない
- compounded/multi-error outputは誤帰属を避けてunclassifiedのままにする
- E0203 explanation、spec §8、migration guideを同期した。migration guideには `go get <imported-package>@<version>`を先に実行し、generated Goができるまで`go mod tidy`しない手順を書いた

## 検証

```sh
go test ./cmd/gom -run TestCheckGoImportDiagnostics -count=1
go test ./internal/goimport -run 'TestGoListImportError|TestParseGoModRequirements' -count=1
go test ./internal/build -run 'TestSpec/E0203_import_missing' -count=1
go test ./internal/resolve -count=1
go test ./internal/diag -run TestErrorCodesDocInSync -count=1
```

manual scratch verification（local replace、missing module）のJSON diagnostic message:

```text
cannot resolve import "github.com/google/go-github/v93/github" (missing module); run `go get github.com/google/go-github/v93/github` in module example.com/e0203manual
```

dataには `module_root=/tmp/gom-e0203-manual`、`module_path=example.com/e0203manual`、`require_state=missing`、`go_sum_state=missing`、rawなreadonly underlying errorが出ることを確認した。その後 `go get github.com/google/go-github/v93/github@v93.0.0` を実行すると `gom check` は通った。

## 残件・scope外

- `-mod=mod`が依存を自動追加して成功する既存behaviorは変えていない。network/proxy failureなどGo toolchain errorがexact shapeでない場合はclassを付けず、raw errorだけを返す
- `replace`やworkspace特有の解釈は診断用の限定的なgo.mod scanでは完全には再現しない。誤り得る分類を増やさないため、module/go.sum stateは補助情報である
- Gom package import側（`.gomi` / `go list -m`）のE0203詳細化はこのlaneの対象外
