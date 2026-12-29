# wave111 lane A検証 — positive-only default / migration rollout

- 日付: 2026-12-30
- lane: [wave111 prompts](2026-12-29-wave111-prompts.md) A
- decision: [positive-only default / migration rollout](../decisions/2026-12-30-gomi-positive-only-default-rollout.md)
- 前置: [wave109 lane E検証](2026-12-29-wave109-lane-e-positive-only-verify.md) / [wave109 lane F検証](2026-12-29-wave109-lane-f-private-claim-migration-verify.md)

## 実装概要

bare `gom info` は、既存 `.gomi` がある package で positive-only regeneration を行う。初回生成（既存 `.gomi` なし）は従来どおり maximal seedである。

- 新規メンバーを公開面にも private claim にも出さない。型宣言、複数名 `let`、uppercase value も同じである
- `--positive-only` は script 互換のため受け付けるが、独立 mode ではなく default と同じである
- stale exact private claim から公開面へ戻さず、W0005付きで hidden のまま保持する
- 新規公開型を draft しないため W0007 を retired にした。既存公開メンバーが hidden 型を参照する drift は従来どおり E0006で止める
- legacy の普通再生成を残す必要がなくなったため、`internal/iface` の legacy drafting API と新規公開型 suppression 経路を削除した
- `-o` の出力先が別 package の既存 draft である場合は、canonical interface として扱わず directive を移植しない
- migration rollout は gom repository内dogfood（このlane）→ selfish → gom-usecases/goparser → gom-usecases残件の順と決め、手順を [release runbook](../ja/release-runbook.md) に入れた
- legacy private claim読み込みは positive-only release publish、first-party migration、scan zero、runbook/release note告知を条件に別waveで終える決定とした

## red-first

最初に `TestInfoBareDefaultsToPositiveOnlyRegeneration` を追加し、bare `gom info` が `fn helper`、`type Internal`、`//gom:private` を出力して失敗することを確認した。その後 `cmd/gom/iface.go` で既存 interface の通常再生成を positive-only 経路へ寄せた。

既存 fixture の多くは legacy default を直接期待していたため、default 切り替え後の新しい規範へ更新した。fixture更新中に2つの実装上の相互作用を修正した。

1. prior import を全部 seed すると phantom import が残り、alias collision 処理を bypass した。legacy private claim が参照する qualifier だけを collision-aware に seed するよう修正した
2. 既存公開メンバーの E0006 fixture は、prior `.gomi` 自体が hidden 型を参照して invalid になり、E0610 `invalid_prior_interface` が先に出ていた。prior は valid な `Int` signature にし、implementation drift で hidden 型を参照する形へ修正した

`TestInfoWriteFailureE0003` は、empty positive surfaceでは更新差分がなく write failure 経路へ進まなくなったため、prior signatureを変えて write が必要なfixtureへ修正した。`.gomi`がinvalidなlegacy projectを positive-only が救済しないのは wave109 の strict invalid-prior 判断を維持した結果であり、この lane では緩めていない。

review指摘への追加修正として、`lib/../lib/lib.gomi` のような unclean spellingで canonical fileを `-o` へ指定した場合に、raw path文字列比較だけでは canonical mismatch 判定を外れるredを確認した。判定は `os.SameFile` による実ファイル同一性へ変更し、package mismatchを持つ実canonical fileをmass-publishしないことをfixtureで固定した。

## unit / integration verification

主なfixture:

- `TestInfoBareDefaultsToPositiveOnlyRegeneration`: bare regeneration が既存公開 signature を推論へ追随し、新規 member / private claim を出さない
- `TestInfoRegenerationOmitsNewMembers`: 新規 `fn` / `let` / type が省略され、冪等である
- `TestInfoPositiveOnlyOmitsNewMembersAndIsIdempotent` ほか既存 `--positive-only` fixture: compatibility flag が受理され、同じ positive-only 契約を保つ
- `TestInfoCarriesPrivateClaims` / `TestInfoWarnsWhenExactPrivateTypeClaimIsStale`: stale exact claim が公開へ戻らず、review用に保持される
- `TestInfoExistingPublicPrivateReferenceConflict*`: valid prior から implementation が hidden 型を参照する drift で E0006、write modeでは `.gomi` を更新しない
- `TestInfoPositiveOnlyPrivateReferenceEdgeCases`: W0007を出さず、新規 type を公開しない
- `TestInfoAlternateOutputSeedsItsOwnDirectives`: `-o` の alternate draft の package boundaryをまたぐ directive carryをしない
- `TestInfoPositiveOnlyStopsWhenPriorInterfaceIsInvalid/package mismatch`: raw spellingがcanonicalへ解決される `-o` でも、package mismatchの実canonical fileをE0610で守る
- `TestInfoBlankPriorImportDoesNotBecomeQualifier`: blank prior importをqualifier化せず、positive-onlyで必要な importだけを出す

実行:

```text
go test ./cmd/gom ./internal/iface ./internal/diag -count=1
ok github.com/podhmo/gom/cmd/gom
ok github.com/podhmo/gom/internal/iface
ok github.com/podhmo/gom/internal/diag
```

`go test ./skills` も passし、guide内の検証済みコード例は維持されている。

## in-repo dogfood migration

source buildの `gom info --drop-private-claims` を次へ実行した。

| package | claims before | claims after | result |
|---|---:|---:|---|
| `bench` | 31 | 0 | 書き換え |
| `examples/module-layout/textkit` | 1 | 0 | 書き換え |
| `tutorial/26-packages-tooling/fraction` | 3 | 0 | 書き換え |

いずれも exit 0・errors 0で、W0008のみ出た。diffはprivate claim行とその空行だけであり、compiled before/after公開API同一性検査を通過した。generated `.go` / test artifactには差分がない。

migration後に bare `gom info` を同じ3packageへ実行すると、exit 0・errors 0・warnings 0・`outputs: []` で冪等だった。さらに次の conformance 確認も exit 0だった。

```text
go run ./cmd/gom check bench examples/module-layout/textkit tutorial/26-packages-tooling/fraction
# summary ok:true errors:0 warnings:0
```

## rollout / legacy読み込み終了の決定確認

wave109 probeでは selfish と gom-usecases/goparser の migration が公開API同一で通ることが確認済みである。selfishは依存方向が `pkg/commithistory/history` → `pkg/commithistory` → `internal`、goparserは `ast` / `scanner` → `parser` なので、post-release rolloutもその順とした。migrationは公開APIを変えないが、旧toolchainで再公開される危険があるため、外部projectでは positive-only defaultを含むreleaseへのtoolchain更新を前提にする。

legacy claim読み込みはこのlaneでは終えない。既存claimを読む互換期間を残し、終了は release publish、first-party migration merge、`//gom:private` scan zero、runbook/release note告知を条件とする別waveとする。

## repo verification

最終検証:

```text
gofmt -l .   # 出力なし
go vet ./... # pass
go test ./... -count=1 # pass
```

## 残る制限・意図的なscope外

- invalidな既存 `.gomi` は自動修復しない。E0610を受け取ったprojectは、interfaceを手修復してから再生成する
- 外部 project（selfish / gom-usecases）の実際の migration PRは、positive-only defaultを含むrelease採番後のrollout作業である
- legacy private claim readerの削除そのものは別waveである
- method oracle-only表現とimpact analysisはwave111 lane Aのscope外である
