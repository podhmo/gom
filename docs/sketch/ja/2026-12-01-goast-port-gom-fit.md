# go/ast / scanner 移植から見えた Gom の充足・不足 (2026-12-01)

go/ast と go/scanner を Gom へ移植する試行の記録。規範ではない。個別の移植方針やその場の判断自体を残すことが目的ではなく、実際の移植を通じて見えた Gom 言語・compiler・stdlib・Go interop で「うまくできる場所」「できない場所」「機能不足」「bug」を洗い出すことが目的。

## 機能面の要約

充足していて移植に効いたもの:

- `import go` から Go named type、定数、exported method、exported field を直接使える。`go/token` の位置基盤を再利用した scanner 移植では特に効いた。
- closed ADT、exhaustive `match`、record、`Option`、`Ptr.make`、record functional update で syntax tree と pure rebuild を表現できた。
- scoped な `Ref` mutation は scanner state machine に十分で、generated Go では自己再帰 loop も `for` 相当へ lowering された。
- Go tuple return、Go slice から `List` への変換、`utf8.DecodeRuneInString`、reflection を boundary に閉じ込める extern shim は実用上動いた。

不足・摩擦として残ったもの:

- Go interface declaration、unexported marker method、uppercase top-level export、exact な 1-field struct representation を `.gom` から直接作れない。
- record field は immutable で、parser/scanner のような段階的構築や Go API の in-place mutation を直接写す方法がない。
- Go slice/map/string/unicode/strconv の primitive surface が不足し、小さな extern shim が繰り返し必要になった。
- cyclic function type、ADT variant metadata の runtime discovery、panic/recover 相当の制御がなく、visitor/bailout/reverse adapter で制約になった。
- `Char` と Go `rune` (`Int32`)、負数 literal、application/selector precedence、extern `Unit`、extern linkage 名、`.gomi` regeneration など、小さいが再現性のある compiler/toolchain の罠がある。

以下は個別の観測。

## うまくいったこと

- `import go "go/token"` で `token.Pos` / `token.Token` / `token.SEMICOLON` などの named type と定数をそのまま参照できた。
- Gom record を `Ptr.make` 経由で構築し、`@method` で `token.Pos` を返す Go メソッドを生やす基本形はコンパイルできた。
- `Go.Any` に対する `match x { v : Ptr Ident -> ... }` の type-test pattern は Go の type switch に近い見た目で書けた。
- 1 フィールド record でも Gom 内部では record literal / field access が使えた。

## 不足・詰まったこと

- Go interface を Gom 側で宣言する手段がない。`go/ast` の `Node` / `Expr` / `Stmt` / `Decl` / `Spec` を exact に再現できないため、第一段は interface 型フィールドを `Go.Any` に逃がす。
- `@method(Name)` は exported Go 名しか受け付けない。Go の interface 識別用の unexported marker method (`exprNode` など) を Gom から生やせない。
- 1 フィールド record は Go defined type に emit される。`CommentGroup` / `ExprStmt` / `DeclStmt` のような 1 フィールド struct を exact struct として再現できず、underlying が interface/pointer になるものには Go メソッドも生やせない。
- record は immutable で、`Ptr T` 経由の field write は named Go struct に限られる。AST node の段階的構築は parser 移植時に苦しくなりそう。
- `Go.conv` は `List (Ptr <Gom type>)` → `Go.Slice (Ptr <Gom type>)` を要素が Gom 宣言型という理由で拒否する。Go slice を忠実に使うには小さな generic shim が必要そう。
- uppercase の top-level `let` は constructor namespace 扱いで書けない。Go の `SEND` / `RECV` / `Bad` などの exported const を Gom 宣言として再現できない。
- `Scope` は Gom builtin の scoped cleanup handle と衝突し、record field に使えない。`go/ast.Scope` は `AstScope` に改名する必要がある。
- record field 名には `type` / `go` / `if` / `else` / `select` / `for` / `package` などの keyword をそのまま使えない。trailing `_` (`type_` など) にすると generated Go 名は元の exported 名に戻るので、この回避はうまく効く。

## 追記: scope/helper 移植中の観測

うまくいったこと:

- `strings.CutPrefix` / `strings.CutSuffix` の tuple 返りは `let (rest, ok) = ...` で自然に受けられた。
- 生成コメント判定は Go 側オラクルと同じ文字列（先頭スペースを残す block comment 行を含む）を返した。
- `map[string]T` 用の小さな extern shim（entries）を足すだけで、Go.Map イテレーション不足を局所的に埋められた。

不足・詰まり:

- トップレベル関数名は小写必須なので、Go 互換の `Walk` / `Inspect` / `NewScope` のような大文字関数を `.gom` から直接 emit できない。Go-facing API は shim wrapper が必要。
- `@method` は receiver を `fn (recv: Type) name ...` に置く必要がある。Go 風の通常関数シグネチャからの機械的変換では引っかかった。
- record literal は複数型が同じ field subset を持つと曖昧になり、`TypeName { ... }` の type-prefixed literal が必要。`File` や `ParenExpr` で頻繁に出る。
- `(Ptr.get x).field` を引数やネストした selector に使う場合、追加の括弧なしでは意図外に parse/infer されるケースが多い。
- `+` は文字列結合に使えない。`strings.Join` などへ逃がす必要がある。
- `Go.Slice.fold` は callback 内で型推論が不安定になりやすく、`List` へ変換して再帰したほうが書きやすい場面があった。
- さらに重要な点として、1-field record の underlying が `Go.Any` だと生成 Go 型が interface へ erase され、record field access も underlying 値そのものへ読み替えられる。`DeclStmt` / `ExprStmt` は struct node として残らないため、今回は `gom_node: Bool` marker field を足して struct 化を選んだ。Go 側 struct shape とはずれるが、node identity が失われるよりは移植しやすい。
- 反対に、unexported marker method は `.gom` から emit できないが、生成された型は同じ Go package の local type なので、handwritten shim に `func (*Ident) exprNode() {}` などを書けば exact な `Expr` / `Stmt` / `Decl` / `Spec` interface を復元できる。これは Go-facing API 適合ではかなり有効だった。
- `Walk` adapter で Go の `Visitor` object をそのまま返すと Gom 側の visitor function 型に合わず子孫へ降りない。返すたびに `func(any) any` closure へ包む必要があった。これはテストで検出した。
- in-place filtering は Gom record field が immutable なので直接写せない。今回は field setter だけを小さな extern shim にし、keep/drop 判定や型再帰などの意味論は `.gom` 側に残した。`filter_slice` は Go slice compaction の primitive として通用した。
- `fn (x: Go.Any) -> ...` と lambda parameter に型注釈を付けると、generic `filter_slice` 経由でも type-test match が通る。注釈なしだと `a` のまま残り E0306 になる。
- `CommentGroup` も 1-field record だと named slice に erase されて struct ではなくなる。`DeclStmt` と同じく `gom_node` marker を足した。primitive underlying (`Int`) の 1-field record は named integer としてかえって都合よく生成されるため、erase の是非は underlying type によって違う。
- `List.sort_by` が既にあり、merge 用 filename sort は extern なしで書けた。
- `MergePackageFiles` の package position は「doc を持つ file だけ」から最大値を取る Go 仕様で、直感とずれる。最初テスト期待値を 20 と書いて失敗し、Go oracle が 2 を返すことを確認して移植側は一致していた。deprecated API の挙動まで写す価値があった。

## 追記: full API surface から見えた機能境界

