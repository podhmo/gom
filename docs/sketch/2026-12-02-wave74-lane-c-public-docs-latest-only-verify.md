# wave74 lane C 公開docs latest-only 検証

## 対象と前提

wave73 の公開docs site整理では、`https://podhmo.github.io/gom/` が `main` 由来の latest/unversioned documentation であることを示しつつ、versioned documentation にするかは未決のままだった。wave74 lane C では、公開Pagesを latest-only に確定し、v0.1.0固定版や hybrid versioning基盤は作らない。版付きdocs基盤は v0.2以降の roadmap判断へ残す。

## 決定と実装

[公開 documentation site は latest-only とする](../decisions/2026-12-02-public-docs-latest-only.md) を採用済み decision として追加した。

反映は最小限に留めた。

- landing page生成器 `internal/tool/tutorialsite` の Documentation shape を latest-only / unversioned の確定表現へ更新し、「versioned documentation policy は未決」という文言を除去
- landing acceptance test を latest-only / unversioned documentation の語を確認する形へ更新
- `README.md` の public documentation entrypoint説明に latest-only 方針と decision linkを追加
- `tutorial/README.md` の公開copy説明を latest-only 方針へ合わせ、v0.1.0固定copyを公開しないことを明示
- `docs/design.md` の tutorial/site生成の説明に公開Pagesの latest-only 方針を追加
- `TODO.md` の DOCS-LATEST-1 を完了へ更新

large static-site dependencyは追加していない。workflowやdeploy経路も変更していない。

## 検証

- `gofmt -w internal/tool/tutorialsite/main.go internal/tool/tutorialsite/main_test.go` 後、`gofmt -l .` 出力なし
- `go generate ./internal/tool/decisionsdoc` pass（decisions index同期）
- `go test ./internal/tool/tutorialsite -count=1` pass
- `sh scripts/tutorial-html.sh /tmp/gomsite-wave74c` pass
- 生成 `/tmp/gomsite-wave74c/index.html` に `latest-only` と `unversioned documentation` があることを確認
- `git diff --check` pass

## 残件

版付き documentation基盤が必要になった場合の設計は v0.2以降の roadmap判断。v0.1.0では扱わない。
