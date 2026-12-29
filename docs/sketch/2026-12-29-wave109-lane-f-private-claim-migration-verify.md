# wave109 lane F検証 — private claim migration

- 日付: 2026-12-29
- lane: [wave109 prompts](2026-12-29-wave109-prompts.md) F
- decision: [positive-only regeneration](../decisions/2026-12-17-gomi-positive-only-regeneration.md)
- 前置: [lane E検証](2026-12-29-wave109-lane-e-positive-only-verify.md)

## 実装概要

`gom info --drop-private-claims`を追加した。これは初回生成コマンドではなく、既存`.gomi`に対するexplicit migrationである。

- positive-only regenerationと同じvisibilityで再生成しつつ、既存private claimを読み込まず、出力から取り除く
- migrationは公開面の推論更新を許さない。compiled before/after interfaceの公開APIを比較し、名前集合、signature、arity、method契約、型パラメータ形状、抽象性、importerへ効く`//gom:noescape` / `//gom:result-notaint`契約が同一でなければE0611で更新を止める
- 既存`.gomi`がない、before/afterどちらかがcompileできない場合もE0611で止める。before/after compileのdiagnosticsはreportへ残す
- migration成功時はW0008でtoolchain下限を通知する
- `--repair-private`との併用は矛盾するため拒否する

公開API比較は`iface.SurfaceDifferences`に入っている。conformanceではなく、migration用にmember kind・arity・method contract・抽象性まで厳密に見る。directiveはtyped memberへ載らないため、escape/taint metadataは`iface.MetadataDifferences`で別途比較する。

## red-first

実装前に次のCLI testを追加し、`flag provided but not defined: -drop-private-claims`でredを確認した。

- private exact/durable claimを消し、公開API・抽象性・method契約を保ち、冪等である
- `--repair-private`との併用を拒否する

さらに、migration中に公開signatureが変わるfixtureではE0611で`.gomi`が変わらないことを追加した。reviewでは、inferred `//gom:result-notaint` / `//gom:noescape`だけが変わるケースが従来通りexit 0で書き換わるred、broken priorのparse diagnosticが出ないredを確認し、どちらも止める/表示する実装へ修正した。これは「migrationはclaim削除だけを行い、公開API更新は先に`gom info --positive-only`でreviewする」という意味を固定する。

## unit/integration verification

`go test ./cmd/gom -run TestInfoDropPrivateClaims -count=1` pass。`internal/iface`の`TestSurfaceDifferences`では、missing/added member、signature変更、method contract消失、abstract→record変更を検出できることを固定した。`TestMetadataDifferences`ではnoescape/result-notaint directive差分を検出できることを固定した。公開メンバ消失はE0611へ進まずE0610 `missing_public_member`で止まることもfixture化した。

最終的なrepo全体検証は`gofmt -l .`（出力なし）、`go vet ./...`、`go test ./...` pass。

## selfish / goparser migration検証

対象:

- selfish `753a7a82eb6dc35674433901790c22862e91cc6f`
- gom-usecases/goparser `784e998d5c6dc311f6b56e9204dccdb4368b5165`

working copyへ`/tmp/gom-wave109f info --drop-private-claims <dir>`を実行した。結果:

| package | claims before | claims after | migration |
|---|---:|---:|---|
| selfish `internal` | 31 | 0 | 書き換え |
| selfish `pkg/commithistory` | 9 | 0 | 書き換え |
| selfish `pkg/commithistory/history` | 8 | 0 | 書き換え |
| selfish `pkg/commithistory/timeutil` | 0 | 0 | 無差分 |
| goparser `ast` | 255 | 0 | 書き換え |
| goparser `parser` | 387 | 0 | 書き換え |
| goparser `scanner` | 44 | 0 | 書き換え |

書き換えたpackageはexit 0・errors 0で、W0008が1件出た。diffはprivate claim行とclaim専用importの削除であり、compiled before/after公開API同一性検査を通過した。timeutilはclaimがなく、warning/outputともになかった。

代表としてselfish `internal`とgoparser `ast`で二度目のmigrationを実行すると、exit 0・errors 0・warnings 0・outputs `[]`だった。さらにmigration後の両packageへ`gom info --positive-only`を実行してもoutputs `[]`で、positive-only運用へそのまま移れることを確認した。

migration後の`.gomi`を使って、selfish `internal` / `pkg/commithistory` / `pkg/commithistory/history` / `pkg/commithistory/timeutil`とgoparser `ast` / `parser` / `scanner`へ`/tmp/gom-wave109f check`を実行し、いずれもexit 0だった。公開API同一性だけでなくimplementation conformanceも通る。

## 旧toolchainでの再公開確認

v0.1.1 binary（`/home/ubuntu/go/bin/gom`）を、positive-only済みの最小probeへ実行した。hiddenな`type Internal`は公開宣言へ戻り、hiddenな`fn helper`はその`Internal`を参照するprivate claimとして再生成された。

```gom
package lib

//gom:private fn helper (x: Internal) -> Internal

type Public = { value: Int }

type Internal = { value: Int }

fn public (x: Public) -> Int
```

したがって、migration後packageをv0.1.1で再生成してはいけない。下限はpositive-only regenerationを含む最初のrelease。release採番前は`gom info -h`に`--positive-only`と`--drop-private-claims`の両方があるsource buildを下限とする。W0008とguide/specにもこの下限を書いた。

## 残る制限・意図的なscope外

- migrationは公開APIの進化そのものを行わない。signatureを変える場合は先に`gom info --positive-only`でreviewし、別diffとして確定する
- private claimに書かれていた`@method`は従来どおりmethod oracleではないので、公開API同一性検査の対象外である。generated Go physical surfaceの話はlane Lのscope外整理どおりmigration対象にしていない
- impact analysisやsurface reportはlane F scope外である
