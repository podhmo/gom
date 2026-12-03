# wave78 prompts草案

- 状態: draft（closeout reviewで採否を確定する）
- 元wave: wave77
- 前提: v0.1.0は初リリースであり、現時点で守るべき後方互換性は存在しない。互換alias/deprecationを残す設計を提案しない

## 候補

1. **M1 — ADT-META-1 compiler-generated ADT adapter metadata layer**
   - [adt-adapter-metadata-layer](../decisions/2026-12-03-adt-adapter-metadata-layer.md)を実装する。owner/variant/payload shapeとtyped constructor metadataをruntime registryへ出し、generic ADTのschema-only metadataとconstructability、concrete `Option T` constructor metadataの出し分け、initialization/binary costを詰める。goast側適用は別laneまたは別repo作業に分ける
   - 優先度: 高。wave77 R2で採用済みの直接続き

2. **M2 — goast reverse adapterへADT metadataを適用する**
   - M1後、goastの55件variant tableをmetadata駆動へ書き換え、manual `Option` instantiationとstruct mapping tableのどこまでが残るかを確認する。compiler repoではdecision検証・必要なcompiler修正だけを行い、adapter本体適用はgoast側の責務として扱う
   - 優先度: M1完了後

3. **E3 — generated-code performance suite再評価**
   - rotation/allocation workload中心で安定した差が出るかを見てから、大規模suite・memory profile・shape限定tuningの採否を決める
   - 優先度: 中

4. **I2 — `gom inspect` dogfoodと次vertical slice再評価**
   - dependency `.gomi`へのdefinition表示をdogfoodし、cross-package implementation jump、reference index、rename、workspace fuzzy search、registry doc searchの採否を観測ベースで再評価する
   - 優先度: 中

5. **T — `gom fix` sibling `.gom` resolutionのbuild-tag境界**
   - 異なるbuild tagの兄弟fileで同名binderが意図的に衝突し得る場合の扱いをprototypeする
   - 優先度: 低〜中

6. **U — UTF-16 diagnostic position helperのdead API整理**
   - 将来LSP復帰時の変換helperとして残すか、使われるまで削除するかを決める
   - 優先度: 低

## 推奨採択順

`M1 → E3 → I2`。M2はM1のAPIが固まった後で分ける。T/Uは需要またはv0.1後整理のタイミングで再評価する。

大きな調査/decision laneは負荷だけを理由に落とさない。途中でresume promptを出し、podhmoが明示的に新しいsessionを始める運用で分割してよい。
