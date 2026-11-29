# wave66 再開 prompt

@podhmo/gom

Gom repository `/home/ubuntu/repos/gom` で wave66 を実行してください。まず `AGENTS.md`、`docs/ja/wave-process.md`、`.gom`/`.gomi` を触る前に `skills/gom-agent-guide` を読んでください。

wave65 の lane PR #383/#384/#386/#387/#388/#389 が merge 済みか確認してください。未 merge なら wave66 実装へ進まず、lane merge 待ちとして報告してください。merge 済みなら closeout PR が merge 済みか確認してください。closeout 未 merge なら wave66 実装へ進まず、closeout merge 待ちとして報告してください。closeout merge 済みなら最新 main commit の CI（check / fuzz advisory）を確認し、失敗していたら原因を切り分けて報告してください。

wave66 の採用 lane・順序・scope は `docs/sketch/2026-11-30-wave66-prompts.md` に確定済みです。採否インタビューをやり直さず、このファイルを正本としてください。

採用順:
1. lane A: invalid variant fallback の inline cost を下げる
2. lane B: idiomatic-gom skill の初版を作る
3. lane C: tutorial HTML を GitHub Pages で公開する
4. lane D: `@`-attribute と `//gom:` directive の選択基準を調査する（実装しない）
5. lane E: `gom info` uppercase/type/multi-name `let` default を見直す
6. lane F: module publish workflow を調査する（実装しない）

運用:
- 子セッションは使わず、そのセッション内で直列に作業する
- 日本語で簡潔に報告する
- lane PR 群とは別に closeout PR を作り、wave 完了は closeout PR merge
- lane merge 後の実装 bug は closeout に混ぜず、小さい follow-up PR に分ける
- PR は GitHub stacked PRs として全部直列に積む
- merge は podhmo が行う。Devin は merge しない
- 完了前に `gofmt -l .`（空）、`go vet ./...`、`go test ./...`、`sh scripts/check-sumtype.sh` を通す
