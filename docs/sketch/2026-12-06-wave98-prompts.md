# wave98 prompts

- 日付: 2026-12-06
- 状態: 採択済み（2026-12-06、A-D全採用）
- 入力: [wave97 round](2026-12-06-wave97-round.md)、TODO、open-questions

採否: podhmoと対話のうえA-D全採用（2026-12-06）。

実行順（確定）: A → B → C → D

## lanes

### A. non-type public memberがprivate typeを参照する場合のrepair境界を決める（中・調査+decision）

wave96のW0007は新規public type draft suppressionに限定した。既存public fn/let/type aliasが参照するtypeを後からprivate化すると、生成`.gomi`がhidden typeを参照するinvalid artifactになり得る。gom-usecasesの操作順をfixtureで再現し、warningのみ・public member suppression・既存public member維持のどれを正とするかdecisionする。実装まで行う場合はdecisionで明示した最小範囲に絞る。

### B. PR test cacheのquota containmentを実装する（小〜中・実装）

wave97 lane Cでimmutable PR keyの効果は確認できたが、PRごとにtest shard合計約700MB残る。cache entryの内訳を測り、PR cacheからGOMODCACHE/staticcheck cacheを外す、GOCACHEと共有dependency cacheを分ける、cross-PR/main seedを使う、のうち最小の効果が大きいものをdecisionして実装する。保存量とsame-PR hit率をbefore/afterで記録する。

### C. `cmd/gom` test packageのcache粒度とcritical pathを計測する（小〜中・調査）

same-PR cache hit後も`cmd/gom`変更がcritical pathに残りwallが下がらなかった。`cmd/gom`内のtest時間分布を計測し、package分割・test grouping・sharding重み付けのどれが効くかを試す。benefitが小さければ不採用decisionとして記録する。


### D. 大きなfileでのsymbol definition/reference navigation改善を決める（中・調査+decision）

gom-usecasesの[inspect-wrapper記録](https://github.com/podhmo/gom-usecases/blob/main/docs/sketch/ja/2026-12-06-goparser-inspect-wrapper.md)で、exact `FILE:LINE:COL`指定そのものはdefinition jumpに有効だが、agentが列位置を作る操作はbrittleと分かった。declaration名位置の扱い、batch inspect、workspace symbol search/references、query的な入口、外部wrapper継続を比較し、問題を解く最小のcompiler native機能とwrapperへ残す境界をdecisionする。queryは回答候補の1つであって前提にしない。実装はdecision後の別laneへ分ける。

## 明示的な見送り候補

- non-type public member suppressionの自動実装 — repair境界をdecisionする前に実装しない
- navigation改善の実装 — Dのdecision前にquery interfaceなど具体解へ固定しない
- cross-PR/main seed cache policyの全面採用 — quota containment計測前に広げない
- fuzz週次schedule実挙動観測 — 引き続き優先度低

## 台帳同期メモ

- Aは未決事項なので採択時もTODOへ移さず、decision後に必要な実装だけTODO化する
- Bは採択時にTODO化する
- C/Dは調査laneなのでTODO化しない