- `Print` / `Fprint` は arbitrary Go value の reflection が必要で、現在の Gom では実装面がない。`CommentMap` / `SortImports` / `NewPackage` も token.FileSet、in-place mutation、scanner.ErrorList、reflect など Go runtime 依存が強い。第一段ではこれらを Go source からの明示的な boundary adaptation として handwritten Go に置き、型・Walk・filter・directive・merge などの意味論中心は `.gom` に残した。
- interface field (`Expr`, `Stmt`, `Decl`, `Spec`) は Gom 側で named Go interface を宣言できず `any` になる。public interface と marker method は shim で復元できたが、struct field の静的型までは exact にできない。これは第一段の最大の型表現差分。
- `@method` は public method に加えて `ScopeInsert` のような uppercase top-level helper function も生成する。Go package surface が stdlib より汚れるので、compile-time implementation detail として整理したい。
- `gom info` が生成する `.gomi` で、ADT payload の `(Ptr T)`  parentheses が落ちて `Ptr T` になるケースを確認した。そのままでは interface file 自体が `Ptr takes 1 type argument(s), got 0` で compile できない。 hand-written で `(Ptr T)` に直す必要がある。
- 相互参照する category sum（`GExpr` / `GStmt` / `GDecl` / `GSpec`）と、それらを内包する `GNode` sum は compile できた。ADT payload として別の ADT を持つ表現は使える。
- Go `ast.Visitor` のような「visitor が visitor を返す」再帰的関数型は cyclic type alias として reject される。typed traversal では node 入力を `Option GNode` まで precise にできたが、visitor return だけは `Go.Any` に残す必要があった。
- public ADT を interface file に入れると、`gom info` がそれを使う内部 helper まで public API として再生成しやすい。 idiomatic core の公開面と実装詳細の公開面を分けるには `.gomi` visibility の手入れが必要。
- idiomatic core から `go/ast` への変換 adapter は、sum wrapper と `Option` を unwrap する reflection conversion で薄く作れた。reflection は core に入れず boundary adapter に置く構成が有効だった。
- traversal を direct-child tree（`children_list`）中心へ inversion すると、`preorder` は inspect/mutation を経由せず pure recursion で書けた。木構造を先に切り出すリファクタは Gom でも有効だった。

## 追記: direct-child tree の pure constructor 化

- `children_list` を node ごとの pure constructor に書き換える段階では、`Go.Slice.to_list` + `List.map` + `List.concat` で slice / `Option` / nullable pointer の direct child を順序付きで組み立てられた。`Ref.set` への copied-list 依存が消え、`gom test ast` の warnings は 0 になった。
- 反面、nullable child 1 件を入れるたびに singleton list と `List.concat` を並べる形になり、Go の `if x != nil { Walk(...) }` よりかなり冗長だった。`Option` や nullable pointer をそのまま list-of-children に畳む stdlib helper があると、木 constructor はもっと読みやすく書けそう。
- mutation-era の `walk_*` helper は `.gomi` 上まで public API として残っていた。implementation を消すと E0603 になるため hand-pruning が必要で、生成された公開面を後から絞るコストが高いことを再確認した。
- `.gomi` の公開面を絞ると generated Go の top-level helper も lowercase になった。extern implementation の linkage 名もその lowercase 側を見るため、`SetCompositeElts` のように public 前提で書いていた handwritten Go shim は `setCompositeElts` へ合わせる必要があった。visibility 整理は API だけでなく extern ABI の命名にも効く。
- positions の slice boundary helper は generic fn `slice_first_pos` / `slice_last_pos` に畳み込めた。annotated lambda を generic helper へ渡す形は型推論が通り、generated Go もかなり小さくなった。
- direct field access へ書き換えるとき、`first_comment_pos v.list` を `first_comment_pos (Ptr.get x).list` と書くと application precedence で `(first_comment_pos (Ptr.get x)).list` 側へ読まれる。`first_comment_pos ((Ptr.get x).list)` の二重括弧が必要で、既知の selector precedence trap が机械化した rewrite で再現した。
- `for child in children_list node` は `Go.Slice` へ戻さず `List Node` のまま書けた。tree API の内部では boundary conversion を減らせる。
- positions の empty-slice boundary は `slice_first_pos` / `slice_last_pos` 側へ寄せると、variant 側の length check を消せた。fallback position が empty 以外の意味を持つ場所（`return` 後ろ、block の lbrace、case colon など）だけ length check を残せばよく、全 variant に同じ形を並べる必要はなかった。

## 追記: parser-backed traversal oracle

- `go/ast` から Gom core への reverse conversion も、sum wrapper を作る reflection adapter として書けた。ただし Go reflection には型名から generated ADT wrapper を引く手段がないため、`*ast.BinaryExpr` → `Expr_ExprBinary` のような明示 table が必要だった。`Option Expr` / `Option Stmt` も generic instantiation を runtime reflection で合成できず、`Some` / `None` の constructor だけ typed helper として明示した。
- stdlib parser で parse した広めの fixture を reverse conversion し、`PreorderList` と `ast.Inspect` の sequence を `型@Pos` で比較すると一度に広い child-order coverage を取れた。type 名だけだと `BinaryExpr` の 2 つの `Ident` のような same-type sibling の入れ替えを検出できないが、position 付きなら検出できる。
- parser fixture は明示 semicolon から `EmptyStmt` を生成した。valid parse では `BadExpr` / `BadStmt` / `BadDecl` は出せないが、これらは direct child を持たないので child-order oracle 上の盲点ではない。
- `ast.Package` の `Files` walk は Go 側も map range なので 2 回の独立した traversal 間に deterministic な oracle ordering が存在しない。`NodePackage` の ordering を oracle test するには、Go 互換から外れて filename sort へ変えるか、1 file のみの退化 case に限る必要がある。
- oracle を手書き fixture から GOROOT の `go/ast` / `go/parser` / `go/scanner` / `go/token` の実ファイル corpus へ広げても、preorder sequence と adapter round-trip は壊れなかった。100KiB 以下の非 test file を使う動的 corpus にしたので、Go version 差で fixture 自体は固定しない一方、現行 Go では `go/parser/parser.go` を含む対象 package の全非 test file を取り込める。

## 追記: conversion adapter API から見えた機能境界

- `Print` / `Fprint` / `CommentMap` は core 側へ再実装せず、conversion adapter から stdlib `go/ast` へ委譲する形で十分だった。これらは入力木を mutation しないので、round-trip copy による identity 差が表に出ない。
- `SortImports` も conversion adapter へ置けたが、stdlib で sort した木を core へ round-trip して input `File` struct へ丸ごと copy し直すため、interior node identity は保存されない。Go exact API の inplace 性ではなく「syntax tree の値として import が整列される」ことを優先した adapter semantics になった。object resolution field は従来どおり boundary の外。
- `NewPackage` は deprecated な object resolution API で、今回意図的に syntax-tree adapter の外に置いた `Obj` / `Scope` / `Unresolved` を中心に据える。この layer では再構築せず、必要なら Go 側で stdlib `go/ast` か `go/types` を使う判断にした。
- exact interface adapter（`ast.Expr` などの unexported marker method を満たす drop-in 型群）も再構築しない。adapter の責務を type erasure による置き換えではなく syntax tree conversion に限定したほうが、idiomatic core の closed sum type と矛盾しない。



## 追記: 最終 oracle audit で効いた確認

- real Go corpus の round-trip では preorder 順だけでなく、全 node の `Pos` / `End` と、object resolution fields (`Obj` / `Scope` / `Unresolved`) を除く全 exported field の deep equality を見るようにした。preorder 順だけでは `End` boundary helper のずれや、同じ型・同じ位置を持つ field の値落ちを検出できない。
- `MergePackageFiles` は全 8 通りの mode bit 組み合わせについて Go oracle と deep equality が一致した。 deprecated で poorly specified な関数だが、写した副作用は input mutation ではなく index map の状態遷移だったため、pure な `MergeOptions` API でも再現できた。
- `NodePackage` traversal は Go 互換の map range order をやめ、filename sort へ寄せた。Go 側にも複数 file の stable order はないため、oracle として固定できる意味論ではなく、modernization 側の deterministic ordering として扱うのが自然だった。
- `Package` merge 用の `sorted_filenames` / `package_file` は merge 専用ではなく traversal でも使う generic helper だった。`helpers.gom` へ寄せると、walk → merge という逆向きの局所依存を避けられる。

## 追記: filtering の pure rebuild 化

