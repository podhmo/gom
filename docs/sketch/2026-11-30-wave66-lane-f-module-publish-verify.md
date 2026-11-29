# wave66 lane F: module publish workflow 調査

- 日付: 2026-11-30
- lane scope: MODLIB-1 後段。version tag、module proxy、local `replace` 除去、generated `.go` freshness、consumer version update を調査する。実装しない

## 現状確認

- `github.com/podhmo/gom` に公開 semver tag はまだない。したがって実 release workflow は未実行で、ここで決めたのは手順の正である
- `gom init` は release binary の `debug.ReadBuildInfo().Main.Version` を `require github.com/podhmo/gom vX.Y.Z` に使う。local source build では `v0.0.0` + local `replace` に落ちる（`cmd/gom/scratch.go`）
- `gom init` は `GOWORK=off` で `github.com/podhmo/gom/rt` と `github.com/podhmo/gom/stdlib/result` を解決できることを要求する。公開 artifact に toolchain package が入っていることが前提
- `examples/module-layout/textkit` は `.gom`、`.gomi`、generated `.go`、handwritten shim を commit する publishable shape。nested module test が `.gomi` と generated `.go` の byte freshness を確認する
- example の `replace` は repository-local self-containment のためで、実 publish 手順ではない

## 推奨 runbook

### 0. toolchain release（前提）

```sh
git tag v0.1.0 <release-commit>
git push origin v0.1.0
GOPROXY=https://proxy.golang.org go list -m github.com/podhmo/gom@v0.1.0
go install github.com/podhmo/gom/cmd/gom@v0.1.0
```

proxy の反映には時間差がありうる。`go install` した binary で `gom init` した新規 project が standalone resolution に成功することを確認する。version 番号は例であり、実 release の採番は podhmo が決める。

### 1. library artifact を固定する

公開 module の root で次を満たす。

- `.gom`、`.gomi`、generated `.go`、handwritten `.go` shim を commit する
- `github.com/podhmo/gom` は versioned require にする
- 開発用 local `replace` は release commit に残さない
- generated artifact freshness は repository root から固定した path spelling で確認する

例（`examples/module-layout` の shape を実 module に移した場合）:

```sh
gom info path/to/textkit
gom build path/to/textkit
git diff --exit-code -- path/to/textkit/textkit.gomi path/to/textkit/textkit.go
go test ./...
```

### 2. tag を打つ

repository root module なら:

```sh
git tag v0.1.0 <release-commit>
git push origin v0.1.0
```

subdirectory module なら Go module rule に従って `<subdir>/v0.1.0` にする。公開 module path は公開 repository URLと一致させる。

### 3. module proxy 経由で確認する

```sh
GOPROXY=https://proxy.golang.org go list -m <module>@v0.1.0
```

直接 VCS fallback ではなく proxy resolution を確認する。consumer 側では local `replace` を消し、

```sh
go get <module>@v0.1.0
go mod tidy
go test ./...
```

Gom consumer なら `gom build` / `gom test` / 実行確認も行う。generated consumer code は `github.com/podhmo/gom` の `rt` / stdlib を import するため、それも解決されていることを確認する。

## 未解決ではなく後続作業になったもの

- 実際の初回 version 番号と tag 作成: maintainer の release 作業
- release automation（workflow で artifact freshness を強制するか、手動 runbook にするか）: D-3/D-4 または release lane
- publish docs の置き場: README quick start に入れすぎず、module guide/example 側へ置く案が有力だが文書整理 lane で決める

## 決定

方針は [`module-publish-workflow-boundary`](../decisions/2026-11-30-module-publish-workflow-boundary.md)。この lane は調査のみで、実装・tag・example 変更は行わない。

## 検証

ドキュメントのみの変更。`go generate ./internal/tool/decisionsdoc`、`gofmt -l .` 空、`go vet ./...`、`go test ./...`、`sh scripts/check-sumtype.sh` を通した。
