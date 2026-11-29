# wave64 resume prompt

wave63 closeout で採択済み台帳同期まで終えた wave64 開始用の貼り付け文。

```text
@podhmo/gom

Gom repository `/home/ubuntu/repos/gom` で wave64 を実行してください。まず `AGENTS.md`、`docs/ja/wave-process.md`、`.gom`/`.gomi` を触る前に `skills/gom-agent-guide` を読んでください。

wave63 の lane PR #367/#368/#370/#371/#372/#373 は merge 済みです。開始前に closeout PR #374 が merge 済みか確認してください。未 merge なら wave64 実装へ進まず、closeout merge待ちとして報告してください。merge 済みなら最新 main commit の CI（check / fuzz advisory）を確認し、失敗していたら wave64 実装へ進む前に原因を切り分けて報告してください。

wave64 の採用 lane・順序・scope は `docs/sketch/2026-11-29-wave64-prompts.md` に確定済みです。採否インタビューをやり直さず、このファイルを正本としてください。

採用順:
1. lane A: EXTERN-1 `@extern` backing type witness を実装する
2. lane B: compile fuzz の mutation-time `@extern` input を skip する
3. lane C: BENCH-2 match constructor matrix benchmark を追加する。CI 実行や閾値 failure は入れない
4. lane D: D-5 tutorial static HTML generator を実装する
5. lane E: Go 式 case-based visibility を調査する（実装しない）
6. lane F: library/module boundary example を調査する（実装しない）

運用:
- 子セッションは使わず、そのセッション内で直列に作業する
- 日本語で簡潔に報告する
- lane PR 群とは別に closeout PR を作り、wave 完了は closeout PR merge
- lane merge 後の実装 bug は closeout に混ぜず、小さい follow-up PR に分ける
- PR は GitHub stacked PRs として全部直列に積む
- merge は podhmo が行う。Devin は merge しない
- 完了前に `gofmt -l .`（空）、`go vet ./...`、`go test ./...`、`sh scripts/check-sumtype.sh` を通す
```
