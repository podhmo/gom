# wave97 prompts

- 日付: 2026-12-06
- 状態: 採択済み（2026-12-06、A-C全採用）
- 入力: [wave96 round](2026-12-06-wave96-round.md)、TODO、open-questions、wave96 decisions

採否: podhmoと対話のうえA-C全採用（2026-12-06）。

実行順（確定）: B → A → C

## lanes

### A. `.gomi` private assistant群をgom-usecasesの実例で検証する（中・検証+必要時修正）

wave96 A/Bで入ったW0007と`--repair-private`を、gom-usecases PR #30系のprivate claim事故へ適用したときの操作手順を検証する。実repoを壊さないfixture/copyで、stale exact claim repair、durable type claim、private参照suppressionの順序を確認する。不足があればgom側の小さい修正またはguide補足へ分ける。gom-usecases PR #34の[main1589再検証](https://github.com/podhmo/gom-usecases/blob/a5e9f986c78486ab2984d7b59fcc47ded70a7380/docs/sketch/ja/2026-12-06-goparser-main1589-recheck.md)ではW0007 suppression、`--repair-private`、W0006維持が最小再現で確認済みなので、このlaneは最小再現の再確認ではなくgoparser実運用への適用確認へ絞る。

### B. private reference suppressionのedge coverageを強化する（小〜中・実装）

wave96 lane Aのfixed-point suppressionについて、type parameter、import aliasを含むpayload、multi-file package、exact stale claim、W0006 contradictionの挙動をCLI testで固定する。誤判定があればtyped surface/rendered surfaceの判定を修正する。

### C. immutable PR test cacheの実運用効果を観測する（小・観測）

wave96 lane C merge後の実PRで、コード変更を伴うsame-PR pushのcache hit率・job wall・cache quota使用を観測する。immutable keyのstalenessが効果を消す場合は、refresh policy（手動削除、週次suffix、base SHA混入など）を比較してdecisionする。cross-PR/main seed policyには広げない。

## 明示的な見送り候補

- fuzz週次schedule実挙動観測 — wave96採否で見送り済み
- cross-PR/main seed cache policy — wave96 lane Cのscope外。実運用観測前に広げない
- `fn` / `let` name-only durable private claim — 従来decisionどおり不採用を維持

## 台帳同期メモ

- Aは検証中心。不足が見つかった場合だけTODOへ分ける
- Bはedge test追加なのでTODO化せずlaneとして扱う
- Cは観測lane。refresh policyを変える場合はdecisionを追加する
