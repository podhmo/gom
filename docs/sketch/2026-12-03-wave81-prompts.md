# wave81 prompts 草案

- 日付: 2026-12-03
- 状態: lane A/B/C/D/E/F 採択済み（2026-12-03、実行順 A → B → C → D → E → F）

### A. Go `context.Context` 対応の全ユースケース監査（中・調査、podhmo指定の必須候補）

podhmo指定「goのcontext.Contextを全ユースケースでサポートするのが結構大切なんじゃないか」を調査する。`context.Context` / `CancelFunc` / deadline / cancellation / `Done` channel / `errgroup` / HTTP handler など、現行の Go interop と concurrency surfaceでどこまで書けるかを実例 probe し、compiler/runtime/std-lib拡張が要るのか、guideと`@extern` recipeで足りるのかを分類する。実装範囲は調査結果を見て decision 化する。

### B. builtin moduleのimplementation jumpをcwd非依存にする（小）

wave80 lane Bで登録したimplementation gap。`List` / `Result` などbuiltin moduleでは `stdlib/...` logical pathがprocess cwd依存で解釈され、同じsource位置で `.gom` jumpと `.gomi` fallbackが分かれる。definition pathの解決をcompiler/toolchain root基準にするか、builtin moduleではimplementation jumpを明示的に扱わないかを決めて修正する。

### C. function-valued / generalized `let` のimplementation jump対応（小〜中）

wave80 lane Bで登録したimplementation gap。implementationに同名 `let` があるのにconsumer側symbolがfunction kindになり、matcherが `fn` declarationだけを探すため `.gomi` fallbackする。`let` declarationの値形状とconsumer symbol kindの対応規則を決め、少なくとも `twice` / `empty` / `ident` 型のcaseをjump可能にするか、仕様上の対象外を明確にする。

### D. type annotation / constructor pattern位置のinspect hit model（中・調査）

wave80 lane Bで登録したimplementation gap。type implementation jumpはmatcher上あるがtype annotation位置は `found:false`、constructor pattern位置は外側match expressionへhitする。exact-expression hit modelをtype reference/pattern constructorへ広げるか、inspectの対象positionを仕様側で限定するかを調査して採否する。reference index前提のoccurrence modelとは分ける。

### E. `gom test` pre-run failureのtext output detail（小）

wave80 lane Aのprobe残件。`go test failed before running tests` では `--format text` がraw outputを見せず、ほぼ空のerror headerになる。wave80 lane A1ではinvocation error/write failureの `error` detailだけを採用し、この `output` detailはscope外だった。pre-run outputをdetailとして出すか、JSON consumerだけの情報に留めるかを決めて実装する。

### F. ADT metadata overlayの重複emit/readability改善（中）

goast stackへの適用結果が到着した（[2026-12-03-goast-main-update-fit.md](https://github.com/podhmo/gom/blob/bdcf03592d5f9202bb1c5d118bd6e86eea4a1767/docs/sketch/ja/2026-12-03-goast-main-update-fit.md)）。metadata駆動 reverse adapterは成立し、55件の手書きvariant tableを消せた一方で、`Option Expr` / `Option ObjectDecl` のconstructor registrationが複数fileへ重複emitされ、ADT registration行は最大約4.7k文字の1行になった。imported type-only generic ADT overlay不足はgoastでは未観測。重複emitのunit集約/重複排除とmetadata生成の複数行formatを prototype し、generated-code cost/readabilityを改善するかを decision 化する。type expression / qualified record literal内のinspect navigationが弱いという観測は lane D の価値を補強するが、lane Fには含めない。

## laneにしないもの

- v0.1.0のtag/publish/post-tag proxy smoke: podhmoのrelease gate。[release runbook](../ja/release-runbook.md)どおり実施する
- reference index / rename / workspace fuzzy search / registry doc search: wave80 lane Bでは採否を変える材料が得られなかった。B–Dのimplementation jump gap修正後に再評価する
