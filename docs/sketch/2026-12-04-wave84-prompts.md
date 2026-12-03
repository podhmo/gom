# wave84 prompts（草案・採否インタビュー前）

- 日付: 2026-12-04
- 状態: 採否確定（2026-12-04 インタビュー）

wave83の残件とopen questionsからの候補。

## 候補 lane

- A. error recovery suppression matrixの再評価（中〜大・prototype調査）: wave83 lane Dの設計材料に基づき、matrixの2〜3件（例: DMG-C constructor欠損 × 独立する別診断、DMG-R record解決失敗 × 型mismatch）をprototype fixtureで実装し、独立性原則が観測可能か確かめる。採否はこのlaneで決める。DMG-D本体check・DMG-TV fallback・lower通過の3論点もここで観測する
- B. `gom eval` / REPL公開の採否（小〜中・調査、wave83 lane F繰り越し）: `internal/eval`のカバー範囲（Go interop・並行でcompiledより狭い）を棚卸しし、evalで返す式とcompiledへ落とす式の境界・表示方法・需要を決める
- C. inspect field hitのdogfood（小・検証）: wave83 lane Cで入れたfield hit（`with`更新・ctor payload含む）をgoast級の実コードで使い、一意性fallbackの実害有無とowner wiring要否を判定する。wave82 lane Aと同じdogfood手法
- D. primitive typeのdefinition扱い（小・調査）: `Int`/`List`等にdeclarationがなくdefinitionを持たない状態はlane B残件。hoverでbuiltin説明を出す程度の小さい改善か、現状維持かを決める
- E.曖昧field名のowner wiring（小〜中・条件付き）: lane C残件。lane Cのdogfoodで実害が確認された場合のみ。複数typeが同名fieldを持つとき`.gomi` fallbackを脱するowner型の配線

## 依存と順序

- CはEの前提（実害確認がなければEは不採択）。順序は A → B → C → (D) → (E)
- stack #531にwave82/83の11件が未mergeで滞留している。merge状況によってはwave84開始を待つ判断もありうる

## 採否インタビュー記録

podhmoインタビュー（2026-12-04）: lane B（`gom eval`/REPL公開の採否）は「価値を感じにくいかも。優先度下げる」で繰り越し・低優先。lane A/C/D/Eは採択。実行順は A → C → D → E（EはCのdogfoodで実害が確認された場合のみ着手）。lane Bは引き続きopen questionとして残る
