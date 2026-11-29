# wave63 resume prompt

新規 session には以下をそのまま貼る。wave63 の採用 lane・順序・scope の正本は [2026-11-29-wave63-prompts.md](2026-11-29-wave63-prompts.md)。

```text
@podhmo/gom

Gom repository `/home/ubuntu/repos/gom` で wave63 を実行してください。まず `AGENTS.md`、`docs/ja/wave-process.md`、`.gom`/`.gomi` を触る前に `skills/gom-agent-guide` を読んでください。

wave62 の lane PR #359/#360/#362/#363/#364/#365 は merge 済みです。開始前に closeout PR #366 が merge 済みか確認してください。未 merge なら wave63 実装へ進まず、closeout merge待ちとして報告してください。merge 済みなら最新 main commit の CI（check / fuzz advisory）を確認し、失敗していたら wave63 実装へ進む前に原因を切り分けて報告してください。

wave63 の採用 lane・順序・scope は `docs/sketch/2026-11-29-wave63-prompts.md` に確定済みです。採否インタビューをやり直さず、このファイルを正本としてください。

採用順:
1. lane A: examples の `read_all` を stdlib traversal へ寄せる
2. lane B: generated `.go` placement / ephemeral build 境界を調査する（実装しない）
3. lane C: `gom info` の新規 helper public default を決める。採用時の実装は小さい範囲に限定する
4. lane D: `@extern` backing validation の境界を調査する（実装しない）
5. lane E: generated-code benchmark baseline を記録し、次の workload を決める。CI 実行や閾値 failure は入れない
6. lane F: tutorial HTML 化の方式を調査する（実装しない）。要件・比較候補・theme 候補は `docs/sketch/2026-11-29-wave62-prompts.md` の見送り候補セクションを正本にする

運用:
- 子セッションは使わず、そのセッション内で直列に作業する
- 日本語で簡潔に報告する
- lane PR 群とは別に closeout PR を作り、wave 完了は closeout PR merge
- lane merge 後の実装 bug は closeout に混ぜず、小さい follow-up PR に分ける
- PR は GitHub stacked PRs として全部直列に積む
- merge は podhmo が行う。Devin は merge しない
- 完了前に `gofmt -l .`（空）、`go vet ./...`、`go test ./...`、`sh scripts/check-sumtype.sh` を通す
```

## closeout 後の確認

wave63 lane PR #367/#368/#370/#371/#372/#373 を podhmo が merge したら、closeout PR の round merge 状態と最新 main CI を確認する。check / fuzz advisory が失敗していれば原因を切り分け、closeout merge 前に小さい follow-up PR へ分ける。lane merge 後の実装 bug は closeout に混ぜない。closeout PR 自体は merge しない。
