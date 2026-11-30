# gom-agent-guide 配布棚卸し実験（クリーン環境 3 アーム）

- 目的: `gom-agent-guide` の記載のうち「`gom` バイナリだけが配布された環境で価値のある記述」と「repo 開発向け・配布では死ぬ記述」を実測で分離する
- 関連: TODO GUIDE-DIST-1、[decision: guide-dist-split](../decisions/2026-11-30-guide-dist-split.md)、実験ログは issue #401 のコメントに逐次記録

## セットアップ

`/tmp/gom-guide-exp/`（repo 外）に `go build ./cmd/gom` のバイナリを
配置。生成コードが import する `github.com/podhmo/gom` は repo から
`rt/` + `stdlib/` + `go.mod` だけを抜き出したローカルモジュールへの
`replace` で解決し、公開モジュールプロキシをシミュレートした。
サブエージェントには repo・他スキルの参照を明示禁止。

3 アームを**同一タスク**（wordfreq CLI: `os.Args`/`os.ReadFile`/
`strings`/`Go.conv`/`List.*`/ソート/エラーハンドリング）で比較:

## タスク

サブエージェントに与えた問題（各アーム同一、skill/バイナリのみ差分）:

> `work/` に go.mod と sample.txt がある。`os.Args` の第 1 引数の
> テキストファイルを読み、出現頻度上位 10 の単語を
> `COUNT WORD` の形式で 1 行ずつ出力する CLI を `main.gom` に書け。
> 単語は空白区切り（case-sensitive）。ソートは頻度降順・同数は
> 辞書順昇順。10 種未満なら全件出力。.gom ソースのみ書くこと
> （Go を手で書かない）。`gom` で check/build/run して最終的に
> エラー診断 0 にすること。

`sample.txt` は 6 行の短文で、期待出力は:

```
5 a
4 b
4 the
3 apple
3 c
3 hello
3 orange
2 d
2 dog
2 foo
```

`os.Args`（Go package var の型写像）・`os.ReadFile` の
`Result (List Byte) GoError`・`Go.conv` の `List Byte`→`String`・
`strings.Fields`・辞書渡しソート（`cmp`）・`list.*` が解に必要で、
API 発見力が問われる課題として選んだ。

## 回答例

arm5（無スキル + 新 help）の最終版 — 発見経路が最も多く、かつ
素直な形に収まったもの:

```gom
package main

import "cmp"
import go "fmt"
import "list"
import "option"
import go "os"
import go "strings"

// group sorted words into (word, count) runs
fn group (words: List String) -> List (String, Int) = (list.fold
  (fn acc w ->
    match acc {
      [(h, n), ..rest] -> if h == w { [(w, n + 1), ..rest] } else { [(w, 1), ..acc] }
      _ -> [(w, 1)]
    })
  []
  words)

// order: count descending, then word ascending
fn by_freq (p: (String, Int)) (q: (String, Int)) -> Bool = {
  let (pw, pn) = p
  let (qw, qn) = q
  if pn == qn { pw < qw } else { pn > qn }
}

fn run () -> Result Unit GoError = {
  let path = option.get_or_else "sample.txt" (list.get 1 os.Args)
  let bytes = try os.ReadFile path
  let text: String = Go.conv bytes : String
  let words = strings.Fields text
  let sorted = list.sort_by cmp.string_ord.lt words
  let ranked = list.sort_by by_freq (group sorted)
  list.iter (fn p -> { let (w, n) = p; ignore fmt.Println "${n} ${w}"; () }) (list.take 10 ranked)
  Ok ()
}

fn main () -> Unit = match run () {
  Ok () -> ()
  Err e -> { ignore fmt.Fprintln (os.Stderr, "error: ${e}"); os.Exit 1 }
}
```

全アームで解の骨格は同じ（`try` + `Go.conv` + `strings.Fields`
で単語列を得て `list.fold`/match で頻度表を組み、`list.sort_by`
のカスタム `lt` でランク付け）だが、頻度表の構築に
`Go.Map`/`Go.Map.to_list` を使う系と、事前ソート + run-length
grouping（上記）に分かれた — 後者は `Go.Map.to_list` のタプル順を
probe せずに済む回避経路でもあった。

| アーム | スキル | gom 起動回数 | 本番ファイルの診断 |
| --- | --- | --- | --- |
| 1 baseline | 無し | ~20 | 成功（probe `check` ~12 回で発見） |
| 2 full | 現行そのまま | ~8 | **0 diagnostic 一発合格** |
| 3 trimmed | repo 専用記述を削減した版 | ~19（`gom info`×7 が API 発見） | **0 diagnostic 一発合格** |

全アーム成功。スキル無しでも `gom explain` の例付きカタログと
E0201/E0401 のシグネチャエコーを probe として使い到達可能だったが、
スキル有りでは構文エラー自体が発生しなかった。

追記（分離実装後の再実験 arm4 — この PR の dist 版スキルで再実行）:
`main.gom` は初回 `gom check` で 0 diagnostic、~14 回の gom 起動で完了
（arm2/3 と同等）。repo ポインタは全除去済みのため死リンク指摘は
消えた。新たに浮上した gap: **stdlib 名前空間の束縛規則** —
`List.map` 等の組み込み member 面は import 無しで capitalized
名前空間で解決するが、`.gomi` パッケージは `import "str"` の
lowercase 短名に束縛される（`Str` は E0201）。どちらが prebound か
の規則が guide に未記載で、エージェントは probe で発見した —
implementation-gaps.md に登録済み。`Go.Map.to_list` の返り値タプル順・
`Go.conv` の `List Byte`→`String` 可否・`os.Args` の型は arm2/3 と
同じく probe 依存（open-questions のメンバ索引論点で追跡）。

