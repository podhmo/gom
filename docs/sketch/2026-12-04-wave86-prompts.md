# wave86 prompts（草案・採否未確定）

- 日付: 2026-12-04
- 入力: [wave85 round](2026-12-04-wave85-round.md)、TODO、open-questions、implementation-gaps

実行順案: A → B → C。採否はpodhmo確認後に確定する。

## lanes

- A. prior `.gomi` の透明alias spelling carry（小〜中・条件付き実装）: wave85 lane F残件。同packageのarity-0 transparent aliasに限定し、expanded signatureが変わらない範囲でprior公開宣言のalias spellingを再生成draftへcarryできるかprototypeで見る。正規化が曖昧・import qualifierと衝突するならscopeを記録して縮める
- B. durableな短い private-name claim（小・条件付き実装）: wave85 lane F残件。まず `//gom:private type T` をauthor-writtenなdurable claimとして解釈し、concrete implementation declarationのshapeが変わっても隠し続けるかprototypeで見る。`fn` / `let` のname-only形はこのlaneでは実装せず、type claimの効果を見て別decisionへ分ける
- C. `gom eval` / REPL公開の採否（中・調査、繰り越し）: `internal/eval` oracleとcompiled semanticsの差、Go interop/並行の扱い、需要を整理して公開範囲を決める。優先度が低いなら再度繰り越し

## 明示的な見送り

- compiler coreへalias provenanceを残すこと（wave85 lane Fで過大と判断）
- wildcard/grouped private claimの導入
- lane Bでauto-generated exact claimの規則を変えること
- lane Aでalias spellingを conformance 上の意味へ格上げすること

## 採否インタビュー用の確認点

1. lane A/Bは両方採用するか、どちらかだけに絞るか
2. lane C（eval/REPL）は今回採用するか、再び繰り越すか
