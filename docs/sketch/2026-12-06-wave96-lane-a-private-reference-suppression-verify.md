# wave96 lane A 検証: private参照public draft抑止

- 目的: private typeを参照するpublic type draftでinvalidな`.gomi`を書かない
- 検証日: 2026-12-06

## 実装

`gom info`は、新しく公開面へ出すtype declarationがprivate claimで隠れた同package typeを参照するとき、そのpublic declarationをdraftへ出さずW0007で警告する。warningは`member`と`reference`をstructured dataに持つ。authorは参照先をpublic/abstract interface memberとして公開するか、参照する側をexplicit private claimで隠す。auto-privateや依存closureの自動公開はしない。

## 検証

`Hidden`へdurable private claimを持ち、`ExposedHidden Hidden`を持つ`Exposed`を実装したfixtureで確認した。

- W0007が`member=Exposed` / `reference=Hidden`で出る
- 生成`.gomi`は`//gom:private type Hidden`を残すが`type Exposed =`を出さない
- そのため生成直後の`.gomi`自体がE0201になる状態を避ける

## 完了前確認

実施: `gofmt -l .`空、`go vet ./...`、`go test ./...`、`sh scripts/check-sumtype.sh`、`sh scripts/check-staticcheck.sh`。
