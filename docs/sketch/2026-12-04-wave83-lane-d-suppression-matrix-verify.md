# wave83 lane D: error recovery suppression matrixの設計

- 日付: 2026-12-04
- lane: wave83 D
- 成果物: [suppression matrix 設計材料](2026-12-04-wave83-lane-d-suppression-matrix-design.md)

## 目的と範囲

wave82 lane D の decision（cross-phase recovery は広げない）を覆すかどうかではなく、将来の再評価 lane が採否を決められる設計材料を作る lane。実装はしない（prompts どおり）。

## 調査したこと

1. **損傷の分類**: resolve/check の各所を読み、未定義 value/type/typevar/constructor/field、record 引けない、import 失敗、重複宣言、parse hole の 9 種に分類し、それぞれの現行の局所 recovery（quiet meta、`arity: -1` typeCtor、detached variant entry など）を特定した
2. **既存抑止機構の inventory**: quiet meta（強）/ silent meta（弱）/ `quietMetasIn` / driver phase gate の 4 種。check phase は既に欠損入力耐性をかなり持って書かれていることが分かった
3. **dependency 構造**: value レベルの波及は quiet meta が処理済み。構造的に波及するのは type/constructor 表の欠損だけで、usefulness については宣言グラフではなく match 単位の skip で足りると設計した
4. **usefulness 入力**: pattern phase の必要入力（scrutinee 型、ctor owner/variant 表、sibling decls）を `internal/pattern/check.go` から特定し、欠損ケースごとの規則を書いた

## 成果物の内容

設計材料は次を含む: 損傷分類表（9 種、一次診断と現行 recovery つき）、抑止 primitive 4 種の整理、suppression matrix（損傷 × 後続診断カテゴリの抑止/衰退/独立/維持）、一次診断所有原則・独立性原則・no-false-positive 優先の 3 原則、fixture 規約案（命名・構造・期待値の pin・12〜18 fixture 概算）、未解決論点 5 件。

## 残件（再評価 lane へ）

- DMG-D（重複宣言）の本体を check するか、DMG-TV の implicit typevar fallback の分離、usefulness skip 宣言を lower へ通すか、は prototype で観測して決める論点として残った
- fixture 規約の「存在しないことの pin」は現行 expected.json の完全一致で自然に成立すると設計したが、実際に fixture を書くのは再評価 lane
- 採否そのものは決めていない。再評価 lane は matrix の 2〜3 件を prototype し、独立性原則が観測可能かを確かめてから決める

## 結論

cross-phase recovery の採否は driver gate の問題ではなく、損傷入力を受け入れる phase 間 contract と抑止 matrix の採用問題と定義できた。再評価に必要な設計材料は揃った。
