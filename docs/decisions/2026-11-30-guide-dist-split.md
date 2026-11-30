# gom-agent-guide の配布対象と repo 専用記述の分離

- 状態: 採用
- 日付: 2026-11-30

## Problem

`skills/gom-agent-guide/` は「`gom` コマンドとして publish された
環境で .gom を書くエージェント」向けの説明書だが、compiler repo 内で
開発する前提の記述（repo layout、spec-fixture ハーネス、
`make check`、tutorial/bench 運用、`docs/`・`testdata/`・`internal/`
へのポインタ）が混ざっていた。配布環境ではこれらの参照先が存在せず、
全て死リンクになる。

クリーン環境実験（[sketch](../sketch/2026-11-30-guide-dist-experiment.md)、
issue #401）で、現行スキルと repo 専用記述を削った版のどちらでも
エージェントが同等にタスク完了できることを確認し、削った記述が
dist では非荷重であることを実測した。

## Proposal

**分離基準**: 「配布環境（`gom` バイナリ + ユーザーのプロジェクト
のみ）にそのファイル・コマンド・対象が存在するか」。存在しない
ものへのポインタは配布 skill に残さない。

**配置**:

- 配布 skill（`skills/gom-agent-guide`、`skills/idiomatic-gom`）は
  言語/ツール利用知識のみを持つ。疑問の解決先は skill 自身と
  `gom explain`/`list`/`info`/`dump`/`schema` — バイナリが答えられる
  問い合わせを正とする
- repo 専用 knowledge は `skills/gom-compiler-dev`（新設）に集約:
  spec-fixture playbook、`testdata/` スイート運用、repo checks、
  tutorial harness、bench、repo 内で normative な docs の一覧。
  `docs/design.md` §3/§7 と `AGENTS.md` がそれぞれ layout・作業
  ルールの正であり、skill は運用詳細を持つ
- `skills/` は配布 skill と repo 専用 skill（`gom-compiler-dev`、
  `fuzz-finding-triage`）の混在を許す。区別は description と
  内容の dist 自足性で判断する
- `spec §N` のような節番号引用はパスを持たない provenance として
  配布側に残してよい（repo 読者には索引になる）

## 未決（open-questions へ）

- 配布経路: スキルを `gom init` がプロジェクトへ emit するか、
  バイナリ埋め込みリソースを `gom` サブコマンドが dump するか、等
- compiler-registered メンバ（`Go.Map`/`Go.Slice`/`Ptr`/`Go.conv` 等）
  の署名索引の提供方法（reference 増補 vs `gom info` の拡張）

## Verification

クリーン環境 3 アーム実験 — [sketch:
guide-dist-experiment](../sketch/2026-11-30-guide-dist-experiment.md)。
trimmed 版で repo 専用記述の不在による劣化がないことを確認済み。
