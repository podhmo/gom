# wave67 lane F: local/offline toolchain bootstrap 検証

- 日付: 2026-11-30
- lane: F

## red-first

`TestLocalDevelopmentBinaryRunAndInitOffline` を先に追加し、未修正 HEAD では module 外 `gom run` が次で失敗することを確認した。

```text
gom run: go mod download github.com/podhmo/gom: exit status 1: go: errors parsing go.mod:
go.mod:5: module lookup disabled by GOPROXY=off
```

原因は local `go build` した binary の build info が `(devel)` ではなく VCS pseudo-version（例: `v0.0.0-20261130065950-7cb46f534ebf`）を持ち、従来の順序ではそれを release version として scratch `require` へ写していたことにある。

## 実装

`cmd/gom/scratch.go` の toolchain dependency 解決を次の順にした。

1. `GOM_TOOLCHAIN_ROOT` 明示指定
2. VCS stamp を持たない module-proxy build の versioned require
3. VCS stamp 付き local build / `(devel)` build の compile-time source checkout replace
4. source checkout が見つからなければ invalid pseudo-version を書かず、`GOM_TOOLCHAIN_ROOT` または released binary を案内するエラー

方針は [decision](../decisions/2026-11-30-local-toolchain-bootstrap.md)、user-visible contract は spec §12 に記録した。公開済み release binary の versioned require 解決は変えていない。

## 検証

- red: 上記の offline smoke が未修正 HEAD で失敗
- green: `go test ./cmd/gom -run TestLocalDevelopmentBinaryRunAndInitOffline -count=1`
  - repo 内で `go build` した unpublished local binary を使う
  - `GOPROXY=off`、`GOSUMDB=off`、`GOWORK=off`、空の `GOMODCACHE`
  - module 外 `gom run` が `offline` を出力し、scratch `go.mod` を残さない
  - 同じ binary で `gom init` が offline に成功する
- unit: `go test ./cmd/gom -run TestModuleProxyToolchainBuildIdentity -count=1`
  - proxy release build、VCS-stamped pseudo-version、`(devel)` の判別を固定

## 残件

- `-trimpath` や checkout 移動で compile-time source path が失われた local binary では自動 replace できない。これは仕様どおり `GOM_TOOLCHAIN_ROOT` を要求する。実害が出たら binary-adjacent config や install-time root embedding を別途検討する
- 実際の release proxy smoke は初回 toolchain release がないと実行できない。lane H の release 準備対象に残す
