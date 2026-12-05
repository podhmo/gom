# wave94 lane A 検証: PR CIでtest result cacheを有効化する

- 目的: PR CIではouter `go test`の`-count=1`を外してtest result cacheを使い、main pushではrace/schedule auditとして`-count=1`を残す
- 関連: [ci-test-cache-race-boundary](../decisions/2026-12-05-ci-test-cache-race-boundary.md)、wave93 lane B input tracking
- 検証日: 2026-12-05

## 結果

`.github/workflows/ci.yml`のroot module test shardをPR/mainで分岐させた。pull_requestでは`go test -race -vet=off`を使い、pushでは従来どおり`go test -race -count=1 -vet=off`を使う。workflow commentも、child-process input trackingが未整備だった時代のstaleなopen question説明から、wave93 lane Bのtrackingを根拠にした現行説明へ更新した。

## 検証

- `python3`のYAML parserで`.github/workflows/ci.yml`を読み込み、syntax errorがないことを確認
- `go test -race -vet=off ./internal/goimport`を2回実行し、1回目は`3.393s`、2回目は`ok ... (cached)`になることを確認

このlane自体はstacked PRの途中branchをbaseにしているため、GitHub Actionsの`pull_request branches: [main]`条件では新しいPR側commandをこのPR上では実行できない。cache hit/missの実CI確認は、下位lane merge後にbaseがmainへretargetされた時点のCIで行う必要がある。

## 残件

- CI実走でのcache hit/miss確認（base retarget後）。workflow変更自体は入っているが、このlaneの chained PR では対象外イベントとなる
