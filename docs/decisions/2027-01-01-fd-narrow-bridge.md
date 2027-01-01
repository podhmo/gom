# `os.File.Fd`だけをsmall integer handleとして公開するnarrow bridge

- 状態: 採用（wave120 lane B prototype、[検証](../sketch/2027-01-01-wave120-lane-b-fd-narrow-bridge-verify.md)）
- 日付: 2027-01-01

## 文脈

raw terminalを`/dev/tty`やstdin中心に構成する形では、`golang.org/x/term`系APIが要求するfdへ進む必要がある。`syscall.Stdin`はLinuxでは`int`として見えるが、`os.Stdin.Fd()`はGoの`uintptr` resultを返すため、現行の写像では`result 0: uintptr is not supported yet`でhiddenになりE0501になる。一方、`syscall.Open`が要求するpermissionは`uint32`であり、fd取得とfile-mode bridgeは分けられる。

Gomは`uint16` / `uint32` / `uintptr`を一般公開しない。`uintptr`をそのまま公開するとpointer-sized integer、unsafe相当のbit操作、fd以外のhandle需要まで同じ面で受けることになる。wave120 lane Bのscopeはfd取得だけである。

## 決定

`os.File.Fd`だけを例外的なnarrow bridgeとして公開する。

1. 対象は`os` packageの`File` receiverに宣言された`Fd` methodで、引数なし・戻り値がちょうど1個の`uintptr`というshapeに限る。他のpackageやreceiverにある同名`Fd` method、他の`uintptr`を含む関数・method・変数には適用しない。
2. Gom viewは`-> Int`とする。ここでの`Int`はfd要求APIへ渡すsmall integer handleの表現であり、fd値への算術や大小比較を意味上の操作として認めるものではない。
3. raw Go viewはcompiler内部だけの`Go.Uintptr`で保持し、lowerは既存の数値変換規則で`uintptr`から`int64`（`Int`の正規表現）への変換を置く。`Go.Uintptr`はsource typeとして綴れず、extern signatureにも書けない。
4. `os.File.Fd`が返すdescriptor / handleはborrowed valueとする。呼び出し側はそれをcloseせず、`File`のcloseやfinalizer後に使わない。platform依存の挙動（deadlineやWindows handleの扱いを含む）はGoの`os.File.Fd` contractに従う。
5. `syscall.Open`のfile-mode bridge、general `uintptr` / `uint32`公開、unsafe相当の公開は入れない。

## 理由

fdを受け取るGo APIはGom側では通常`int` parameterとして`Int`へ写像される。`Fd` resultを`Int`へ読むと、`x/term`系や`syscall.Dup`のようなfdを整数で受け取るAPIへ追加の専用conversion surfaceなしで接続できる。`Int`が`int64`で表現されるため、machine-widthの`uintptr`値は少なくともbit containerとしては64bit環境でround-tripでき、32bit環境では値域を失わず保持できる。fdは通常小さい非負整数なので、整数変換の符号差は実用上の意味を持たない。

対象を`os.File.Fd`のexact shapeへ限定すると、general `uintptr`の意味論を決めずに観測済み需要だけを通せる。`Fd`の所有権とplatform差はGo側contractとして既に明確で、Gomが独自のsafe abstractionを装わずに済む。

## 却下案

- **general `uintptr`を公開する**: fd以外のpointer-sized integer需要まで受け、unsafe相当のbit操作へ近づく。wave120 lane Bのscope外
- **`Go.Uintptr`を`Go.Int`と同じboundary-only scalarとして公開する**: 型を綴れる時点でgeneral exposureになる。今回はraw lowering viewだけを内部へ置き、source surfaceへ出さない
- **専用のopaque `Fd`型を導入する**: 所有権や算術禁止を型で表せる一方、`int`を要求する既存Go APIへ渡すconversion規則、表示、equality、boundary写像を新設する必要がある。fd取得だけのprototypeとしては重い
- **`Fd`という名前のmethod全般をbridgeする**: 同名methodがfd以外の`uintptr`を返す余地を残す。exactly `os.File.Fd`へ限定する
- **`syscall.Open`まで同時に通す**: permissionの`uint32`はfdではなく、file-modeの意味論とbitflag設計が必要になる。別laneで判断する

## 影響

利用者から見える変更は`os.File.Fd`がE0501にならず`Int`を返すことだけである。既存の`uint16` / `uint32` / `uintptr`非公開規則は変えない。生成コードでは`Fd`呼び出し結果を一度`int64`へ変換し、raw `int`を要求するGo APIとの境界では通常どおり`int`へ変換する。

## 検証観点

- `os.Stdin.Fd ()`と`Ptr os.File` receiverの`f.Fd ()`が`Int`としてtypecheckする
- `Fd` resultが`syscall.Dup`のようなraw `int` parameterへ渡せる
- 生成Goで`uintptr` resultから`int64`、raw `int` boundaryで`int`への明示変換が出る
- `unsafe.Sizeof`のような他の`uintptr` resultと、`syscall.Open`の`uint32` permissionはhiddenのままである
