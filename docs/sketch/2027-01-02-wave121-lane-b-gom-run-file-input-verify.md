# wave121 lane B: `gom run` file input / probe UX検証

- 日付: 2027-01-02
- 対象: `GOMRUN-FILE-INPUT-1`
- decision: [gom-run-file-input-package-unit](../decisions/2027-01-02-gom-run-file-input-package-unit.md)

## red確認

実装前に次の2テストを追加し、`go test ./cmd/gom -run 'TestRunFileInput' -count=1`でredを確認した。

- `TestRunFileInputCompilesPackageSiblings`: `main.gom`がsibling `helper.gom`の`helper`を使うと、file input側だけがcompile対象なのでE0201 `undefined name helper`で失敗した
- `TestRunFileInputProbeSiblingIsNotFileListMode`: generated `main.go`がない状態では`gom run probe.gom`が成功し、probeをfile-list modeのように隔離して見せた。generated siblingがある状態では従来はlink時のGo側errorになりうる

後者はprobe UXの状態依存を固定するため、テストではgenerated marker付き`main.go`を事前に置き、修正後はGo link errorではなくGom compile diagnostic E0202を期待する形にした。

## 実装とdecision

`gom run`だけ、compile前にrun package directory直下の未指定`.gom` siblingをdriver-added inputとしてcompile unitへ補完するようにした。linkは従来どおりdirectory全体である。file inputはGo-style file-list modeではなく、run packageの1 memberを指定してpackage directoryを選ぶ操作とdecisionした。

`helper.gom`を指定した場合も同じpackageの`fn main`を実行する。1 directory = 1 packageでは`fn main`はpackage全体で高々1つなので、fileごとのentry point選択は存在しない。driver-added siblingは`_test.gom`だけを明示入力した場合の`package main` gateへ使わず、test-only inputをproduction executableへ格上げしない。

`gom build`、module-local dependency expansion、scratch module、generated `.go`をソース隣へ書くpublish artifact modelは変えていない。

## 検証

追加した対象テストはすべてpass。

```sh
go test ./cmd/gom -run 'TestRunFileInput|TestRunTestOnlyFileInput' -count=1
```

確認した挙動:

- `gom run main.gom`がsibling `helper.gom`の宣言を解決し、実行結果`42`を返す
- `helper.go`が同じinvocationで生成される
- `gom run helper.gom`も同じpackageの`fn main`を実行する
- generated `main.go`が残っていても、独立probeのduplicate `fn main`はlateなGo link errorではなくE0202として報告される
- `_test.gom`だけを指定した場合はdriver-added siblingのmainで実行可能へ格上げされない
- handwritten Go siblingを含むlinkは従来どおりGo toolchainがdirectory全体を見る。既存の`TestRunBuildErrorFoldsSpan`がこの経路をregression coverageとして持つ

repo checksもpass。

```sh
gofmt -l .                    # 出力なし
git diff --check              # pass
go vet ./...                  # pass
sh scripts/check-sumtype.sh   # pass
go test ./...                 # pass
go generate ./internal/tool/decisionsdoc # decisions index更新、PASS
```

## 残件

なし。`gom build`のfile input意味、file-list link mode、probe専用の新しいlink設計は採用しなかった。
