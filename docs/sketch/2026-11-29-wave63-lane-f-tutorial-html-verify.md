# wave63 lane F — tutorial HTML 化方式調査

2026-11-29。scope は調査のみ。恒久 dependency や generator は repo へ入れていない。正本は `docs/sketch/2026-11-29-wave62-prompts.md` の見送り候補セクション。

## source of truth の確認

- `tutorial/README.md` は step index と表を持つ
- 各 step は executable `.gom` fixture で、step 1 のように説明 prose が file/declaration comment に入る
- `expected.txt` / `expected-check.txt` は executable verification artifact
- したがって pure Markdown static site generator にそのまま入力できる形ではない。どの候補でも `.gom` から prose/code block を抽出する生成段が要る

## navigation acceptance criteria

必要要件は index、step 間 prev/next、現在位置、最終 step 到達、mobile/keyboard navigation。small generator では次を出力仕様にする必要がある。

1. index に全 step と現在地導線を出す
2. step page に previous/next link を固定位置へ出し、step 1 では previous、最終 step では next を無効化する
3. mobile では上下移動しやすい本文幅と大きめの nav target、keyboard では左右キーまたは visible anchor focus で移動する
4. generated HTML は `go test` で goldens または structural test を持ち、tutorial source からの再生成 diff で検証する

peitho は ArrowLeft/Right、overview、slide position を持つが、unit は long-form page ではなく reveal slide。mdBook は chapter linear navigation が要件に近い。Hugo/Zola book theme も同等だが theme update を repo が追う。VitePress/MkDocs Material は navigation が十分な分 dependency が重い。

## dependency footprint

| 候補 | repo/CI に残るもの | footprint 評価 |
| --- | --- | --- |
| peitho | Rust/Go 以外の single binary install、layout/theme | binary は軽いが toolchain acquisition を追加。固定 canvas layout に合わせる設計負荷が大きい |
| mdBook | Rust binary install、theme/highlight 設定 | single binary で比較的軽い。Gom highlight は既存 tree-sitter grammar をそのまま使えず highlight 調整が残る |
| Hugo/Zola | binary + theme submodule/copy | binary は軽いが theme upstream の更新責務が残る |
| small Go generator | repo 内 Go code、必要なら Markdown renderer 1 件 | 既存 toolchain と同じ。CI install を増やさない |
| VitePress | Node runtime、npm lockfile、依存群 | 最重級。比較基準に留める |
| MkDocs Material | Python runtime、pip lockfile/依存群 | 重い。比較基準に留める |

## theme 候補

wave62 が挙げた `examples/code-walkthrough` / `examples/keynote` は現行 repository に存在しない。調査時点で実物 screenshot を repo artifact として再現できないため、これらは採用材料から外す。mdBook default light/dark/navy は linear book baseline として有効だが、mdBook 自体を採用しない場合は theme を移植しない。

small generator では system font stack の repo 内 CSS とし、初回は dark mono を base、長文向け light contrast を alternate にする。web font を vendored すると asset size/reproducibility が悪化するため初期要件から外す。theme 実装時には mobile width、コード密度、日本語/英語混在の screenshots を `docs/sketch` へ残す。

## 決定と残件

decision: [tutorial-html-generation](../decisions/2026-11-29-tutorial-html-generation.md)。small Go generator 方式を採用。残件は generator 実装、その前に comment extraction 規則（どの comment を prose、どの code block を原文どおり出すか）と keyboard navigation の acceptance test を決めること。
