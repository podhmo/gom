# wave95 prompts

- 日付: 2026-12-05
- 状態: 採択済み（2026-12-06、A-G全採用）
- 入力: [wave94 round](2026-12-05-wave94-round.md)、TODO、implementation gaps、race/fuzz/CI decisions

採否: podhmoと対話のうえA-G全採用（2026-12-06）。

実行順（確定）: A → B → F → G → D → E → C

## lanes

### A. fuzz advisoryをmain push + 週次scheduleへ絞る（小・実装）

wave94 lane Dで決定済み。PR既定実行をやめ、issue起票条件をscheduleへ広げ、`FUZZTIME=25s`は維持する。workflow変更後、手動/高risk PR向けのlocal `make check-fuzz`導線をdocsへ残す。TODO登録済み。

### B. incremental cacheがposition-only editでgenerated `//line`を更新しないgapを直す（小〜中・bugfix）

wave94 lane Hで発見。canonical token hashはcomment/blank/positionを除く設計だが、generated artifactは`//line file:N`へ位置情報を持つ。comment追加だけのeditでcache hitし、artifact freshnessとdebug位置がsemantic regenerationまで古い。cache keyへposition-relevant inputを別途載せるか、position-only regeneration境界をdecisionして修正する。

### C. race対象分割をregistry入力で試す（中・計測+実装判断）

wave94 lane BでAST registry gateが入った。`cmd/gom`、`internal/build`、`internal/fuzzutil`、`internal/goimport`、`rt`だけraceを掛けるtrialを作り、warm/cold CPU時間とwall timeを測る。benefitが小さい、またはchild-process coverage上の注意が大きいなら不採用理由をdecisionへ記録する。registry自体は維持する。

### D. PR test result cacheの実効を観測する（小・計測）

wave94 lane Aはworkflowを分けたが、chain中は`pull_request branches: [main]`のため実PRでのcache hit/missを観測できなかった。merge後のPR CIでcache hit率、节约時間、miss原因を確認し、必要ならinput tracking漏れだけを修正する。race分割やexperiments cache policyは対象外。

### E. compile-only `go/types`移行の追加対象を棚卸しする（小・調査）

wave94 lane Cは単一package prototypeのみ。link/実行/Go diagnostic foldingを必要としないcompile-only testが他に残るか数え、移行benefitが小さいことを確認して閉じる。複数件あり時間削減が見込める場合だけ実装laneへ分ける。workflow変更なし。

### F. `.gomi` private claim運用guideを整備する（小・ドキュメント）

gom-usecases PR #30で、internal type追加前のdurable claim、W0005 canonical replacement、public block除去、W0006矛盾解消の手順管理が負荷になっている。まず確定している運用知識をgom-agent-guideへ整理する。TODO登録済み。

### G. `.gomi` private化支援とrepair assistantを調査する（中・調査）

internal typeのpublic draft事故をwarning/抑止/auto-privateで防げるか、exact private claimのconfirm付きrepair assistantを再検討できるかを調べる。wave94 lane F decisionをすぐ覆さず、PR #30の再観測をevidenceとして採否を決める。

## 明示的な見送り候補

- generated artifact review toolingの独自実装 — wave94 lane Hはcompiler出力変更なし・reviewer toolingで扱う決定。GitHub側のcollapseで足りる限り優先しない
- compile-only検査の全面`go/types`化 — module-local dependency/materializationとdiagnostic fidelityの境界が大きい
- child generated binaryのrace coverage拡大 — 別build modeが必要で、root test binaryのrace分割とは別問題

## 台帳同期メモ

- lane A/Fは採択前からTODO登録済み。重複登録しない
- lane Bは採択に伴いbug TODOへ登録する
- lane C/D/E/Gは調査・計測または実装判断を含むため、実装確定分だけを後続decisionに応じてTODO化する
