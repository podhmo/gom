# wave105 lane B1 verification — `nil-and-empty-values` concept

- 日付: 2026-12-16
- lane: [wave105 prompts](2026-12-16-wave105-prompts.md) B1
- 対象: `gom explain --concept nil`と関連alias/searchをcanonical docsへ繋ぐconcept card追加（CONCEPT-NIL-EMPTY-1）

## red-first

実装前に`internal/diag/concept_test.go`と`cmd/gom/cli_test.go`へ期待を追加し、意図どおり失敗することを確認した。

```text
concept catalog size = 19, want the full curated catalog of 20 entries
"nil" lookup = , false
"null" lookup = , false
"empty slice" lookup = , false
"nil slice" lookup = , false
"zero value" lookup = , false
non-nil empty search results = []diag.Concept(nil)
gom explain --concept nil: exit 2; stderr="gom explain: no concept \"nil\" is registered\n"
```

実装後は同じテストが通る。

## 決定したcard

[decision](../decisions/2026-12-16-nil-and-empty-values-concept.md)のとおり、`nil-and-empty-values`を1件だけ追加した。

- category: `go-interop`
- canonical pointer: spec §8と`references/go-interop.md`
- related codes: E0407 / E0513
- aliases: `nil` / `null` / `empty slice` / `nil slice` / `zero value`
- summaryはGo nilとempty non-nil collectionの区別に限定し、`None`との混同を避ける
- catalogは19件から20件になり上限ちょうどになった

zero-hit warningとsearch algorithm変更はlane scopeどおり入れていない。

## output evidence

`gom explain --concept nil -format text`で次のcardが出る。

```text
concept[nil-and-empty-values]: nil and empty values
category: go-interop · spec: §8

Use Go.nil only when nil itself is meaningful; use Ptr.is_nil/to_option for pointer reads, and Go.Slice.empty/Go.Map.make for non-nil empty collections.

Guide:

references/go-interop.md

Related codes: E0407, E0513

Example:

let xs : Go.Slice String = Go.Slice.empty ()
```

`gom explain --search "empty slice" -format text`でも同じcardへ届く。`gom explain --concepts`の`kind: concept`件数は20で、`nil` / `null` / `empty slice` / `nil slice` / `zero value`の各exact lookupが`nil-and-empty-values`を返すことを確認した。

## 検証

lane固有のテスト:

```sh
go test ./internal/diag ./cmd/gom -run 'TestConceptTableShape|TestLookupAndSearchConcepts|TestExplainConcept$|TestExplainConceptSearchAndIndex' -count=1
```

repo全体では次をすべて通した。

```sh
gofmt -l .   # 出力なし
go vet ./...
sh scripts/check-sumtype.sh
go test ./... -count=1
```

## 同期した文書

- decision追加: `nil-and-empty-values` conceptをcatalogへ追加する
- `docs/decisions/README.md`を`go generate ./internal/tool/decisionsdoc`で同期
- spec / design / error-code explanationは変更しない。concept object schema、lookup/search規則、canonical docs本文は既存のままで、このlaneはcatalog entryの追加だけである

## 残件・scope外

- zero-hit warningやdiagnostic出力へのconcept自動提示は入れない
- deterministic substring searchのtoken化・ranking変更は入れない
- catalogは上限20に達した。`newline-and-block-separation`を後で追加する場合は、既存のcatalog入替decisionに従ってfrequency evidenceとstructural coverageを比較する
