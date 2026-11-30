# wave67 resume prompts

状態: wave67 中断用（2026-11-30）。このファイルは lane 採否を変えない。正本は引き続き [wave67 prompts](2026-11-30-wave67-prompts.md)。

## 再開時の前提

- repository: `/home/ubuntu/repos/gom`
- 子セッションを使わず、そのセッション内で直列に作業する
- 日本語で簡潔に報告する
- PR は GitHub stacked PRs として直列に積む。merge は podhmo が行う。Devin は merge しない
- lane merge 後の実装 bug は closeout に混ぜず、小さい follow-up PR に分ける
- 完了前に `gofmt -l .`（空）、`go vet ./...`、`go test ./...`、`sh scripts/check-sumtype.sh` を通す
- `.gom` / `.gomi` を触る前に `skills/gom-agent-guide`、compiler 開発では `skills/gom-compiler-dev` も読む

## 2026-11-30 15:55 時点の進捗

stack #407（base: main）:

1. lane A: PR #405 `devin/1796020356-wave67-lane-a-inline-cost` — generated match payload extraction の emission-time copy elision。inline cost `scoref2p1` 54→34、`scoref2p2` 80→50
2. lane B: PR #406 `devin/1796021134-wave67-lane-b-unknown-directives` — unknown `//gom:` directive 診断方針 decision。実装は TODO 化済み
3. lane D: PR #408 `devin/1796021645-wave67-lane-d-cli-help` — 残りサブコマンドの positional help
4. lane E: PR #409 `devin/1796021850-wave67-lane-e-stdlib-display-path` — stdlib inspection summary path canonicalization
5. この resume prompts PR — lane F/G/H + closeout の再開用

main commit `fc2d12eb`（wave66 closeout）の CI は check / fuzz advisory とも success を確認済み。Pages はユーザー報告どおり確認済み。lane A の PR CI では staticcheck が `walk.go` の unused bool wrapper を検出し、`wave67 lane A: drop unused use predicates` で修正して push 済み。

## 再開 prompt 本文

```text
@podhmo/gom

Gom repository `/home/ubuntu/repos/gom` で wave67 を再開してください。まず `AGENTS.md`、`docs/ja/wave-process.md`、`.gom`/`.gomi` を触る前に `skills/gom-agent-guide` を読んでください。compiler 開発では `skills/gom-compiler-dev` も読んでください。

wave67 の採用 lane・順序・scope は `docs/sketch/2026-11-30-wave67-prompts.md` が正本です。採否インタビューをやり直さないでください。中断時点の状態は `docs/sketch/2026-11-30-wave67-resume-prompts.md` にあります。

済: lane A/B/D/E。stack #407 の PR #405/#406/#408/#409 と resume prompts PR を確認し、未 merge ならその top branch から続けてください。merge 済みなら最新 main から残り lane を積み直してください。既存 stack の CI / review も確認し、失敗があれば先に直してください。

残り順:
1. lane F: module 外 `gom run` / `gom init` が未公開ローカルビルドで失敗する問題を直す
2. lane G: 配布版 skill/docs の提供経路と組み込み面索引の境界を調査する（実装しない）
3. lane H: 初回 toolchain release の準備作業を決める
4. closeout PR

lane C（idiomatic-gom skill の実使用レビュー）は wave67 では実施しません。wave68 送りです。再開時は「なぜ Gom を使うのか」（`docs/ja/why.md` 相当）と「Gom 採用後に idiomatic なコードを書く方法」の分離方針を先に決めます。

運用:
- 子セッションは使わず、そのセッション内で直列に作業する
- 日本語で簡潔に報告する
- lane PR 群とは別に closeout PR を作り、wave 完了は closeout PR merge
- lane merge 後の実装 bug は closeout に混ぜず、小さい follow-up PR に分ける
- PR は GitHub stacked PRs として全部直列に積む
- merge は podhmo が行う。Devin は merge しない
- 完了前に `gofmt -l .`（空）、`go vet ./...`、`go test ./...`、`sh scripts/check-sumtype.sh` を通す
```

## lane F/G/H の入口

### lane F

scope: 未 publish local build・offline・明示的 source checkout 利用の bootstrap。公開済み release の versioned require 解決は変えない。offline/local smoke test を足す。

入口: `cmd/gom/run.go` の `ensureScratchModule`、`cmd/gom/init.go` の `toolchainRequirement`、関連 test は `cmd/gom/run_test.go` / `cmd/gom/init_test.go`。`docs/sketch/2026-11-30-guide-dist-experiment.md` の「ツール側の発見」に再現観測がある。

### lane G

scope: decision のみ。dist skill/docs の提供経路（`gom init` 簡易 SKILL.md・binary embedded dump・module 同梱・upstream link）と compiler-registered メンバ索引（`Go.Map`/`Go.Slice`/`Ptr`/`Go.conv`）の配置を一緒に決める。実装しない。

入口: `docs/sketch/2026-11-30-guide-dist-experiment.md`、`docs/decisions/2026-11-30-guide-dist-split.md`、open questions の GUIDE-DIST / compiler-registered メンバ索引。compiler-registered 面は `internal/stdlib/builtin.go` 系。

### lane H

scope: 実際の tag push はしない。release checklist、artifact freshness gate、proxy/consumer smoke、rollback/retract 方針を docs または workflow に決める。proxy smoke は `go install github.com/podhmo/gom/cmd/gom@vX.Y.Z` した binary が clean module 外で local copy/replace なしに `gom run` / `gom init` できることを含める。

入口: `docs/decisions/2026-11-30-module-publish-workflow-boundary.md`、wave66 lane F round/verification、`.github/workflows/`、stdlib freshness gate（`internal/stdlib` tests、`scripts/`）。

## closeout で残ること

- round 記録 `docs/sketch/2026-11-30-wave67-round.md`
- TODO/open-questions の promotion と GC 要否の確認
- skill sync（`skills/gom-agent-guide` / `skills/gom-compiler-dev` / `.devin/skills` symlink や snippet test）
- index/README pass、implementation-gaps ledger sweep
- wave68 prompts draft（lane C を先頭候補。why と idiomatic の分離方針を先に決める）
- 全 lane merge 状況の確認。wave 完了は closeout PR merge
