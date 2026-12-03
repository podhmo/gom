# driver / Go tool 診断の位置と text 詳細表示

- 状態: 採用・実装済み（wave80 lane A1、検証: [sketch](../sketch/2026-12-03-wave80-lane-a1-pos-ux-eval-verify.md)）
- 日付: 2026-12-03

## Problem

wave80 の診断UX残件として、(b) 位置を持たない driver 診断（E0001-E0004系）へファイル位置を付けるか、(c) `--format text` の snippet / 行番号表示を改善するか、(d) `go build` エラーの `.gom` 位置変換を改善するかが未決だった。

probe で次を確認した。

- E0003 の write failure は text では `output could not be written` だけになり、`permission denied` などの本体が `data.error` に隠れる
- `go test could not run` でも invocation error の本体が text に出ない
- extern backing の型ずれでは、Go compiler の `\thave ...` / `\twant ...` continuation line が独立した位置なし E0001 になり、text では空の error header だけが並ぶ
- `.gom` 位置へ解決できた Go tool 診断では、既存の line number + caret snippet は既に読める
- `//line file:line:col` は Go compiler 診断に列を載せられるが、生成 Go の indentation が `.gom` の column と一致しないため、入れ子構造では誤った列を作る。runtime traceback は列を落とす（wave80 lane A0）

## Decision

1. **fake span は付けない。** E0002 は path 自体が unsafe、E0003 は output path / filesystem の失敗、E0001 の tool 起動失敗は単一 source position の問題ではないため、primary span を捏造しない。E0003 の従来の positionless 規定を維持する。
2. **E0004 だけは file-head point span を付ける。** これは input file 名そのものに関する file-level diagnostic で、対象ファイルが確実に存在する。offset 0 の point span を IDE/text の file navigation 用の正規な位置とする。filename 自体は byte range を持たないため、エラー範囲を広げない。
3. **text に必要な事実は data 汎用ダンプではなく explicit details にする。** E0001 invocation failure と E0003 write failure は `error` detail を付ける。これは wave56 lane D の「人間向け価値が確定した値だけを phase が details へ置く」方針の適用であり、汎用 `data` 昇格ではない。
4. **Go tool output の indented continuation line は直前の diagnostic に `TOOL output` detail として畳む。** `\thave ...` / `\twant ...` のような行を独立 E0001 にしない。位置を持たない non-position line は独立 diagnostic のままだが、同じ detail に raw line を載せ、text で空 header だけにならないようにする。
5. **`//line` directive に列は入れない。** 生成 Go indentation と `.gom` column のずれにより誤位置を生む。`.gom` span の正は引き続き SourceMap 側の inverse mapping とし、列精度が必要な表示は wave80 lane A0 の panic 位置表示と同じく source map 経由で扱う。
6. **近接 snippet 統合は再検討しない。** wave56 lane D で見送った汎用統合の再検討条件（利用例でノイズが常態化）は今回の probe では満たさなかった。

## Alternatives

- **すべての driver diagnostic に input file の span を付ける**: IDE では見えるが、write failure や invalid path を source code の問題のように見せる。E0003 の既存 decision に反する。
- **text renderer が `data.error` / `data.raw` を汎用表示する**: key 追加が text output の互換性問題になり、machine-facing の補助値まで漏れる。wave56 lane D の否定済み案。
- **continuation line を message に連結する**: `message` は 1 行の invariant に反する。detail は複数行を正しく扱える。
- **`//line` directive に column を付ける**: top-level の無 indent 行では効くが、indent された生成行では directive の column が Go indentation 分ずれる。誤った列を出すより line-level inverse mapping を維持する。

## Consequences

- `GoToolDiagnostics` は continuation line を直前 diagnostic の details に畳み、non-position line も details に raw line を持つ
- E0001/E0003 の driver 生成箇所は `error` detail を付ける
- E0004 は file-head point span を持ち、spec fixture と text output が変わる
- spec/design はこの境界を明示する
