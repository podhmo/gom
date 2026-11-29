# wave65 resume prompt

Gom repository `/home/ubuntu/repos/gom` で wave65 を実行してください。まず `AGENTS.md`、`docs/ja/wave-process.md`、`.gom`/`.gomi` を触る前に `skills/gom-agent-guide` を読んでください。

wave64 の lane PR #375/#376/#378/#379/#380/#381 と closeout PR が merge 済みか確認してください。未 merge なら wave65 実装へ進まず、merge 待ちとして報告してください。merge 済みなら最新 main commit の CI（check / fuzz advisory）を確認し、失敗していたら原因を切り分けて報告してください。

wave65 の採用 lane・順序・scope は `docs/sketch/2026-11-30-wave65-prompts.md` に確定済みです。採否インタビューをやり直さず、このファイルを正本としてください。

採用順:
1. lane A: GOMI-FMT-1 `gom info` / `gom fmt` serialization mismatch を直す
2. lane B: MODLIB-1 module-layout example を実装する
3. lane C: BENCH-3 direct/opaque inline boundary benchmark を記録する
4. lane D: TUTHTML-2 tutorial HTML の使用導線を整える
5. lane E: case-based visibility open question を不採用 close する
6. lane F: D-3/D-4 の分割境界を調査する（実装しない）

運用:
- 子セッションは使わず、そのセッション内で直列に作業する
- 日本語で簡潔に報告する
- lane PR 群とは別に closeout PR を作り、wave 完了は closeout PR merge
- lane merge 後の実装 bug は closeout に混ぜず、小さい follow-up PR に分ける
- PR は GitHub stacked PRs として全部直列に積む
- merge は podhmo が行う。Devin は merge しない
- 完了前に `gofmt -l .`（空）、`go vet ./...`、`go test ./...`、`sh scripts/check-sumtype.sh` を通す
