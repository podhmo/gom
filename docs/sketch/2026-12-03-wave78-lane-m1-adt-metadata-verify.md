# wave78 lane M1 ADT adapter metadata 実装検証

- 日付: 2026-12-03
- lane: wave78 M1
- 対象: compiler-generated ADT metadata layer、generic schema-only metadata、concrete constructor overlay、initialization/binary cost

## 実装内容

runtime registryを `rt/adt.go` に追加した。公開APIは `RegisterADT` / `RegisterADTConstructors` / `LookupADT` / `ADTs`。

- `RegisterADT`: owner type、type parameter数、variant representation type、payload/field shapeを登録する。monomorphic ADTはtyped constructor closure付き。generic ADTは `[any]` schema-onlyで、Constructはnil。
- `RegisterADTConstructors`: compilerが知る concrete instantiationについて、exact owner typeへconstructor overlayを登録する。
- `LookupADT`: exact instantiationのconstructor metadataをgeneric schemaへ重ねて返す。payload fieldのreflect typeはvariant representation structから正規化する。
- registryはgenerated programの生存期間だけ生きるprocess-local状態で、first registration wins / idempotent。callerがregistry内部を書き換えられないようlookup結果のfield sliceはcopyする。

compiler側は sum declarationごとの既存 `gomShowInit_<Type>()` registration functionへ schema registrationを載せた。concrete instantiationは別走査でproduction outputだけから拾う。対象はtype declaration bodyと実際のconstructor application/reference。binderや式のinferred type全件は対象外で、test declaration/test-only declarationもproduction costへ入れない。

builtin `Option` はhand-written representationなので `stdlib/option/types.go` にschema registrationを置いた。concrete `Option T` のSome/None closureはuseを知るcompilation unitが生成する。例として `type Node = { next: Option Shape }` から `Option[shape]` のSome/None construction metadataが出ることを確認した。

sibling file間では `core.UnitScope.Sums` を constructor symbolのみから owner type parameters + payload field shapeつきへ拡張し、ADT宣言fileとconcrete use fileが分かれていてもconstructor metadataを生成できるようにした。

## 検証

| 検証 | 結果 |
| --- | --- |
| `go test ./rt` | pass。monomorphic constructor、generic schema + concrete overlay、lookup copyを確認 |
| `go test ./internal/build -run TestADTMetadataRuntime` | pass。generated program内で `rt.LookupADT` し、Shapeと `Option[shape]` のCircle/Some/Noneをconstructして `adt-metadata-ok` を確認 |
| `go test ./internal/build -run TestCompileFilesADTMetadataSiblingSumInstantiation` | pass。sibling fileのgeneric sum declarationから concrete instantiationのpayload shapeを生成 |
| `go test ./internal/codegen` / golden | pass。sum宣言のschema registrationとconcrete overlayのgenerated output差分を確認 |
| `gofmt -l .` | 空 |
| `go vet ./...` | pass |
| `GOMAXPROCS=2 go test -race -p=4 -parallel=4 ./...` | pass（module-layout含む全package） |

fixture/meta-test先行について: runtime registry APIは `rt/adt_test.go` を先に追加して仕様を固定し、compiler outputはgolden差分でredを確認してから実装した。compiler end-to-endではgenerated output欠落を先に観測せず実装と並行して追加したため、厳密なred-firstではない。代わりにgolden diffとcompiled-program testで回帰を固定した。

## initialization / binary cost

小さなfixture（`Shape` sum + `type Node = { next: Option Shape }`）で、生成された `RegisterADT` / `RegisterADTConstructors` 行を除いたgenerated outputと比較した。どちらも同じworking treeのruntime/stdlibへlinkする marginal cost測定で、feature導入前全体との差ではない。

| 指標 | baseline | metadata付き | delta |
| --- | ---: | ---: | ---: |
| stripped binary size | 2,929,903 bytes | 2,935,982 bytes | +6,079 bytes (+0.207%) |
| `GODEBUG=inittrace=1` main init clock | 0.007 ms | 0.009 ms | +0.002 ms（1 run） |
| main init bytes | 1,208 bytes | 2,728 bytes | +1,520 bytes |
| main init allocs | 25 | 36 | +11 |

costは小さいが、type数・instantiation数に比例する。そのため全inferred typeではなく、production type declarationとconstructor useから必要なinstantiationだけを出すuse-driven overlayにした。一方、同じconcrete instantiationが複数fileへ現れると現状は重複emitしうる。runtimeはidempotentだがgenerated code量とbinary costは重複する。

## scope / 残件

- builtin `Result` はflat representationとconstructor functionを持ち、variant-struct metadata modelに合わないため今回のmetadata対象外。adapterでResult constructionが必要なら別contractが要る。
- imported Gom packageのgeneric ADTがtype declaration fieldにだけ現れ、constructor useがない場合、そのpackage unit内ではowner variant payload shapeを再構成できずconstructor overlayを出せない。schemaはdefining packageのregistrationから見える。必要なら `.gomi` / type oracle経由でowner shapeを渡す拡張が要る。
- 同じconcrete instantiationの複数file重複emitは未解決。unit-level dedupをcodegen driverへ寄せる余地がある。
- metadata行は1行のgenerated expressionになり長い。Go compilationと `//line` pinningは通るが、generated-code readabilityの観点では複数行render改善の余地がある。
- constructor closureはadapterが正しいarity/typeで呼ぶ contractであり、wrong arity/typeはGoのtype assertion/index panicになる。metadata APIはvalidation済みshapeを返すため、adapter generator側で正しい呼び出しを生成する前提。

## 決定

実装中に詰めた schema/overlay分離、scan boundary、initialization/binary cost方針を [adt-constructor-metadata-overlay](../decisions/2026-12-03-adt-constructor-metadata-overlay.md) として記録した。design.mdにもcompiler-internal contractを反映した。
