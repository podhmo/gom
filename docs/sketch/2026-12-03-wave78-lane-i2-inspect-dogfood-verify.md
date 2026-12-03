# wave78 lane I2 `gom inspect` dogfoodと次 vertical slice再評価

- 日付: 2026-12-03
- lane: wave78 I2
- 対象: dependency `.gomi` definition表示のdogfood、cross-package implementation jump / reference index / rename / workspace fuzzy search / registry doc searchの採否

## dogfood観測

対象は `examples/module-layout/gom-app/main.gom` の `textkit` dependency。current compiler binaryで `gom inspect` を実行した。

| 位置 | 観測 |
| --- | --- |
| `main.gom:7:22` (`textkit.make_slug`) | type `example.com/gom-textkit.CaseStyle -> String -> example.com/gom-textkit.Slug`、definition `examples/module-layout/textkit/textkit.gomi:12:4-13` |
| `main.gom:7:40` (`textkit.Lower`) | type `example.com/gom-textkit.CaseStyle`、definition `textkit.gomi:6:5-10` |
| `main.gom:8:31` (`textkit.slug_text`) | type `example.com/gom-textkit.Slug -> String`、definition `textkit.gomi:14:4-13` |
| same positionで `peek-def` | hoverと同じ `.gomi` definitionを返す |

functionだけでなくconstructor `Lower` も `.gomi` declarationへ辿れた。APIの公開面確認としては実用に足る。一方、`make_slug` の本体やprivate helperは `.gomi` に存在しないため、依存関数の挙動を読む用途は残る。

観測メモ: module qualifier自体 (`textkit`) のhoverはtype `?a`を返す。これはdependency definition laneの退行ではないが、inspect UXとしては別途改善余地がある。今回の採否判断には使わない。

## 実装成本の再確認

`internal/gomimport` はimplementation-import cycle検査（E0606）のため、dependency packageの `.gom` filesを読み import clausesをscanしている。`dirOf` はmain module配下、外部module、replace/workspace sibling、module cache、vendorをまたいでpackage directoryを解決する。

したがって cross-package implementation jump は、新しいmodule discovery基盤を作るのではなく、解決済みpackage directory内の `.gom` declarationをname/type constructor単位でparseし、`.gomi` memberとの対応を付けるsliceに絞れる。sourceがない、parseできない、private/hidden declarationに対応できない場合は `.gomi` definition fallbackでよい。

## 候補の採否

| 候補 | 採否 | 観測ベースの理由 |
| --- | --- | --- |
| cross-package implementation jump | **次 vertical sliceとして採用** | `.gomi` jumpでAPI契約は見えるが、本体を読む需要は残る。loaderのpackage directory解決とimplementation scan基盤を再利用できる |
| reference index | 現時点では不採用 | API変更前の影響確認には価値があるが、全occurrence indexとdependent探索範囲が必要。definition navigationほど頻繁ではない |
| rename | 不採用 | 正確なreferences、shadowing/conflict、複数file編集、rollbackが前提。references未導入の段階では重すぎる |
| workspace fuzzy search | 不採用 | editor/ripgrepが強く、compiler identityによる差別化がまだ小さい |
| registry doc search | 不採用 | registry/distribution基盤が未確立。IDE vertical sliceから独立しない |

## 決定

[gom-inspect-next-vertical-slice](../decisions/2026-12-03-gom-inspect-next-vertical-slice.md) として、次はcross-package implementation jumpを採る。wave78 lane I2では実装しない。implementation jumpのdogfood後に、reference index / rename / workspace fuzzy search / registry doc searchを再評価する。

## checks

調査 lane。production code変更なし。`gom inspect` manual dogfoodのみ。既存のcompiler checksはstack下部のM1/E3で実施済み。
