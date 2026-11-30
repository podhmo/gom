# wave72 lane E `gom explain` fragment examples 検証

## 結論

`Example` は diagnostic-trigger fragmentとして formalizeし、compile validation / coverage meta-testの対象外にする方針を採用した。self-contained化はしない。

## 現状測定

`internal/diag/codes.go`の `Example` は81件。先頭tokenの分布は `fn` 15、`let` 13、`match` 6、`type` 5、その他expression/directive/comment片を含む。package宣言を含むのは1件だけで、50件が複数行である。

代表的なfragment:

- `/* this comment is never closed` — 意図的にcompile不能
- `let s = "column\qvalue"` — escape errorそのものを示す
- `match o { ... }` — scrutineeや型定義を省略した最小形
- `strings.Repeat(_, _, 3)` — 補助importや文脈を省略した呼び出し形

これらは説明としては最短だが、self-contained moduleへ育てるとpackage/import/補助宣言が必要になる。

## coverageとの境界

coverage meta-testの目的は live diagnostic codeに emitter coverageがあることの保証であり、example textの正しさ証明ではない。実際の trigger挙動は `testdata/spec`、CLI test、unit/recovery testが持つ。`Example` をcompile対象へ入れると、例のcontext整備がcoverage目的を越えて膨らむ。

## 実施内容

- `CodeInfo.Example`コメントを「self-containedではない explanatory fragment」と明確化
- `gom explain`転送struct側コメントも同じ境界へ揃えた
- output JSON/text形式やexample本文は変更していない

## 残件

なし。example本文の個別改善は通常のdocs reviewで扱う。compile harnessは追加しない。

## checks

- `go test ./internal/diag`: pass
- `git diff --check`: pass
