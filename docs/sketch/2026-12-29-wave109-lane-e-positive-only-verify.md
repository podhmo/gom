# wave109 lane E検証 — positive-only `.gomi` regeneration

- 日付: 2026-12-29
- lane: [wave109 prompts](2026-12-29-wave109-prompts.md) E
- decision: [positive-only regeneration draft](../decisions/2026-12-17-gomi-positive-only-regeneration.md)
- 前置audit: [lane L visibility gaps](2026-12-29-wave109-lane-l-visibility-gaps-audit.md)

## 実装概要

`gom info --positive-only`を追加した。既存`.gomi`がある再生成では次を行う。

- 公開宣言にもprivate claimにもない新規memberを、公開面にもprivate claimにも追加しない
- 既存公開宣言のsignatureだけは推論結果へ追随する
- positive `@method` declaration、型の抽象性、既存の有効なprivate claimを保持する
- stale exact private claimから公開面へ戻さず、W0005を出しつつclaimを保持する
- hidden implementation memberが消えても既存private claimを消さない（implementation-only変更で差分を出さないため）
- 公開member消失、method契約消失またはGo名変更、抽象型の型パラメータ形状変更、既存`.gomi`のcompile/package mismatchをE0610として更新停止する
- absenceベースのhidden typeを公開signatureが必要とするとき、自動公開せずE0006で更新停止する
- hidden memberだけが使うimportを出力へ残さない（implementation-only diff noise防止）

初回生成（`.gomi`なし）は従来どおりmaximal seedである。

## red-first

実装前に`cmd/gom/cli_test.go`へ次の期待を追加し、`flag provided but not defined: -positive-only`でredを確認した。

- 新規fn/type/multi-name `let`を出さず、既存signatureは追随し、冪等である
- stale private claimが再公開しない
- absenceベースhidden type参照でE0006・更新停止
- 公開member消失でE0610・更新停止
- `@method`消失または`@method(GoName)` renameでE0610・更新停止
- 既存`.gomi`のparse error / package mismatchでE0610・更新停止
- bare abstract typeをtransparentへ戻さない

追加後、hidden member専用importが出力へ残るredも確認し、positive-only出力のunused import pruningを入れた。

## unit/integration verification

`go test ./cmd/gom -run TestInfoPositiveOnly -count=1`がpass。追加case:

- `TestInfoPositiveOnlyOmitsNewMembersAndIsIdempotent`
- `TestInfoPositiveOnlyStalePrivateClaimDoesNotRepublish`
- `TestInfoPositiveOnlyHiddenTypeReferenceStopsUpdate`
- `TestInfoPositiveOnlyKeepsEmptyPublicSurfaceEmpty`
- `TestInfoPositiveOnlyInitialDraftRemainsMaximal`
- `TestInfoPositiveOnlyKeepsPrivateClaimForDeletedImplementationMember`
- `TestInfoPositiveOnlyStopsWhenPublicMemberDisappears`
- `TestInfoPositiveOnlyStopsWhenMethodContractDisappears`
- `TestInfoPositiveOnlyStopsWhenMethodContractIsRenamed`
- `TestInfoPositiveOnlyStopsWhenPriorInterfaceIsInvalid`
- `TestInfoPositiveOnlyPreservesBareAbstractType`

最終的なrepo全体検証は`gofmt -l .`（出力なし）、`go vet ./...`、`go test ./...` pass。

## selfish / goparser検証

対象:

- selfish `753a7a82eb6dc35674433901790c22862e91cc6f`
- gom-usecases/goparser `784e998d5c6dc311f6b56e9204dccdb4368b5165`

手順はworking copyへ`/tmp/gom-wave109 info --positive-only <dir>`を実行し、`.gomi` diffを見るもの。対象はselfishの`internal`、`pkg/commithistory`、`pkg/commithistory/history`、`pkg/commithistory/timeutil`、goparserの`ast`、`parser`、`scanner`。

### 公開API同一性

未変更のimplementationに対して、全対象でexit 0かつ`outputs: []`。byte diffもなかった。したがって公開API（名前集合、signature、抽象性、method契約）は保持された。特にselfish `internal`の`@method(RoundTrip)`を含むsingle-line private claimと、positive `@method(Validate)` / `@method(UnmarshalText)` / `@method(MarshalText)`がそのまま残ることを確認した。

### implementation-only変更無差分

- selfish `internal/client.gom`: hiddenな`zero_time`のbodyを局所変数経由へ書き換え
- goparser `parser/parser.gom`: hiddenな`bailout_active`のmatch腕順を入れ替え

どちらもexit 0かつ`.gomi`無差分、`outputs: []`だった。

### 新規implementation memberの非公開

両working copyへ`PositiveProbeHidden`型と`positive_probe_helper`を追加した。どちらもexit 0かつ`.gomi`無差分、`outputs: []`だった。新規型も公開面へ出ず、private claimも増えなかった。

### 冪等

unit testでは一度生成した`.gomi`へ再実行してbyte一致を確認した。real-repo probeでは初回実行時点で`outputs: []`であり、未変更implementation・implementation-only変更・新規hidden member追加のいずれでも再生成が差分を生じなかった。

## 残る制限・意図的なscope外

- private claimを読む互換期間は残る。既存claimを消すのはlane Fのexplicit migrationである
- `@method`のoracle-only表現は作っていない。private claimは従来どおりmethod oracleではない
- positive-onlyはopt-in flagであり、bare `gom info`のdefaultはまだ変えていない
- implementation member削除に対応するprivate claimはorphanとして保持する。これはhidden intentを消さないための互換動作であり、lane Fで明示的に移行する
- 既存`.gomi`自体がtypecheckしない場合はfail-closedで更新を止める。修復そのものはauthorが`.gomi`を直す手動操作であり、自動repairは入れていない
