# wave104 lane D audit — nil / empty slice concept discovery

- 日付: 2026-12-16
- lane: [wave104 prompts](2026-12-16-wave104-prompts.md) D
- 性質: audit-only。concept catalog・CLI・spec・guideは変えない
- 入力: [selfish session information transfer](ja/2026-12-16-selfish-session-information-transfer.md)、[concept catalog decision](../decisions/2026-12-05-concept-discovery-evidence-criteria.md)、[Go.Slice.empty verification](2026-12-16-wave102-lane-e1-go-slice-empty-verify.md)

## 結論

`nil` / empty sliceにはcanonical docsと実測された明示queryの両方がある。現行catalogは`--concept nil`をexact lookupできず、`--search nil` / `--search empty` / `--search "empty slice"`も0件をsilent successで返す。`Go.Slice.empty`実装後も、catalog経由ではその存在へ届かない。

採用するなら最小scopeは**新規conceptを1件追加する**ことに絞るのがよい。alias/keywordだけでは観測された`gom explain --concept nil`を解決できず、zero-hit warningだけでは「ないことが分かる」だけでcanonical docsへ届かない。検討対象のcard案:

```text
id: nil-and-empty-values
title: nil and empty values
category: go-interop
summary: Use Go.nil only when nil itself is meaningful; use Ptr.is_nil/to_option for pointer reads, and Go.Slice.empty/Go.Map.make for non-nil empty collections.
spec: ["8"]
guide: ["references/go-interop.md"]
related_codes: ["E0407", "E0513"]
keywords: ["Go.nil", "Ptr.nil", "empty collection", "non-nil empty slice", "JSON null", "Option"]
aliases: ["nil", "null", "empty slice", "nil slice", "zero value"]
example: let xs : Go.Slice String = Go.Slice.empty ()
```

これはauditの判断材料であり、実装決定ではない。

## 観測需要とcanonical docsの対応

[concept catalog decision](../decisions/2026-12-05-concept-discovery-evidence-criteria.md)の基準では、新規entryはcanonical docsと観測需要の両方を持つものを優先する。

| 基準 | nil / empty sliceの現状 |
| --- | --- |
| 観測需要 | selfish移行sessionで`gom explain --concept nil`が実際に実行され、`no concept "nil" is registered`だった。分析ではnil / Ptr / Option境界の調査中だったと記録されている |
| canonical docs | spec §8.6はnil-able型、`Go.nil`、`Ptr.is_nil` / `Ptr.to_option`、`Go.Slice.empty`、nil/emptyのJSON形状を説明する。guide `references/go-interop.md`も`Ptr`操作、`Go.Slice.empty`、`nil and contract boundaries`を持つ |
| structural coverage | nilはGo interopの中核conceptで、特定狭い構文のentryではない。empty non-nil collectionはJSON/API互換で意味を持つ |
| 頻度の強さ | 明示queryは1 session中1回。wave92のnewline evidence（E0101が21件）ほど強くないが、query語そのものがcentral conceptで、検索0件はstructural gapと読める |

## 現行導線の実測

current branch build`gom version v0.1.1-0.20261216064120-dbb0922405f7`で確認した。lane C/Dはcompiler behaviorを変えていない。

| command / route | 現行結果 | 評価 |
| --- | --- | --- |
| `gom explain --concept nil` | exit 2、`no concept "nil" is registered` | exact conceptはない。エラー自体は明確だがcanonical docsへ進めない |
| `gom explain --search nil` | concept 0件、summaryのみ、exit 0 | 「0件」と「出力失败/空catalog」の区別が付かない |
| `gom explain --search nil --format text` | stdout/stderrとも空、exit 0 | textでは完全に無言。zero-hit UXのgapが最も見えやすい |
| `gom explain --search null` | `option-type`にhit | `nullable` keywordへsubstring一致するため。`nil`側だけ届かない |
| `gom explain --search "zero value"` / `empty` / `empty slice` / `nil slice` | いずれも0件、exit 0 | empty collection追加後もcatalog検索へ反映されていない |
| `gom explain --search slice` | `go-slice-ownership`にhit | ownership概念には届くが、そのcardはempty constructorやnil/empty差をsummary/keywordへ持たない |
| `gom explain --concepts` | 19件 | catalog上限20まで残り1件。newline-and-block-separationが既存decisionの第一候補 |
| `gom info Go.Slice` | `fn empty [a any] () -> Go.Slice a`を含む | type名が分かっている利用者にはfeatureへ届く |
| `gom info Ptr` | `nil` / `is_nil` / `to_option`を含む | Ptr中心の調査ではsurfaceがある。central語`nil`からここへ辿る導線がない |

