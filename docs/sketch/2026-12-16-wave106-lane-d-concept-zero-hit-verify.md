# wave106 lane D verification — concept search zero-hit

- 日付: 2026-12-16
- lane: [wave106 prompts](2026-12-16-wave106-prompts.md) D
- 対象: `gom explain --search` zero-hitの出力を無言成功からmachine-readable / human-readableな結果表示へ変える

## red-first

実装前、`go test ./cmd/gom -run 'TestExplainConceptSearchZeroHit' -count=1` は次で失敗した。

```text
summary missing concept_search: map[errors:0 files:[] kind:summary ok:true outputs:[] warnings:0]
```

これはzero-hit JSON streamがsummaryだけを返し、0件であることを読み取るfieldを持たなかった現行状態を固定したredである。

## 採択した lane 内 decision

[concept search zero-hitをsummary拡張とtext stderrで表す](../decisions/2026-12-16-explain-concept-search-zero-hit.md)を採用した。

- JSON Linesのsummaryへoptionalな`concept_search` objectを追加する
- `queries`は`--search`のcommand-line order、`results`はdedupe後にemitされたconcept object数
- zero-hitでもexit code 0、`summary.ok`はtrueのまま
- `--format text`ではstdoutを空のままにし、stderrへ`gom explain: no matching concepts`を出す
- warning diagnosticは出さない

## fixture / test evidence

- `cmd/gom/cli_test.go`の`TestExplainConceptSearchZeroHit`: JSONではsummary only stream、`concept_search.results == 0`、query保持、stderr emptyを固定。textではstdout empty、stderrの`no matching concepts`、exit 0を固定
- 同じfileの`TestExplainConceptSearchAndIndex`: nonzero searchでもsummaryの`concept_search.results`がemit行数と一致することを固定
- `internal/diag/schema_test.go`の`TestSchemaSummaryConceptSearch`: schemaのoptional `concept_search`と必須子fieldを固定

concept catalog本体と`SearchConcepts`のmatching規則には手を入れていない。

## 検証

```sh
go test ./cmd/gom -run 'TestExplainConceptSearchZeroHit' -count=1
go test ./cmd/gom -run 'TestExplainConcept|TestSchema' -count=1
go test ./internal/diag -count=1
gofmt -l .
go vet ./cmd/gom ./internal/diag ./skills
go test ./cmd/gom ./internal/diag ./skills -count=1
go generate ./internal/tool/decisionsdoc
```

いずれも通った。repo全体のfmt/vet/sumtype/testはwave106 stack末尾で実行する。

## 同期した文書

- spec §12: summaryの`concept_search` shape、zero-hitのtext stderr、exit semanticsを明記
- `gom schema`のmessage schemaへoptional `concept_search` objectを追加。optional field追加なのでschema versionは据え置き

## review対応

初期commitでは`gom-agent-guide`にもzero-hit時の表示を追記していたが、zero-hitを期待してagentが取る操作はなく、guideは規約ではないためreview指摘で削除した。toolchain挙動の正はspec §12と`gom schema`側に残す。

## 残件・scope外

- 複数`--search`でqueryごとのhit件数は返さない。現行streamはquery間でdedupeしたconcept rowsしか持たず、per-query集計へ拡張するとschemaとconsumer contractが大きくなるため、このlaneではdedupe後合計だけを返す
- zero-hitをusage errorやwarning diagnosticへ格上げしない。検索語が存在しないことはqueryの失敗ではなく、`--strict`のwarning意味を侵さないためである
- `--concept`のunknown conceptは従来どおりusage error、`--concepts`のcatalog index出力は変更しない
- concept catalogの20件cap、search algorithm、ranking、keyword/alias整備はlane E以降または別waveの対象で、このlaneでは変更しない
