# wave83 prompts 草案

- 状態: lane A/B/C/D/E 採択済み、lane F 保留（2026-12-03、実行順 A → B → C → D → E）
- 元: [wave82 round](2026-12-03-wave82-round.md)

wave82は調査中心で、採用した大きな拡張はimported type-only generic ADT overlayだけだった。inspectには forward hit modelの残りgapが2件残った。wave83はまずそのgapを小さく潰し、大きい再評価（error recovery / multi-module goimport / REPL）は採否を分けて確認する。

## lane候補

### A. qualified record literal type hitのimplementation jump修正（小〜中）

`ast.BadExpr { ... }` の `BadExpr` 位置がouter expression型だけを返しsymbol/definitionを持たない。type-hit modelとqualified record literalのsurface/typed AST対応を調べ、specどおりtype名からimplementation declarationへjumpできるようにする。record literal field名のhit modelは別lane扱い。TODO `INSPECT-RECORD-TYPE-HIT`。

### B. builtin `Option` constructor definitionの扱い（小〜中・調査）

`Some` / `None` はconstructor hitでもdefinitionを持たない。compiler-owned builtin representationにsource identityを持たせるか、definitionなしを仕様化するかを decision 化する。実装は小さい場合のみ。TODO `INSPECT-BUILTIN-OPTION-DEF`。

### C. record literal field名のinspect hit model（中・調査）

`{ scan_comments = true, ... }` のfield名がouter record型だけを返し、field symbol/definitionへ進めない。field occurrenceをforward navigationへ入れるか、型推論済みrecord literalのどの表現にfield identityを載せるかを調査する。reference indexは対象外。

### D. error recovery suppression matrixの設計（中〜大・調査）

cross-phase recoveryを将来広げる場合の前提として、unresolved value/type/constructor/field、quiet meta、declaration dependency、pattern usefulness欠損の抑止matrixとfixture規約を設計する。実装はしない。wave82 lane Dの結論を覆すかどうかではなく、再評価可能な設計材料を作るlane。

### E. multi-module buildでのgoimport decode実測（小〜中・調査）

process-wide decode共有を再検討する前に、複数module contextを1 invocationでcompileする実規模fixtureでdecode costをprofileする。hotspotがなければ共有設計を再び見送る。benchmark追加は小さい場合のみ。

### F. `gom eval` / REPL公開の採否（中・調査、wave82から保留）

`internal/eval` はoracleとしてあるが、Go interopや並行のカバー範囲がcompiledより狭い。evalで返す式とcompiledへ落とす式の境界、表示方法、REPL需要を整理し、公開採否をdecision化する。wave82/wave83では保留。

## 採否確認点

1. lane A/B/Cのinspect gapを優先するか
2. lane D/Eの大きめ調査をwave83に入れるか、実測需要が出るまで保留するか
3. wave82で保留したlane F `gom eval` / REPLを再び保留するか
