# wave76 lane G1 go/ast/scanner 移植監査

- 日付: 2026-12-03
- lane: wave76 G1 / TODO GOAST-1
- 対象: [PR #465](https://github.com/podhmo/gom/pull/465) を頂点とする goast stack（#459〜#465、tip `c06dd943`）、`experiments/goast`、同梱レポート `docs/sketch/ja/2026-12-01-goast-port-gom-fit.md`

## 方法

report だけでなく、tip の `ast/*.gom`、`scanner/*.gom`、`parser/parser.gom`、`ast/shim.go`、`scanner/shim.go`、`parser/shim.go`、`adapter/{convert,reverse,compat}.go` を読み、extern shim・adapter・mutable state・boundary conversion の実体をレポート記述と突き合わせた。current branch 上で疑義のある toolchain 挙動だけ最小例で確認した。

## 実コード監査の要点

### adapter / handwritten Go

- `adapter/convert.go` / `reverse.go` は reflection ベースの syntax-tree conversion。`structTargets` と reverse variant table が手書きで、object-resolution fields (`Obj` / `Scope` / `Unresolved`) は意図的にコピーしない。
- `reverse.go` は `Option Expr` / `Option Stmt` の runtime instantiation を generic に作れず、`option.Option_Some` / `None` を明示している。ADT variant lookup も `*ast.BinaryExpr` → `Expr_ExprBinary` のような全件 table。ここが runtime metadata 不足の最も具体的な証拠。
- `adapter/compat.go` は `Print` / `Fprint` / `NewCommentMap` を conversion + stdlib delegation で処理する。`SortImports` は stdlibで sort した木を round-trip して input `File` へ丸ごと copy し直すため、Go exact APIの interior node identity は保存しない。
- exact drop-in interface adapter、`NewPackage`、object resolution、mutable `scanner.Scanner` / `scanner.ErrorList` 互換は意図的に外れている。これらは Gom core の closed sum / value-oriented API と矛盾するため、現時点では「不足の未実装」ではなく adapter 境界の設計結果。

### 現存 extern shim

| shim | 実装/利用 | 分類上の意味 |
| --- | --- | --- |
| `any_is_nil` | visitor return が `Go.Any` の間だけ必要 | cyclic function type が書けないことの派生。primitive surfaceではない |
| `slice_of_list` / `slice_append` | AST merge/traversal、parser boundary | `List` ↔ `Go.Slice` の surface不足。`slice_of_list` は ast/parser両方に重複 |
| `map_string_entries` | scope/merge相当の map entry走査 | `Go.Map` iteration不足。順序はGo map依存で、deterministic化は利用側責務 |
| `trim_left_space` / `trim_right_space` / `index_space` / `starts_unicode_space` | directive parsing | Unicode whitespace / string scanning surface不足 |
| `quoted_prefix` / `unquote` | directive literal parsing | `strconv` surface不足。error付きGo signatureを `(String,Bool)` / `String` へ寄せている |
| `strip_cr` / `last_index_byte` / `parse_uint10` | scanner core | byte/string scanningと`strconv`不足。`strip_cr`はcomment中のCR例外があり単純な`strings`組合せではない |
| `scanner_panic_size` | scanner invariant violation | panic送出の表面不足だが、goast内ではformat付きinvariant panic 1箇所だけ。一般 panic/recover とは分ける |
| `go_build_version` | `//go:build`から`File.GoVersion`抽出 | `go/build/constraint` delegate。stdlib equivalentを言語へ移植する理由は今回出なかった |

### mutation/control の実体

- scannerは `ScannerState` recordを `Ref`へ入れ、`next`・literal scanning・error蓄積を Go scannerに近い形で写している。この領域では `Ref` が十分で、immutable rebuildへの書き換えはかえって悪い。
- AST filtering/mergeは pure rebuildへ移行済みで、mutation-eraの `filter_slice` / setter群は削除されている。`Ptr.make` + functional updateで意味論を写せたため、「record field mutation一般」が必要という証拠にはならない。
- parserは `Ref ParserState` に token lookahead、comment slots、error list、`expr_lev`、`nest_lev`、`nest_bailed` を持つ。Goのpanic bailoutは panic/recoverではなく explicit stateで写せたが、`nest_enter`/`nest_dec`の対応は規約で、compilerは漏れを検査しない。
- backtrackingは大きな一般機構としては使われず、type/field/specごとの中間表現・guard・明示stateで分解されている。`tryIdentOrType`のような読み戻しは grammar を分けることで大半を避けている。
- control-flow error recoveryは「AST構築」と「診断収集」が同じpassに必要で、pure grammar layerへ分離するとGo exactnessからずれる。ここは言語機能不足ではなく、exact portの設計制約。

## 分類

### (a) 既存 decision / 現行設計で済むもの

| 観測 | 判断 |
| --- | --- |
| `Char` と Go `rune` (`Int32`) の変換 | v1は明示`Go.conv`。既にfuture workとして台帳化済み。scannerは内部を`Int32`に統一して回避できた |
| nullable child / Go pointer boundary | `Ptr` / declared `Option` の既存境界で足りる。`comment_group_ptr`のようなdowngrade helperはadapter的な局所cost |
| `token.Pos` / `token.File` line table | `import go`のnarrow boundaryで正しく機能。port対象にしない判断は適切 |
| filtering / mergeのmutation | pure rebuildで十分だった。record field mutation一般の必要性を示さない |
| `List` ↔ `Go.Slice`のcopy semantics | 既存soundness decisionどおり。shimが要るのはcopy方針の誤りではなく操作面不足 |
| `Print` / `Fprint` / reflection-heavy API | `reflect`本格対応はfuture work。adapter delegationは現行設計に合う |
| parser `Mode` bit flag | `|||` / `&&&`で写せた。nominal flag typeがない点はあるが、exactness自体は既存bit演算で足りる |
| `String + String`不在 | parser diagnosticsはinterpolationで足りた。今回の監査でも演算子追加の根拠は出ない |
| `token.Pos`比較、extern Unit backing、lower camel linkage、selector precedence、negative literalの括弧 | wave74 lane Gの分類どおり、仕様/guide理解または導線の問題。機能gapとして再分類しない |

### (b) open question化するもの（既存項目の入力確定）

1. **Go primitive surface**（既存open question、G2へ）  
   具体的な不足は `List`→`Go.Slice` / slice append、map entries、Unicode whitespace、byte index/CR stripping、`strconv` quote/parseUint系、`go/build/constraint` delegate。ただし`go_build_version`・`scanner_panic_size`は泛用surface候補から外し、前者はadapter delegate、後者はpanic policy論点へ分けるのがよい。
2. **Go互換宣言面**（既存open question、G3へ）  
   `.gom`から directに作れないのは (i) Go interface declaration、（interfaceではなく）(ii) unexported marker method、（iii）uppercase exported const/function、（iv）exact 1-field struct representation。`DeclStmt`/`ExprStmt`/`CommentGroup`は`gom_node` markerでstruct化しており、これはGo-facing exactnessを歪める実害あるworkaround。
3. **mutation/control/runtime論点**（既存open question、G4へ）  
   分けるべき個別論点は、paired cleanup保証、Go in-place API adapter、cyclic visitor type、ADT variant runtime metadata、panic送出/回復、mutable ErrorList/event stream、correlated optional stateの表現。単に「record fieldをmutableにする」では今回の主な摩擦は解けない。
4. **W0501 `Ref List` precision**（既存open question）  
   parserでcopied-slice warningを避けるためtuple返しへ寄せた事例は残っているが、goast auditから新たなcompiler根拠は増えなかった。wave74のfixture化/ precision decisionを継続する。

### (c) 明確な bug / TODOへ落とすもの

- **`gom info`が`(Ptr T)` payloadの括弧を落とす**: current branchの最小例で `type X = | A (Ptr Y)` が `| A Ptr Y` と出力され、出力した`.gomi`自体が `Ptr takes 1 type argument(s), got 0` になることを確認した。`TODO.md`へ `GOMI-PTR-PAYLOAD` として登録し、implementation-gapsにも登録した。
- それ以外に「再現できたcompiler bug」と断言できるものは今回の監査では出なかった。guide gapはwave74 lane Gで既に分類済み。

### (d) v0.1後 roadmap候補に留めるもの

- reflection/runtime metadata一般: arbitrary Go value printing、runtimeでのgeneric instantiation、ADT variant discovery/生成。今回はadapter tableで代替可能だが、table maintenance costは大きい。
- exact Go mutable API互換: `scanner.Scanner` / `scanner.ErrorList` / `token.FileSet` serialization / object resolution / `NewPackage`。Gom coreではなく adapter または別Go backend層の問題。
- nominal bitflag type: `type alias Mode = Int`では未定義bitや他の`Int`が通る。需要はあるがv0.1必須ではない。
- general panic/recover、linear/affine的なpaired-use検査、mutable builder/runtime event stream。個別必要性はG4で確定するが、いずれもv0.1の小修正ではない。
- error recovery exactnessの残件（array-length trailing comma、empty type-parameter listなど）。goast experiment自体の継続 scopeであり、compilerの機能gapではない。

## G2/G3/G4への入力

- **G2**: 上記shim inventoryを正入力にする。`slice_of_list`重複、map entry、Unicode/strconv/byte scanningに絞り、`go_build_version`と`scanner_panic_size`はoutlierとして扱う。
- **G3**: `gom_node` marker、shimのunexported marker method、uppercase constants/functions、1-field erase/struct化の実害を正入力にする。case-based visibility不採用decisionの全否定ではなく、Go-facing declaration surface限定で見る。
- **G4**: `Ref`で足りたscanner state、pure rebuildで足りたfiltering、explicit bailoutで代替できたpanic、paired cleanupが残るnest level、visitor cyclic type、ADT runtime metadataを分けて扱う。

## checks

- 調査主体。compiler/source変更は台帳登録のみ
- current branchで `gom info -o -` の最小例を実行し、`| A Ptr Y` の invalid outputを確認
- 同じ出力を `gom check` へ入力し、`Ptr takes 1 type argument(s), got 0` を確認
- repo共通: `gofmt -l .` / `go vet ./...` / `go test ./...` はPR作成前に実施しpass
