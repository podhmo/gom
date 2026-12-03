# wave77 lane R2 ADT metadata / generated adapter support 検証

- 日付: 2026-12-03
- lane: wave77 R2
- 対象: goast reverse adapter の全件 variant table、manual `Option` runtime instantiation、compiler-generated metadata / typed adapter generation / runtime reflection support の選択

## 観測

### goast reverse adapter の重複

`experiments/goast/adapter/reverse.go` では Go interface の dynamic type から Gom variant wrapperへの table を手書きしている。件数は次の通り。

| table | entries |
| --- | ---: |
| `goExprVariants` | 23 |
| `goStmtVariants` | 21 |
| `goSpecVariants` | 3 |
| `goDeclVariants` | 3 |
| `goDirectNodeVariants` | 5 |
| total | 55 |

`Option Expr` / `Option Stmt` だけは `noneOption` / `someOption` が `option.Option_None[gomast.Expr]`、`option.Option_Some[gomast.Stmt]` のような concrete instantiationを直接書く。これは runtime reflection が generic type instantiationを作れないためで、adapter拡張のたびに同じ特殊ケースが増える。

### compiler が既に持つ情報

generated Goはvariant wrapper型を出し、pattern match/equality/show生成のために compiler internalでは owner、constructor、payload type、field名を持っている。現在runtimeへ出ているのは show metadataだけで、例えば `rt.RegisterShowVariant(rt.TypeOf[pair_MkPair[any, any]](), "MkPair", "fst", "snd")` の形。

この show metadataはconstructor/field spellingには使えるが、generic ADTを `[any]` schemaで登録する。adapterが必要とする concrete constructionには使えない。owner sum typeごとの variant enumerationも payload reflect typeもconstructor factoryもない。

### Go reflection capability

`go doc reflect` には generic type/functionを instantiate する API がない。runtime typeだけから `option.Option[Expr]` の `Some` を作る仕組みを runtime reflection support単体で用意することはできない。constructor factoryは compile-time に型引数を確定した generated code が必要。

## 候補評価

| candidate | 評価 |
| --- | --- |
| compiler-generated metadata | **採用**。compilerが知っている owner/variant/payload shapeをadapterへ渡せる。typed constructor closureを含めれば monomorphic `Option T` のmanual instantiationも消せる。domain conversion policyはadapterへ残せる |
| typed adapter generation | 不採用。Go側 struct mapping、object-resolution field除外、nil identityなどはgoast固有policyで、compilerは知らない。conversion本体生成はmapping DSL/API固定を要求しすぎる |
| runtime reflection support | 単体では不採用。type列挙とgeneric instantiationをGo reflectionが提供しない。`rt` registryはmetadata layerのsubstrateとして使うが、一般 `reflect` 対応とは分ける |

## 決定

[adt-adapter-metadata-layer](../decisions/2026-12-03-adt-adapter-metadata-layer.md) として compiler-generated metadata layer を採用した。実装はwave77 scope外で、後続laneが metadata schema、registration timing、generic instantiation境界、initialization/binary costを詰める。

## 残件

- 実装lane: adapter metadata schemaとrt registry APIの設計
- 実装lane: concrete `Option T` constructor metadataをどの出現位置から生成するか
- 実装lane: generic ADTのschema-only metadataとconstructabilityの表現
- goast側適用: metadata駆動へ書き換え、残るstruct mapping tableの最小化を確認する

これらは実装が決まった作業なので、wave77 closeoutでTODOへ登録する候補。

## checks

調査 lane。docs以外のcompiler実装変更なし。PR作成前に repo 全体の `gofmt -l .` / `go vet ./...` / `go test ./...` を実施する。
