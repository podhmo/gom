# Go primitive surface は compiler-owned boundary と adapter に分ける

- 状態: 採用
- 日付: 2026-12-03

## 前提

go/ast/scanner 移植では `slice_of_list`、`slice_append`、`map_string_entries`、Unicode whitespace、CR/byte scan、`strconv` 系、`go/build/constraint` delegate の小さな extern shim が重なった。wave76 lane G1 の監査では、これらは単一の「文字列/stdlib不足」ではなく、境界変換・Go builtin操作・アプリ固有adapter・標準Go関数 delegate に分かれることが分かった。

## 決定

1. **`List T` ↔ `Go.Slice T` の浅い境界 copy は compiler-owned conversion とする**。T が Gom 宣言型や `Ptr <Gom type>` でも、両辺の要素型が同じ Gom 型なら拒否しない。copy の深さは container 1 段に限り、要素の nested conversion や値変換は行わない。要素を変えたい場合は `List.map` / adapter で明示する。
2. **`Go.Slice.append` と `Go.Map.entries` は compiler-owned な `Go.Slice` / `Go.Map` の操作面へ足す対象とする**。`append` は Go builtin、map entry走査は Go の range/型参数 runtime support が要るため、ユーザーごとの extern shim に置かない。entries の順序は Go map に従い unspecified とする。
3. **Unicode/string/strconv の包括的な並行 stdlib surface は今回作らない**。直接呼べる Go API は `import go` と必要箇所での小さい adapter を使う。`str` に足すのは porting で繰り返し観測され、意味と命名が安定した操作だけに限る。
4. **領域固有の合成は adapter/extern に残す**。`strip_cr`（commentかどうかでCR規則が変わる）、`go_build_version`（`go/build/constraint`合成）、`scanner_panic_size`（invariant violation）は言語 primitive にしない。

## 理由

goast 実コードでは `slice_of_list` が ast/parser に重複し、`slice_append` / `map_string_entries` もドメイン固有ではない。一方で Unicode directive parsing や strconv quote/unquote は、Go 標準関数を直接呼ぶか用途に合わせて error を落とすadapterで足りる場面が多い。全部を stdlib へ入れると曖昧な文字列 API が増え、全部を extern に残すと同じ unsafe boundary helper が移植ごとに再発明される。compiler-owned にするのは「Gom の型表現を知らなければ正しくcopy/instantiateできないもの」だけに絞る。

## 却下した案

- Go APIをなぞった包括的 `unicode` / `strconv` stdlibを先行して作る案: 需要が adapter 数箇所に偏り、命名と error surface を固定する根拠が弱い
- すべてアプリ側 extern shimに残す案: `slice_of_list` の重複と `Go.conv` の Gom宣言要素拒否が移植ごとに再発する
- nested container conversionまで compiler-ownedにする案: copy深度と要素 coercion の意味が曖昧になり、明示adapterより危険

## 検証

[wave76 lane G2検証](../sketch/2026-12-03-wave76-lane-g2-primitive-surface-verify.md)

## 補足（wave77 lane P3）

実装時に `Go.Map.to_list` が同じ snapshot 意味を既に持つことが分かった。`entries` は alias として残さず、v0.1.0 が初リリースで release 前互換を守る必要がないため `to_list` を置き換える。反復面は `entries` だけとする。
