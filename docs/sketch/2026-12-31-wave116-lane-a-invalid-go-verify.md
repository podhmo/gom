# wave116 lane A検証 — invalid generated Goを前段診断へ寄せる

- 日付: 2026-12-31
- lane: [wave116 prompts](2026-12-30-wave116-prompts.md) A
- decision: [invalid generated Goとなる型メンバ衝突とnon-nilable Option method payloadを前段診断にする](../decisions/2026-12-31-invalid-go-member-diagnostics.md)
- 状態: 検証メモ（規範ではない）

## 問い

`gom check` / `gom build` が成功するのに generated Go だけが compile error になる入力を、compiler の前段診断へ寄せられるか。対象は型メンバ名衝突と、`@method` の `Result (Option T) GoError` における non-nilable `T` である。併せて、surface reparse oracle が duplicate declaration の multiplicity を落とす限界をどう扱うかを決める。

## 決めたこと

- 型メンバ名は silent rename せず compile error にする。record field 同士、同一 variant 内 payload field 同士、同一 receiver の `@method` 同士、struct 表現の record field と `@method` の衝突を E0421 とする。variant positional payload の `V0` / `V1` も physical member 名として扱う。
- `@method` の `Result` payload では、`Go.funcN` と同じく direct `Option T` と tuple element の `Option T` を検査し、`T` の raw Go view が nil 許容でない場合を E0420 とする。
- surface reparse oracle は duplicate declaration を unexpected finding として扱う。package-level type / function / variable、struct field、receiver method の重複を `status=mismatch` へ入れる。これは Go type checker の代替ではなく、oracle が multiplicity を落とさないための最小修正である。

## red 確認

実装前に次の spec fixture を追加し、期待 1 件に対して diagnostic 0 件であることを確認した。

- `E0421_record_field_collision`
- `E0421_variant_payload_collision`
- `E0421_method_collision`
- `E0421_field_method_collision`
- `E0420_method_option_nonnilable`

method collision fixtureだけはcodegenまで進むとpackage-level functionのW0602も出うるが、check時点ではE0421がなかった。実装後はcheck errorでcodegenへ進まないため、E0421だけが出る。

## 実装

- `internal/check/member_collision.go` に emitted member name 衝突検査を追加した。`core.ExportName` と positional payload の `V<N>` ruleをchecker側で評価し、record / variant / method / field-methodの衝突をE0421で報告する。
- `checkMethodDecl` で `Result T GoError` の payloadを検査し、nil 許容でない `Option T` を E0420 で拒否する。nilability判定は現行の`goFuncRawView` / `goRawNilable`を使い、`Go.funcN`と同じ境界ルールに揃えた。
- `internal/surface/oracle.go` の再解析で declaration multiplicityを保持し、duplicate package-level declaration / field / methodをunexpectedへ出す。
- spec §5へ型メンバ衝突ルール、§8.9へnon-nilable Option payloadのE0420を追加した。E0421をdiagnostic catalogへ追加した。

## 検証

- `go test ./internal/build -run 'TestSpec/E0421|TestSpec/E0420_method_option_nonnilable' -count=1`
- `go test ./internal/surface -count=1`
- `go test ./internal/build -count=1`
- `go test ./cmd/gom -run TestExplainExamples -count=1`
- `gofmt -l .`（出力なし）
- `go vet ./...`
- `go test ./...`

Fixtureはrecord field、variant named payload、variant positional payload、method-method、field-method、non-nilable Option payloadを固定する。oracle testはduplicate fieldとvalue/pointer receiver間のduplicate methodを固定する。

## 残件・scope外

- builtin shadowingによるnilability / `Result` unwrap誤判定はlane B。現状の`goRawNilable`は名前ベースの弱点を残す。
- user-declared sum typeやinterface-underlying defined typeを`Option` payloadのnilable型としてどこまで許すかは、今回のinvalid-output修正では広げていない。現行`Go.funcN`のraw-view規則をそのまま使う。
- oracleのduplicate検出はGo syntax levelのphysical surface検査であり、go/types相当のcomplete validity oracleではない。handwritten additive coverageやpublic API compatibilityは従来どおりscope外。
- deferred member application inference、cross-package method call surface、1-field record representationはwave116では未採択または別laneのまま。