- filtering は入力を mutate せず、`filter_decl` / `filter_file` 系が `(filtered, has_decls)` を返す API にした。`Ptr.make` + record functional update で structurally shared な新しい木を作れるため、in-place setter なしでも Go `filter.go` の意味論を写せた。
- `List.filter_map` / `List.filter` / 再帰的な cons rebuild で Go slice を pure に加工し、最後だけ `slice_of_list` へ戻す形は、mutation-era の `filter_slice` より見通しがよい。
- Go oracle 側は `FilterFile` / `FileExports` が mutate するため、oracle tree も一度 adapter round-trip へ通して object resolution field の差を normalize してから `reflect.DeepEqual` で比較した。この normalize により、positions・`Incomplete` flag・spec/field 残存まで厳密に比較できる。
- pure API の確認には「filter 後も入力 file を conversion した dump が変わらない」ことを別途見る必要があった。意味論一致だけでは、従来の in-place 実装が残っていても通ってしまう。

## 追記: 現存 shim inventory

ここでの shim は `ast/shim.go` に置いた extern implementation と exported Go constant を指す。`adapter/convert.go` / `adapter/reverse.go` も handwritten boundary code だが、core を Go 表現へ寄せないための意図的な adapter であり、この inventory では削除候補とは別に扱う。

現時点で必要側:

- `any_is_nil`: visitor return が cyclic type を書けず `Go.Any` に残っている間、nil 判定に必要。typed visitor が書けるようになれば消したい。
- `slice_of_list` / `slice_append`: `List` → `Go.Slice` と slice append が compiler/stdlib surface にない。`merge` と `preorder_stack` が使う。
- `map_string_entries`: `Go.Map` の entry iteration がないため必要。ただし Go map range なので順序は非 deterministic。
- `trim_left_space` / `trim_right_space` / `index_space` / `starts_unicode_space`: directive parsing に必要な Unicode whitespace 処理で、現在の `str` surface には対応がない。
- `quoted_prefix` / `unquote`: `strconv.QuotedPrefix` / `strconv.Unquote` の error 付き Go signature を directive parser 向けの `(String, Bool)` / `String` へ寄せる adapter。stdlib に quote surface ができるまでは必要。

余分・縮小候補:

- `slice_concat`: 現在 `.gom` 側の参照は 0。mutation-era traversal の残りだったため、この layer では削除した。
- `MergeMode` / `FilterFuncDuplicates` / `FilterUnassociatedComments` / `FilterImportDuplicates`: exact Go-facing constant は core へ戻さず、idiomatic core では `MergeOptions` record に置き換えた。内部では従来どおり bit mask へ落として `merge_package_files_impl` を駆動する。deprecated な exact API が必要なら adapter が `MergeOptions` へ変換する場所になる。
- `SEND` / `RECV` と `Bad` / `Pkg` / `Con` / `Typ` / `Var` / `Fun` / `Lbl`: `.gom` 内部では `obj_kind_*` constructor を使っており、exported constant 側は参照されていなかった。core package からは削除し、Go 互換 API を adapter layer に再構築するときだけ adapter 側へ置く方針にした。
- `filter_slice` と setter 群は、filtering を pure rebuild API へ書き換えたことで削除できた。`{ base with field = value }` の functional update と `Ptr.make` で node を再構築する形に変えたため、Go slice compaction や record field write を extern shim へ逃がす必要がなくなった。
- reflection conversion 側の explicit variant table（`reverse.go`）は余分というより generated ADT の runtime discovery がないことの埋め合わせ。compiler/runtime が ADT variant metadata を提供するなら、あの table は生成または elimination できる。

## 追記: parser/scanner 移植に必要な依存と機能境界 (2026-12-02)

- parser phase の初期 scope は `ParseFile` / `ParseExprFrom` 相当で、object resolution は常に skip する。Go の `resolver.go` は `SkipObjectResolution` 未設定時にしか呼ばれず、今回の AST surface が `Obj` / `Scope` / `Unresolved` を外しているので依存 inventory から外せた。`ParseDir` も deprecated 側なので初期 scope に入れない。
- `token.Token` / precedence / keyword lookup は scanner/parser の前提だが、これらは既に `import go "go/token"` で正確に使える。最初に enum を Gom へ写すより、scanner/parser 本体の意味論移植に進むほうが差分を小さくできる。`token.Pos` も AST core が既に Go interop 型を使っているため、この layer では port しない。
- probe では `token.NewFileSet()` → `AddFile` → `file.AddLine` → `file.Pos` → `file.Position` と、返ってきた `token.Position` の exported field `Line` まで Gom から直接読めた。したがって `token.File` line table は Gom port せず、`Name` / `Size` / `Pos` / `Offset` / `Position` / `AddLine` / `AddLineColumnInfo` だけを使う narrow boundary にできる。`FileSet` 自体は public entrypoint adapter に残す。
- `token.File` を残す判断の理由は、line table・`//line` / `//go:line` 調整・FileSet base allocation・concurrency/serialization が position の正確性に直結し、しかも mutation-heavy だから。scanner が必要とするのは上記 7 method 程度で、inverse direction に広い surface を持ち込まなくてよい。
- `unicode.IsLetter` には Gom の `Char` をそのまま渡せず、`Go.conv 'a' : Int32` が必要だった。guide 上は rune が `Char` に対応するように読めるが、Go export 側の raw signature は `Int32` として見える。scanner port では Unicode 判定用の小さな変換 helper が必要。
- scanner 本体の依存は `bytes` / `fmt` / `path/filepath` / `strconv` / `unicode` / `unicode/utf8` に見えるが、意味論上の中心は UTF-8 decode、Unicode identifier 判定、literal scanning、CR stripping、line directive 解釈、semicolon insertion、error 蓄積。`fmt` は error message 構成と panic だけ、`bytes` は CR stripping と line directive 補助、`path/filepath` は relative line directive の base directory だけなので、依存 import 数ほど移植面は広くない。
- parser 本体の `go/build/constraint` 依存は `//go:build` comment から `File.GoVersion` を取るだけで、grammar には使われていない。初期 oracle では defer できる。
- Go parser は error 数制限で `panic(bailout{})` を使う。Gom には panic/recover 制御がないので、error recovery 段階では bailout を panic として写さず、parser state の explicit termination として扱う必要がある。trace/debug output は意味論ではないので省略候補。

## 追記: scanner core 移植で見えたこと (2026-12-02)

うまくいったこと:

- scanner 本体は `ScannerState` record を `Ref` に入れる形で Go の mutable scanner にかなり機械的に写せた。`Ref` の mutation は scanner lifetime に閉じているので、この種の state machine 移植では明示的な pure state threading より読みやすい。
- `utf8.DecodeRuneInString` はそのまま呼べ、返り値の rune は `Int32` として扱えた。scanner 内部で `Char` ではなく `Int32` を通すと、`unicode.IsLetter` / `unicode.IsDigit` も変換なしで呼べる。`Char` を直接渡すと型エラーになる罠は、この表現なら避けられた。
- 自己再帰の scanning loop は generated Go では `for` loop へ lowering された。`scanIdentifier` や whitespace skipping を loop 相当で書いても、実ファイル corpus で stack を気にせず動いた。
- `token.File` method (`AddLine` / `Pos` / `Position` / `AddLineColumnInfo`) と `token.Position` の exported field は Gom から直接使えた。line table を Go interop boundary に残す設計で、scanner の意味論移植に集中できた。
- Go scanner oracle との比較は `(pos, tok, lit)` に加えて error position/message と adjusted position を見る形にすると、line directive の index ずれを検出できた。GOROOT の `go/ast` / `go/parser` / `go/scanner` / `go/token` から 25 個の非 test file (100KiB 以下) を scan して一致した。

不足・詰まり:

