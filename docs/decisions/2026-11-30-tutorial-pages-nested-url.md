# tutorial HTML は `/` landing と `/tutorial/` 配下へ分ける

- 状態: 採用
- 日付: 2026-11-30
- Supersedes: [tutorial-pages-deployment](2026-11-30-tutorial-pages-deployment.md) のうち公開 URL layout（`https://podhmo.github.io/gom/` に tutorial index を直置きする形）

## 文脈

wave66 lane C の Actions artifact deploy は tutorial index を Pages root に置く形だった。実際の公開導線では repository の Pages entrypoint `https://podhmo.github.io/gom/` から tutorial へ進み、tutorial index から `01-hello` などの各 step へ進む形が分かりやすい。GitHub Pages を legacy branch deploy に設定すると README が root に出て relative link が壊れるため、Actions artifact deploy 側でこの URL 構造を明示的に作る。

## 決定

Pages artifact の root `index.html` は小さい documentation landing page とし、`tutorial/` へリンクする。executable tutorial の index と各 step は `tutorial/` 配下へ生成する。したがって公開 URL は root が `https://podhmo.github.io/gom/`、tutorial index が `https://podhmo.github.io/gom/tutorial/`、最初の step が `https://podhmo.github.io/gom/tutorial/01-hello/` である。generated HTML は引き続き commit せず、Actions artifact deploy と tutorial inputs 限定 trigger の運用は変えない。

## 理由

- root / tutorial / step の URL 構造が利用者の navigation 期待と一致する
- legacy branch deploy の README レンダリングと見分けやすく、artifact deploy 後の確認が容易になる
- tutorial 内部の relative link は既存の 1 階層構造を保ったまま `tutorial/` へ移せる

検証: `go test ./internal/tool/tutorialsite`、generated artifact の root landing と nested step path を確認。
