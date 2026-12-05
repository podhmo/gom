# wave96 lane B 検証: `--repair-private`

- 目的: stale exact private claimをexplicit opt-inでcanonical replacementへ更新し、public draft復帰を抑える
- 検証日: 2026-12-06

## 実装

`gom info --repair-private`を追加した。flag付きrunでは、prior exact `//gom:private <declaration>`がimplementation driftで stale になったmemberについて、public declarationを出さず、現在のcanonical declarationを持つexact claimへ更新する。repair対象はW0005で`repaired to the current canonical declaration`としてreportする。既定の`gom info`、W0006、新規member、durable type claimの挙動は変えない。

## 検証

`fn helper (x: Int) -> Int`のprior exact claimを持ち、implementationを`fn helper (y: Int) -> Int`へ変えたfixtureで確認した。

- 通常run（既存テスト）: W0005を出し、public declarationへ戻る
- `--repair-private` run（`TestInfoRepairPrivateUpdatesStaleExactClaim`）: W0005 repair reportを出し、`//gom:private fn helper (y: Int) -> Int`へ更新され、public declarationは出ない

## 完了前確認

実施: `gofmt -l .`空、`go vet ./...`、`go test ./...`、`sh scripts/check-sumtype.sh`、`sh scripts/check-staticcheck.sh`。
