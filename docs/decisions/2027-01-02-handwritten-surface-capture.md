# handwritten additive surfaceにmethodとtype/callable shapeを載せる

- 状態: 採用（wave125 lane A prototype、[検証](../sketch/2027-01-02-wave125-lane-a-handwritten-surface-verify.md)）
- 日付: 2027-01-02
- Supersedes: [generated Go reparseを`gom surface -check-generated`のintegration oracleにする](2026-12-30-go-surface-reparse-oracle.md) のうち、handwritten additiveをexported package-level symbolのpresenceだけに限定する部分

## 文脈

wave124 lane Aのauditで、現行の`origin=handwritten` rowはexported package-level symbolのadded / removedだけしか表せず、handwritten exported method、exported typeのfield/interface shape、function / method signatureの変更が`gom surface diff -include-handwritten`へ出ないことを確認した。stdlibの`List.Head` / `Result.Unwrap`のようなGo consumer向けmethodや、`Result.Value` / `Option_Some.V0`のようなrepresentation detailはpublic reviewに必要なfactである。

wave125 lane Aのscopeは、ASTベースのexported handwritten methodとreceiver owner join、exported type/callable shape captureに限る。unexported symbolのwholesale scan、全build configuration網羅、Go type checkerへの完全移行、handwritten-only Go package対応は入れない。

## 決定

`gom surface -check-generated`のhandwritten additive scanを次へ拡張する。

- package-level exported function / type / variable / constantは従来どおり`kind=member`、`origin=handwritten`で出す
- exported owner typeをreceiverに持つexported methodも`kind=member`、`member_kind=method`、`origin=handwritten`で出す。receiver base ownerは`owner.go`へ、receiver spellingはphysical oracleと同じ正規化形を`go.method.receiver`へ入れる。pointerは保持し、generic receiver instantiationはowner joinと同じくbase type `T`へ正規化する
- unexported method、およびunexported owner typeのmethodはtop-level additive rowへ入れない
- exported type rowの`logical.type`にはAST renderしたtype shapeを入れる。record fieldやinterface methodのうちunexportedなものはtop-level rowへは出さないが、type shape内部のrepresentation detailとしては保持する。type parameterは`logical.type_params`へ宣言順で入れる
- exported function / method rowの`logical.type`にはAST renderしたcallable signatureを入れる。method signatureにはreceiverを含めない
- AST renderはGo sourceとして再emitするための正ではなく、surface comparison用のdeterministicな文字列とする。`go/printer`出力のlayout差とmulti-line trailing commaはcomparison stringへ入れないよう正規化するが、canonical type identityやimport qualifier解決は行わない
- build constraintはcurrent build contextの`go/build.Context.MatchFile`で評価し、現在のbuildでinactiveなfileはscanしない。multi-GOOS / multi-tag surfaceの統合はしない

handwritten methodのdiff identityはownerを含めて`member:method:go:<owner>.<name>`とする。Gom declarationを持たないmethodをmethod nameだけでkeyにすると、同一package内の別ownerにある同名methodを区別できないためである。`origin=handwritten` rowはpartial scanのままなので、diffでは引き続き`-include-handwritten`指定時だけ比較する。

## 理由

exported methodとsignature/type shapeは、Go consumerまたはGom generated codeとのboundaryで実際にvisibleなpublic factである。これをpresenceだけのrowへ載せると、破壊的変更のreview以前にsurface inventoryがfactを落とす。AST renderなら、generated in-memory sourceとhandwritten Goを無理に1つのtypecheck packageへ合成せず、主要なgapを小さいimplementationで閉じられる。

unexported symbolはfirst-party shimでは意図的なimplementation detailが多い。一方、exported recordのunexported fieldやinterface sealing methodはrepresentation contractの説明に必要なので、top-level symbolとしてではなくtype shapeの内部detailとして残す。

## 却下案

- **unexported symbolをwholesale scanする**: backing/helper churnをpublic surface reviewへ混ぜる
- **全build configurationを1つのinventoryへ入れる**: GOOS / GOARCH / custom tagごとのidentityとdiff意味論が必要になり、current package inventoryのscopeを超える
- **初回から`go/types`でcanonical joinする**: generated in-memory sourceとhandwritten sourceの合成、external dependency import、generic instantiation表示まで必要になる。AST renderのnoiseが実害になった時点で別decisionとする
- **handwritten-only Go packageを同じinventoryへ入れる**: `gom surface`の入力modelは1つのGom package unitであり、Go-only package対応は別decisionとする
- **methodをownerなしのmethod nameだけでkeyにする**: 同名methodが別ownerへあるとduplicate keyになり、receiver owner誤りをadded / removedとして見えなくする

## 影響

`gom surface -check-generated`の`gom.surface.v1` outputへ、handwritten method rowとhandwritten function/type rowのadditiveな`logical` fieldが増える。schema versioningルール上はadditive optional fieldであり、consumerは未知fieldを無視できる。`gom surface diff`のdefault比較対象は変わらず、`-include-handwritten`指定時にだけこれらのrowを比較する。

## 検証観点

- handwritten method追加、receiver owner誤り、exported function arity変更、exported record field変更が`gom surface diff -include-handwritten`へ出る
- exported methodだけが出て、unexported methodとunexported ownerのmethodは出ない
- type shapeにstruct field、interface method、type parameterが出る
- current build contextでinactiveなfileは出ない
- generated / extern backing / inventory-owned symbolはadditive rowへ重複計上されない
