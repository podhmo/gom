# wave73 公開docs site整理 検証

## 対象と前提

`https://podhmo.github.io/gom/` は従来「Gom documentation」とtutorial linkだけの薄い入口だった。v0.1.0前に、初見の利用者が何のための言語か、tutorial/spec/repositoryのどこへ進むかを理解できる必要がある。一方で、siteを v0.1.0固定の版付き文書とするか latest/main の文書とするかは未決であり、今回の実装だけで確定しない。

## 実装

- landing pageに `docs/why.md` をrenderして掲載し、adoption fit / weak fit / adoption shapeを公開面へ出した
- tutorial、repository、language specへの導線を入口へ追加した
- 現行生成物は `main` 由来の latest/unversioned documentation であることを明示した
- `docs/why.md` 変更でも Tutorial Pages workflowがdeployされるよう pathへ追加した

## 検証

- `go test ./internal/tool/tutorialsite -count=1` pass
- `sh scripts/tutorial-html.sh /tmp/gomsite` pass
- 生成 `index.html` に `Why Gom` / `decision-heavy` / `latest/unversioned` があることを確認

## versioning候補

1. latest/mainのまま: v0.1.0直後でも公開docsは進行中仕様を示す。spec/repository linksと齟齬が少なく運用は軽い。利用者は release版と差がありうる
2. v0.1.0版として固定: install versionと説明を一致させやすい。ただしtag前には内容を確定できず、版付きURL・更新運用・latestとの関係を追加で決める必要がある
3. hybrid: landing/why/tutorialはlatest、installやspec抜粋だけv0.1.0へ pin する。利用者導線としては自然だが、生成器の責務が増える

この lane では現行挙動を明示するに留め、版付き方針は podhmo 判断へ残す。
