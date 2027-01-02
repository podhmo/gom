# wave124 lane A handwritten additive surface coverage audit

- 日付: 2027-01-02
- lane: wave124 lane A
- 入力: [wave124 prompts](2027-01-02-wave124-prompts.md)、[wave115 lane B検証](2026-12-30-wave115-lane-b-reparse-oracle-verify.md)、[go-surface-diff decision](../decisions/2027-01-01-go-surface-diff-gate.md)
- 状態: audit完了。implementationはしない

## 結論

現行の`origin=handwritten` factsだけでは、handwritten shim/facadeを含むgenerated Go surface reviewには足りない。検出できるのはexported package-level symbolのadded / removedだけで、しかもsnapshot生成時に`-check-generated`、diff時に`-include-handwritten`の両方をopt-inした場合だけである。public APIになりうるhandwritten method、exported typeのfield/interface shape、関数やmethodのsignature変更は現在のdiffへ出ない。

優先度は次の順で評価する。

1. **handwritten methodとreceiver ownerの捕捉**: 採用価値あり。stdlibだけでも`List.Head` / `List.Tail` / `List.ToSlice` / `Result.Tag` / `Result.IsOk` / `Result.Unwrap`の6件がpublic surfaceなのにinventoryへ出ない
2. **exported type shapeとcallable signatureの捕捉**: 採用価値あり。stdlibのgenuine additive row33件はnameとkindだけで、`Result.Value` / `Result.Error` / `Option_Some.V0`や`ListView` / `Result.Unwrap`の型変更が見えない
3. **build tagの現行build context評価**: 単独laneにするほどの需要証拠はないが、scannerへ触れるなら`go/build.Context.MatchFile`程度のcurrent-context filteringは小さいcorrectness改善になる。multi-GOOS surfaceは別設計
4. **unexported symbolのwholesale追加**: 採用しない。first-party shimは意図的にunexported backingであり、public surface reviewへimplementation helper churnを混ぜる
5. **handwritten-only Go packageのcoverage**: 別scope decision。gom-usecases `goparser/adapter`はexported function 7件を持つfacadeだが、`.gom`を持たないので現行の「1 Gom package unitのinventory」へは構造的に入らない

`gom surface diff`は、これらのcoverageを足してもsemanticなbreaking / compatible判定にはならない。ただし現状はsemantic判定以前に、public surface fact自体を落としている。まずfacts coverageを埋める価値がある。

## 調査方法

- `internal/surface/oracle.go`、`internal/surface/diff.go`、`cmd/gom/surface.go`、wave115 / wave119 decisionを読み、現行contractを確認した
- `gom surface -check-generated`をstdlib / example / fixtureへ実行し、`origin=handwritten` rowを確認した
- repo内のhandwritten production `.go`をAST scanし、exported / unexported package-level symbol、method、struct field、interface method、build tagの有無を分類した
- first-party consumerとしてselfishとgom-usecasesを見た。selfishのproduction `.go`はすべてgom generated marker付きで、handwritten additiveの実例はなかった
- `testdata/surfacematrix`を`/tmp`へ複製し、signature / struct field / methodだけを変えたcontrolled probeで`gom surface diff`の挙動を確認した

## 現行contract

wave115 lane Bのdecisionでは、handwritten additiveはexported package-level type / function / variable / constantだけを`kind=member`、`origin=handwritten`で追加する。unexported symbol、handwritten method、build tag評価、型情報joinはscope外だった。

wave119 lane Bの`gom surface diff`では、`origin=handwritten` rowはpartial scanなのでdefault比較から外れている。`-include-handwritten`を付けた場合だけ比較される。したがって現行のdefault gateでは、handwritten additiveのadded / removedすらdiffへ出ない。

## repo内evidence

### stdlibのgenuine additive row

`gom surface -check-generated`で、`@extern` backingを除いた`origin=handwritten` rowは次だった。

| package | handwritten rows | 内訳 | inventoryへ出ないpublic shape |
|---|---:|---|---|
| `stdlib/list` | 14 | function 12、type 2 | `List.Head` / `List.Tail` / `List.ToSlice`。`ListView`など12関数のsignature、`List` / `View`の型本体 |
| `stdlib/option` | 6 | function 3、type 3 | `Option` interface shape、`Option_Some.V0`。`FromGo` / `NilOr` / `ResultToOption`のsignature |
| `stdlib/result` | 13 | function 8、type 2、constant 3 | `Result.Tag` / `Result.IsOk` / `Result.Unwrap`。`Result.Value` / `Result.Error` / unexported `state`を含むrepresentation shape、8関数のsignature |

これらは実験fixtureではなく、generated codeが参照し、Go consumerにも見えるstdlib representation APIである。特に`Result.Unwrap`や`List.ToSlice`はGo consumerが直接使うmethodだが、現行inventoryには存在しない。

`stdlib/str`と`stdlib/cmp`のexported handwritten functionは`@extern` backingとしてinventory rowへ載るため、additive coverageのgapではない。handwritten rowとextern backing rowを混同しない必要がある。

### examples / tutorial

`examples/module-layout/textkit/shim.go`の`normalize`と`tutorial/27-extern-shim/shim.go`の`hashString`は、どちらも意図的なunexported backingである。public surface reviewへ出さない現行方針はこれらに合っている。

`testdata/surfacematrix/shim.go`だけはexported package-level `Shim` / `ShimType` / `ShimConst` / `ShimVar`を持ち、現行検出の最低限の動作を確認できる。ただしproduction use caseとしては薄い。

### first-party consumer

selfishではproduction `.go`にgom generated markerが付いており、handwritten additiveの対象は見つからなかった。

