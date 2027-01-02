# `gom run`のfile inputはrun package member指定でありcompile unitはpackage directory

- 状態: 採用（wave121 lane B prototype、[検証](../sketch/2027-01-02-wave121-lane-b-gom-run-file-input-verify.md)）
- 日付: 2027-01-02
- Supersedes: [module-local-transitive-emit](2026-11-26-module-local-transitive-emit.md) のうち「利用者が既に入力した dir は dependency expansion で広げない。file 単位入力の意味を変えない」という `gom run` の same-directory sibling 取り扱い

## 文脈

`gom run`は利用者が指定した`.gom`だけをcompile対象にしていた一方、生成`.go`をソース隣へ書き、linkはそのdirectory全体へ`go build`していた。このため、`probe.gom`だけを指定した実行でも、以前に生成された兄弟`main.go`がlinkへ混ざり、`main redeclared`のようなGo側errorとして現れた。Goのfile-list modeを知っている利用者には、未指定fileをlinkしない挙動に見えるため分かりにくい。

一方、Gomでは1 directory = 1 Gom package = 1 Go packageである。同じdirectoryの`.gom`はtop-level scopeを共有し、handwritten Go shimやbuild constraint付きGo fileもそのGo packageの一部になりうる。Goのfile-list modeを真似て指定したgenerated `.go`だけをlinkすると、`@extern`のbacking shimを持つ普通のpackageがfile inputから動かなくなる。handwritten Go fileだけを残してgenerated siblingを除外するhybridも、build tagsやcgo/assemblyを含むpackage構成を file list で再構成する必要があり、directory identityを曖昧にする。

## 決定

`gom run`のfile inputは「run packageの1 memberを指定してpackage directoryを選ぶ」操作とし、Goのfile-list modeにはしない。1つのpackageには`fn main`が高々1つなので、fileごとのentry point選択は存在しない。

1. `gom run`はcompile前に、run package directoryのdirect child `.gom`をcompile unitへ補完する。利用者がdirectoryを指定した場合は従来どおり全直接childが最初から入るため挙動は変わらない。
2. 補完されたsiblingはdriver-added inputとしてcompileし、generated `.go`もソース隣へ出力する。`helper.gom`を指定しても同じpackageの`fn main`を実行する。`package main` gateは従来どおり利用者が明示したinputのproduction outputに適用し、`_test.gom`だけを指定した場合はdriver-added siblingで実行可能へ格上げしない。
3. linkは従来どおりrun package directory全体へ行う。handwritten Go shim、build constraint付きGo file、その他のGo package構成はGo toolchainへ委ねる。
4. `gom build`の入力解釈は変えない。module-local dependency expansion、scratch module、generated `.go`をソース隣へ書くpublish artifact modelも変えない。
5. 独立したprobeを置く場合は、別の`.gom`と同じdirectoryへ置かず、probeごとのdirectoryへ分ける。同じdirectoryに複数の`fn main`や衝突するtop-level名がある場合、それはlateなgenerated-Go link errorではなく、通常のGom package compile errorとして報告される。

## 理由

compile unitとlink unitを同じpackage directoryへ揃えると、`main.gom`が`helper.gom`の宣言を使う通常のmulti-file packageで`gom run main.gom`が動く。同時に、独立probeの衝突はGo linkerの偶然ではなく、shared top-level scopeを持つGom packageのcompile errorとして説明できる。

file-list linkを採らないのは、Gomのfile inputだけではGo package全体を表せないためである。`gom run`は`.gom`入力しか受け取らず、利用者がhandwritten `.go`をfile listへ追加する経路がない。generated fileだけをlinkするmodeは`@extern` shimを持つpackageを壊し、handwritten fileを暗黙に残すmodeは「何がlink unitか」をさらに分かりにくくする。

## 却下案

- **Go-style file-list linkにする**: generated `.go`だけをlinkするとhandwritten shimやbuild constraint付きfileを落とす。`.gom`だけのCLI入力では完全なGo packageを表せない
- **handwritten Go fileだけをfile listへ追加する**: generated siblingの除外規則、build tag評価、cgo/assembly、test fileの扱いをcmd/gom側で再実装する。probe用途のために1 directory = 1 packageのmodelを複雑にする
- **file inputに未指定siblingがある場合はrejectする**: compile/linkのずれは消えるが、multi-file packageの`gom run main.gom`まで使えない。directory-firstの利便性より制限が強い
- **file inputをentry file指定として扱う**: 1 directory = 1 packageで`fn main`はpackage全体で高々1つなので、選択できるentry fileが存在しない。helper fileとmain fileを区別しても実行意味は変わらず、制限だけが増える
- **directory-firstのdocsだけにする**: 現状のcompile unitとlink unitのずれは残り、generated siblingが存在するかどうかで成功/失敗が変わる。挙動をpackage modelへ揃えるほうが説明できる

## 影響

- `gom run main.gom`は、同じdirectoryの`helper.gom`が提供するtop-level宣言を解決できる。`helper.go`も同じrunで生成される
- `gom run helper.gom`も同じpackageの`fn main`を実行する。file inputはpackage memberを選ぶ指定であり、memberごとのentry pointではない
- `gom run probe.gom`は独立probeを隔離しない。同じdirectoryに別の`fn main`を持つ`main.gom`がある場合はE0202などのcompile errorになる。probeは専用directoryへ置く
- `gom run .`やdirectory指定は従来どおりである
- `gom build FILE`は引き続き指定inputだけをemit対象にする。`gom run`だけがlinkのためにpackage completeになる

## 検証観点

- file inputで sibling declarationを参照できる
- sibling `.gom`のgenerated outputがrunと同じinvocationで書かれる
- helper file inputからpackageの`fn main`を実行できる
- `_test.gom`だけのfile inputはdriver-added siblingで実行可能へ格上げされない
- 独立probeのduplicate mainがGo link errorではなくGom compile diagnosticになる
- handwritten Go siblingを含むpackageのlinkが従来どおりGo toolchainへ残る
