# v0.1.0では `gom init` を project template の正とし module-layout は参照例とする

- 状態: 採用
- 日付: 2026-12-02
- Supersedes: [module-layout-example-placement](2026-11-30-module-layout-example-placement.md) のうち module boundary example を project-template 型とする位置づけ

## 文脈

v0.1.0の利用者導線では、新規 project の正しい開始点が必要である。`gom init` は `go.mod` / `main.gom` の生成、standalone checksum、失敗時 rollback まで toolchain が担う。一方 `examples/module-layout/` は repository self-contained にするため `example.com` module path と local `replace` を持ち、そのまま copy template にすると公開 module path・version・`replace` 除去の説明が必要になる。

generated `.go` の扱いも用途ごとに異なる。tutorial は `.gom` 入力が正で生成物を ignore し、publishable library は Go-only consumer のため generated `.go` を commit する。consumer example と CLI example を同じ ruleで説明すると、何が publish artifact で何が実行用の一時生成物か分かりにくい。

## 決定

v0.1.0では次の最小判断を採用する。

1. 新規 project templateの正は `gom init` とする。READMEには最小 quick startと詳細文書への linkだけを置き、advanced semantics（既存 module への additive edit、checksum、workspace非依存、rollback）の詳細は READMEへ展開しない
2. `examples/module-layout/` は copy templateではなく、publishable library・Gom/Go consumer・generated artifact配置を示す参照例とする。`example.com` pathとlocal `replace` は repository-local harnessのものであり、copy用の置換手順はv0.1.0では用意しない
3. generated `.go` の用途別policyは次のとおりとする
   - tutorial生成物: ignoreする。`.gom` 入力が正
   - publishable library artifact: commitする。Go-only consumerがcompilerなしで依存できるようにするため
   - consumer example: 教材としてcommitし、freshnessを検査する
   - CLI examples: temporary outputとし、generated `.go` はcommitしない
4. copy template用の `replace` 除去/version書き換え、external dependency example、multi-package/workspace、実publish versioningはv0.1.0では扱わず先送りとする

## 影響

利用者はまず `gom init` から始めればよい。`examples/module-layout/` は module boundaryを読むための参照例になり、copy/pasteしてそのまま公開する手順ではないことが明示される。実publish versioningを扱うときは、既存の [module publish workflow boundary](2026-11-30-module-publish-workflow-boundary.md) を前提に別途利用者向け手順を設計する。

検証: [wave74 lane D verification](../sketch/2026-12-02-wave74-lane-d-readme-module-layout-verify.md)
