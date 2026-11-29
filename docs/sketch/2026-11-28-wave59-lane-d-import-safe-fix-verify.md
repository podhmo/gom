# wave59 lane D: import 追加 safe fix 調査

## 比較した fixture 形状

| 形状 | 観察 | safe fix への影響 |
| --- | --- | --- |
| import なし | formatter は package clause の後に 1 空行を置き、import group を最初の declaration の前へ置く | 最初の declaration 先頭へ `import "x"\n\n` を挿入すれば canonical 形にできる |
| import あり | formatter は全 import を first import の位置へ集め、path / Go flag / name で sort する | fix も path 文字列順を計算し、canonical sort を維持すべき |
| leading comment 付き import | formatter は import 直上の comment をその import entry と一緒に動かす | comment と既存 import の間へ挿入すると comment ownership を奪う。comment block 前へ挿入するか unsafe にする必要がある |
| 同一 import を示す複数 diagnostic | `ApplyEdits` は同一点 insertion を入力順に連結する | duplicate import をそのまま適用しうる。`gom fix` の planning で dedup が必要 |
| 異なる import を示す複数 diagnostic | import なしファイルでは同一点 insertion になり diagnostic 順に連結する | sort 順が逆だと non-canonical。planning でまとめて sort するか、同一点 group を unsafe 扱いにする必要がある |
| alias 衝突 | candidate 生成時に同名 module/package/binding は除外済み | fix 側の追加衝突判定は最小限でよい |

## `gom fix` ownership

現行の `fixApplicable` は `start < other.end && other.start < end` の重なりだけを拒否し、zero-width insertion 同士は衝突しない。これは一般には正しいが、import 追加では同一点への複数 fix が意味的に同一または順序依存になる。したがって import fix 実装は diagnostic 個別の edit 生成だけでは完結せず、`gom fix` に import-edit identity (`file`, `path`, `alias`) の dedup/ordering rule が必要である。

## 結論

採用可能。ただし comment-aware insertion と `gom fix` の duplicate/ordering ownership を先に設計へ入れる。詳細は [decision](../decisions/2026-11-28-import-addition-safe-fix.md)。
