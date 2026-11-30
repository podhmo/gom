# wave68 lane A: why/idiomatic 分離の検証

- 日付: 2026-11-30
- lane: A（idiomatic-gom の why/idiomatic 分離を決めて反映する）
- prompts: [2026-11-30-wave68-prompts.md](2026-11-30-wave68-prompts.md)
- decision: [2026-11-30-why-idiomatic-separation](../decisions/2026-11-30-why-idiomatic-separation.md)
- 入力: DMMF-1 実験 [PR #415](https://github.com/podhmo/gom/pull/415) / [記録](2026-11-30-dmmf-1-ordertaking-experiment.md)

## 実施

- `docs/why.md` を新設し、採用前の読者が必要とする適合/不適合、generated Go の扱い、低リスクな adoption path を独立文書へ移した
- `skills/idiomatic-gom` から `When Gom is worth writing` の適合表と weak-fit の説明を取り除き、post-adoption design judgment skill であることを冒頭で明示した
- README の first-read 段落と document map に Why Gom / idiomatic-gom の導線を追加した
- open-questions の idiomatic-gom 内容分離項目を decision リンクつきで `[x]` にした

## 判断

why は `docs/ja/why.md` や skill 内 section ではなく英語 `docs/why.md` を正とした。理由は、README/tutorial/skill と同じ公開導線の言語に揃えること、配布 skill は post-adoption execution knowledge に絞る wave67 lane G の配布境界と一致させること、D-3 README 最終化を待たずに詳細を独立文書へ避難できること。採用前評価を binary embedded guide に入れる必要はないと判断した。

## 検証

- `rg` で `When Gom is worth writing` / weak-fit 相当の採用前 pitch が `skills/idiomatic-gom` に残っていないことを確認
- `go generate ./internal/tool/decisionsdoc` で decisions README を同期
- `go test ./skills` / `go test ./internal/tool/decisionsdoc` / `git diff --check` を実施（結果は PR 本文）
- 言語仕様・compiler 実装の変更なし

## 残件

- `docs/why.md` の日本語版は作らない。必要なら translation として追加するが、責務分離は変えない（decision に記録）
- DMMF-1 由来の guide/spec の事実誤認修正は lane B。why/idiomatic の分離とは別に実施する
