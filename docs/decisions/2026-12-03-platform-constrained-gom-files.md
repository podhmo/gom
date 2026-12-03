# platform 条件付き `.gom` ファイル名は unsupported とし、`gom fix` の sibling scope は広げない

- 状態: 採用
- 日付: 2026-12-03

## Problem

Go では `foo_linux.go` のようなファイル名 suffix が build constraint として働く。Gom は `.gom` を同名の `.go` へ生成するため、`value_linux.gom` は `value_linux.go` になり、Go 側では GOOS 条件付きファイルになる。一方 Gom compiler は `.gom` ファイル名を constraint として解釈せず、direct sibling をすべて無条件に1つの package unit へ入れる。

prototype でこの齟齬を2方向から確認した。

1. `value_linux.gom` と `value_windows.gom` が同名 binder `value` を持つとき、Go なら platform ごとに排他で問題ないが、Gom は両方を同一 scope に入れて E0202 duplicate definition になる。意図的な platform 別実装を書けない。
2. `value_linux.gom` だけが `value` を定義し `main.gom` が参照するとき、linux では compile が通るが、生成済み package を `GOOS=windows go build` すると `value_linux.go` が外れて undefined になる。Gom compiler は windows 非対応を検出できない。

wave62 lane A で `gom fix` は direct sibling `.gom` を name resolution にだけ含めたが、build tag 付き sibling の解釈は未決のままだった。

## Decision

platform 条件付きの `.gom` ファイル名（`_GOOS` / `_GOARCH` / `_GOOS_GOARCH` suffix）は **unsupported とし、compiler が診断で拒否する** 方向を採用する。実装は後続 lane に分ける。

`gom fix` の write allowlist と name resolution scope は現行のまま広げない。constraint-aware な filtering を `gom fix` だけへ入れることもしない。

## 理由

正しく constraint を support するには `gom fix` だけの filtering では不十分で、compiler 全体の問題になる。

- `gom fix` だけ active file へ絞っても、`gom build` / `gom check` が全 sibling を見る以上、fix 適用後の package が compile できない齟齬が残る
- 逆に compiler 全体を GOOS/GOARCH ごとの compile unit へ変えると、package interface の正である `.gomi` が platform ごとに分岐する。dependency loading は単一 `.gomi` を読む設計であり、platform dependent interface は artifact 配置・依存解決・cache key の再設計を要する
- custom `//go:build` line は `.gom` から generated `.go` へコメントとして運ばれないため、実際に効く constraint はファイル名 suffix だけという半端な model になる

Gom の package を platform independent に保つ現行設計と矛盾しないよう、conditional compilation は v0.1/v1 scope 外とし、入口である constraint 付きファイル名を明示拒否する。silent に半分だけ動く状態より、利用者へ早期に分かる診断の方がよい。

需要が集まれば、platform dependent `.gomi` を含む conditional compilation の全体設計として別途検討する。

## 採らなかった案

- **compiler 全体を constraint-aware にする**: 正しい方向ではあるが、platform dependent `.gomi`、cross-compile 時の再 compile、`gom fix` の multi-config 編集意味論まで必要で大きい。v0.1 前に partial 実装を入れる価値に見合わない
- **`gom fix` だけ active sibling を filter する**: build/check との不整合を残し、linux で書いた fix が windows package composition を壊す multi-config 問題にも無力
- **現状維持（全 sibling を無条件で見る）**: probe のとおり、Go 出力との意味論が壊れているのに診断が出ない

## Verification

wave78 lane Tのprototype。詳細は [検証レポート](../sketch/2026-12-03-wave78-lane-t-build-tag-boundary-verify.md)。
