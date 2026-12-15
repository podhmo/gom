# wave101 lane C verification — `gom version` / bootstrap PATH

- 日付: 2026-12-16
- lane: [wave101 prompts](2026-12-15-wave101-prompts.md) C
- 対象: `gom version` を追加し、bootstrap手順をPATH明示へ揃える

## red-first

先に `gom version` のCLI test、usage掲載test、`-h` testを足して次を実行した。

```sh
go test ./cmd/gom -run 'TestVersionPrintsBuildInfoVersion|TestUsageListsAllSubcommands|TestSubcommandHelpExplainsPositionalArgs/version' -count=1
```

実装前は `gom: unknown command "version"` で exit 2、usageにも `version` がないことを確認した。

## 実装

- `gom version` を追加し、Go build infoのmain module versionを `gom version VERSION` の1行でstdoutへ出す
- build infoがない、またはversionが空の場合は `(unknown)`。module proxy installではrelease version、source checkout buildでは `(devel)` または未publishのVCS pseudo-versionをそのまま出す
- help、spec、README、migration guide、agent guideに source build / installed binaryの違いと `go version -m` の役割を書いた
- migration guideとREADMEのinstall確認は `export PATH="$(go env GOPATH)/bin:$PATH"`（GOBIN使用時はそちら）を明示し、`gom version` と `go version -m "$(command -v gom)"` の両方を残した

## 検証

```sh
go test ./cmd/gom -run 'TestVersion|TestBuildInfoVersion|TestUsageListsAllSubcommands|TestSubcommandHelpExplainsPositionalArgs/version' -count=1
```

pass。完了前に `gofmt -l .`（空）、`go vet ./...`、`go test ./...` も通した。

source checkoutからbuildしたbinaryでは次を確認した。

```text
gom version v0.1.1-0.20261215173933-652ca1827241+dirty
```

このpseudo-versionはlocal VCS stampを含む開発binaryの表示であり、publish済みreleaseとは限らない。release install時のmodule versionはunit testで `v0.1.0` をpinした。

## 残件・scope外

- `gom --version` aliasはlaneの最小形に入れていない。必要なら別途仕様化する
- VCS revisionやbuild settingsの構造化表示は追加しない。`go version -m` を使う導線に限定した
