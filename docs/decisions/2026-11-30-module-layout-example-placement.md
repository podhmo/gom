# module boundary example は examples に project-template 型で置く

- 状態: 採用
- 日付: 2026-11-30

## 文脈

external module から使う library package は `.gomi` だけでなく generated `.go` も publish artifact にする。既存 examples は main module 内 CLI、tutorial は generated output ignore、testdata/multifile は regression fixture であり、利用者が真似る module publish layout がなかった。

## 決定

user-facing な module boundary example は `examples` に 1 つだけ project-template 型で置く。初版の scope は publishable Gom library（`.gomi` + committed generated `.go`）、Gom consumer module、handwritten Go consumer module、最小 `@extern` shim に限定する。third-party dependency と multi-package Gom application は初版に入れない。`testdata/multifile` は compiler regression fixture として残し、documentation の正にしない。

## 理由

- examples は README・layout・build/run 手順を示せる唯一の user-facing 場所であり、generated `.go` commit の意味を実物で示せる
- tutorial は generated output ignore 前提の言語ツアーなので、publish artifact を commit する layout と矛盾する
- testdata は compiler behavior の regression には適するが、module publish 方針の説明を置く場所ではない
- third-party dependency や multi-package application を混ぜると external module publish という主題がぼける

調査記録: [wave64 lane F](../sketch/2026-11-30-wave64-lane-f-library-example-verify.md)。
