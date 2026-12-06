# wave99 prompts

- 日付: 2026-12-06
- 状態: 草案（採否未決）
- 入力: [wave98 round](2026-12-06-wave98-round.md)、TODO、open-questions、implementation-gaps

採否: 未決。lane PR merge後にpodhmoと対話して決める。

実行順（案）: A → B → C → D → E

## lanes

### A. 既存public memberのprivate type参照をerrorで止める実装（中・実装）

wave98 lane A decisionを実装する。prior `.gomi`に明示public declarationがあるtype/type alias/fn/letがhidden typeを参照する場合、new draft suppressionと分けて専用errorを出し、write modeでは`.gomi`を更新しない。typed surface判定、stdout/write mode、member種別をCLI testで固定し、implementation gapを解消する。

### B. `gom inspect`のdeclaration hitとbatch exact-position inspectを実装する（中・実装）

wave98 lane D decisionを実装する。type/constructor宣言名をhitにし、同じpackage unit内の複数positionsを1 compileで検査するbatch modeを追加する。batchのwire schemaと一部miss時のexit semanticsは最小形をlane内で決め、spec §12・CLI test・guideを同期する。symbol名query/reference searchは入れない。

### C. PR test cacheのpopulation率低下を調べる（小〜中・調査）

wave98 lane B/Cで、extracted test result cache restoreはhitしても`(cached)` packageが7/21程度に留まった。`cmd/gom`はlocal repeatではcacheableなので、CI初回runでcacheable entryが作られない条件をinput log・packageごとのhit分布・local/CI差・race/mtime/env差から特定する。最小の修正があれば実装し、benefitが小さければ不採用decisionとして記録する。

### D. goparser inspect wrapperをbatch inspectへ移行して効果を測る（小〜中・検証）

lane Bのbatch inspectをgom-usecases `goparser-inspect` wrapperから使い、`ParserState`級の全件探索でprocess-per-position版とのwall/result一致を比較する。batchで十分ならwrapper内部だけを置き換え、不足があればcompiler native化の具体的要求として記録する。workspace references/queryの実装はこのlaneに含めない。

### E. Go named primitive equality fallbackを測って最適化境界を決める（中・調査+prototype）

gom-usecasesのgap inventoryでは、`token.Token`/`token.Pos`比較が`rt.Equal`/`reflect.DeepEqual`へ落ち、real parser hot pathで大きい。underlying scalarが分かるimported named primitiveへ限り、native comparisonまたはper-type comparatorへ寄せられるかをsemantic差（NaN、nil、dynamic type）とperformanceで調査する。arithmetic/comparison operator loweringは別scopeとし、必要ならopen questionへ残す。benefitが小さければ不採用decisionとして記録する。

## 明示的な見送り候補

- native workspace symbol search/references/query — wave98 lane Dで不採用。batch wrapperの実測不足がない限り再検討しない
- `cmd/gom` package分割・test grouping・sharding重み付け — wave98 lane Cで不採用
- `extract-test-cache.py`のGo cache layout依存の事前 hardened 化 — 現行Goでは実CI hit済み。Go version更新や実害が出たときに見直す
- reflection-based Go AST adapterの一般的なconverter生成 — goparser側でtype-specific converter prototypeを計測するまではupstream issue化しない
- generated Go name collisionのdiagnostic/guide改善 — 現行suffix dedupはspecどおりで、改名回避もできた。優先度は低く今回は追跡だけに留める
- fuzz週次schedule実挙動観測 — 引き続き優先度低

## 台帳同期メモ

- A/Bは既にTODO化済み。実装laneで`[x]`にする
- Cは調査laneなので採択時点ではTODO化しない。修正が決まればlane内でdecision/TODO整理する
- Dは検証lane。gom-usecases側の変更が必要な場合は別repo PRとして扱う
- Eは調査lane。最適化を採用する場合だけimplementation laneへ分ける