- `Ref.new (-1)` は負数 literal の parse/inference に引っかかり、`let invalid_ref : Ref Int = Ref.new (-1)` のように型注釈と括弧が必要だった。
- `@extern fn ... -> Unit` に対応する handwritten Go 関数は `struct{}` を返す形が必要。Go の void function では generated extern witness と型が合わない。
- extern snake_case 名は generated linkage では lower camel になる。`strip_cr` は handwritten Go 側を `stripCr` にする必要があり、Go 標準の `stripCR` 風命名とはずれる。
- Go scanner は line directive を CR stripping 前の comment text から読む。最初 stripped text を使ってしまっていたが、CR 混じり directive の意味差になり得るため raw text側へ修正した。
- `//line file:line:col` の error position/message は「最終 colon 区切りの index」を 2 段階で使い回す Go 固有の実装で、素直な structured parser にするとずれる。`invalid column number` の oracle で検出して Go と同じ index 規則へ合わせた。
- scanner port は value-oriented API (`ScanToken` / `ScanError` / `ScanOptions`) を返す core で、exact な mutable `scanner.Scanner` / `scanner.ErrorList` drop-in API ではない。parser が必要とする scan/end/error 蓄積はあるが、Go-facing compatibility は adapter layer に残す必要がある。
- `dontInsertSemis` は Go scanner では unexported flag なので、外部 oracle から直接比較できない。`ScanOptions` には写したが、検証は主に parser 経由か internal test に寄せる必要がある。

## 追記: parser 初回 increment で見えたこと (2026-12-02)

- module 内の別 Gom package は full import path (`github.com/podhmo/gom/experiments/goast/ast` など) で参照でき、public ADT constructor (`ast.ExprBinary` など) と type-prefixed record literal (`ast.Ident { ... }`) を cross-package に使えた。scanner/ast を別 package に分けたまま parser を書ける。
- scanner core が value-oriented API でも、parser の one-token lookahead は `Ref ParserState` に scanner state・現在 token・literal・error 蓄積を入れて自然に書けた。`token.Token.Precedence` のような Go method もそのまま呼べた。
- `Ref` に `List` を入れて条件分岐の中で `Ref.set` すると、generated Go では list が copied slice として渡されるため W0501 が出た。今回は mutation を避け、分岐ごとに `(Option Expr, List Expr)` tuple を返す形へ書き換えたほうが警告も意味論も明確だった。Gom の `List` は immutable な persistent list ではなく Go slice 表現なので、「参照先を差し替えるだけ」のつもりでも copy 警告が出る点は注意が必要。
- 初回 increment では package clause、import/const/var declaration、簡単な type/expression を書き、`ToGoNode` 経由で stdlib `go/parser` の `ast.File` と deep equality が取れた。adapter があれば parser oracle を二重に実装しなくてよい。
- ただし Go parser の `tryIdentOrType` は「type らしいものを読んでみて、違えば引く」backtracking を含む。Gom 側で通常の direct parser として写すと、untyped const (`const x = 1`) の `=` を operand として読みに行く差分になった。exact 移植には lookahead/backtracking を状態として表す必要がある。

## 追記: primary expression suffix 移植で見えたこと (2026-12-02)

- selector/type assertion/index/slice/call の suffix loop は、Go 側の `for` + mutable `x` を tail-recursive helper へ置き換えて写せた。self-tail recursion が Go loop へ lowering されるため、generated Go でも深い suffix chain を素朴に処理できる。
- `Option Expr` は slice index/type assertion の nullable child を adapter 経由で Go の nil field へ自然に写せた。oracle は complete `go/ast.File` deep equality のままで、call ellipsis・3-index slice・type instance (`IndexListExpr`) まで位置込みで一致した。
- 一方で Go parser は「operand を読んだ後に suffix を破壊的に伸ばす」形なので、Gom では suffix ごとの helper と再帰呼び出しへ分解が必要になる。機能不足ではないが、忠実さよりも control flow の書き換えが先行し、後続の composite literal/function literal 分岐では Go との差分が大きくなりやすい。

## 追記: structural type grammar 移植で見えたこと (2026-12-02)

- type grammar を expression grammar から分けると、`const x = 1` で問題になった backtracking 差分の一部は自然に解消した。`parse_type` が `=` を読みに行かず、array/pointer/map/channel/parenthesized type を閉じた再帰で扱える。
- `IndexExpr` / `IndexListExpr` の pack 規則は list pattern (`[arg]`) で写せ、type instantiation を type grammar と expression suffix の両方から再利用できた。
- 1-field record `ChanDir` は generated Go では named integer へ erase されるため、cross-package から record literal で構築せず `Go.conv value : ast.ChanDir` を使う必要があった。adapter 側では underlying integer conversion が効くが、Gom 側の構築記法としては record 宣言の見た目とずれる。
- channel direction の `SEND | RECV` のような exported bit constant は `.gom` では作れない既知の制約がある。parser 内部では数値 literal を `ChanDir` へ変換して済むが、Go 互換 API 側へ露出するときは adapter constant が必要なまま。

## 追記: FieldList 系 type grammar 移植で見えたこと (2026-12-02)

- `struct` / `func` / `interface` のうち valid input の基本形は、`ParamPart` のような中間 record へ一旦落としてから `Field` を組み立てる形で書けた。Go parser が mutable struct slice と count/後処理でやっている parameter type distribution も、`distribute_param_types_loop` の reverse scan + rebuild で再現できた。
- `a, b int` の grouped field と `a int, b int` の separate field を区別する必要がある。`same_type` は `x == y` で書けるが、これは `Ptr` equality が同一性比較という仕様に依存している。AST node が同じ構造でも別 pointer なら separate field になり、型配布で共有された node だけが grouped field になる。今回はこの性質が移植に都合よく効いたが、構造等価と同一性の境界はかなり微妙な仕様依存。
- token 分岐は深く入れ子にした `if` より guard 付き `match` (`t if t == token.STRUCT -> ...`) のほうが読みやすく、brace 数の事故も減った。Go の switch 相当の dispatch はこの形へ寄せたい。
- struct field の `x [3]int` と embedded type instance `pair[int, string]` は bracket の中身を読むまで分岐できない。Go parser は途中状態を mutable に解釈し直すが、Gom では `(Option name, type)` を返す helper にして後から named/embedded を決める形にした。backtracking を明示 state にしない範囲ではこの分解で十分だった。

## 追記: composite literal 移植で見えたこと (2026-12-02)

- type grammar を先に分けていたため、operand 側へ「type から始まる token なら `parse_type`」を足すだけで array/struct/map/named/qualified/instantiated type の composite literal を繋げられた。`Option Expr` の `type_` は bare nested literal (`{1, 2}`) の nil Type とも自然に対応した。
- element list と call argument list はどちらも trailing comma を許す scan loop で、 immutable list accumulator + reverse の形で写せた。`KeyValueExpr` も `parse_value` を両側に使うだけで deep equality が取れた。
- ただし Go parser は `exprLev` を使って `{` が composite literal と block statement のどちらかを判定している。statement/block 未実装の間は常に composite literal 側へ寄せられるが、function body を入れる時点で expression nesting level を `ParserState` または explicit parameter として設計する必要がある。これは言語機能不足ではなく parser state 設計の先送り。

## 追記: function declaration / simple statement 移植で見えたこと (2026-12-02)

- `FieldList` parsing を先に分けていたため、function declaration は receiver、parameter/result、body を組み合わせるだけで写せた。method receiver も `parse_parameters` をそのまま再利用でき、少なくとも valid input では追加の backtracking は不要だった。
- simple statement は expression grammar をそのまま使い、後続 token (`:=` / `=` / compound assign / `<-` / `++` / `--`) で `AssignStmt` / `SendStmt` / `IncDecStmt` / `ExprStmt` へ分ける形に写せた。Go の mutable `x[0]` と mode 引数より、immutable list + guard 分岐のほうが意図が見えやすい。
- block が書けた時点で function literal は小さな追加で済んだ。`func` を type と literal の共用入口にし、body が続くかだけで `FuncType` / `FuncLit` を分けられる。一方、`if x {` のような control-flow header と composite literal の ambiguity は、if/for を入れる時点で expression nesting level を parser state に入れる必要がある。現状は control flow 未実装なので保留。
- Gom では forward reference が自然に使えたため、statement/body/function literal/declaration が相互再帰でも宣言順を意識せず書けた。言語機能としては十分。ただし再帰が増えると変更箇所の依存関係が追いにくいので、parser ファイルは expression/type/statement/declaration の区画を維持したほうがよい。

