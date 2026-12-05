# goast stack の origin/main 追従再評価 (2026-12-04)

goast stack（#459〜#465 + #520）を 2026-12-04 時点の `origin/main` へ rebaseし、wave80〜83 で入った機能を experiment 本体へ適用した記録。規範ではない。前回は [2026-12-03-goast-main-update-fit.md](2026-12-03-goast-main-update-fit.md)。

> 2026-12-05 時点の wave84-91 main への再評価は [2026-12-05-goast-main91-recheck.md](2026-12-05-goast-main91-recheck.md)。`.gomi`、inspect field jump、generated artifact reproducibilityの評価はそちらが新しい。

## 今回取り込んだ main 側の更新

- `_test.gom` の file-level test-only source 化
- runtime panic位置表示と driver / Go tool診断UXの改善
- `gom inspect` の hit model 拡張: generalized `let`、type occurrence、constructor pattern、nested type-prefixed record literal、record field名、builtin `Option` / `Result` constructor definition
- builtin implementation sourceの toolchain embed
- ADT constructor metadata overlayの unit 集約と複数行format
- imported type-only generic ADTの overlay 改善
- `gom test` pre-run output の text 表示改善

## 再生成で起きたこと

- 現行 compiler で `experiments/goast/ast` / `scanner` / `parser` を再生成した。
- `ast/basic_test.gom` は新しい `_test.gom` semantics に自然に乗った。`gom build` では production outputへ出ず、`gom test` では declaration と `test` blockをまとめて自然な `basic_test.go` へ出力する。
- 旧compilerが作っていた `basic_test_test.go` は stale artifact なので削除した。初回の `gom test` では新旧両方の生成物に同じ `Test*` 関数があり redeclaration になったが、旧 artifact を消すと 13/13 pass になった。filename semantics変更時の移行コストは小さいが、古い生成物を残すと分かりにくいGo errorになる。
- `.gomi` も再生成した。`ast.gomi` から `_test.gom` の helper (`test_pos` / `walk_label` / `package_test_file`) が消え、test-only scopeが公開面へ漏れないことを確認した。
- `scanner.gomi` は `//gom:abstract ScannerState` を足すことで、再生成しても `ScannerState` の内部recordを公開しない形を保てた。
- `parser.gomi` は internal type (`ParserState` / `ParamPart` / `SimpleStmtMode` / `SimpleStmtResult` / `ForClassicHeader` / `ForHeader`) を explicit `//gom:private type ...` claim で隠した。lowercase helper群は `gom info` の private defaultが自動で claim を生成した。

## `gom inspect` 再評価

前回「弱い」と書いた位置を現行 `gom inspect` で確かめた。かなり実用寄りに改善している。

| 位置 | 結果 |
| --- | --- |
| `parser/parser.gom:13` の type expression `Ptr ast.File` | `ast.File` type hitになり、`ast/types.gom:447` の `type File` へjumpした |
| `parser/parser.gom:212` の qualified record literal `ast.CommentGroup { ... }` | literal全体ではなく `CommentGroup` type hitになり、`ast/types.gom:96` へjumpした |
| `parser/parser.gom:502` の `ast.ExprBinary` | constructor hitになり、`ast/types.gom:31` の variant へjumpした |
| `parser/parser.gom:150` の `scanner.scan` | `.gomi` ではなく `scanner/scanner.gom:673` の implementation へjumpした |
| `parser/parser.gom:178` の `Some` | builtin logical source `stdlib/prelude.gom:16` へjumpし、doc `Some x is the presence of the value x.` も返った |
| `parser/parser.gom:2728` の `file_start` field名 | package内一意なfieldなので `ast/types.gom:452` の implementation declaration へjumpした |
| `parser/parser.gom:212` の `list` / `gom_node` field名 | 複数typeが同名fieldを持つため、仕様どおり `.gomi` declaration fallbackだった |

