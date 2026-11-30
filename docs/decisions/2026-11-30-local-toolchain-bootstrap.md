# local development binary の toolchain bootstrap は source checkout replace にする

- 状態: 採用（prototype 検証済み）
- 日付: 2026-11-30

## 文脈

module 外 `gom run` の scratch module と `gom init` は、generated code が import する `github.com/podhmo/gom/rt` / stdlib を解決するため `require github.com/podhmo/gom` を書く。[module-external-run-init](2026-11-27-module-external-run-init.md) は release build で build info の module version、開発版で source checkout replace を使う方針だった。

Go 1.27 の local module build は `(devel)` ではなく VCS 由来の pseudo-version（例: `v0.0.0-20261130065950-7cb46f534ebf`）を build info に持つ。これを release version と誤認すると、未 publish commit を module proxy へ引きに行き、offline では `go mod download` が失敗する。

## 決定

toolchain dependency の version 解決は次の順とする。

1. `GOM_TOOLCHAIN_ROOT` があれば、その `github.com/podhmo/gom` checkout への `require v0.0.0` + local `replace` を使う。offline / vendor / test ではこの明示指定を正にする
2. build info が `github.com/podhmo/gom` 系 module pathと非 `(devel)` versionを持ち、かつ VCS stamp を持たない場合は、module proxy 経由で取得された binary とみなしてその version を `require` に使う。公開済み release の versioned require 解決は変えない
3. VCS stamp 付き local build、または `(devel)` build では versioned require を使わず、compile-time source path から辿れる checkout への `require v0.0.0` + local `replace` を使う
4. compile-time source path が移動済み・削除済み、または `-trimpath` 等で失われていれば、無効な pseudo-version を書かずに失敗し、`GOM_TOOLCHAIN_ROOT` または released binary の利用を案内する

`go install github.com/podhmo/gom/cmd/gom@vX.Y.Z` のような proxy build には VCS stamp がないことを release / local の判別に使う。pseudo-version 文字列の形だけで release かどうかを推測しない — proxy 経由で intentional に pseudo-version を install した場合は、その version を使える。

## 却下した形

- build info の version を常に `require` へ写す: local build の未 publish pseudo-version を proxy へ解決しに行く
- pseudo-version 文字列を常に拒否する: proxy 経由で明示 install された pseudo-version まで使えなくする
- binary に `rt` / stdlib を埋め込んで module 解決をやめる: toolchain artifact と runtime package の版ズレ診断、Go build cache、vendor / replace の通常規則から外れる

## 影響

`gom run` / `gom init` のユーザー可視契約は spec §12 に記載する。既存 project 内での module resolution、公開済み release binary の versioned require、local `replace` を持つ project の扱いは変えない。

検証記録: [wave67 lane F](../sketch/2026-11-30-wave67-lane-f-local-bootstrap-verify.md)。
