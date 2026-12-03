# goast stack への origin/main Go相互運用更新の適用 (2026-12-03)

goast stack（#459〜#465）を `origin/main` へ rebase したあと、main で入った Go 相互運用まわりの更新を experiment 本体へ適用した記録。規範ではない。特に open-questions の Go 相互運用項目だった ADT constructor metadata、primitive surface、cyclic visitor type、`gom inspect` の実用性を見る。


> 2026-12-04 時点の `origin/main`（wave80〜83）への再評価は
> [2026-12-04-goast-main-update-recheck.md](2026-12-04-goast-main-update-recheck.md)。
> 特に inspect hit model、`_test.gom`、ADT metadata overlay の評価はそちらが新しい。

## 適用した更新

| 更新 | goastへの適用 | 結果 |
| --- | --- | --- |
| `Go.conv` の `List T` ↔ `Go.Slice T` で Gom 宣言要素を許可 | `slice_of_list` を handwritten Go extern から通常の `.gom` helper へ変更 |  nonempty ではそのまま使えた。ただし empty list は nil slice へ正規化しないと Go AST deep equality が崩れたため、`List.is_empty` 分岐は残った |
| `Go.Slice.append` / `Go.Map.entries` | `slice_append` / `map_string_entries` を compiler-owned surface 経由へ変更 | handwritten Go shim を削除できた |
| 1-field function record による cyclic function type | visitor を `type Visitor = { visit: Option Node -> Option Visitor }` へ変更 | `Go.Any` visitor、`any_is_nil`、`Go.try_as` を削除。generated Go は `type Visitor func(option.Option[Node]) option.Option[Visitor]` になった |
| compiler-generated ADT metadata | reverse adapter を metadata 駆動へ変更 | 55件の手書き variant tableを削除。`Option Expr` / `Option Stmt` の手書き instantiation も削除。adapter testはpass |
| `.gomi` positional payload括弧修正 | `gom info` で `ast.gomi` を再生成 | invalid interface になる問題は再発しなかった |

## うまくいったところ

- rebase 自体は conflict なしで済んだ。rebase 直後も root `go test ./...` と `experiments/goast` の `go test ./...` は通った。
- visitor の型安全化はほぼ機械的だった。`{ visit = fn node -> ... }` / `v.visit x` の spelling は直接関数呼び出しより重いが、Go.Any 境界よりずっとよい。
- ADT metadata は wave78 M2 prototype の予想どおりそのまま使えた。導出件数は Expr 23、Stmt 21、Spec 3、Decl 3、direct Node 5、計55件で、旧 manual table と一致した。
- `Go.Map.entries` / `Go.Slice.append` は goast の用途では extern shim と同じ意味を compiler/runtime surface へ移せた。
- `Go.conv` の宣言要素制約解除により、AST node の `Ptr` / record / sum を含む `List` から `Go.Slice` への変換を project-local generic shim なしで書けた。

## 残った不足・摩擦

- `Go.conv xs : Go.Slice a` は empty input の nil/non-nil を Go AST が必要とする形へ正規化しない。go/ast は nil slice と empty slice を deep equality で区別するため、`slice_of_list` には `List.is_empty` guard が残った。これは conversion soundness の問題ではなく、Go API exactnessのための境界調整。
- `structTargets` の55件は残る。これは Gom record ↔ `go/ast` struct の domain mappingであり、ADT metadataで消えるものではない。
- Unicode whitespace、`strconv` quote/unquote、CR/byte scanning、`go/build/constraint` delegate、formatted panicは project-local adapter/extern のまま。main の decisionどおり汎用 surface にはしない。
- exact Go mutable API（`scanner.Scanner` / `scanner.ErrorList` / object resolution / `NewPackage`）は引き続き core の外。今回の更新で需要判断は変わらない。
- `.gom` から Go interface declaration、unexported marker method、uppercase exported const/function、exact 1-field structを作る面も decisionどおり adapter 責務のまま。機能不足として再カウントしない。

## open-questions の ADT metadata overlayへの観測

main側の open item は「imported generic ADTのoverlay不足」「複数file重複emit」「metadata行のreadability」の3件。goast適用で後ろ2件は実害として観測できた。

- 重複emit: `Option Expr` の constructor registration が `types.go` と `filter.go` の両方に出た。`Option ObjectDecl` も `types.go` と `scope.go` に出た。runtime registrationはidempotentなので正しさは壊れないが、generated code量は増える。
- readability: `types.go` の ADT registration行は最大で約4.7k文字の1行になった。生成物を読む対象としてはかなり重い。
- imported generic ADTの制限: goastでは concrete `Option Expr` / `Option Stmt` が同じ unit内にあったため未観測。今回のadapter用途では問題にならなかった。
- 追加観測: metadata導入後の再生成差分は非常に大きい。ただしこれはcompiler出力形式変更とmetadata追加が重なったためで、adapter適用自体のcostとは分けて見る必要がある。

## `gom inspect` の使い道

今回の goast 調査では、cross-package implementation jump は実用になった。

うまくいった位置:

- `parser/parser.gom:502` の `ast.ExprBinary` は constructor定義 `ast/types.gom:31` へjumpした。
- `scanner.error_count` / `scanner.scan` / `scanner.init_scanner` は `.gomi` ではなく `scanner/scanner.gom` の実装行へjumpした。依存packageの内部実装を読む用途に使える。
- parser-local `slice_of_list` は同じpackageの `externs.gom` 実装へjumpした。

引っかかった位置:

- type expression内の `ast.File`（`ParseResult` record field）では `found:false` だった。
- `ast.CommentGroup { ... }` の qualified record literalでは literal全体がhitし、symbol/definitionは返らなかった。
- module qualifierやmember名の先頭ではなく途中を指す必要がある。qualifier側では外側の `let` 式が `Unit` として選ばれることがある。

判断: references/renameがなくても、「この依存constructorやfunctionの実装はどこか」を辿る調査には十分使える。一方、type positionやrecord literal constructorのnavigationは弱く、大規模codebase探索の主軸にはまだならない。

## 機能の充足・未充足の更新

充足したと判断できるもの:

- Go slice/map primitive surfaceのうち、goastで繰り返していた slice append/map entries/boundary conversion はcompiler-owned surfaceで足りる。
- cyclic visitor typeはcompiler変更不要で、1-field function recordで実用的に表せる。
- reverse adapterのADT shape二重管理はcompiler-generated metadataで解消できる。

未充足または保留のままのもの:

- metadata overlayの generated-code cost/readability。機能要求としては「registrationのunit集約または重複排除」「複数行format」が具体化した。
- nil slice exactnessが必要なGo API boundaryでは、`List` ↔ `Go.Slice` conversionだけではなく empty値の意味を利用側で調整する必要がある。一般機能化するかは需要不足。
- Unicode/string/strconv surfaceはgoastだけでは包括stdlib化の根拠にならない。adapterで十分というmain decisionを支持する観測だった。
- `gom inspect` はimplementation jump済みでも type-position navigationが弱い。references/renameより先に、type expressionやqualified record literal内のsymbol resolutionを改善する価値がありそう。

## 検証

- rebase直後: `go test ./...`（repo root）pass、`experiments/goast` で `go test ./...` pass
- `gom test experiments/goast/ast`: 13 run / 0 failed
- `gom test experiments/goast/scanner`: 88 run / 0 failed
- `gom test experiments/goast/parser`: 259 run / 0 failed / 1 skipped
- `experiments/goast` で `go test ./...`: adapter / ast / parser / scanner pass