判断: cross-package implementation jumpだけでなく、type expression、qualified record literal、constructor、field、builtin constructorまで辿れる。goast規模では「構造を読む」用途に十分使える。references/rename/workspace searchはないが、forward navigationの不足感はかなり減った。

## ADT metadata overlay 再評価

前回の2件は解消している。

- `Option Expr` / `Option ObjectDecl` などの concrete-use overlayは1回だけ生成される。`experiments/goast/ast/*.go` では `option.Option[Expr]` 等の registration が `comments.go` にunit集約され、重複はない。
- 巨大な1行 registration は複数行composite literalになり、`types.go` の最長行は約175文字まで下がった。前回の約4.7k文字行とは大きく違う。
- overlayがunitの最初のproduction fileへ寄るのはdecisionどおり。利用側からは「使っているfileに出る」わけではないが、runtime lookupはpackage単位なので実害はなかった。

## `.gomi` 再生成で見えた摩擦

- type宣言は `fn` / 単一名 `let` のような private default の対象外なので、internal typeを隠すには explicit `//gom:private type ...` が要る。これは仕様どおりだが、大きな implementation record の claim は長く、手入れの感触は重い。
- `//gom:abstract` はseedを正しく `type ScannerState` の抽象宣言にした状態で再生成すると期待どおり carry された。abstract directiveをconcrete declarationの上に置くだけでは意図が読み取れない。
- `gom info` は `type alias Mode = Int` を実体型へ展開し、`parse_file` / mode constants を `Mode` ではなく `Int` で書いた。透過aliasとしては同じだが、public APIの意図は `Mode` のほうが明確なので、今回は `.gomi` 側で公開宣言だけ `Mode` 表記へ戻した。alias spellingを残す仕組みがあるとよい。
- `parser.gomi` / `scanner.gomi` の private helper claimは再生成で網羅される一方、かなり大きい。公開APIを狭く保つ代价としては許容できるが、大規模実験では `.gomi` diffのノイズになる。

## 機能の充足・未充足

充足が確認できたもの:

- `_test.gom` は goastの `basic_test.gom` の形にちょうど合う。test-only helperとtest blockを1つの `_test.gom` に置ける。
- inspect の forward navigationは、type/constructor/field/builtinを含めてgoast調査の主な導線をカバーし始めた。
- ADT metadata overlayの重複とreadabilityは実害レベルではなくなった。
- `gom info` は `_test.gom` の宣言を公開面から除外できた。

未充足・残っているもの:

- nil slice exactness、Unicode/string/strconv surface、exact Go mutable API、Go interface declaration、uppercase exported API生成は前回どおり未対応または採用しない領域。
- ambiguous field名は `.gomi` fallbackのまま。owner typeをinspect側へもっと明示的に渡せば改善できるかもしれないが、現行の「package内一意ならimplementation jump」でも実用になる。
- reference index/rename/workspace searchはない。goastでは `rg` と inspect forward jumpの組み合わせでかなり代替できる。
- `gom info` の type private claimとalias spellingは、大きな実験を続けると運用負荷になりそう。
- `_test.gom` 移行では旧生成物の削除が必要。generated markerがある古い `<base>_test_test.go` を compiler が warningやcleanup候補として示せると移行しやすい。

## うまくいったところ

- cascading rebaseは最上位の `docs/implementation-gaps.md` だけ conflictした。本体コードのconflictはなかった。
- 現行compilerでの再生成後、ast/scanner/parserの `gom test` はすべてpassした。
- Go側oracleも `go test ./...` で adapter / ast / parser / scanner すべてpassした。
- inspectの確認はソースを目視で追うより速く、今回のメモの検証そのものに使えた。

## 検証

- `gom test experiments/goast/ast`: 13 run / 0 failed
- `gom test experiments/goast/scanner`: 88 run / 0 failed
- `gom test experiments/goast/parser`: 259 run / 0 failed / 1 skipped
- `experiments/goast` で `go test ./...`: adapter / ast / parser / scanner pass