追記（arm5 — 無スキル + 新 help 版バイナリで再実行、arm1 の対照実験）:
`main.gom` 最終 `gom check` 0 diagnostic で成功。~55 回の gom 起動
（全 ~90 エラーコードを `gom explain` で通読する thorough な探索を
含む）。arm1 と違い **`gom info <短名>` を発見して使用した** —
新 `gom -h` の discovery pointer が効いた（「help が explain/list/info
を discovery の仕組みとして明示していた」と報告）。探索経路は
`gom -h` → `gom list` → `gom info` → `gom init`（template から
`import go` を学習）→ `gom explain` 全コード通読。診断は依然として
最良の教師（E0201 の "did you mean `cmp`?" / "add import"、E0401 の
expected-vs-actual）。新たな観測: `.gomi` doc comment が `Cmp.sort` /
`Cmp.float_ord` と capitalized で書いていたため実際の lowercase
修飾子（`cmp.string_ord`）と食い違い、2 回失敗して E0201 hint で
発見 — **実害のある doc bug としてこの PR で修正済み**（list.gom /
list.gomi）。ラムダ仮引数のタプル destructure 不可（`fn (w, n) ->`
は parse error の連鎖）、`++` 非文字列連結・`${}` 補間が正解、
`gom fmt` の stdout 既定（`-w` 必要）、flag は positional より前、
`os.Args`/`[]byte` は `List String`/`List Byte` のコピーとして境界を
越えること（`Go.Slice` ではない）を再確認。

## 実測で価値が確認された記述（dist に残す）

- SKILL.md の言語知識全体: Agent Workflow / Language Tour /
  Common LLM Mistakes / Toolchain 表 / Fast Task Playbooks —
  両アームで全文熟読され全構文エラーを未然防止
- `references/language-fundamentals.md`, `references/go-interop.md` —
  両アームで全文・大部分を実使用
- 「`gom list` → `gom info <短名>` で inventory を引く」動線 —
  スキル有りの両アームが API 発見の主経路にした

## repo 専用で非荷重と確認された記述（分離対象）

- SKILL.md「Add or edit a compiler spec-fixture (this repo)」playbook
- `project-layout.md` の "This repo" ブロック・"Repo checks"・
  "Running the tutorial"・bench・`examples/` 解説
- 全ファイルに散らばる `docs/spec.md` / `docs/error-codes.md` /
  `docs/grammar.ebnf` / `docs/decisions/` / `docs/sketch/` /
  `docs/problems/` / `docs/implementation-gaps.md` / `tutorial/NN-*` /
  `testdata/*` / `internal/*` へのポインタ — dist では全て死リンク
  （エージェントから明示的に「dangling pointers」と指摘された）

## dist で欠落している記述（新たな gap）

1. **compiler-registered メンバの署名索引**（`Go.Map.*`/`Go.Slice.*`/
   `Ptr.*`/`Go.conv` 許容変換・`to_list` のタプル順）— 両アームとも
   probe で補った最大の gap。`gom info` は compiler-registered 面を
   列挙できない。過去の sandbox run-2 gotchas アーカイブ
   （`docs/sketch/ja/2026-11-24-sandbox-explorer2-gotchas.md`）でも
   「組み込みモジュールの全メンバ表は spec にある」と記録されており、
   spec が repo 専用になる dist では同じ消失点になる
2. **`gom info <短名>` が help から発見不能** — `gom info -h` は
   flag のみで positional arg の説明がなく、無スキルアームは
   「メンバ一覧を出す術がない」と誤結論した。**この PR で対応**:
   `gom -h` に言語 identity + discovery pointer、`gom info -h` /
   `gom explain -h` に positional arg の説明を追加。効果は
   arm5（無スキル + 新 help）の再実験で検証する
3. package var の型写像（`os.Args` が `List String` か
   `Go.Slice String` か）— 2 アームで解釈が分岐。sandbox run 1 の
   ログも `Go.Slice.to_list os.Args` を使っており 3 観測で割れる。
   **この PR で対応**: go-interop.md に `os.Args` → `List String`・
   zero-result Go func → `Unit` の写像を明記。arm5 も `List String`
   を確認
4. `Go.conv` 変換可否表（`List Byte`→`String` 等）— probe で確認した
5. docs 例が `gom fmt` 正規形でない差分（`os.ReadFile (path)` →
   `os.ReadFile path` のような fmt 書き換えが docs 例とずれる）— 軽微

## ツール側の発見（スキル分離とは別件）

- `gom info` が埋め込み stdlib `.gomi` の**ビルド機絶対パス**を出力 —
  dist では環境リークに相当
- `gom run` の scratch-module bootstrap は `require github.com/podhmo/gom`
  に HEAD の pseudo-version を書くため、未 publish ローカルビルド +
  オフラインで `go mod download` が失敗。`gom init -dir` も同様に
  オフラインで失敗（arm1 で確認）。モジュール内 or `replace` 済み
  go.mod 上では正常動作

## 結論

分離基準は「**配布環境にそのファイル・コマンド・対象が存在するか**」で
機械的に引ける。配置は「言語/ツール利用知識 → 配布 skill」「repo 開発
作業知識 → repo 専用 skill + `docs/design.md` + `AGENTS.md`」とし、
実装は [decision](../decisions/2026-11-30-guide-dist-split.md)。
配布経路（`gom init` による SKILL.md 生成、バイナリ埋め込み等）は
未決事項として open-questions に登録。
