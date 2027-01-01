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

- [x] **stdlib private helperが`.gomi`公開面に残っている**: `stdlib/list/list.gom`は`length_go` / `sum_go` / `sumi_go`を`// --- private helpers ---`の下に置くが、`stdlib/list/list.gomi`は3つとも公開している。`stdlib/cmp/cmp.gomi`も`fold_min` / `fold_max` / `list_eq_loop` / `list_lt_loop`を公開しており、意図したpublic APIか初期draft残存かは未確認（[audit](sketch/2026-12-31-stdlib-signature-label-audit.md)）
  対応: 7個すべてをimplementation helperとして非公開化し、generated Goでもunexportedにした。参照: [decision](decisions/2027-01-01-stdlib-surface-labels.md)、[検証](sketch/2027-01-01-wave118-lane-d-stdlib-surface-verify.md)。
- [ ] **`//gom:abstract`が旧decision/specの説明と違い抽象性保存へ効いていない**: 2026-11-26 decisionはdirectiveでabstract化を表すとするが、現行実装とpositive-only decisionはprior `.gomi`にbare `type T`があればdirectiveなしでも抽象のまま維持する方向で、directiveは主に自分自身を再出力するだけになっている（[監査](sketch/ja/2026-12-31-modifier-directive-consistency-audit.md)、[旧decision](decisions/2026-11-26-gomi-abstract-private-carry.md)、[positive-only](decisions/2026-12-17-gomi-positive-only-regeneration.md)、[実装](../internal/iface/draft.go)）
- [x] **malformed directive warningとscanner消費がずれている**: W0009/W0010はdirectiveを適用できない / malformed lineはignoredと説明するが、`//gom:mutable Queue`を`fn`へ付けたwrong-target caseでは`ScanMutable`がpayloadを消費し、同名typeがあればcanonical `//gom:mutable Queue`としてregeneration carryされる。indexed directive scannerもtarget宣言kindを検査しない構造なので、warning済みlineが意味を持ちうる。wave117 lane Dは意味解釈を変えずbroken原文もpreserveするため、canonical carryと重複しうる（[W0009/W0010説明](../internal/diag/codes.go)、[scanner](../internal/iface/mutable.go)、[検証](sketch/2027-01-01-wave117-lane-d-malformed-directive-verify.md)）
  対応: warning semanticsへ合わせ、malformed directiveはscannerへ供給しない。`mutable` / indexed directive scannerはtarget declaration kindとguard名を確認し、canonical carryしないためverbatim保存との重複も解消。参照: [decision](decisions/2027-01-01-malformed-directive-scanner-semantics.md)、[検証](sketch/2027-01-01-wave118-lane-b-malformed-directive-scanner-verify.md)。
