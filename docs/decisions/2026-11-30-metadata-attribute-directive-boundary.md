# `@`-attribute と `//gom:` directive の選択基準

- 状態: 採用
- 日付: 2026-11-30

## 文脈

spec 付録 A は `//gom:` directive の catalog を持ち、本文は `@test` / `@tailrec` / `@extern` / `@method` の attribute を個別に定義する。しかし、新しい metadata を追加するときに `@foo` と `//gom:foo` のどちらへ置くかの基準はなかった。単純な「`//gom:` は `.gomi` metadata」では `//gom:embed`（`.gom` 内・declaration-attached・codegen 意味あり）を説明できない。

## 現状の分類

| metadata | 位置 / 付着 | 主な意味 | 生成者 |
| --- | --- | --- | --- |
| `@test` | `.gom` の declaration | test-only scope と build/test 出力分割の宣言 semantics | author |
| `@tailrec` | `.gom` の `fn` | 自己末尾再帰の要求と診断 | author |
| `@extern` | `.gom` の `fn`/`let` | 実装生成を止め、外部 backing 契約にする | author |
| `@method` | `.gom` の `fn` | Go method/interface 用の codegen 契約 | author |
| `//gom:allow` | `.gom`、file scope | 診断の格下げ/抑制だけ。プログラム意味は変えない | author |
| `//gom:noescape` / `//gom:result-notaint` | `.gomi` の signature | package 境界を渡る escape/taint 情報 | 主に machine（`gom info`） |
| `//gom:mutable` | `.gomi` の型宣言 | 実装の見えない型の可変性表明 | author、再生成が carry |
| `//gom:abstract` / `//gom:private` | `.gomi` | interface surface と再生成 intent | author または `gom info` |
| `//gom:embed` | `.gom` の `@extern let` 直上 | `//go:embed` backing 自体の生成 | author |

## 決定

新しい metadata の置き場は、次の順で決める。

1. **declaration の意味・診断要求・codegen contract を author が明示するものは `@attribute` にする**。対象は通常 `.gom` の1宣言で、綴り忘れや不適合な付着を compile diagnostic にしたい metadataである。attribute vocabulary は parser が閉じた集合として検査できる。
2. **package interface を跨ぐ事実、`.gomi` の公開面/再生成 intent、`gom info` が推論して書き出す metadata は `//gom:` directive にする**。これらは implementation declaration そのものではなく interface artifact の metadataなので、comment directive に置く。machine-written ならなおさら `@` にしない。
3. **診断の報告レベルだけを変えるものは `//gom:` directive にする**。program semantics/codegen を変えず、file scope または diagnostic scope の policy は attribute にしない。
4. **file-scope metadata は `//gom:` directive にする**。`@` は declaration-attached に限定する。
5. **複雑な payload、宣言文言の保存、複数行/テーブル的な metadata は `//gom:` を優先する**。`@` の引数は小さい宣言修飾に留める。
6. `.gom` 内の declaration-attached な codegen directive は原則として新規に増やさない。Go の comment directive をそのまま写す場合だけ例外候補とする。

## `//gom:embed` の例外性

`//gom:embed` は declaration-attached で codegen 意味を持つため、上の基準だけなら `@embed` 側に見える。それでも directive なのは、生成対象が Go の `//go:embed` comment directive そのもので、付着位置と payload が Go 側の形を mirror するからである。`@extern let` の backing を compiler が作る特殊形であり、一般の `.gom` declaration metadata を `//gom:` に広げる先例にはしない。

## 却下した境界

- 「`//gom:` は `.gomi` 専用」: `allow` と `embed` を説明できない
- 「author-written なら `@`」: `.gomi` 内の author-written な interface metadata（`mutable`/`abstract`/`private`）を説明できない
- 「codegen に効くなら `@`」: `embed` の Go directive mirror を説明できない

## 影響

この decision は選択基準だけを定め、既存 metadata の移動や構文変更は行わない。新規 metadata の proposal は、対象 scope、author/machine、program semantics か diagnostic/interface metadata か、payload 形状を decision に書いてこの基準へ当てはめる。

調査記録: [wave66 lane D](../sketch/2026-11-30-wave66-lane-d-metadata-criteria-verify.md)。