## 追記: control-flow statement 移植で見えたこと (2026-12-02)

- `exprLev` は `ParserState` の `Int` フィールドとして写せた。`if` / `for` / `switch` header では `-1`、parentheses/call arguments/composite literal elements/function literal body では increment する形で、`if x {}` を `x` + block、`if g(T{}) {}` を call argument 内 composite literal として oracle 一致できた。imported ADT constructor を pattern (`ast.ExprIdent` など) に使えるので、composite literal suffix を許す node kind 判定も closed sum の exhaustive `match` で書けた。
- 一方で Gom には `defer` や bracket 相当の構文がないため、`expr_level_inc` / `expr_level_dec` / header 前後の `expr_level_set` 復帰を手動で対にする必要がある。valid input では問題ないが、error recovery や bailout を入れると「途中経路でも必ず戻す」性質を言語レベルで保証しにくい。parser state 設計で済む範囲とはいえ、scoped cleanup があると写しやすい領域。
- `for` header の init/cond/post は Go では mutable local を書き換える形だが、Gom では `Ref (Option ast.Stmt)` を複数用意して状態遷移させた。`Ref` はこういう correlated nullable state に使えるものの、Go 原文よりかなり冗長になる。小さな header record を返す helper へ寄せたほうが idiomatic かもしれないが、忠実移植の段階では差分追跡が難しくなる。
- labeled statement は `parse_simple_stmt_mode` が colon を見たとき identifier expression かを `match` して `LabeledStmt` を組み立てる形で写せた。Go の mode 定数 (`basic` / `labelOk` / `rangeOk`) は private int 相当で足りたが、意味のある有限集合なので Gom では private ADT のほうが読みやすい可能性がある。
- `switch` / `select` も valid input では case/default clause の body を `parse_stmt_list_loop` に任せる形で写せ、expression switch、type switch guard、init statement、send/receive comm clause、assignment receive の deep equality が取れた。`case` / `default` を statement list の terminator に足すだけで、通常 block と clause body の両方を再利用できた。
- receive expression `<-ch` は unary operator として追加できた。ただし Go parser は `<-chan T` / `<-chan<-T` のような入力について、unary arrow を nested `ChanType` へ再帰的に再関連付けするため immutable record では写しにくい。現時点は receive expression を優先し、exact な receive/channel-type reassociation は未実装として STATUS に残した。これは Go の in-place node rewrite に依存する代表例。
- `go` / `defer` は valid input では expression を読んで `ExprCall` かを `match` するだけで足りた。`GoStmt` / `DeferStmt` は call pointer を直接持つため、adapter 側も追加作業なしで oracle 一致した。

## 追記: type parameter declaration 移植で見えたこと (2026-12-02)

- 既存の parameter-list 配布 (`ParamPart` → reverse scan → same-type grouping) を再利用すると、`[T, U any]` のような type parameter group を Go AST の 1 つの `Field` に自然に写せた。`Ptr` equality が identity comparison であるため、配布時に共有された constraint node だけが grouped field になるという前段の仕様依存がそのまま効いた。
- constraint の union (`T int | string`) と approximation (`T ~int`) は、interface embedded element 用に先に作っていた `parse_embedded_elem` / `parse_embedded_elem_tail` を再利用できた。closed ADT として既に `BinaryExpr` / `UnaryExpr` で表現されるので、adapter 側の追加作業なしで deep equality が取れた。
- `type List[T any] []T` と `type B [N]int` の曖昧性は、one-token lookahead だけでは完全には解けない。valid input subset では「最初の ident の次が constraint/type-set/comma なら type parameter、そうでなければ array length expression」という簡易規則で足りたが、Go 本体は ident/type/expression を解析しながら後から意味を確定する。exact 移植には token rewind または未確定 node を保持する中間表現が必要で、現在の immutable direct parser とは相性が悪い。
- generic function declaration では、通常の function type を読んだ後で `type_params` だけ immutable record update する形にした。`{ base with field = value }` はここでも使えるが、`Ptr.make { ... }` のように write 側は括弧まわりの precedence が読みにくく、小さな mutation 1 箇所のために式が重くなる。
- Go parser の `parseGenericType` は array type と type parameter listを同じ入口で扱い、`parseArrayType` 側へ len expression を引き渡す。Gom でも一度読んだ ident から `parse_primary_tail` / `parse_binary_tail` へ続ければ array length を保てた。forward reference と既存 expression suffix helper の組み合わせで backtracking なしの近似は書けたが、分岐の条件だけは Go より非自明になる。

## 追記: comment association 移植で見えたこと (2026-12-02)

- `next0` を raw token scan、`next` を comment-aware advance に分けると、Go parser の lead/line comment 判定をかなり忠実に写せた。`Ref ParserState` に `lead_comment` / `line_comment` / `comments_rev` を持たせるだけで、既存の one-token lookahead 設計を壊さずに済んだ。
- comment group の「同一行」「n 行以内」「次 token が直後の行」判定は line directive 調整前の line が必要で、`token.File.PositionFor(pos, false)` を直接呼べることが重要だった。line table を Go interop boundary に残す判断がここでも有効だった。
- multiline block comment の終了行は text 中の `\n` 数で調整する。Gom の `str.get` は byte 相当に使えたが、返り値変換 (`Go.conv b : Int`) が必要で、文字列を byte sequence として扱う primitive はもう少し direct だと写しやすい。
- `expect_semi` が `Unit` ではなく line comment を返す Go 設計は Gom でも自然に写せたが、mid-block expression は `Unit` 必須なので、comment を使わない 20 箇所に `ignore` が必要になった。Go の返り値黙殺より明示的でよい一方、機械移植では diff が増える。
- immutable AST では、interface method の doc/comment のように parsing 後半で確定する field を作るとき `Ptr.make { base with ... }` で再構成する必要がある。今回は 1 箇所なので写せたが、Go の「先に object を作って後ろの field を埋める」スタイルが増えるほど冗長になる。

## 追記: error recovery 移植で見えたこと (2026-12-02)

- Go parser の `advance` は token set ごとの同期点探索 + `syncPos`/`syncCnt` による no-progress 解除という小さな state machine で、`ParserState` に 2 フィールド足すだけで写せた。Gom では token set を map ではなく predicate 関数 (`token.Token -> Bool`) として渡した。first-class function をそのまま再帰 helper に渡せるので、この種の写し替えは自然。
- panic/recover の bailout を使わなくても、少なくとも operand/statement/declaration の recovery は explicit state で再現でき、4 件の invalid input で recovered partial AST が stdlib と deep equality した。「Go の error recovery は panic 前提」という予想より、同期ロジック本体は値と状態だけで写せる。
- `expect` と `expect2` の違い (mismatch 時に `NoPos` を返すか) は recovered AST の `Rbrace` position に出る。valid input では観測できない差分なので、invalid oracle を足して初めて検出できた。error recovery の検証は「error が出ること」ではなく partial AST の deep equality に寄せる価値がある。
- `advance` 内で `token.Pos` の大小比較をするには `Go.conv s.pos : Int` が必要だった。`Pos` は Go named int だが、Gom 側では opaque な interop 型として扱われるため演算が直接効かない。position 算術が増えるなら Pos helper の薄い wrapper があるとよい。

## 追記: real Go corpus oracle で見えたこと (2026-12-02)

