# goast type-switch guard modernization メモ

2026-12-05。wave91 main 追従後のstack最上位で、switch header / type-switch guard を broad tree rewrite した観測。

## やったこと

- `parse_switch_header` が返す guard を `Option ast.Stmt` から `Option SwitchSimple` へ変えた。
- `SwitchSimple` は plain simple statement と type-switch guard treeを分ける。
- type-switch guardは `TypeSwitchBare` / `TypeSwitchAssigned` で表し、initializerとguardの分離、`:=` / `=`、対象expressionをparser-internalなdomain stateとして持つ。
- `ast.TypeSwitchStmt.assign` へ入れる直前だけ `ast.StmtExprStmt` / `ast.StmtAssign` へ落とす。
- behavior/diagnosticは変えず、oracle 259 run / 0 failed / 1 skippedを維持した。

## うまくいったところ

- `parse_simple_start` が lhs listとassignment operatorをstructuralに返すので、range clause用の広域rewriteと同じ形でtype-switch guardへ再利用できた。
- sum type + recordで、invalid `=` type-switchをdiagnostic付きのdomain caseとして扱えた。booleanやsentinelを足さなくてよかった。
- durable `//gom:private type T` により、新しいinternal type群を `.gomi` の公開面へ出さずに済んだ。type形状が変わってもclaimを追従する必要がない。

## 残っている制約・未充足

- `x.(type)` 自体はexpression parserが先に `ast.ExprTypeAssert` を作るため、最初の認識では `type_ = None` を一度だけ読む。switch header制御フローはAST decodeを脱したが、type keyword自体を完全にparser-internal domain stateへ移すには、expression layerにも type assertion の中間表現か `type` keyword位置を持たせる必要がある。
- `TypeAssertExpr` はGo AST互換のため `type` keyword位置を持たない。内部表現にだけ位置を足す設計は可能だが、expression parser全体の戻り値をunion化する変更になり、今回のbehavior-preserving rewriteより大きい。
- nonassign simple statementはlabel/send/incdec/expressionの分岐を共用している。valid bare type-switchではfake `ExprStmt`を作らなくなったが、plain simple statement全体のtree化はまだ残る。

## 機能充足・不足の評価

- 充足: sum type、record、generic `Option`、List pattern match、token enum比較はこのrewriteに十分だった。
- 不足: Go互換ASTへ早期に落ちる表現を途中でdomain表現へ戻す必要があると、どうしてもboundary conversionが残る。parser-internal ASTとoutput ASTを分ける大掛かりな設計がないと、「sentinelを使わない」 modernization は途中までしか進めにくい。
- 要望: 現時点ではcompiler新機能というより、実験側の設計問題として扱うのがよい。強いて言えば、`.gomi` private type durable claimはこの種のparser-internal型追加で効果が大きい。
