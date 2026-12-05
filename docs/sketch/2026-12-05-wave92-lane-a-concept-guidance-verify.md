# wave92 lane A: concept導線の実利用調査

- 日付: 2026-12-05
- lane: A（concept導線の実利用調査とcatalog/explanationの再評価基準を作る）
- prompts: [wave92 prompts](2026-12-05-wave92-prompts.md)
- 状態: 調査レポート（規範ではない）

## 方法

- go/ast rewrite系の archived session 9件を対象に、`devin_session_events` で shell event 中の compiler diagnostic を検索し、`error[CODE]` / `warning[CODE]` の行だけを数えた
- 対象は initial AST rewrite、parser port、parser grammar系、deep exactness、parser.Mode exactness、parser idiomatic refactor、range modernization。代表: [#465](https://github.com/podhmo/gom/pull/465) / [session](https://app.devin.ai/sessions/453b8344088e4984b6843f43bcad408f)、[#565](https://github.com/podhmo/gom/pull/565) / [session](https://app.devin.ai/sessions/bcdd1b8add5d4132a83e0dc045801f9d)、[#584](https://github.com/podhmo/gom/pull/584) / [session](https://app.devin.ai/sessions/c2a6210530024f40a39f70cde1659e1e)
- `go run ./cmd/gom explain -format text E0101/E0301/E0401/W0501` で curated explanation を確認した
- `go run ./cmd/gom explain --search QUERY --format text` で代表queryのhit状況を確認した
- implementation、catalog entry、search algorithmは変更していない

## session diagnostic集計

9件中8件でparse可能なshell diagnostic eventが得られた。再compileによる重複を含む occurrence数であり、unique bug数ではない。

| code | events | occurrences | catalog上の対応 |
| --- | ---: | ---: | --- |
| E0401 type mismatch / member mismatch | 14 | 30 | broad。`curried-application` / `go-conv` / `option-type` / `pipe-operators` が部分的に関係 |
| E0101 syntax error | 9 | 21 | 対応conceptなし |
| W0501 copied List / Go.Slice ownership | 3 | 6 | `go-slice-ownership` |
| E0301 non-exhaustive match | 2 | 2 | `match-patterns` |
| E0409 structural equality | 0 | 0 | `structural-equality` |
| E0418 record spread | 0 | 0 | `record-spread-arguments` |
| E0507 conversion | 0 | 0 | `go-conv` |

E0101の代表message:

- `expected a newline, ";" or "}" between match arms, found "let"`
- `expected a newline, ";" or "}" between block items, found "type"`
- `expected "}", found end of file`

E0401の内部は単一conceptに寄らなかった。

- partial application / arity mismatch: `expected Ref ParserState, got Int -> Ref ParserState` → `curried-application`
- Go scalar conversion: `expected Int32, got Char` → `go-conv`
- Option/Ptr shape mismatch: `expected Ptr ..., got Option (Ptr ...)` → `option-type`
- field/method mismatchや通常の型不一致: 単一のprimary conceptなし

## `--search` hit観察

現行searchはquery全体のcase-insensitive substring match。複数語queryはtoken化されない。

| query | 結果 | 評価 |
| --- | --- | --- |
| `partial application` | `curried-application` | good |
| `record spread` | `record-spread-arguments` | good |
| `equality` | `structural-equality` | good |
| `channel` | `concurrency-primitives` | good |
| `pipeline` | `pipe-operators` | good |
| `gomi` | `package-interface` | good |
| `newline` | 0件 | gap。E0101/spec 1.5へ対応するconceptがない |
| `newline between match arms` | 0件 | gap。複数語exact matchでもあるが、そもそも対応conceptがない |
| `block` | `concurrency-primitives` / `tests-and-assertions` | noise。newline/block区切りへ辿れない |
| `type mismatch` | 0件 | broad diagnosticのconcept searchでは未対応。ただし単一concept化は不適切 |
| `copy` | `go-slice-ownership` | good |
| `copied slice` | 0件 | alias/keyword不足の候補 |
| `assertion` | `type-test-match` / `go-any-extraction` / `tests-and-assertions` | `assertion`がtype assertionとtest assertionで衝突。許容だがnoiseあり |

## curated explanationの充足

- E0101 explanationはspec 1.5のnewline rules、control-expression headの`{`、match armの`->`位置を説明し、具体例も持つ
- E0301 explanationはmissing patterns、guardの扱い、infinite typeへのwildcard/variable armを説明する
- W0501 explanationはcopied Listの意味、`rt.RefSet`例外、Go.Sliceによる回避を説明する
- E0401 explanationはbroadだがexpected/actual type、provenance label、`gom inspect hover`案内を持つ

このsampleでは、curated explanationでは不足するcompile error事例を確認できなかった。したがって`gom explain CODE`限定のprimary concept表示を再評価する根拠はまだ弱い。

## 判断

[decision](../decisions/2026-12-05-concept-discovery-evidence-criteria.md)を追加した。要点:

- `gom explain CODE`へのprimary concept表示は引き続き追加しない
- catalog入替は頻度実証とstructural coverageを分ける
- `concurrency-primitives`はgo/ast sampleで未観測でも、major guide章の入口なので頻度だけでは落とさない
- `record-spread-arguments`はnarrow feature entryなので、20件上限に対する最初の入替比較候補とする
- 次の追加候補は`newline-and-block-separation`とし、E0101/spec 1.5/guide newline rulesへpointerを持たせる
- search algorithmは変えず、まずkeywords/aliasesの不足を直す

## 制限

- sampleはgo/ast parser rewriteに偏り、concurrency・record spread・test構文をほぼ使わない。E0409/E0418/E0507が0件でもcatalog需要ゼロとは言えない
- 大半のsessionはconcept catalog導入前であり、`--concept/--search`の直接利用頻度は測れない。post-catalog sessionでも見えた利用はimplementation/verification用途が中心で、実利用の定量 evidenceはまだ薄い
- diagnostic occurrenceは再compileや同じ失敗の重複を含む。概念需要の方向を見る下限集計であり、厳密な発生率ではない

## 残件

catalog entryやkeyword/aliasの変更はlane scopeどおり未実施。次にcatalogを変更するときは、`newline-and-block-separation`追加と20件上限内の入替比較を行う。primary concept表示は、curated explanationに書けない具体例が出てから再検討する。