- GOROOT の `go/ast` / `go/parser` / `go/scanner` / `go/token` から 100KiB 以下の非 test file を対象にした corpus oracle では、24 件の valid file が初回実行でほぼそのまま deep equality した。失敗したのは `go/parser/testdata` 内の意図的に invalid な fixture だけで、parser 本体の未知の不具合は出なかった。small oracle を積み上げたあとの corpus は「新規バグの発見」より「coverage の保証」として機能した。
- `go/parser/testdata` には valid な fixture も混ざっている。単純に testdata を exclude すると coverage が 24→18 に落ちたため、stdlib parser が受け付けた file だけを oracle 対象にし、invalid fixture は skip 判定にする形が妥当だった。
- `File.GoVersion` は `//go:build` constraint の評価が必要で、parser の grammar とは独立の依存 (`go/build/constraint`) になる。corpus 比較では両側の GoVersion を normalize して比較した。adapter の narrow boundary 方針と同じく、「grammar に必要ない依存は後回し」が綺麗に効いた例。
- corpus test の harness は Go 側 (walk + 大小 2 parser + reflect.DeepEqual) に書け、Gom 側の追加実装なしで済んだ。oracle 層を Go test に寄せる分割は引き続き効率がよい。

## 追記: GoVersion 移植で見えたこと (2026-12-02)

- `//go:build` constraint の評価は grammar ではなく依存 library (`go/build/constraint`) の仕事なので、Gom へ写さず extern helper 1 本 (`go_build_version: String -> String`) に閉じ込めた。Go error を Gom 側で nil check する必要がなく、interop boundary としてはこの形が一番薄い。
- `top` (package clause 前か) と `goVersion` は `next0` の raw scan 層に足すだけで済んだ。comment-aware な `next` に入れなくてよいのは、Go 本体も scan loop 内で処理しているためで、層の対応がそのまま保てた。

## 追記: extractName 移植で見えたこと (2026-12-02)

- Go parser の generic/array 曖昧性解消は「式として parse した後、AST をパターンマッチして name と constraint に split する」in-place 書き換え (`extractName`)。immutable な Gom AST でも、分裂は新規 node 構築 (`StarExpr` / `ParenExpr` / 再構築 binary) だけなので忠実に写せた。`{ bx with x = l }` の record update で binary を部分書き換えできるのが効いた。
- `(Option name, Option type)` の 2 値で Go の `(name, typ)` nil 组合をそのまま表現でき、3 状態 (split+type / split+typeless / no split) の区別も問題なかった。
- 判定ロジックを別増分に分けていたおかげで、簡易版 (`type_param_suffix_start`) から exact 版への差し替えは `parse_type_spec_body` の分岐だけで済んだ。段階的 exactness の進め方はこの構造と相性がよい。

## 追記: `<-chan` reassociation で見えたこと (2026-12-02)

- Go parser は `<-` unary の直後が channel type だったとき、in-place な代入列 (`arrow, typ.Begin, typ.Arrow = typ.Arrow, arrow, arrow`) で木を書き換える。immutable な Gom では「上から降りながら再構築し、下から上へ再構築済み child を返す」再帰で同じ意味論を書けた。多重代入は `(rebuilt, final_dir, final_arrow)` の tuple 返しに落とせるが、loop の継続条件 (親の元 dir) と子への遷移の依存関係を読み解く必要があり、この種の in-place 書き換えは写す側の頭の中でデータフローを一度明示化しないといけない。
- 再帰に書き直した結果、Go の loop より「dir==SEND かつ value が chan type のときだけ再帰する」という構造が明白になった。写し直しが必ずしも悪い方向ではなく、semantics の露出という点では idiomatic 側に寄っている。

## 追記: nesting limit 移植で見えたこと (2026-12-02)

- Go parser の `incNestLev` / `decNestLev` は 7 箇所だけで、再帰 depth だけでなく primary suffix chain や binary operator chain のような「 iterative だが出力木が深くなる箇所」も count している。Gom では `ParserState` に `nest_lev` / `nest_bailed` を持たせ、loop helper へ count `n` を渡して終端で `nest_lev - n` に戻す形で同じ計量を写せた。`Ref` 更新だけで実装でき、言語機能としての不足ではない。
- 一方で Go は上限超過を `panic(bailout{})` で API 境界まで一気に unwind する。Gom に panic/recover がないため、「bail 後は error を追加しない」「`next` を EOF へ寄せて parse loop を終わらせる」「entry function は dummy node を返す」という explicit state が必要になった。結果として valid input では差が出ないが、panic による non-local exit を写す箇所では制御フローをデータとして設計し直す必要がある。
- Go の `defer decNestLev(incNestLev(p))` に相当する対応は、body function を分けて wrapper が `nest_enter` / `nest_dec` を挟む形にすると書きやすかった。ただしこれは規約であり、compiler が対の漏れを検査してくれるわけではない。scoped cleanup や linear/affine な使用回数チェックがあると安心できる領域。
- `ParseExpr` は bailout 時に nil expression を返す。closed ADT には nil が入らないため、Gom の public result は `Option Expr` にする必要があった。Go interface type の nilability は ADT 化したときに自然には消えず、boundary の型を `Option` に変える判断が必要になる代表例。
- `ParseFile` 側は Go API が bailout recovery で empty File を保証するため、Gom 側も explicit に empty File を構築すれば nil を公開せずに済んだ。ただし recovery File には object-resolution 系の `Scope` が stdlib では作られるため、この experiment が除外している object-resolution surface だけは oracle 側で normalize が必要だった。
- nesting oracle は 100k 規模の入力になるが、Go interop の `token.File` と immutable AST のままでも 1 件あたり 0.1–0.6 秒程度で完了した。少なくともこの workload では generated Go の再帰と refcount 相当の値構築が実用上問題なかった。

## 追記: parameter/spec error recovery 移植で見えたこと (2026-12-02)

- Go parser の parameter list 後処理は、右から左へ直近の type を配布しつつ、欠けた name/type に `_` や `BadExpr` を挿入する。immutable な Gom でも reverse scan + rebuild tuple で AST 形は再現できた。ただし「配布用の current type」と「最初に見つけた error position」という 2 つの state を同時に運ぶ必要があり、Go の mutable local よりデータフローは明示的になる代わりに関数シグネチャが重い。
- 空の recovery field (`=` だけの parameter など) を type distribution へ混入させないかは AST shape に効く。`ParamPart` の空判定を先に filter するだけで直ったが、Go では `if par.name != nil || par.typ != nil` の 1 行なのに対し、closed record + `Option` ではネストした `match` が必要で些細な条件が冗長になる。
- invalid ellipsis は AST 修復 (`BadExpr` への置換) と error 報告が同じ走査に混ざる。Gom でも helper 1 本で書けたが、「最初の 1 件だけ報告する」ために reported flag を再帰 state として運ぶ必要があり、Go の早期 continue より状態数が増える。loop の continue/break 相当は再帰では状態として見える。
- `type T[P ...int]` のような入力では、generic/array 曖昧性の first parameter を読み直す helper が `...` constraint を通常 parameter と同じ扱いにする必要があった。Go の switch 分岐を helper ごとに写した結果、分岐の重複と漏れが出やすい。closed ADT 側では grammar の特殊分岐を共有の predicate/helper へ集約しないと exactness の maintenance cost が高い。
- 今回の error message は parameter/spec 周辺だけ exact に近い文字列を入れた。error を出すこと自体は `ParserState` helper で足りる一方、AST 修復と同じタイミングで position を決める必要があるため、「AST 構築」と「診断収集」を完全に分離する設計は Go parser との exactness ではかえって難しい。

## 追記: exact diagnostics / error capping 移植で見えたこと (2026-12-02)