## empty collectionの実fixture測定

`Go.Slice.empty`自体の到達対象は実装済みで、現行fixtureは通る。

```sh
go test ./internal/build -run 'TestSpec/(ok_go_slice_empty|E0407_go_slice_empty|ok_go_slice_empty_named_conv)' -count=1
go test ./internal/build -run 'TestGolden/(go_slice_empty|go_slice_empty_named_conv)' -count=1
go test ./cmd/gom -run TestEndToEnd_GoCallsGom -count=1
```

いずれもpass。fixtureが固定している内容:

- `ok_go_slice_empty`: return type、local annotation、Go.Slice parameter expectationからelement typeが推論される
- `E0407_go_slice_empty`: 期待型なしの`let xs = Go.Slice.empty ()`はE0407
- `go_slice_empty` golden: generated Goは`rt.SliceEmpty[T]()`
- `TestEndToEnd_GoCallsGom`: Go consumerからnon-nil、len/cap 0、JSON `[]`を確認
- `ok_go_slice_empty_named_conv`: raw constructorをnamed collectionへ`Go.conv`する明示経路も残る。wave103以降はnamed collection expected typeへ直接置くimplicit conversionもある

したがって問題は「empty non-nil sliceを作れない」ではなく、**featureとnil/empty差のcanonical docsへcatalog検索から到達できない**ことに限定できる。

## 選択肢の評価

| 選択肢 | 解決できるもの | 残る問題 / cost | 評価 |
| --- | --- | --- | --- |
| 既存conceptへaliasを足す | exact `--concept`を1件へ寄せられる | `nil`を`option-type`へ寄せるとGo nilと`None`を混同させる。`go-slice-ownership`へ寄せるとPtr/GoError/Go.Anyのnilを外す。適切な既存ownerがない | 不適 |
| 既存conceptへkeywordを足す | `--search empty`や`--search nil`を既存cardへ寄せられる | keywordは`--concept` exact lookupに効かないため、観測された`--concept nil`は解決しない。broadな`nil` keywordのownerも同じ問題を持つ | 単独では不十分 |
| 新規conceptを1件追加 | `nil`・`empty slice`・`zero value`を1つのcanonical docs入口へ集約できる。empty constructor追加後のdiscovery gapを直接埋める | catalogは現状19件で上限20件なので即時入替は不要だが、これで20件に達する。次のnewline entry追加時に既存decisionどおり入替判断が必要になる | **最有力** |
| zero-hit search warning | `--search nil`が無言成功する問題を直接減らす。将来の未知語にも効く | canonical docsへは依然届かない。JSONへwarning diagnosticを足すか、summaryを拡張するか、text stderrへ出すかのoutput designが必要。spec §12のconcept出力へ影響する | 有効だが今回の最小scopeにはしない |

## catalog上限との関係

現行catalogは19件で上限は20件。`nil-and-empty-values`を追加すると20件ちょうどになる。一方、既存concept decisionは`newline-and-block-separation`を次候補とし、上限を超える場合は`record-spread-arguments`を最初の比較対象にすると決めている。

したがってnil concept追加は即時の削除を必要としないが、newlineを後から追加するときは入替判断へ入る。nilはcentral conceptでcanonical docsが強い一方、newlineはE0101の頻度実証が強い。二者を同時に入れるかはこのlaneでは決めず、次のcatalog変更時にfrequency evidenceとstructural coverageを比較すればよい。nilを入れたからといってnewline decisionを自動的に覆すものではない。

## 推奨する最小scope

採用する場合は、次の1つだけを実装laneにする。

1. `nil-and-empty-values` conceptを1件追加する
2. aliases/keywordsはそのcard内部にだけ持たせる
3. zero-hit warningとsearch algorithm変更は入れない
4. canonical docs本文は複製せず、spec §8 / guide `references/go-interop.md`へのpointerに留める

不採用とする場合でも、`--search nil`がtextで無言成功する現状は残る。次の観測では、利用者が`gom info Ptr` / `gom info Go.Slice`へ自力で辿れたかを記録するとよい。

## checks

audit-onlyでrepo内compiler/source/fixtureの変更なし。concept/search/info commandの現行挙動と、上記fixture testのpassを確認した。repo全体の`gofmt`（空）、`go vet ./...`、`sh scripts/check-sumtype.sh`、`go test ./... -count=1`もすべてpassした。
