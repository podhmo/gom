# wave66 lane C: tutorial HTML GitHub Pages 公開 検証

- 日付: 2026-11-30
- lane scope: TUTHTML-3。generated static site を commit せず、main branch push 時に CI で生成して Pages artifact として deploy する最小経路。custom domain、versioned archive、external static site dependency、永久 CDN/Hosting dependency は入れない

## 実装

- `.github/workflows/tutorial-pages.yml` を追加。tutorial inputs（`tutorial/`、renderer、script、workflow）を変える `main` push と manual dispatch で `scripts/tutorial-html.sh` を実行し、`tutorial/_site` を Pages artifact として upload、別 job で `actions/deploy-pages` に渡す
- Pages へ必要な permission は workflow 側で `contents: read` / `pages: write` / `id-token: write` に限定。artifact deploy なので legacy branch source や generated HTML commit は使わない
- 公開 URL `https://podhmo.github.io/gom/` と更新契約（tutorial inputs 変更時に regenerate/deploy、generated HTML は commit しない）を `README.md` と `tutorial/README.md` に短く書いた
- workflow comment に、GitHub Pages 側は事前に source `GitHub Actions` で有効化が必要であることを残した。GitHub は `GITHUB_TOKEN` による初期 Pages site 作成を許可しないため

## 検証

- `sh scripts/tutorial-html.sh /tmp/gom-tutorial-site-check` pass
- generated `index.html`、`style.css`、`01-hello/index.html` の存在を確認
- generated HTML に root-absolute な `href="/..."` / `src="/..."` がないことを確認し、project Pages の `/gom/` base path で相対 link が壊れないことを確認
- workflow YAML は Python YAML parser で parse できる
- `gh api repos/podhmo/gom/pages` は 404（Pages 未有効化）。`POST` による有効化は integration permission では 403 だったため、この lane では repository setting を変更できていない

## 残件 / 必要な一度だけの設定

podhmo が GitHub repository settings で Pages を source `GitHub Actions` として有効化する必要がある。未設定のまま lane PR を merge すると workflow は artifact 生成までは進むが、Pages deploy で失敗する見込み。設定後は tutorial inputs を変える次の `main` push または manual dispatch で公開される。

## 対象外

- custom domain、versioned archive、external hosting dependency
- Markdown renderer coverage や syntax highlighting の改善
- generated HTML の commit
