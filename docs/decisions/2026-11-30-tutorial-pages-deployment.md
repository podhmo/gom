# tutorial HTML は GitHub Pages artifact deploy で公開する

- 状態: 採用
- 日付: 2026-11-30

## 文脈

tutorial HTML は executable source から生成する disposable static site で、generated HTML を commit しない。wave65 lane D では local 閲覧導線までを整え、hosting は wave66 lane C に残った。公開経路は generated artifact を別の正にせず、tutorial source 変更へ追随する必要がある。

## 決定

GitHub Pages へは **Actions artifact deploy** で公開する。`main` push 時に workflow が `scripts/tutorial-html.sh` を実行し、生成した `tutorial/_site` を Pages artifact として upload して deploy する。generated HTML は repository に commit しない。custom domain、versioned archive、external static hosting dependency は持たない。

## 理由

- source of truth は executable tutorial fixture と generator であり、generated HTML を commit すると freshness の第二の管理対象になる
- GitHub Pages artifact deploy は repository に追加の static-site dependency を置かずに済む
- main push ごとの rebuild は tutorial source と公開物の更新契約を単純にする

## 運用上の前提

GitHub Pages の初回有効化は `GITHUB_TOKEN` から行えない。repository settings で source を `GitHub Actions` にする一度だけの設定が必要である。設定後は `main` push または manual dispatch が `https://podhmo.github.io/gom/` を更新する。

検証: [wave66 lane C](../sketch/2026-11-30-wave66-lane-c-tutorial-pages-verify.md)。
