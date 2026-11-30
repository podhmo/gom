# wave66 lane B: idiomatic-gom skill 初版 検証

- 日付: 2026-11-30
- lane scope: IDIOMATIC-1。Gom 使用者/エージェント向けに、なぜ Gom で書くか・設計と意思決定の整理・sum types + exhaustive match・nil safety・Go interop boundary・generated-code performance caveat を扱う。compiler 内部 guide とは分け、言語仕様は変えない

## 実装

- `skills/idiomatic-gom/SKILL.md` を追加。対象は application design / review / refactor で、内容は次の軸に限定した
  - domain alternatives を sum type へ置く
  - records / one-field record / `Option` の使い分け
  - validate once の境界設計
  - `Result` / `try` / `|?>` の error type 選択
  - Go interop の ownership / mutability boundary
  - immutable-first、mutation scope、concurrency ownership
  - generated-code performance は benchmark で判断する
- `.devin/skills/idiomatic-gom` symlink を追加し、この repo の Devin skill として参照できるようにした
- `skills/gom-agent-guide/SKILL.md` から design judgment 用の導線だけを張った。言語仕様・compiler guide の本文は変更しない
- `skills/snippets_test.go` の snippet extraction を `gom-agent-guide` 固定から `skills/<name>/` 全般へ広げ、idiomatic-gom の `gom` block も `gom check` で検証されるようにした。`gom-agent-guide` だけは snippet 0 件を fail にして、従来の guard を維持した
- review feedback を受け、nil boundary の具体手段、abstract type による validate once、Go boundary tool ladder、Go-facing ownership caveat、dated performance measurements、typed nil/shallow copy（`List (Go.Slice T)` の内側共有を含む）の注意を追加した。詳細は `references/go-boundary.md` / `references/performance.md` に分けた
- refine-slops の基準を仮想適用して文章を推敲し、強調記号・カッコ書き・曖昧な理由節を減らした。事実確認では `gom test` が `go test` を実行すること、recognized shape に限る match-cons loop、monomorphic one-field record の defined type、nil-able named Go type、benchmark count を修正した
- `agents/openai.yaml` を追加し、`gom-agent-guide` と同じ OpenAI skill 配布形に揃えた
- main の guide-dist 分割（`gom-agent-guide` は配布向け、repo 専用知識は `gom-compiler-dev`）に合わせ、performance 節から `bench/`・`docs/sketch/` への配布環境では辿れない参照を外した。測定値自体は generated-code performance の利用者向け知識として残し、再現は「自分の生成コードを測る」手順へ寄せた

## 検証

- `go test -count=1 ./skills` pass
- code fence の内容は推敲前後で同一であることを script で確認
- symlink contract は既存 `TestSkillSymlinks` が検査する
- skill 内の compiling examples は `TestSkillSnippets` が検査する

## 読み取りと境界

初版は「意思決定の checklist」に寄せ、個別構文の再説明を避けた。`gom-agent-guide` と重複する syntax/toolchain 知識はリンクに留め、こちらは type design・boundary・ownership・measurement だけを持つ。

言語仕様の変更、compiler 内部 guide の再編、tutorial/examples の改修は scope 外。performance 節は wave66 lane A の invalid variant fallback 改善後の数値を日付付きで書き、恒久仕様ではなく再計測対象として扱う。

## 残件

- 実使用レビューはまだない。利用者/エージェントが迷った箇所を見て、例や checklist の不足を後続 wave で補う。PR review で指摘された nil safety / validate once / interop ladder / performance facts は取り込み済み
- `.gomi` 公開面・module publish との関係は最小限の記述。publish workflow は wave66 lane F の調査対象
