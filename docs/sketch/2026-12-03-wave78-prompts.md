# wave78 prompts

- 日付: 2026-12-03
- 状態: lane M1/M2/E3/I2/T/U 採択済み（2026-12-03、実行順 M1 → M2 → E3 → I2 → T → U）
- 元wave: wave77
- 前提: v0.1.0は初リリースであり、現時点で守るべき後方互換性は存在しない。互換alias/deprecationを残す設計を提案しない

## M1. ADT-META-1 compiler-generated ADT adapter metadata layer（大・実装）

[adt-adapter-metadata-layer](../decisions/2026-12-03-adt-adapter-metadata-layer.md)を実装する。owner/variant/payload shapeとtyped constructor metadataをruntime registryへ出し、generic ADTのschema-only metadataとconstructability、concrete `Option T` constructor metadataの出し分け、initialization/binary costを詰める。goast側適用はM2へ分ける。wave77 R2で採用済みの直接続き。

## M2. goast reverse adapterへADT metadataを適用する（中〜大・調整/検証）

M1後、goastの55件variant tableをmetadata駆動へ書き換え、manual `Option` instantiationとstruct mapping tableのどこまでが残るかを確認する。compiler repoではdecision検証・必要なcompiler修正だけを行い、adapter本体適用はgoast側の責務として扱う。M1依存。

## E3. generated-code performance suite再評価（中・調査）

rotation/allocation workload中心で安定した差が出るかを見てから、大規模suite・memory profile・shape限定tuningの採否を決める。tuning実装は差が再現できる場合だけ後続laneへ分ける。

## I2. `gom inspect` dogfoodと次vertical slice再評価（中・調査）

dependency `.gomi`へのdefinition表示をdogfoodし、cross-package implementation jump、reference index、rename、workspace fuzzy search、registry doc searchの採否を観測ベースで再評価する。

## T. `gom fix` sibling `.gom` resolutionのbuild-tag境界（中・調査/decision）

異なるbuild tagの兄弟fileで同名binderが意図的に衝突し得る場合の扱いをprototypeする。write allowlistやname resolutionのscopeを広げるかはdecisionまで。採用実装は必要なら次waveへ分ける。

## U. UTF-16 diagnostic position helperのdead API整理（小・decision/実装）

将来LSP復帰時の変換helperとして残すか、使われるまで削除するかを決める。削除なら小さい実装laneとして完結する。

## 実行上の注意

実行順は `M1 → M2 → E3 → I2 → T → U`。1 lane = 1 branch = 1 PR。前lane未mergeならchainして積み、GitHub stacked PRsの規範に従う。mergeはpodhmo。M2はM1完了前に始めない。大きな調査/decision laneは負荷だけを理由に落とさず、必要なら途中でresume promptを出し、podhmoが明示的に新しいsessionを始める。v0.1.0 tag/publish/post-tag proxy smokeはwave78 laneではなくpodhmoのrelease gate。
