# wave78 lane M2 goast reverse adapter metadata適用検証

- 日付: 2026-12-03
- lane: wave78 M2
- 対象: goast reverse adapterへのM1 ADT metadata適用可否、manual `Option` instantiation、55件variant tableとstruct mapping tableの残存範囲

## 方法

compiler repo本体ではadapterを持たないため、wave76で監査したgoast stackのtip（PR #465、`origin/pr-465`）を一時directoryへ展開して検証した。adapter本体の変更はgoast側責務なので、このrepoへは prototype patchを持ち込まず、compiler metadataが足りるかの検証結果だけを記録する。

手順:

1. `origin/pr-465` を `/tmp/goast-m2` へ展開
2. M1 compilerで `experiments/goast/ast` を再生成（最初 `gom build`、test生成確認のため `gom test`）
3. M1の `rt/adt.go` と `stdlib/option/types.go` をoverlay
4. scratch上の `adapter/reverse.go` だけをmetadata駆動 prototypeへ書き換え
5. `go test ./adapter` と `go test ./...` を実行

## prototype

reverse table導出は次の写像に置き換えた。

```go
meta, _ := rt.LookupADT(owner)              // gomast.Expr など
payload := variant.Fields[0].Type           // *gomast.BinaryExpr など
goStruct := structTargets[payload.Elem()]   // stdast.BinaryExpr
out[reflect.PointerTo(goStruct)] = variant  // *stdast.BinaryExpr -> ExprBinary constructor
```

constructor実行は `reflect.New(wrapperType)` + field setterではなく `variant.Construct(payload.Interface())`。`Option Expr` / `Option Stmt` は `rt.LookupADT(target)` の `Some` / `None` constructor metadataから作り、`someOption` / `noneOption` 内のexplicit type switchと direct instantiationを消した。

## 観測

baseline（`origin/pr-465`）:

| 対象 | 件数 |
| --- | ---: |
| reverse variant table entries | 55 |
| `structTargets` entries | 55 |
| direct `option.Option_Some` / `option.Option_None` use in reverse.go | 4 |

metadata prototype:

| 対象 | 結果 |
| --- | ---: |
| derived Expr variants | 23 |
| derived Stmt variants | 21 |
| derived Spec variants | 3 |
| derived Decl variants | 3 |
| derived direct Node variants | 5 |
| total | 55 |
| manual reverse variant table | 0件へ削減可能 |
| `structTargets` | 55件のまま残る |
| direct `Option_Some` / `Option_None` instantiation | 0件へ削減可能 |

`structTargets` はGom struct ↔ `go/ast` structのdomain mappingなので残る。逆にreverse variant tableは、`structTargets` に既にある対応とcompiler metadataのowner/variant/payload shapeから完全に導出できた。manual `Option` instantiationもM1のconcrete constructor overlayで消せた。object resolution field除外、nil identity、slice/interface conversion policyはadapter固有のまま残る。

## テスト

scratch prototypeでの結果:

- `go test ./adapter`: pass
- `go test ./...`（goast module内: adapter / ast / parser / scanner）: pass
- `gom test experiments/goast/ast`: 13 run / 0 failed

最初に `gom build` だけで再生成した状態では、ast packageのstaleな `basic_test_test.go` が旧compiler生成の `gomEq*` を参照して `go test ./...` が失敗した。`gom test experiments/goast/ast` でtest outputを再生成すると解消し、metadataとは無関係な再生成手順の問題だった。

## compiler側修正の要否

M1 metadataで必要な要素は足りた。

- monomorphic `Expr` / `Stmt` / `Spec` / `Decl` / `Node` constructor closure: schema registrationから取得できた
- concrete `Option Expr` / `Option Stmt` constructor closure: ast package内のrecord field出現からoverlayが生成されていた
- variant payload reflect type: `structTargets` derivationに使えた
- constructor metadata不在: 観測せず

したがってwave78 M2時点で追加のcompiler修正は不要。adapter本体へprototypeを適用する作業はgoast側責務として残る。

## 残件

- goast側で `reverse.go` をmetadata駆動へ書き換え、prototypeをcommitする
- `structTargets` 55件は残る。これはcompiler metadataではなく Go struct ↔ Gom structのdomain mappingで、object resolution field除外などと同じadapter policyである
- direct Node derivationはbaseline tableと同じ5件。`Package` はbaselineでもdirect conversion対象外なので今回のscopeでは増やさない
- metadata行のgenerated-code readabilityと複数file重複emitはM1 reportの残件のまま
