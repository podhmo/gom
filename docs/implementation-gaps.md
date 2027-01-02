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

- [x] **`//gom:abstract`が旧decision/specの説明と違い抽象性保存へ効いていない**: 2026-11-26 decisionはdirectiveでabstract化を表すとするが、現行実装とpositive-only decisionはprior `.gomi`にbare `type T`があればdirectiveなしでも抽象のまま維持する方向で、directiveは主に自分自身を再出力するだけになっている。wave121 lane Cとしてretire可否のauditを採択（[prompts](sketch/2027-01-01-wave121-prompts.md)）。lane C auditでは`//gom:abstract` / `//gom:private`ともretire可、active readerとmigration helperを撤去しheadはretired tombstoneとしてdropする方向を整理したが、implementation/spec更新はwave123 lane Aで実施。`//gom:abstract` / `//gom:private`はretired tombstoneとしてdropし、bare `type T`とpositive-only absenceだけをcontractとするdecision/spec/implementationへ揃えた。external projectのlegacy artifact scanは残件情報として検証へ記録。wave123 lane Aとしてretire implementationを採択（[prompts](sketch/2027-01-02-wave123-prompts.md)）（[lane C audit](sketch/2027-01-02-wave121-lane-c-directive-retire-audit.md)、[監査](sketch/ja/2026-12-31-modifier-directive-consistency-audit.md)、[旧decision](decisions/2026-11-26-gomi-abstract-private-carry.md)、[positive-only](decisions/2026-12-17-gomi-positive-only-regeneration.md)、[実装](../internal/iface/draft.go)、[retire decision](decisions/2027-01-02-gomi-legacy-directive-retire.md)、[検証](sketch/2027-01-02-wave123-lane-a-directive-retire-verify.md)）
- [x] **`@method` receiverのpointer underlyingがE0420にならずinvalid Goをemitする**: spec §8.9はinterface-underlying 1フィールドrecordの制約を明示するが、pointer underlyingは未検査で、`type P = { x: Ptr Int }`への`@method`が`gom check`を通り、generated Goでは`type p *int64`へmethodを付けて`invalid receiver type p (pointer or interface type)`になる。wave122 closeoutで確認したprobeでは`gom build`自体は`.go` emitまで成功し、Go compile段で失敗した。wave123 lane Bとして採択し、E0420のpointer-underlying caseとして前段診断へ実装。direct `Ptr` / `Ref`、defined type chain、transparent alias、go/types oracleがpointerと証明するnamed Go type（instantiated generic typeはgeneric originで判定）を対象とし、valid named scalarとfile-local shadowはrejectしないことをfixture化した（[prompts](sketch/2027-01-02-wave123-prompts.md)、[decision](decisions/2027-01-02-gom-method-pointer-underlying.md)、[検証](sketch/2027-01-02-wave123-lane-b-pointer-underlying-verify.md)）（[spec](spec.md)、[実装](../internal/check/method.go)、[wave122 round](sketch/2027-01-02-wave122-round.md)）
