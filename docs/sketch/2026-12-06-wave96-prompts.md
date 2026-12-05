# wave96 prompts

- 日付: 2026-12-06
- 状態: 採択済み（2026-12-06、A-C採用・D見送り）
- 入力: [wave95 round](2026-12-06-wave95-round.md)、TODO、open-questions、wave95 decisions

採否: podhmoと対話のうえA-C採用、D見送り（2026-12-06）。

実行順（確定）: C → B → A

## lanes

### A. private memberを参照するpublic draftの抑止を実装する（中・実装）

wave95 lane Gで採用方針を決定。`gom info`が同packageのprivate/未公開typeを参照する新規public type declarationをdraftへ出すとき、invalidな`.gomi`を書かずwarningで明示修復を要求する。typed surfaceで参照を判定し、warning code、structured data、spec、CLI testを整備する。TODO登録済み。gom-usecases PR #30の[rhs-context記録](https://github.com/podhmo/gom-usecases/blob/f74fde84c904315c2fa681cef9a1b42e215b0242/docs/sketch/ja/2026-12-06-goparser-rhs-context.md)でも、private payload参照を持つpublic draftがwarningなしで生成されE0201へ至る再現が確認された。

### B. exact private claimの`--repair-private` assistantを実装する（中・実装）

wave95 lane Gで採用方針を決定。explicit flag付き`gom info`だけ、prior exact claimをcanonical replacementへ更新してpublic draft復帰を抑える。W0006・新規member・durable claimには触れず、repairをreportする。CLI/report/spec surfaceから整備する。TODO登録済み。

### C. PR test result cache populationをPR branch cacheで成立させる（小〜中・実装+観測）

wave95 lane Dで実hit率0を観測。mainの`-count=1` auditはcache entryを残さないため、まずPR自身が実行済みのcacheable test結果を同じPRの後続runへ保存できるかを試す。GitHub Actions cacheのbranch scopeとquota影響を確認し、PR runでsaveを許可するworkflow変更と、同一PR内でのhit率観測を行う。cross-PR/main seed policyまで広げない。

## 明示的な見送り候補

- fuzz週次schedule実挙動観測 — Dは2026-12-06の採否対話で見送り。main push挙動は確認済みで、週次待ちのcostに対し優先度が低い
- race対象分割 — wave95 lane Cでwarm benefit約2.1%、cold悪化、coverage uncertaintyのため不採用
- compile-only `go/types`追加移行 — wave95 lane Eで条件を満たす残件なし
- generated artifact review toolingの独自実装 — wave94 lane Hのreviewer tooling decisionを維持
- `fn` / `let` name-only durable private claim — wave94/wave95 decisionどおり不採用を維持

## 台帳同期メモ

- A/Bは採択前からTODO登録済み。重複登録しない
- Cはopen questionを採否確定へ更新する。採用時はworkflow実装TODOへ移す
- Dは見送り。必要になったら別途観測する
