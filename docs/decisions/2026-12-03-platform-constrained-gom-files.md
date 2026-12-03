# platform 条件付き `.gom` ファイル名は unsupported とし、platform 固有処理は Go 側へ書くよう導く

- 状態: 採用・実装済み（wave79 lane B）
- 日付: 2026-12-03

## Problem

Go では `foo_linux.go` のようなファイル名 suffix が build constraint として働く。Gom は `.gom` を同名の `.go` へ生成するため、`value_linux.gom` は `value_linux.go` になり、Go 側では GOOS 条件付きファイルになる。一方 Gom compiler は `.gom` ファイル名を constraint として解釈せず、direct sibling をすべて無条件に1つの package unit へ入れる。

prototype でこの齟齬を2方向から確認した。

1. `value_linux.gom` と `value_windows.gom` が同名 binder `value` を持つとき、Go なら platform ごとに排他で問題ないが、Gom は両方を同一 scope に入れて E0202 duplicate definition になる。意図的な platform 別実装を書けない。
2. `value_linux.gom` だけが `value` を定義し `main.gom` が参照するとき、linux では compile が通るが、生成済み package を `GOOS=windows go build` すると `value_linux.go` が外れて undefined になる。Gom compiler は windows 非対応を検出できない。

wave62 lane A で `gom fix` は direct sibling `.gom` を name resolution にだけ含めたが、build tag 付き sibling の解釈は未決のままだった。

## 前提: platform 固有処理は Gom で書くものではない

[why.md](../why.md) と [idiomatic-gom](../../skills/idiomatic-gom/references/go-boundary.md) の layered 構造では、OS・framework・resource lifecycle は Go 側に残し、Gom は decision core を持つ。platform 固有の処理はまさに OS/platform 層の関心事であり、そもそも Gom で書きたい状況はほぼない — Go で書く内容である。したがってこの問題は「Gom で conditional compilation をどう support するか」ではなく、「誤って `.gom` で platform 分岐しようとした利用者を、正しい Go 側の書き方へどう導くか」である。

## Decision

platform 条件付きの `.gom` ファイル名（`_GOOS` / `_GOARCH` / `_GOOS_GOARCH` suffix）は **unsupported とし、compiler が診断で拒否する** 方向を採用する。wave79 lane Bで実装済み（[検証](../sketch/2026-12-03-wave79-lane-b-build-tag-reject-verify.md)）。

診断は単なる拒否ではなく、**「platform 固有の実装は Go で書く」というメッセージと、そのやり方のリファレンスを示す** ものにする。正しい書き方は既に存在し、検証済みである:

1. `.gom` 側には `@extern fn`（または `@extern let`）で platform independent なシグネチャだけを書く
2. 実装は同じ package の手書き `*_linux.go` / `*_windows.go` などに書く。build constraint は Go ファイル側の自由であり、Go toolchain が正しく解釈する
3. `.gomi` には通常どおりシグネチャが出るため、依存側は platform を意識せず使える
4. 対応していない platform では `go build` が backing 未定義を報告する — platform coverage の検査は Go toolchain の責務であり、それが正しい境界

`gom fix` の write allowlist と name resolution scope は現行のまま広げない。constraint-aware な filtering を `gom fix` だけへ入れることもしない。

## 検証済みの代替パターン

wave78 lane T の probe（[検証レポート](../sketch/2026-12-03-wave78-lane-t-build-tag-boundary-verify.md)）で確認:

- dependency package `plat` が `@extern fn platform_value () -> Int` を `.gom` に持ち、`plat.gomi` にそのまま export される。backing は `value_linux.go` / `value_windows.go` に `PlatformValue` として手書きする
- `GOOS=linux` / `GOOS=windows` の `go build` はともに pass。`GOOS=darwin` では `undefined: PlatformValue` — backing 未対応 platform が Go compile で正しく検出される
- generated witness（`var _ func(struct{}) int64 = PlatformValue`）により、参照されない backing の drift も同じ境界で検出される

## 採らなかった案

- **compiler 全体を constraint-aware にする**: platform dependent `.gomi`、cross-compile 時の再 compile、cache key、multi-config editing の再設計が必要。そもそも platform 固有処理を Gom で書く需要自体が弱く、cost に見合わない
- **`gom fix` だけ active sibling を filter する**: build/check との不整合が残り、片側だけで見る composition が実際の Go build と一致しない
- **現状維持（全 sibling を無条件で見る）**: probe のとおり、Go 出力との意味論が壊れているのに診断が出ない

## Verification

wave78 lane Tのprototype。詳細は [検証レポート](../sketch/2026-12-03-wave78-lane-t-build-tag-boundary-verify.md)。