- `errorExpected` の `"expected X, found ..."` 組み立ては string interpolation で書けた。`String + String` は numeric 専用の `+` では型が付かないが、interpolation は lowering が concat hook を持つため parser の診断には十分だった。user-facing な文字列連結演算子がないこと自体は interpolation で大部分を埋められる。
- Go の `parseIdent` は invalid token でも `expect(IDENT)` 経由で 1 token 消費し、name は `_` になる。最初 error message だけを合わせたときはこの進行差が残ったが、invalid input では「1 token 消費するか」が後続 AST に効く。exactness では error handling が制御フローの一部で、付け足しではない。
- `expectSemi` も同様で、default error 後に `advance(stmtStart)` するかで `const x = 1 2` の recovered File が変わる。error list と partial AST を両方 oracle にすると、message 修正だけでは足りない同期処理の欠けが検出できた。
- missing comma (`atComma`) は error を出した後も「comma があったもの」として offending token を 1 つ消費する。Gom 側も再帰 loop の継続条件として同じ形に写せたが、Go の boolean return が実質 consume 操作と結合しているため、読み写しでは副作用を展開して追う必要がある。
- 同一行の重複 error 抑制は errors を reverse order で蓄えているとちょうど先頭が最新 error なので、head pattern だけで書けた。10 件上限は Go の条件が `len(errors) > 10` なので実際には 11 件記録される。off-by-one に見えるが oracle でも 11 件一致を確認した。
- error capping の bailout も panic/recover ではなく `nest_bailed` flag で止められた。nesting limit と error cap で原因は違うのに同じ boolean を使っているため、今後 mode や復帰条件を増やすなら `bailout` を enum/record として分けたほうが意図を保ちやすい。

## 追記: parser.Mode exactness で見えたこと (2026-12-02)

- Go の bit-flag mode は `type alias Mode = Int` と `&&&` / `|||` でそのまま表現でき、独立 flag の組み合わせを closed ADT や options record で爆発させずに済んだ。ただし alias なので `Mode` 以外の `Int` や未定義 bit も型上は通る。primitive 演算をそのまま持つ nominal な flag type を作る手段がなく、型安全性と表記の簡単さは現状トレードオフ。
- `.gom` 側では lowercase の top-level `let` を `.gomi` へ載せるだけで generated Go では `ParseComments` のような exported 名にできた。一方で top-level `let` は Go では `var` なので、Go の mode constant のような immutable `const` にはならない。interop surface を exact に見せる用途では、exported scalar constant を生成する手段がまだ不足している。
- `ParseComments` unset 時も scanner 自体は comment token を返し、parser の lookahead 層で読み捨てる Go 構造を再帰で写せた。`//go:build` だけは読み捨て前に処理する必要があり、comment suppression と build metadata は同じ token 種別でも別責務だった。
- Go parser の error list は scanner error と parser error が時系列で混ざる。Gom 側でも scan 後に新規 scanner error を parser state へ drain する形で suppression/capping の「直前 error」を再現できた。`scanner.error_count` と `scanner.errors` があれば incremental drain は書けるが、errors を毎回 reverse してから drop するので、大量 error 時には O(n²) 寄り。event stream を pull する API か mutable ErrorList 相当があると自然。
- 最終的な error ordering は Go `scanner.ErrorList.Sort` と同じ filename/line/column/message 順へ `List.sort_by` で並べられた。String/int field の比較と `List.sort_by` で十分で、extern sort shim は不要だった。
- `PackageClauseOnly` / `ImportsOnly` は grammar ではなく top-level declaration loop の構成差なので、宣言列を「連続 import 部」と「本体部」に分けるだけで写せた。Go では同じ loop 内の mode guard だが、Gom 側で helper を分けたほうが accumulator の reversed/ordered 境界が見え、かえって局所バグを避けやすい。
- parser mode oracle では AST だけでなく、`ParseExpr` で scanner error (`?`) と parser error (`expected 'EOF'`) が同位置に混ざる入力を使った。sort 規則の message tie-break まで確かめられるため、error exactness の fixture として有用だった。

## 追記: less-common error recovery audit で見えたこと (2026-12-02)

- `1 expression` / `1 or 2 expressions` / `at most 2 expressions` は、Go では first/truncate しながら error だけ出す小さな分岐だが、Gom では `first_expr_report` / `first_two_exprs_report` のような「診断つき access helper」へ閉じ込めると重複を避けられた。partial AST を保つ error recovery では、list の先頭取得そのものより「報告しながら先頭を選ぶ」操作が primitive になる。
- select の receive assignment は 3 個以上の lhs を 2 個へ切り詰める。immutable list でも pattern (`[x0, x1, _x2, .._]`) で truncate でき、closed な list pattern はこの種の修復に向いている。
- if header の exactness には explicit/inserted semicolon の `pos` と `lit` を後段まで運ぶ必要があった。Go の mutable local struct ではなく tuple 返しにしたほうが依存関係は見えたが、分岐ごとに 4 要素をそろえる必要があり、correlated optional state はやはり冗長。小さな record 型を置くか、parser 本体を木構造の状態遷移へ refactor する余地がある。
- type argument list の exactness は `atComma` だけでなく `expectClosing` と `exprLev` の increment/decrement も一体だった。error message を個別に足すのではなく、Go parser 側の「list context」を単位として写さないと partial AST がずれる。
- missing condition や assignment guard の診断は、grammar 本体より後の `makeExpr` で出る。つまり構文木としては一度 assignment statement を受理し、guard 用の意味変換で `BadExpr` へ落とす。Gom の closed ADT でもこの 2 段構えは自然に写せ、validation をparse 時点へ前倒しするとかえって Go とずれることが分かった。
- 今回の audit はまず stdlib message 文字列を機械的に抜き出し、`.gom` 側にないものを inventory 化した。error path は広いので、この種の negative-space audit は手動の case 想起より残りを把握しやすい。

## 追記: parser idiomatic refactor の初回 increment (2026-12-02)

- simple statement の mode (`basic` / `label_ok` / `range_ok`) と result の range marker は、Go では int constant と bool 返しだが、Gom では 2 つの closed sum に分けるほうが自然だった。呼び出し側では boolean を後から参照する代わりに、variant から statement を取り出す helper が必要になる。これは冗長に見えるが、「range かどうか」と「本体 statement」が独立な値ではないことを型へ移せた。
- inline `match` を `&&` の左辺や if 条件へ直接置くと改行の解釈に引っかかる。small scalar dispatch は helper function に出すか、`(match ...)` と明示的に括る必要がある。見た目の refactor ではここが noise になるので、boolean 化 helper を用意したほうが読みやすい可能性がある。
- comment の lead/line は parser 内部では absence/presence なので `Option` が合う。一方 AST node の field は Go interop 形状で nullable pointer を要求するため、境界に `comment_group_ptr` のような小さな downgrade helper が必要だった。nil を domain state へ使わない方向は idiomatic skill と一致するが、Go-shaped AST をそのまま使う限り変換点は残る。
- for header は `init/cond/post` の 3 slot と `is_range` bool が独立に見えて、実際には classic/range の排他だった。sum type へ移すと local `Ref` を消せ、statement を parse する順序も残せた。ただし Go parser が一旦 range を unary expr 入り assignment として作り後で分解する歴史的表現は残っている。ここを直接 `RangeClause` の部品として parse するには broad rewrite が必要で、stage 3 の材料。

## 2026-12-03 追記

`origin/main` の Go 相互運用更新を goast stack に適用した結果は [2026-12-03-goast-main-update-fit.md](2026-12-03-goast-main-update-fit.md) に分けた。cyclic visitor type、ADT metadata reverse adapter、slice/map surface、`gom inspect` の実用性を再評価している。

## 追記: parser idiomatic refactor の継続で見えたこと (2026-12-04)

