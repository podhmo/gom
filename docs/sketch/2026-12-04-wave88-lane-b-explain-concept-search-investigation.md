# wave88 lane B: `gom explain` concept catalog/search調査

- 日付: 2026-12-04
- lane: B（`gom explain` concept catalog/searchの採否）
- prompts: [2026-12-04-wave88-prompts.md](2026-12-04-wave88-prompts.md)
- 状態: 調査記録（規範ではない）。実装なし

## 結論

小さいconcept catalogを`gom explain`へ additive に足す方向を採用する。ただしwave88では実装しない。既存のerror code positional引数やbare `gom explain`の意味は変えず、concept参照は明示flagへ分ける。長文のguide複製ではなく、machine-readableな概念カード + spec/guide/error codeへのリンクに限定するのが、需要と維持費の均衡点である。

## 現状

- `gom explain [CODE]`はerror code catalogだけを返す。引数はLCCNN形へ限定され、非code文字列はmalformed errorになる
- JSON出力は`kind:"explanation"`で、schemaもerror code entry前提である
- 言語conceptの正は`docs/spec.md`と`gom-agent-guide`のMarkdownである。`gom guide`はinstalled binaryと同じ版のguideをofflineで返せるが、concept単位の構造化lookupではない
- wave69 lane Dではtype-prefixed record literalの発見をE0407のnoteで解決した。その場では「concept検索型のexplain catalogは作らない」とし、error code catalogの範囲で閉じた
- lane Aでerror code explanationへinspect案内を足したが、これはdiagnostic後の調査行動であり、構文conceptそのものを引く面ではない

## 需要の証拠

- LLM/agentはGomの事前知識を持たず、guideには「Go/OCaml/F#風の plausibleだが存在しない構文」の避け方が繰り返し書かれている。agentが必要なのは長文ではなく、concept名や関連error codeから正確なcanonical entryへ跳ぶ導線である
- type-prefixed record literalのように、利用者が困った場面でerror noteへ直接書けば足りるcaseもある。ただしそれはerrorを踏んだ後の導線であり、errorを踏む前にconceptを引く用途を埋めない
- `gom guide`はofflineで正しい版を返せるが、agentは大きなMarkdownから該当節を探す必要がある。id・aliases・keywords・related codeを持つentryなら、agentが不確かな用語からcanonical conceptへ寄せやすい

## 設計案

### CLI surface

後方互換を優先し、positional引数は従来どおりerror codeだけにする。concept面は明示flagに分ける。

- `gom explain --concept CONCEPT`: concept idまたはaliasのexact lookup。複数指定可
- `gom explain --search QUERY`: conceptのid/title/aliases/summary/keywordsへのcase-insensitive substring search。deterministicなcatalog順で返す
- `gom explain --concepts`: concept index。textではid/title一覧、JSONでは全concept object stream
- positional codeとconcept/search flagの同時指定は初回はusage errorにする。混在streamの意味を早く広げない

### wire object

新しいmessage kind `concept`を足す。既存`explanation`は変えない。

```json
{
  "kind": "concept",
  "id": "type-prefixed-record-literal",
  "title": "type-prefixed record literal",
  "category": "syntax",
  "summary": "...",
  "spec": ["3"],
  "guide": ["references/language-fundamentals.md#types"],
  "related_codes": ["E0407"],
  "keywords": ["record literal", "ambiguous record"],
  "aliases": ["type prefixed literal"],
  "example": "TypeName { field = value }"
}
```

`spec`/`guide`/`related_codes`/`keywords`/`aliases`/`example`はoptionalにし、必須は`kind/id/title/category/summary`に限定する。text outputはexplanationと同じくrustc風blockでよい。

### concept entryの責務

concept entryは長文docではない。1 concept = 1枚のカードとして、次だけを持つ。

- canonical nameと短い意味
- spec sectionへのlink
- guide referenceへのlink
- related error code
- 最小example

詳細な規則・網羅的な構文・移行手順はspec/guideへ残す。guideをconcept cardへcopyしない。

### categoryと初期entry

categoryはcontrolled vocabularyにする。初期は次程度でよい。

- `syntax`: type-prefixed record literal、curried application、labeled arguments、match/patterns、pipe operators
- `types`: Option、Result、type-test match
- `go-interop`: import go、Go.conv、extern signature override、Go.Any extraction
- `packages`: package interface / `.gomi`
- `tooling`: exact-position inspection

採用baseは「複数のdiagnosticやguideのmistake sectionから参照されるconcept」。網羅的な言語索引を最初から目指さない。10件前後のseedで始め、需要がないentryを増やさない。

### 実装費用

変更はcompiler semanticsに触れない。必要なのはcatalog table、CLI flag parsing、JSON/text renderer、schema/spec、generated concept docまたはindex、testである。主なcostは実装よりentryの維持である。次の制約で抑える。

1. entryはid/title/category/summaryと参照リンク中心にする
2. related error codeの存在をtestで検査する
3. spec section形式とcategory vocabularyをtestで検査する
4. 長文をcardへ複製しない
5. concept検索からcompile error messageや`gom inspect`へ自動連携しない

## 比較した案

| 案 | 判定 | 理由 |
| --- | --- | --- |
| `gom explain`へconcept catalog/searchを追加 | 採用方向 | 既にagentが使うmachine-readableなoffline surface。additiveにすれば既存error code契約を壊さない |
| `gom guide`だけを改善 | 不採用 | guideは正しい長文sourceだが、concept id/alias/error codeからの構造化lookupではない |
| positional argをcode以外にも広げる | 不採用 | `gom explain foo`が現在malformed errorなので、暗黙のconcept lookupへ変えると後方互換とerror contractを崩す |
| error code explanationへconcept fieldを追加 | 初回は不採用 | schemaと全entryの維持費が大きい。まずconcept側の`related_codes`だけを持つ |
| spec/guide本文をconcept objectへ全部入れる | 不採用 | 二重管理になる。cardはcanonical pointerに留める |
| compile errorからconceptを自動提示 | 初回は不採用 | lane Aと同じくnoise設計が要る。catalogができてから個別に評価する |

## 残件

- concept idの命名規則と初回seed一覧は実装laneで確定する。idはkebab-case、aliasは検索補助であって公開構文名を増やさない
- `gom explain --search`のrankingは初回は入れず、catalog順のdeterministic substring matchにする
- error code側からconcept idへの参照は必要になってから追加する。初回はconcept側の`related_codes`だけにする
- open questionは採用方向へ決着したが、実装は次wave以降の独立タスクである

## 完了前確認

docs/decisionのみのlaneだが、lane branch上で実施済み:

- `gofmt -l .`: 出力なし
- `go vet ./...`: pass
- `go test ./...`: pass
- `sh scripts/check-sumtype.sh`: pass
- `sh scripts/check-staticcheck.sh`: pass
