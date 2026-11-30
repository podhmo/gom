# why Gom と idiomatic-gom の責務分離

- 状態: 採用
- 日付: 2026-11-30

## Problem

`skills/idiomatic-gom` の初版には、採用前の読者へ向けた「なぜ Gom を
使うのか」（導入動機・適合/不適合）と、採用後の設計判断である
「idiomatic な Gom コードをどう書くか」が混在していた。

DMMF-1 の 3 アーム実験（[sketch](../sketch/2026-11-30-dmmf-1-ordertaking-experiment.md)、
[PR #415](https://github.com/podhmo/gom/pull/415)）では、
idiomatic-gom が panic adapter のような採用後の設計分岐に実効を持つ
ことが確認できた。一方で、配布 skill は `.gom` を書く agent が読む
実行用文書であり、採用前評価のための長い導入説明を毎回読ませるのは
責務がずれている。

## Decision

責務を読者と時点で分ける。

- **why / adoption fit** は user-facing document に置く。正は
  [`docs/why.md`](../why.md) とし、README からリンクする。内容は
  Gom が向く component shape、弱い fit、generated Go の扱い、低リスクな
  adoption path とする
- **idiomatic / post-adoption design judgment** は
  `skills/idiomatic-gom` に置く。domain representation、error/nil
  boundary、Go interop ownership、mutation/concurrency、measurement を
  扱い、skill は「Gom 採用済み」を前提にする
- `skills/idiomatic-gom` には why の要約や適合表を残さない。採用前の
  読者は upstream の Why Gom へ一度だけ誘導する。配布 skill が自己完結
  すべきなのは採用後の設計判断であり、採用前評価ではない
- `skills/gom-agent-guide` は構文・toolchain reference のままとし、
  採用動機も設計判断も持たない

## 却下した配置

- **skill 内 section に留める**: 実装は小さいが、post-adoption な
  execution skill を読むたびに pre-adoption pitch が荷重になる。DMMF-1
  で有効だった設計判断部分と、一度だけ必要な導入評価を分けられない
- **README だけへ寄せる**: README は first-read として短く保ち、D-3 の
  最終化対象でもある。適合/不適合の判断材料を README だけへ増やすと、
  quick start と document map の主役がぼける
- **`docs/ja/why.md` を正にする**: spec/decision 系は日本語が中心だが、
  why は README/tutorial/skill と同じく採用前後の公開導線に置く文書なので、
  まず英語の `docs/why.md` を正とする。日本語版が必要になった場合は
  translation として追加し、正の責務分離は変えない

## Verification

lane A の反映後、`skills/idiomatic-gom` は post-adoption design judgment
だけを冒頭の責務として宣言し、`docs/why.md` は adoption fit を独立に
説明する。README は両者への導線を持つ。検証は
[wave68 lane A verification](../sketch/2026-11-30-wave68-lane-a-why-idiomatic-split-verify.md)。
