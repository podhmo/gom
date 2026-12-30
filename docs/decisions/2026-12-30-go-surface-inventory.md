# compiler-owned structured Go surface inventoryを`gom surface`のdeterministic JSONで公開する

- 状態: 採用（wave115 lane A prototype、[検証](../sketch/2026-12-30-wave115-lane-a-surface-inventory-verify.md)）
- 日付: 2026-12-30

## 文脈

generated Goの公開面をreviewするとき、`go doc -all`はexportedだけ、`go doc -all -u`はgenerated-internal noiseまで出る。一方、`gom dump -phase=emit`はpackage-scope名の衝突検出ledgerで、method、record field、variant payload、`.gomi` visibility、role-method oracleを表せない。wave113 lane Aのauditは、canonical outputをcompiler-owned structured emit inventoryのdeterministic JSONとし、generated Go再解析はintegration oracleに限ると整理した。

wave115 lane Aのscopeはinventory prototype、schema確定、最小CLI surface、synthetic matrix fixtureに限る。generated Go reparse oracle、API diff gate、impact analysis、visibility規範変更は入れない。

## 決定

compiler-owned inventoryのcanonical outputを`gom.surface.v1`とし、最小CLI surfaceは`gom surface FILE|DIR`とする。stdoutはinventory JSONだけ、診断はstderrのmessage streamへ出す。入力fileがpackageの一部分でも、`.gomi`と同じpackage unit全体をcompileしてinventoryを作る。

JSONのtop-levelは次の形とする。

```json
{
  "schema": "gom.surface.v1",
  "package": { "name": "surface", "files": ["matrix.gom"] },
  "rows": []
}
```

rowはdiff reviewしやすいflatなobjectとし、`kind`で意味を分ける。`package.files`とrowの`file`は直接package fileのbasenameとし、cwdや入力spellingへ依存しない。初回schemaのkindは次の7種類とする。

- `type`: Gom型、`.gomi` visibility、representation、generated Go型名
- `variant`: sum variantのgenerated Go struct
- `record_field`: record fieldのGo露出。multi-field recordは`access=field`、1-field defined typeは`access=defined-type-conversion`
- `variant_payload`: variant payloadのGo field露出。positional payloadは`V<N>` semanticsを持つ
- `member`: package-level member。`member_kind`はgenerated Go shapeの`function` / `variable`で、originは`compiler-generated`または`extern-backing`
- `method_impl`: `@method` implementation 1件。package-level functionとreceiver methodの2 facetを分ける
- `generated_internal`: sum sealing method、show registration helper、equality/display helperなどのpublic contractではないphysical surface

`method_impl`だけは`gomi.function`（`positive` / `hidden`）と`gomi.method_contract`（`positive` / `role-method` / `absent`）を分ける。role-methodはpackage-level functionを隠しつつreceiver method contractを残すため、単一visibilityでは表せない。

type visibilityは`public-transparent` / `public-abstract` / `public-alias` / `hidden`とする。handwritten additive symbolはlane Aではjoinせず、lane Bのgenerated Go reparse oracleで`origin=handwritten`として検出する。

wave114 lane Cの`gom info Go` row outputはこのschemaへ統合しない。あれはcompiler intrinsic catalogの人間向けinspectionで、あるGom packageがemitしたgenerated Go surfaceのinventoryではない。machine-readable安定APIは`gom.surface.v1`側に置き、`row <kind> <name> - <summary>`はstable API扱いしない。

## 理由

generated Go再解析だけでは`.gomi` visibilityとmethod oracleを失う。逆にcompiler内部の型情報だけでは、collision suffixを含む物理的な生成名を確定しにくい。Core/typed declarationとcodegenのemit ledgerをjoinすると、semantic ownerと物理名の両方をcompiler-owned情報として出せる。

rowをnested type別schemaへ完全に分けず、kind付きflat rowへ寄せるのは、review差分で欠けたfacetを`omitempty`で自然に扱えるからである。methodだけはvisibility oracleが2系統あるため専用のnested objectを持つ。

## 却下案

- **`gom dump -phase=emit`を拡張するだけにする**: collision ledgerの責務と混ざり、method/fieldのowner関係を表せない
- **`go doc` textをcanonical outputにする**: machine処理とdeterministic diffの両方で弱い
- **generated Go再解析を一次情報にする**: `.gomi` visibility、role-method oracle、Gom declaration対応を再構成できない
- **lane Aでhandwritten additiveまで完全joinする**: 型情報joinを始めるとscopeが大きくなる。lane Bではexported additive名の最小検出に留める

## 影響

`gom surface`はread-only inspectionで、generated Go fileや`.gomi`を書かない。compilerの型検査、generated Go output、`.gomi`規範は変わらない。初回schemaはmachine-readable toolingの入力だが、breaking change時は`gom.surface.v2`へ進める。

## 検証観点

- synthetic matrixでpublic transparent receiver + positive method、role-method、hidden receiver + hidden/lowercase method、transparent/abstract/hidden sum、multi-field record、1-field record、extern backingを固定する
- outputがdeterministicで、同一入力の2回実行がbyte-identical
- generated-internal noiseがpublic contract rowへ混ざらず`generated_internal`へ分類される