- switch header は `init` と `guard` の independent な optional slot として `SwitchHeader` にまとめ、guard の意味判定は `SwitchGuard` の closed sum に分けた。これにより Go 側の `s1` / `s2` を入れ替える local `Ref` と、type switch 判定 boolean の横に statement を持つ表現を消せた。`expected ':=', found '='` の診断は分類時に一度だけ出す形を保て、oracle は変わらなかった。
- `ParamPart` は `Option name` / `Option type` の相関 record ではなく、parse 直後の raw alternative (`ParamNamed` / `ParamNameOnly` / `ParamTypeOnly`) にすると自然だった。さらに右から左へ type を配布した後は `NamedParam` へ narrowing でき、empty field 判定や `None` 用の dummy `_` fallback を消せた。複数引数の variant constructor は curried type として inspect にも出るので、この粒度の ADT 化は compiler / tooling の両方で扱いやすい。
- 型を分けたことで、type parameter 宣言側に残っていた旧 record literal (`{ name = Some ..., typ = Some ... }`) が E0401 として露出した。closed sum への置き換えは exhaustive match だけでなく、record shape が変わったことで残存 construction site も見つけやすい。
- `gom inspect` は新しく足した multi-arg constructor (`ParamNamed`) の使用位置から variant definition へ jump できた。`SwitchHeader` の type occurrence から record definition への jump も効いた。大きな parser file の中で局所 refactor を追う用途では、forward navigation の不足感はかなり小さい。
- `.gomi` の `//gom:private` claim は宣言名だけでなく signature/representation まで含むため、internal function や type の形を変えると古い claim が効かなくなり、`gom info` の draft では public API 側へ出てくる。今回も `parse_param_decl` / `distribute_param_types_loop` / `ParamPart` 周辺を手で追従させた。内部 refactor を重ねる実験では、private claim を名前だけで carry するか、signature 変更時に warning を出す仕組みがないと運用負荷になる。
- generated `.go` を `experiments/goast` 内から `gom test parser` で再生成すると `//line` が `parser/parser.gom` 系へ変わり、repo root から生成した artifact と無関係な大差分になる。repo root から `gom test experiments/goast/parser` で再生成すればよいが、invocation directory で出力が変わるのは生成物を commit する workflow では noise になる。
- parser bailout は `nest_bailed` bool ではなく `Bailout` (`BailoutNone` / `BailoutNesting` / `BailoutErrorCap`) にできた。現状の利用は active/inactive 判定だけだが、nesting limit と error cap を同じ boolean へ潰さずに済む。Go の panic/recover を写す箇所では、非局所脱出の reason を enum として残す表現が合う。
- if header の semicolon は `token.NoPos` と空文字を対にした sentinel だったが、`IfSemicolon` record を `Option` で持つ形にできた。pos/lit は必ず同時に意味を持つ値なので、小さな record + `Option` はこの種の correlated optional state にちょうどよい。
- `parse_qualified_ident` は nil pointer を「ident 未供給」として使っていたが、`Option (Ptr ast.Ident)` に変えても複雑さは増えなかった。Go-shaped AST の外側では nil を domain state に使わない方針を parser 内部にも適用できる。
- type spec の parse 結果は nil `FieldList` と `token.NoPos` を内部表現に使っていたが、`TypeSpecParts` では `Option` にし、AST 構築直前でだけ nil/NoPos へ downgrade する形にできた。comment absence と同じ境界パターンで、Go-shaped AST を最終成果物にしつつ parser 内部は idiomatic に保てる。
- これらの refactor でも `.gomi` private claim の手追従が毎回必要だった。内部的な型付けを進めるほど compiler warning がないと public surface へ漏れやすい点が繰り返し確認できた。
- type parameter 名の抽出は `(Option name, Option type)` ではなく `TypeNameExtraction` (`ExtractedNamedType` / `ExtractedNameOnly` / `ExtractedTypeExpr`) にできた。`ParamPart` と同じく、解析直後の曖昧さは mutually dependent な `Option` pair ではなく closed alternatives で表すのが自然だった。型を変えたことで type parameter 宣言側の implicit boolean (`is_generic`) も消せた。
- call argument の ellipsis、parameter type 配布の error position も、内部では `Option token.Pos` にして AST 構築・診断利用時にだけ `token.NoPos` 相当へ落とせた。位置情報の sentinel はかなり一律にこのパターンへ寄せられる。
- ellipsis 診断の `dddok` / `reported` boolean は `EllipsisPolicy` と `EllipsisDiagnosticState` に分けられた。boolean 2 個の組み合わせより語彙が増えるが、call site の `false` が何を意味するか分からない問題は確実に減る。
- `parse_parameters` の `result` boolean も `ParameterListRole` にできた。parser 内部で残った明示 boolean parameter は `extract_name` の `force` くらいで、これは状態の種類というより上下文中の論理条件なので、無理に enum 化しない方が読みやすい。

## 追記: range clause の broad tree rewrite (2026-12-05)

迂回・手動対応した箇所の再現セットは [2026-12-05-goast-parser-stage3-repros.md](./2026-12-05-goast-parser-stage3-repros.md) に分けた。ここには分類と設計上の観測だけを残す。

- unary-`RANGE` assignment encoding は、parser 内部の `RangeClause` / `RangeBinding` / `RangeLhs` / `RangeAssignment` へ直接分解できた。`RangeAssignment` の operator は `RangeOpAssign` / `RangeOpDefine` の closed sum なので、compound assignment が range binding へ混入する余地が型上ない。bare range の `token.NoPos` / `token.ILLEGAL` は `range_assignment_boundary` で Go-shaped AST を作る時だけ復元する形にでき、parser 内部の domain state から sentinel を外せた。
- `for x := range xs` と classic for header は先頭の expression list と assignment operator まで同じ入力を読む。ここを `SimpleStmtStart` (`SimpleAssignStart` / `SimpleNonassignStart`) として切り出すと、普通の simple statement と range-or-simple の両方が同じ parse 済み prefix を消費する木になる。副作用のある token 消費を 2 つの解釈で重複して書かずに済むので、broad rewrite では closed sum より先に「どこまでが共通 prefix か」を型へ出すのが有効だった。
- lhs の arity は `RangeKey` / `RangeKeyValue` / `RangeExcess` に分けた。`RangeExcess` は key/value/third/rest を保持するので、`at most 2 expressions` が最後の expression を指す Go 診断を保ちつつ、invalid case を単なる list length 判定へ戻さずに済んだ。exhaustive match があると valid/invalid 分類後の handling を漏れなく書ける。
- 一方で `parse_expr_list` は error recovery 込みでも必ず 1 要素以上を返すのに、通常の `List` ではその invariant を表せない。今回は `ExprList1 { first, rest }` を導入し、range/simple statement 側だけ nonempty で扱った。record 1 つで足りるので言語機能としては不足ではないが、stdlib に non-empty list 相当がないため、既存の `List` API との間に `expr_list1_to_list` の変換が残る。parser 内でこの種の invariant は他にもありそうなので、再利用可能な表現が欲しくなる可能性はある。
- fake AST node を作らず parse 中間表現を入れても、Go-shaped AST boundary への変換はかなり自然だった。今回必要だった downgrade は bare range の assignment absence から `(token.NoPos, token.ILLEGAL)` を作る 1 箇所だけで、range position と対象 expression は `RangeClause` の field からそのまま `ast.RangeStmt` へ移せた。Go oracle 259 pass / 1 skipped を保ったまま変えられた。
- `.gomi` private claim の手追従は broad rewrite で顕著に重い。`SimpleStmtStart`、`RangeClause` 周辺の型群、`parse_simple_start` などを追加し、`parse_simple_stmt_mode` や `classify_range_lhs` の signature も変えた。stale claim があると `gom info` draft では internal type/function が public surface へ出るので、広域 refactor では claim 更新を後回しにできない。特に型追加が多い変更では private type claim も exact representation ではなく名前だけで済ませたくなる。
- generated `.go` は挿入位置が `parse_expr_list` 周辺のような前半だと、後続の `//line` がほぼ全行ずれて巨大 diff になる。生成物を commit する workflow では避けられないが、broad tree rewrite のレビューでは source diff と generated line-noise を分けて読む必要がある。formatter / diagnostics / Go compile 自体はこの規模の構造変更に追従できた。
- formatter は複雑な scrutinee を直接 `match` へ置くと `match (parse_simple_start\n  p)` のような読みにくい layout になった。`let start = parse_simple_start p` へ分ける見た目 refactor で canonical format も自然になった。副作用のある parser では scrutinee を一度名前へ置くほうが、改行規則と formatter の両方で安定する。

