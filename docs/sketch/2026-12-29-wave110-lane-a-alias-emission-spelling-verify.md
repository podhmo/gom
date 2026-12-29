# wave110 lane A: non-generic alias emission spellingの検証

- 日付: 2026-12-29
- lane: wave110 lane A（non-generic aliasのpublic spellingをgenerated Goへ保持する）
- decision: [go-alias-emission-spelling](../decisions/2026-12-29-go-alias-emission-spelling.md)

## 採用案

imported Go named typeのcanonical identityはaliased targetのままとし、generated Go・診断表示・`.gomi` draftだけoptionalなemission spellingを使う。directに書かれたexported aliasはgeneric/non-genericを問わずそのspellingを保持し、target occurrenceはunexported/internal targetの場合だけ最初に見たpublic aliasへ寄せる。

aliasをcanonical identityへ昇格させる案は、Goのtransparent alias規則を壊すため不採用とした。public target occurrenceまでfirst aliasへ寄せる案は、`fs.FileMode`/`os.FileMode`のような併存spellingをimport順依存で書き換えるため不採用とした。

## red-first

`internal/goimport/session_test.go`のmodule fixtureへ次を先に追加した。

```go
package styleattr
type Attr struct{ Name string }

package style
import "example.test/dependency/internal/styleattr"
type Attr = styleattr.Attr
```

implementation前の`TestModuleInteropNonGenericAliasReexport`では、generated Goが`example.test/dependency/internal/styleattr`をimportし、関数`annotatedAttr` / `newAttr` / `targetAttr`へ`styleattr.Attr`を出力してredになった。これは外部moduleからcompileできないlaneの再現である。

`.gomi` draftにも同じ問題が残ることをimplementation中のprobeで確認し、interface draft assertionを追加して再度redを確認した。implementation前のdraftは次を出していた。

```gom
import go "example.test/dependency/internal/styleattr"
fn annotated_attr (a: styleattr.Attr) -> styleattr.Attr
```

## fixtureとidentity

`TestModuleInteropNonGenericAliasReexport`は次を固定する。

- generated Goは`style.Attr`を使い、`styleattr.Attr`を出さない
- generated Goを外部consumer moduleで`go test`するとpassする
- alias経由とtarget経由の値はGoで同じidentityとして比較できる
- `.gomi` draftは`style.Attr`を使い、`internal/styleattr`を出さない

`TestModuleSessionIdentity`は既存どおりpassし、`service.Alias = model.Value`とtarget occurrenceがload orderに関係なく同じGom型identityを持つことを確認した。`TestGoAliasSpellIsEmissionOnly`は、`Spell`が`types.Equal`へ影響せず、`WithArgs`でinstantiationをまたいでもemission spellingだけが保持されることを固定する。

## spelling境界のfixture更新

direct alias annotationを保持するようになったため、target-normalizedを前提にした既存期待を更新した。

- `fs.FileMode`をalias `os.FileMode`で綴ったsourceはgenerated GoとE0417/E0513表示でも`os.FileMode`を保持する
- `fs.DirEntry`をalias `os.DirEntry`で綴ったsourceはgenerated Goでも`os.DirEntry`を保持する
- extern宣言で`goiface.NetError`を綴った場合、declared type表示はそのalias spellingを保持する。produced Go signatureのhintはpublic target `net.Error`のままである

一方で、public target occurrenceをfirst aliasへglobal canonicalizationはしない。scannerが`os.FileMode`や`goiface.NetError`を見ただけでは、targetとして直接現れた`fs.FileMode`や`net.Error`のspellingを書き換えない。

実施コマンド:

```console
go test ./internal/build -run 'TestSpec/(E0417_go_conv_named_target|E0509_extern_nary_iface_elem|E0513_go_nil)$|TestGolden/(go_named_scalar_display|go_nil|iface_pair_views)$' -count=1 -update
go test ./internal/goimport ./internal/build ./internal/iface ./internal/types -count=1
```

結果: いずれもpass。

## 実mygo probe

実mygo `github.com/egoist/mygo@v1.0.0-beta.16`を使う一時moduleで、`style.Padding`の戻り値を`style.Attr`へ注釈する形を確認した。

```gom
import go "github.com/egoist/mygo/style"

fn padded_attr () -> style.Attr = style.Padding 8.0 12.0
```

`gom check` / `gom build`はpassし、生成Goは次のpublic spellingを出した。

```go
func paddedAttr(_ struct{}) style.Attr {
```

`go build ./...`もpassした。`gom info -o -`の`.gomi` draftも`internal/styleattr`ではなく次を出力した。

```gom
import go "github.com/egoist/mygo/style"
fn padded_attr () -> style.Attr
```

実施コマンド（probeディレクトリ内）:

```console
GOTOOLCHAIN=go1.27.5 /tmp/gom-wave110a check main.gom
GOTOOLCHAIN=go1.27.5 /tmp/gom-wave110a build main.gom
GOTOOLCHAIN=go1.27.5 go build ./...
GOTOOLCHAIN=go1.27.5 /tmp/gom-wave110a info -o - main.gom
```

結果: いずれもpass。probe binaryは`GOTOOLCHAIN=go1.27.5`でビルドした。通常の`go build`で作ったcompilerではexport data version mismatchがE0203として報告され、lane Aの挙動とは無関係だった。

## `.gomi` roundtrip

aliasを公開面に持つGom libraryを別moduleへ置き、`gom info`で生成した`.gomi`経由でconsumerをtypecheckする形も確認した。library側は次を出力した。

```gom
import go "github.com/egoist/mygo/style"
fn padded_attr () -> style.Attr
```

consumerでは同じ`style.Attr`注釈を持つ関数へ`lib.padded_attr ()`の結果を渡した。`gom check` / `gom build`と生成Goの`go build ./...`がpassし、`.gomi`に書いたpublic alias spellingがcanonical target identityへ戻り、direct alias annotationと同じ型として扱われることを確認した。生成Goはlibrary/consumer両方で`style.Attr`を使い、`internal/styleattr`をimportしなかった。

probe配置: `/tmp/gom-alias-roundtrip`。主な確認コマンド:

```console
cd /tmp/gom-alias-roundtrip/lib
GOTOOLCHAIN=go1.27.5 /tmp/gom-wave110a info -o lib.gomi lib.gom
GOTOOLCHAIN=go1.27.5 /tmp/gom-wave110a build lib.gom
cd /tmp/gom-alias-roundtrip/app
GOTOOLCHAIN=go1.27.5 /tmp/gom-wave110a check main.gom
GOTOOLCHAIN=go1.27.5 /tmp/gom-wave110a build main.gom
GOTOOLCHAIN=go1.27.5 go build ./...
```

## repo checks

最終確認:

```console
gofmt -l .
go vet ./...
go test ./...
```

結果: `gofmt`出力なし、vet/testともpass。
