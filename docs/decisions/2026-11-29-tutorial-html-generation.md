# tutorial HTML 化は small Go generator 方式にする

- 状態: 採用
- 日付: 2026-11-29

## 文脈

tutorial の source of truth は `tutorial/README.md` の index と、各 numbered directory にある executable `.gom` fixture・`expected*.txt` である。step 本文は independent Markdown file ではなく、主に `.gom` 先頭や宣言間の comment に書かれている。HTML 化が tutorial prose と executable fixture を fork してはいけない。

wave62 で指定された theme 候補のうち `examples/code-walkthrough` と `examples/keynote` は現行 repository に存在しない。したがって theme の実物比較は peitho/mdBook の公開 look と、要件上の contrast/code density/font footprint に限定し、不存在の 2 候補は復元しない限り採用材料にできない。

## 決定

tutorial HTML 化は **small Go generator** 方式にする。`tutorial/README.md` と numbered `.gom` fixture から static HTML を生成し、prev/next/index/current position を generator が直接出力する。実装は wave63 lane F の scope 外。

- source of truth は repo 内の現行 file のまま。generator は build 時に読み、派生 Markdown/HTML を commit しない
- dependency は既存 Go toolchain を基準にする。Markdown rendering が必要になった場合でも外部 service や Node toolchain は入れず、Go module dependency 1 件以内を上限に検討する
- theme は repo 内 CSS とし、dark mono を base、長文用 light contrast を alternate 候補にする。font asset は system font stack 優先で、web font を vendored 追加しない
- peitho や mdBook に合わせた Markdown 変換層は作らない。どちらを使っても `.gom` comment/code extraction が必要なので、HTML emission まで small generator で閉じる方が依存と変換段数を減らせる


## wave64 lane D の extraction / navigation acceptance

implementation では次を固定した。

- standalone `//` comment は reading order を保った prose block とし、`//gom:` directive は compiler metadata なので code block に残す。trailing comment は対象行の注釈なので code に残す
- `.gom` 以外にも、step の理解に必要な sibling `.gomi`・handwritten Go shim・`expected*.txt` を同じ directory から読む。generated marker を持つ `.go` と同名 `.gom` の生成 sibling は除く
- index は `tutorial/README.md` の Steps table だけを step 一覧の正に使い、step 番号の連続性と directory existence を generator が検査する
- 各 page は `step N of total`、index link、prev/next link を上部と下部に出し、端では無効化する。ArrowLeft/ArrowRight は存在する端だけに出力する
- mobile acceptance は 680px 以下の media query、1 column index、48px 以上の nav target。structural test は index completeness、端の prev/next、current position、keyboard output、mobile CSS、決定的再生成を検査する

## 比較

| 候補 | navigation 適合 | dependency footprint | source-of-truth 適合 | 判定 |
| --- | --- | --- | --- | --- |
| peitho | keyboard/prev/next は強いが slide/reveal 前提 | Rust single binary + layout/theme | Markdown deck への変換が要り、長文 step を fixed canvas へ圧縮しやすい | 不採用 |
| mdBook | linear book の prev/next/index は最も自然 | Rust single binary + theme/highlight 調整 | Markdown chapter を生成すれば fork は避けられるが、HTML shell を制御しにくい | 不採用（強い次点） |
| Hugo + book theme / Zola + book theme | book navigation あり | single binary + theme 更新責務 | 同じく Markdown chapter 生成が要る | 不採用 |
| small Go generator | 必要な prev/next/index/current position を正確に出せる | 既存 Go toolchain、追加は高々 Markdown renderer 1 件 | `.gom` comment/code を直接読め、fork しない | 採用 |
| VitePress / MkDocs Material | 機能は十分 | Node/Python toolchain と依存群が重い | Markdown 生成が要る | 比較基準どまり |

## 検証

調査記録: [wave63 lane F tutorial HTML verify](../sketch/2026-11-29-wave63-lane-f-tutorial-html-verify.md)。
