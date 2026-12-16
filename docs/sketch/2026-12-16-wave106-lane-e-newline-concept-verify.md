# wave106 lane E verification — newline concept catalog replacement

- 日付: 2026-12-16
- lane: [wave106 prompts](2026-12-16-wave106-prompts.md) E
- 対象: concept catalog上限20を保ったまま`newline-and-block-separation`を追加するか、追加/入替/見送りを決める

## red-first

実装前、`go test ./internal/diag ./cmd/gom -run 'TestLookupAndSearchConcepts|TestExplainConceptSearchAndIndex' -count=1` は次を示して失敗した。

- `newline` / `block item` / `newline between match arms` searchが0件
- `match arm` searchが`match-patterns`だけでnewline conceptを含まない
- text concept indexに`newline-and-block-separation`がなく、replacement targetの`record-spread-arguments`が残る

## 比較した evidence

| 観点 | `newline-and-block-separation` | `record-spread-arguments` |
| --- | --- | --- |
| frequency evidence | wave92 lane Aのgo/ast rewrite系9 sessionでE0101が9 events / 21 occurrences。代表messageはmatch arm/block itemのnewline separator不足 | 同じ集計でE0418は0件 |
| structural coverage | spec 1.5のtoken-driven newline rule。block、match arm、top-level declarationなど広い構文の中核規則 | spec 2のlabeled callに属するnarrow feature |
| 既存導線 | E0101 explanationはあるが、concept catalogからは`newline` / `block item`で辿れなかった | feature構文、guide、E0418 explanationはcardを外しても残る |
| 追加観測 | wave92で`newline`と`newline between match arms`のsearch missを確認済み | wave105 lane Aではcompiler hintの境界条件として現れたが、利用者の検索需要evidenceではない |

sampleはgo/ast parser workloadに偏り、occurrenceは再compileの重複を含む。ただし既存decisionが`record-spread-arguments`を最初の比較対象と決めていたため、この限定的evidenceでも比較対象としては十分と判断した。

## 採択した lane 内 decision

[newline-and-block-separationをrecord-spread-argumentsと入れ替えてconcept catalogへ入れる](../decisions/2026-12-16-newline-concept-catalog-replacement.md)を採用した。

- catalog上限20を維持する
- `record-spread-arguments`を外し、同じsyntax位置へ`newline-and-block-separation`を入れる
- cardはE0101、spec 1.5、guideのnewline/block規則へpointerを持つ
- `~..record`構文、E0418 explanation、guideのrecord spread記述は残す
- search algorithm変更やdiagnosticへのconcept自動提示は行わない

## fixture / test evidence

- `internal/diag/concept_test.go`: catalog size 20、id uniqueness、`newline` / `block item` / `newline between match arms`で先頭hit、`match arm`で候補に入ること、`record spread` lookupが外れたことを固定
- `cmd/gom/cli_test.go`: `gom explain --concepts -format text`へ`newline-and-block-separation`が出て`record-spread-arguments`が出ないことを固定

concept catalog以外のsearch algorithm、`SearchConcepts`のsubstring matching、diagnostic generationには手を入れていない。

## 検証

```sh
go test ./internal/diag ./cmd/gom -run 'TestConceptTableShape|TestLookupAndSearchConcepts|TestExplainConceptSearchAndIndex' -count=1
gofmt -l .
go vet ./cmd/gom ./internal/diag ./skills
go test ./cmd/gom ./internal/diag ./skills -count=1
go generate ./internal/tool/decisionsdoc
```

いずれも通った。repo全体のfmt/vet/sumtype/testはwave106 stack末尾で実行する。

## 同期した文書

- lane decisionにfrequency evidence、structural coverage、replacement target、scope境界を記録
- `docs/decisions/README.md`をgeneratorで更新

spec §12はconcept schemaだけを規定し、具体的なcatalog entryを規範化していないため変更しなかった。guide本文は既にnewline規則とrecord spread記述を持つため、このlaneではcardからのpointer追加だけに留めた。

## 残件・scope外

- `match arm` searchでは既存`match-patterns`がcatalog順で先に返り得る。ranking変更は既存decisionどおり需要蓄積まで行わない
- 複数語queryのtoken化、`copied slice`のような他のalias不足、diagnosticからconceptへの自動提示は行わない
- `record-spread-arguments`をcatalogへ戻すかどうかは、E0418や明示search利用のfrequency evidenceが出たときに改めて比較する
- `concurrency-primitives`のようなmajor guide章入口はこのsampleの未観測だけでは落とさない
