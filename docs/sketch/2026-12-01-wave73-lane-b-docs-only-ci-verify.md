# wave73 lane B docs-only CI 検証

## 対象と前提

docs-only PRでも現行CIでは `check` / advisory `fuzz` が毎回fullに走る。ただし `docs/error-codes.md` と `docs/decisions/README.md` には生成sync testがあるため、単純な全省略はできない。trigger-level path filteringは required checkが Pendingに残りうるので、branch protection設定へ依存しない形が必要だった。

## 決定と実装

[docs-only CI decision](../decisions/2026-12-01-docs-only-ci-lightweight.md) に従い、workflow triggerは変えず、job内で変更pathを分類する形を実装した。

- `scripts/ci-docs-only.sh`
  - pull request以外、base SHAなし、diff失敗、空diffはすべて `false`（full check）
  - `docs/**`、`README.md`、`TODO.md`、`TODO-archive.md`、`AGENTS.md`、`CLAUDE.md` だけの差分なら `true`
  - `skills/**` は embedded guide、`tutorial/**` / `examples/**` は executable fixture/Pagesへ効くため allowlistに入れない
- `.github/workflows/ci.yml`
  - `check` はdocs-only時に `TestErrorCodesDocInSync` / `TestDecisionsReadmeInSync` だけ実行し、重いstepをskip
  - `fuzz` はdocs-only時に setup-go / `make check-fuzz` をskip
  - main pushとmixed PRでは従来どおりfull check/fuzz

## 検証

- 実測コスト確認: lane R CIでは `check` 約4分15秒、`fuzz` 約1分46秒。docs sync testはlocalで `internal/diag` 約1.34秒、`decisionsdoc` 約0.17秒
- classifierの一時git repo検証:
  - `docs/x.md` only → `true`
  - root `README.md` only → `true`
  - docs + allowlist外file → `false`
  - push event扱い → `false`
- `sh -n scripts/ci-docs-only.sh` pass
- `.github/workflows/ci.yml` / `tutorial-pages.yml` は YAML parse pass
- `go generate ./internal/tool/decisionsdoc` で decisions indexを再生成
- `go test ./internal/tool/decisionsdoc -run TestDecisionsReadmeInSync -count=1` pass
- `git diff --check` pass

## 残件

このPR自体は workflow/scriptを変更するためdocs-only経路の実地検証にはならず、CIではfull checkが走る想定である。docs-only経路は merge後の最初のdocs-only PRで確認する。job内分岐のため、trigger-level filteringのように required checkが欠ける構造ではないが、GitHub上の挙動もそのPRで観測する。

この lane はCI/docs運用だけを変える。compiler behaviorは変えていない。
