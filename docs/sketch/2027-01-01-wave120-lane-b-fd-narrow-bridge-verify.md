# wave120 lane B: fd narrow bridge検証

- 日付: 2027-01-01
- 対象: `FD-NARROW-BRIDGE-1`
- decision: [fd-narrow-bridge](../decisions/2027-01-01-fd-narrow-bridge.md)

## red確認

実装前にpositive fixture `testdata/spec/ok_go_file_fd.gom`を追加し、期待を空診断として実行した。既存compilerでは`os.Stdin.Fd ()`と`Ptr os.File` receiver経由の`f.Fd ()`が3箇所ともE0501でredだった。

```text
Go symbol `os.Fd` is not exposed: result 0: uintptr is not supported yet
```

確認コマンド:

```sh
go test ./internal/build -run 'TestSpec/ok_go_file_fd' -count=1  # red
```

## 実装

`os.File.Fd`のexact shapeだけを例外写像するnarrow bridgeを追加した。対象は`os` packageの`File` receiverに宣言された`Fd`で、引数なし・結果ちょうど1個の`uintptr`・hidden理由が`uintptr`非対応のものに限る。

Gom signatureは` -> Int`、raw lowering signatureはcompiler-internalな`Go.Uintptr`とする。`Go.Uintptr`はresolver / type environmentへ登録せず、source typeやextern signatureからは綴れない。lowerはこのraw typeをnumeric conversion入力としてだけ認める。

一般の`uintptr`写像、`uint16` / `uint32`公開、`syscall.Open`のfile-mode bridge、unsafe相当の公開は変更していない。

## 検証

### compiler fixture

`testdata/spec/ok_go_file_fd.gom`はpass。確認した形は次のとおり。

- `os.Stdin.Fd ()`が`Int`としてtypecheckする
- `Ptr os.File` receiverの`f.Fd ()`が`Int`としてtypecheckする
- `Fd` resultをraw `int` parameterを持つGo fixture `goiface.UseFD`へ渡せる
- bound method value `let fd = os.Stdin.Fd`経由でも同じbridgeが効く

`internal/goimport`のunit testでは、method signatureが` -> Int`、raw `GoSig` resultが`Go.Uintptr`であることを確認した。同じtestで`unsafe.Sizeof`の`uintptr` resultと`syscall.Open`の`uint32` permissionがhiddenのままであることも確認した。

### 生成コード

`testdata/golden/go_file_fd.gom`のgenerated Goで、`uintptr` resultを`Int`の`int64`表現へ変換し、raw `int` boundaryで`int`へ戻す形を確認した。

```go
tmp3 := f.Fd()
tmp4 := int64(tmp3)
tmp5 := int(tmp4)
tmp6 := goiface.UseFD(tmp5)
```

scratch moduleでfixtureを`package main`へ写して`gom build`し、生成Goを`go test ./...`でcompileしたところpassした。

### repo checks

```sh
gofmt -l .                    # 出力なし
git diff --check              # pass
go vet ./...                  # pass
sh scripts/check-sumtype.sh   # pass
go test ./...                 # pass
```

## scope確認

- general `uintptr`は公開していない
- `syscall.Open`の`uint32` permissionはhiddenのまま
- unsafe相当の公開はない
- fd値の所有権・close禁止・finalizer / platform差はGoの`os.File.Fd` contractに従う
