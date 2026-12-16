# wave105 lane B1 verification — nil and empty values concept

- 日付: 2026-12-16
- lane: [wave105 prompts](2026-12-16-wave105-prompts.md) B1
- 対象: `gom explain --concept nil` / `--search empty slice` がcanonical docsへ届かない問題（CONCEPT-NIL-EMPTY-1）

## red-first

実装前に`nil` / `null` / `empty slice` / `nil slice` / `zero value`のexact lookupと、`nil` / `empty slice` / `zero value`のsearchを要求するテストを追加した。実装前は意図どおり失敗した。

```text
alias lookup "nil" = , false
search "empty slice" results = []diag.Concept(nil)
gom explain --concept nil: exit 2; stderr="gom explain: no concept \"nil\" is registered\n"
```

実装後は同じテストが通る。

## 決定した境界

[wave104 lane D audit](2026-12-16-wave104-lane-d-nil-empty-concept-audit.md)の最有力案どおり、新規conceptを1件だけ追加する。

- idは`nil-and-empty-values`
- aliases / keywordsはそのcard内部にだけ持たせる
- zero-hit warningとsearch algorithm変更は入れない
- canonical docs本文は複製せず、spec §8 / guide `references/go-interop.md`へのpointerに留める

catalogは19件から20件ちょうどになる。`newline-and-block-separation`は依然として次候補だが、上限を超える追加が必要になった時点で既存decisionどおり入替判断へ戻る。

## output evidence

`gom explain --concept nil`は`nil-and-empty-values`を返す。

```json
{"kind":"concept","id":"nil-and-empty-values","title":"nil and empty values","category":"go-interop","summary":"Use Go.nil only when nil itself is meaningful; use Ptr.is_nil/to_option for pointer reads, and Go.Slice.empty/Go.Map.make for non-nil empty collections.","spec":["8"],"guide":["references/go-interop.md"],"related_codes":["E0407","E0513"],"keywords":["Go.nil","Ptr.nil","empty collection","non-nil empty slice","JSON null","Option"],"aliases":["nil","null","empty slice","nil slice","zero value"],"example":"let xs : Go.Slice String = Go.Slice.empty ()"}
```

`gom explain --search 'empty slice'`も同じcardを返す。text / JSON出力形そのものは変えていない。

## 検証

```sh
go test ./internal/diag -run 'TestConceptTableShape|TestLookupAndSearchConcepts' -count=1
go test ./cmd/gom -run 'TestExplainConcept$' -count=1
gofmt -l .
go vet ./...
sh scripts/check-sumtype.sh
go test ./... -count=1
```

最終状態では`gofmt`は空、`go vet`、`check-sumtype`、`go test ./... -count=1`はすべてpass。`check-sumtype`の`missing cases for Shape_Rect`は意図したcanaryで、直後のdetection confirmedが成功条件である。

## 同期した文書

- spec §12の`concept`出力schemaとcategory語彙は既存のままで足りるため変更なし
- guide `gom-agent-guide`の`gom explain`説明はconcept検索の一般形だけを説明しており、catalog個別entryを列挙しないため変更なし
- 長文のnil/empty説明は既存のguide `references/go-interop.md`にあり、重複を避けてconcept cardからpointerだけを張った

## 残件・scope外

- `--search nil`のzero-hit UXそのものは変えない。今回の語はhitするが、未知語が無言成功になる問題は別題
- search algorithmのtoken化・rankingは入れない
- catalogが20件に達したため、次に`newline-and-block-separation`などを追加する場合は入替判断が必要
