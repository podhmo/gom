# wave65 lane D: tutorial HTML 使用導線 検証

- 日付: 2026-11-30
- lane scope: TUTHTML-2。生成方法と閲覧方法を README/guide に反映し、desktop/mobile の実画面を確認する。必要な CSS/accessibility 修正だけを行う。external hosting、permanent web dependency、generated HTML commit は入れない

## 実装

- `tutorial/README.md` に `Reading as HTML` を追加。`sh scripts/tutorial-html.sh` で生成し、`python3 -m http.server 8765 --directory tutorial/_site` で local 閲覧する手順を書いた
- `skills/gom-agent-guide/references/project-layout.md` に同じ導線を追加。output は derived/gitignored/disposable で、README または numbered fixture 変更後に再生成することを明記した
- scrollable code block を keyboard でも操作できるよう、生成する `<pre class="code">` に `tabindex="0"` を付け、`pre.code:focus-visible` outline を追加した
- `TestNavigationAcceptance` に keyboard-scrollable code block と focus-visible CSS の structural acceptance を追加した

## 実画面確認

`sh scripts/tutorial-html.sh` で生成し、local HTTP server 経由で Chrome 表示を確認した。

- desktop 幅: index hero、3 列 navigation、intro、step index が読める。code block は横 scroll 内に収まる
- mobile 幅（約 700px 相当の window）: navigation は index + prev/next の 2 行へ畳まれ、step index は 1 column、text は折り返される。code block は横 scroll になるが viewport からレイアウト全体ははみ出ない
- step page: prev/index/next、current position、prose と source file section、companion `expected.txt` が意図どおり出る

今回の accessibility 修正後も layout 自体は変えていない。`tabindex` と focus outline のみ追加した。

## 残件

- Markdown emphasis (`*today*`) は現行の小さい renderer では inline code/link だけを処理するため literal に見える。renderer の Markdown coverage 拡張は lane scope の CSS/accessibility 修正を超えるため今回は変えていない
- GitHub Pages など external hosting は採択 lane scope 外。wave66 候補として扱う
- syntax highlighting は未導入。外部 dependency を増やさない範囲で別途検討が必要

## 検証

- `go test ./internal/tool/tutorialsite` pass
- `sh scripts/tutorial-html.sh` pass、generated `01-hello/index.html` に `tabindex="0"`、`style.css` に `pre.code:focus-visible` があることを確認
- generated `tutorial/_site/` は gitignored で commit していない
