# wave92 prompts

- 日付: 2026-12-05
- 状態: 採択済み（2026-12-05、podhmoインタビュー）
- 入力: [wave91 round](2026-12-05-wave91-round.md)、TODO、open-questions、implementation-gaps、problems棚卸し

実行順: A → B → C（podhmo確定）。採用: A/B/C。草案DはAへ統合。

共通実行条件: 1 lane = 1 branch = 1 PR。前lane未mergeならchainして積み、GitHub stacked PRsの規範に従う。mergeはpodhmo。A/B/Cはすべて調査laneであり、catalog・CI・`gom install`の実装変更は行わない。wave91 closeout merge後に、次のターン（tick）として開始する。

## lanes

### A. concept導線の実利用調査とcatalog/explanationの再評価基準を作る（中・調査）

wave91 lane Dでconcept catalogは20件上限まで埋まり、lane Cではcompile error textやJSON diagnosticへの自動提示は不採用になった。wave91 closeout後の予備集計では、go/ast書き換えsession（PR #465/#565/#584系）でE0401/E0301/E0101/W0501が観測された。既存`match-patterns`/`curried-application`/`go-conv`とlane D追加の`go-slice-ownership`には需要実証がある一方、E0101の改行・block/match arm区切りに対応するconceptは未収録で、`record-spread-arguments`と`concurrency-primitives`はこのworkloadでは利用・error evidenceがなかった。

archived/recentなDevin sessionと`gom explain`利用導線を対象に、`--search`のhit精度・不足語・error codeごとのconcept適合度・curated explanationでは不足するcompile error事例を調べる。頻度実証とguide章coverageを分けたcatalog入替基準、および`gom explain CODE`限定のprimary concept表示を再評価すべきかどうかをdecisionへまとめる。diagnostic streamとJSON schema拡張は対象外。catalog entryの追加・入替・表示実装は行わない。

### B. CI test cache/race対象の計測lane（中・調査）

open questionsにあるCI高速化のうち、`go test` cacheとrace対象分割のどちらが安全に効くかを現行CIログとローカル計測で比較する。cacheを使う場合の入力追跡漏れ検出、race対象packageの機械的判定方法を設計する。CI workflowやtest harnessの変更は行わず、採用判断に必要な計測値・リスク・推薦案をdecisionへまとめる。

### C. `gom install`の設計調査を行う（中・調査）

wave91では見送った項目。外部module/install先/cache/Go module version解決の境界を調べ、v1に入れるかどうかの判断材料を作る。`go install`互換の程度、Gom package artifactとgenerated `.go`の扱い、stdlib/toolchain version一致性を論点に含める。実装しない。調査結果はv1 scope判断と最小設計契約をdecisionへまとめる。

## 台帳同期メモ

- lane Aはwave91 lane C/Dの残件から採択された調査lane。実作業は確定していないためTODOへは登録しない
- lane Bはopen questionsの`go test` cache/race対象分割に対応する調査lane。採択済みpromptsリンク付きでarchiveへ移し、実作業TODOは登録しない
- lane Cはopen questionsのfuture work `gom install`に対応する調査lane。採択済みpromptsリンクを注記し、実作業TODOは登録しない
- 調査結果として実装が採用された場合は、そのdecision/promptsに基づいて通常どおりTODOまたは次wave promptsへ同期する

## 明示的な見送り候補

- 草案Dの独立lane化 — lane Aへ統合
- labeled run reorder/E0401 wording — wave90 closeoutで現行spec/fixture済みと確認
- Unicode一般処理 — string byte surface decisionで対象外のまま
- `gom inspect` reference index/rename/workspace fuzzy search — 現行forward navigation scope維持
- stdlib `str`の追加操作 — 需要の具体例がない限り見送り
- test performanceの広い継続改善 — Bの採否判断材料に限定し、包括programにはしない
