# 仕様・実装・文書のずれ

このリポジトリで見つけた「こことここがずれている」を残す台帳。
セッションをまたいで使う。仕様と実装だけでなく、文書同士、評価器と
生成コード、説明とテストのずれも含む。この台帳自体は規範ではない。

## 使い方

- 見つけたら末尾に `- [ ] **短い説明**` と該当箇所へのリンクを足すだけでよい。
  原因・優先度・修正方針・担当・番号付けは登録の条件にしない。
  未確認なら「未確認」と書いて登録してよい。既存項目があれば追記する。
- 解消したら `[x]` にし、「何を合わせたか」と検証・変更へのリンクを1行足す。
  作業中という理由だけでは解消扱いにしない。`[x]` 項目は定期的に
  [implementation-gaps-archive.md](implementation-gaps-archive.md) へ移し、live 台帳には未解消だけを残す。
- ここで正しい側を決めない。規範の所在は [AGENTS.md](../AGENTS.md) に従う。
  決定が必要なら decisions の draft → prototype → 検証の手順を使う。
- 実装する作業は [TODO.md](../TODO.md)、詳しい懸念・検証は problems / sketch に置き、
  台帳からリンクする。同じ説明を長く複製しない。台帳だけのメモでもよい。
- 未解消だけを探すときは `rg '^- \[ \]' docs/implementation-gaps.md`。

追記例: `- [ ] **短い説明**: A にはこう書かれているが、B ではこうなっている。`
次の行に `[仕様](spec.md)`、`[実装](../internal/goimport/mapping.go)` などの参照を足す。

## 記録

以下は実装・実行検証で発見、または関連資料から確認したもの。
未解消項目は網羅的な未実装機能一覧ではない。

- [x] **`@method` と `.gomi` private claim の Go method surface が未明確**: spec 8.9 は `.gomi` で宣言された method 名が契約になると述べるが、`.gomi` から外した `@method` implementation が generated Go method を export し続けるかは明確でない。selfish#52 では private claim 化しても generated Go method が残り、Gom importer 側の interface satisfaction だけが失われた。visibility list と Go interop type oracle のどちらを `.gomi` の責務とみなすかを仕様化する必要がある。調査メモ: [visibility exploration](sketch/ja/2026-12-17-visibility-control-exploration.md)。wave109 lane Lとして採択。[lane L監査](sketch/2026-12-29-wave109-lane-l-visibility-gaps-audit.md)ではprivate claimがmethod oracleを構成しないこと、positive-only lane E/Fの保存責務、残るrole-method/surface report論点を切り分け。wave112 lane Bで`.gomi`をvisibility listとmethod contractに分け、`//gom:role-method <name> [note]`がreceiver method contractを残しつつpackage-level function visibilityだけを外し、generated Go physical surfaceは変えないことを仕様化した（[decision](decisions/2026-12-30-gomi-role-method.md)、[検証](sketch/2026-12-30-wave112-lane-b-role-method-verify.md)）。
- [x] **`gom info -h` のflag表記とtoolchain floor文書のずれ**: W0008 / spec / guideはsource build判定を「`gom info -h`が`--drop-private-claims`をlistする」と書いていたが、Go flag packageのhelp表示は`-drop-private-claims`の単一hyphen形だった。wave114 lane Aで文書側をflag名`drop-private-claims` / `positive-only`が表示されることへ合わせ、smoke入力も`grep -F 'drop-private-claims'`基準にした（[検証](sketch/2026-12-30-wave114-lane-a-release-readiness-verify.md)）。