gom-usecasesでは`goparser/ast` / `goparser/parser` / `goparser/scanner`のshimにunexported functionが合計11件ある。これらはbacking / helperで、public surfaceとして出すものではない。unexported symbolをwholesale追加すると、first-party shimのimplementation detailをsurface diffへ混ぜることになる。

一方、gom-usecases `goparser/adapter`には`ToGoNode` / `FromGoNode` / `ToGoExpr` / `Print` / `Fprint` / `NewCommentMap` / `SortImports`のexported function 7件がある。ただしこのdirectoryには`.gom`がなく、現行`gom surface`の「1つのGom package unitをcompileしてinventoryを出す」入力modelに乗らない。これはmethod/signature coverageを足しても解決しない別のscope問題である。

### build tag

scan対象にしたgom repoのstdlib / examples / tutorialとgom-usecasesの対象directoryでは、production handwritten `.go`に`//go:build` / `// +build`を観測しなかった。full build-tag評価やmulti-GOOS surfaceの需要証拠はない。ただし現行scannerはbuild constraintを見ずにparseするため、他projectではinactive fileのsymbolをadditiveへ混ぜうる。current build contextだけのfilteringは小さいcorrectness修正として価値がある。

## controlled probe

`testdata/surfacematrix`を2つへ複製し、current側だけ次を変えた。

```diff
-func Shim() string { return "shim" }
+func Shim(x bool) string { return "shim" }

-type ShimType struct{}
+type ShimType struct{ X int }
+
+func (s ShimType) Extra() string { return "extra" }
```

この2つの`gom surface -check-generated` snapshotを`gom surface diff -include-handwritten`で比較すると、結果は`status=same`、`added=0`、`removed=0`、`changed=0`、`unchanged=37`だった。exported functionのsignature変更、exported struct field追加、exported method追加のどれもdiffへ出ない。

別probeで`func NewShim() string`を追加すると、`-include-handwritten`では`status=changed`、`added=1`、`key=member:function:go:NewShim`になった。同じ比較をdefault flagで行うと`status=same`のままだった。現行factsは「opt-in時のexported package-level symbolのadded / removed」だけをカバーすることが確認できた。

## 候補ごとの評価

| 候補 | 評価 | 最小prototype概算 |
|---|---|---|
| handwritten method / receiver owner | 採用価値あり。public APIなのに完全に欠落する。receiverは`*T` / generic instantiationをbase typeへ正規化し、exported methodかつexported ownerをまず対象にすればnoiseを抑えられる | 小。AST scanへreceiver method rowを追加し、owner joinとdiff keyをfixture化するlane |
| exported type shape / callable signature | 採用価値あり。現行rowはpresenceだけで、stdlibの33件すべてが型変更を見せない。function / method signature、struct field、interface method、type parameterをadditive fieldへ載せる価値がある | 中。第1段はASTベースのdeterministic renderでよい。canonical type identityまで必要なら`go/types`でgenerated in-memory sourceとhandwritten fileをまとめてtypecheckする第2段になる |
| unexported symbolのwholesale追加 | 採用しない。first-party shimは意図的にunexportedで、public surface reviewへimplementation churnを混ぜる。backing signature driftはGo compilerが既に検出する | 実装しない。exported typeのshape説明に必要なunexported field / sealing methodだけを、top-level symbolとしてではなくtype shapeの内部detailとして扱うかはimplementation laneで決める |
| build tag評価 | 限定的に価値あり。first-party evidenceはないが、inactive fileのfalse positiveは避けたい。current build contextだけに限定する | 小。`go/build.Context.MatchFile`でfile inclusionを決める。multi-GOOS / custom tagsを1つのinventoryへ混ぜる設計はscope外 |
| handwritten-only Go package | 別scope。gom-usecases adapterのようなfacadeは重要だが、`.gom` package unitのinventoryへ混ぜるとpackage boundaryが曖昧になる | 別decision。Go-only packageを`gom surface`へ入力可能にするか、module-level inventoryを別artifactにするかを決める |
| semantic compatibility判定 | 今回も採用しない。signature diffが出てもbreakingかどうかはreview判断である | 実装しない |

## 推奨する次段

次wave以降のimplementation候補は、まず**handwritten exported method + owner join + exported type/callable shapeのASTベースcapture**を1つの小〜中laneにすることである。あわせてcurrent build contextのfile filteringを入れてよい。これにより、controlled probeで`same`だったsignature / field / method追加が少なくともfactsとしてdiffへ出る。

`go/types`によるcanonical joinは、AST renderのnoise（alias spelling、import qualifier、formatting差）が実害になった時点で別laneにする。最初からfull typecheckerへ行くと、generated in-memory sourceとhandwritten sourceの合成、external dependency import、generic instantiation表示まで必要になり、今回確認した最大のgapである「public methodとsignatureがそもそも出ない」の解消が遅れる。

unexported wholesale追加とmulti-GOOS build surfaceは推奨しない。handwritten-only Go packageは、gom-usecases adapterの需要が具体なので、module-level / Go-only package surfaceを別decision候補として残す価値がある。

## 残る論点

- handwritten rowのschema表現: `member`へ`member_kind=method`を足すか、別row kindにするか。diff keyはGom名を持たないためGo owner/nameから安定化する必要がある
- type shapeへunexported detailをどこまで載せるか。`Option`のsealing methodや`Result.state`はpublic API名ではないが、representation contractの理解には必要である
- AST renderとcanonical type identityのどこまでを`gom.surface.v1`のadditive fieldにするか。schemaルール上はadditive optional fieldにできるが、consumerへの意味付けを先に決める必要がある
- handwritten-only Go packageを扱うか。扱うなら`gom surface`の入力model自体のdecisionが必要である
