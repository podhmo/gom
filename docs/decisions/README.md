# 決定の記録

1 件 1 ファイル。決定を覆すときは元のファイルを消さず、新しいファイルの「Supersedes」で参照する。

## ファイル名

- 新しい決定は `YYYY-MM-DD-<slug>.md`。日付は作成日で、状態や内容を更新してもファイル名は変えない。並列の worktree で同時に足しても名前が衝突しないように、連番は使わない
- 同じ日付で slug がかぶったら slug を変える
- 以前は連番（[juxtaposition-and-currying](2026-11-01-juxtaposition-and-currying.md)〜[development-order](2026-11-01-development-order.md)）だったが、日付形式に改名した
- 一覧表は `go generate ./internal/tool/decisionsdoc` で各ファイルの frontmatter（`# タイトル`、`- 状態:`、`- 日付:`、`- Supersedes:`）から生成する。行を手で編集しない。squash merge で衝突したら、マージ後に再生成すればよい
- `Supersedes:` の行の値に `のうち` が含まれると「一部を置き換え」として一覧に注記される（含まれなければ全置き換え扱い）

## 状態

実装中に生まれた決定は次の順で進める。

1. `draft`: 案と背景を書いた段階。まだ spec / design には反映しない
2. `prototype`: 案を検証するための prototype を作っている段階。検証の手順と結果は `docs/sketch/` にレポートとして書き、ここからリンクする
3. `採用` / `不採用`: 検証結果を踏まえて決着した状態。`採用` なら spec.md / design.md を更新し、作業を TODO.md に足す。`不採用` でもファイルは消さない

既存の「一部採用、一部未決」「未決」は、P0 の実験で決める決定に使っている。

## 一覧

<!-- BEGIN GENERATED -->
<!-- Code generated from docs/decisions/*.md by "go generate ./internal/tool/decisionsdoc". DO NOT EDIT. -->
| ファイル | 決定 | 状態 |
| --- | --- | --- |
| [compiler-in-go](2026-11-01-compiler-in-go.md) | コンパイラは Go で実装 | 採用 |
| [concurrency-model](2026-11-01-concurrency-model.md) | 並行処理は `go` 式・チャネル型・`select` 式だけを言語に入れる（一部を [select-receive-arms](2026-11-01-select-receive-arms.md) で置き換え） | 採用 |
| [core-ir-invariants](2026-11-01-core-ir-invariants.md) | Core IR の不変条件 | 採用 |
| [cute-placeholder](2026-11-01-cute-placeholder.md) | Go 呼び出しの `_` プレースホルダ（`cute` 方式） | 採用 |
| [development-order](2026-11-01-development-order.md) | 開発順序を P0〜P5 に変える | 採用 |
| [evaluation-order](2026-11-01-evaluation-order.md) | 評価順序 | 採用 |
| [formal-grammar-interpretations](2026-11-01-formal-grammar-interpretations.md) | Interpretations adopted in the formal grammar (spec 1.5 / 1.6 formalization) | 採用（P1-3 のパーサーがこの解釈のまま実装・検証した。パーサー側の追加解釈は [2026-11-02-p1-3-parser-interpretations](2026-11-02-p1-3-parser-interpretations.md) を参照） |
| [fsharp-pipes](2026-11-01-fsharp-pipes.md) | F# 流のパイプと関数合成 | 採用 |
| [function-representation](2026-11-01-function-representation.md) | 関数値の表現（一部を [function-value-representation](2026-11-02-function-value-representation.md) で置き換え） | 採用（P0-2 の実験で決定。根拠: [sketch: P0-2](../sketch/2026-11-01-p0-2-function-representation.md)） |
| [generated-code-goals](2026-11-01-generated-code-goals.md) | 生成 Go コードの位置づけ | 採用 |
| [go-calls-as-tuples](2026-11-01-go-calls-as-tuples.md) | Go 関数は Go の書き方で呼び、型は自動で取り込む（一部を [go-interop-boundary](2026-11-01-go-interop-boundary.md) で置き換え） | 採用 |
| [go-interop-boundary](2026-11-01-go-interop-boundary.md) | Go 相互運用の境界 | 採用 |
| [gomi-interface-files](2026-11-01-gomi-interface-files.md) | `.gomi` を採用し、ライブラリでは必須、`pub` は廃止 | 採用 |
| [inline-tests](2026-11-01-inline-tests.md) | テストは実装と同じファイルに書く | 採用 |
| [json-diagnostics](2026-11-01-json-diagnostics.md) | コンパイラのメッセージは既定で JSON | 採用 |
| [juxtaposition-and-currying](2026-11-01-juxtaposition-and-currying.md) | 関数適用は並置 `f x y`、関数はカリー化（一部を [function-representation](2026-11-01-function-representation.md) で置き換え） | 採用 |
| [labeled-required-arguments](2026-11-01-labeled-required-arguments.md) | ラベル付き必須引数 | 採用 |
| [language-name](2026-11-01-language-name.md) | 言語名は Gom | 採用 |
| [no-offside-rule-and-gom-fmt](2026-11-01-no-offside-rule-and-gom-fmt.md) | オフサイドルールを持たず、出力が一意な `gom fmt` を持つ | 採用 |
| [result-pipe-auto-wrap](2026-11-01-result-pipe-auto-wrap.md) | `\|?>` と `%w` による自動ラップ | 採用 |
| [select-receive-arms](2026-11-01-select-receive-arms.md) | `select` の受信腕はチャネルごとに 1 つの `case` | 採用 |
| [try-boundary](2026-11-01-try-boundary.md) | `try` の脱出先は最も内側の関数（一部を [result-pipe-local-boundary](2026-11-03-result-pipe-local-boundary.md) で置き換え） | 採用 |
| [try-keyword](2026-11-01-try-keyword.md) | 早期脱出は前置の `try` | 採用 |
| [value-representation](2026-11-01-value-representation.md) | 値の表現（ADT・List・Result） | 採用（P0-1・P0-3・P0-4 の実験で決定） |
| [value-restriction](2026-11-01-value-restriction.md) | 一般化は value restriction 付き | 採用 |
| [ast-representation](2026-11-02-ast-representation.md) | Placement and shape of the pre-Core intermediate representations | draft |
| [build-driver](2026-11-02-build-driver.md) | The P1-11 build driver: error boundaries, compilation unit, and CLI shape（一部を [write-failure-e0003](2026-11-25-write-failure-e0003.md) で置き換え） | 採用 |
| [builtin-type-identity](2026-11-02-builtin-type-identity.md) | Builtin type identity is decided by declaration, not by name | 採用 |
| [canary-vet-analysis](2026-11-02-canary-vet-analysis.md) | Compile canary: stdlib-only vet-equivalent analysis on generated Go | 採用 |
| [ci-check-scope](2026-11-02-ci-check-scope.md) | Scope of CI checks and `make check` (B-2) | 採用 |
| [constant-zero-division](2026-11-02-constant-zero-division.md) | `/` / `%` の定数ゼロ除数は型検査エラー（E0414） | 採用 |
| [core-ir-node-inventory](2026-11-02-core-ir-node-inventory.md) | Core IR node inventory and validator | draft |
| [diag-internal-model](2026-11-02-diag-internal-model.md) | Shape of the internal diagnostic model (internal/diag) | 採用 |
| [diag-output-formats](2026-11-02-diag-output-formats.md) | Diagnostic output formats: JSON Lines and text emitters (P1-10)（一部を [e0301-text-missing-patterns](2026-11-27-e0301-text-missing-patterns.md) で置き換え） | draft |
| [error-code-table](2026-11-02-error-code-table.md) | Error-code table and numbering scheme (D-2) | 採用 |
| [eval-value-model](2026-11-02-eval-value-model.md) | Value model of the typed-AST evaluator (internal/eval) | draft |
| [function-value-representation](2026-11-02-function-value-representation.md) | Function value representation: canonical curried form（一部を [flat-fn-params](2026-11-18-flat-fn-params.md) で置き換え） | 採用 |
| [fuzz-strategy](2026-11-02-fuzz-strategy.md) | Fuzz strategy: parser oracle, compile canary, and the knownBugs registry | 採用 |
| [generated-go-conventions](2026-11-02-generated-go-conventions.md) | Generated Go code conventions: names, unused binders, //line（一部を [source-location-correspondence](2026-11-03-source-location-correspondence.md) で置き換え） | draft |
| [generated-support-packages](2026-11-02-generated-support-packages.md) | Generated-code support packages: `rt/` and `stdlib/` | draft |
| [gom-fmt-layout](2026-11-02-gom-fmt-layout.md) | `gom fmt` layout: engine, width, and canonical style (P4-2) | adopted |
| [grammar-based-generator](2026-11-02-grammar-based-generator.md) | Grammar-based random program generator (internal/gomgen) | 採用 |
| [ignore-keyword](2026-11-02-ignore-keyword.md) | `ignore` is a keyword, not a plain function | 採用 |
| [import-go-loader-seam](2026-11-02-import-go-loader-seam.md) | The package-loader seam for `import` and `import go` | draft |
| [let-polymorphism-emission](2026-11-02-let-polymorphism-emission.md) | Emission shape for let-polymorphic bindings (P2-1) | 採用（[sketch: let-polymorphism-emission](../sketch/2026-11-02-let-polymorphism-emission.md) で検証） |
| [monomorphic-checker-design](2026-11-02-monomorphic-checker-design.md) | Design of the P1 monomorphic checker | draft |
| [name-resolution](2026-11-02-name-resolution.md) | Name resolution: scopes, shadowing, and constructor lookup | draft |
| [p1-3-parser-interpretations](2026-11-02-p1-3-parser-interpretations.md) | P1-3 parser: interpretations made while implementing grammar.ebnf | 採用 |
| [pattern-checking](2026-11-02-pattern-checking.md) | Pattern-matrix checking: domains, guards, counterexamples (internal/pattern) | draft |
| [record-recursion-by-value](2026-11-02-record-recursion-by-value.md) | レコード型は自分自身を値として内包できない（E0413） | 採用 |
| [sumtype-exhaustiveness-tool](2026-11-02-sumtype-exhaustiveness-tool.md) | Exhaustiveness checker for sealed interfaces (B-3) | 採用 |
| [tailrec-requirement](2026-11-02-tailrec-requirement.md) | `@tailrec`: a requirement attribute for tail-call optimization | 採用（実装・検証済み: [sketch: tailrec-validation](../sketch/2026-11-02-tailrec-validation.md)） |
| [test-harness](2026-11-02-test-harness.md) | テストハーネスの配置とファイル規約 (internal/gomtest)（一部を [gomtest-multifile-cases](2026-11-05-gomtest-multifile-cases.md) で置き換え） | 採用 |
| [treedump-format](2026-11-02-treedump-format.md) | IR テキストダンプ形式 (internal/treedump) | draft |
| [agent-skill-example-verification](2026-11-03-agent-skill-example-verification.md) | gom-agent-guide の例示コードを抽出テストで検証する方式（一部を [skill-vendoring-via-symlink](2026-11-03-skill-vendoring-via-symlink.md) で置き換え） | 採用 |
| [extern-override-binding](2026-11-03-extern-override-binding.md) | extern go binding: signature-level overrides with declared conversion rules | 採用（実装・検証した — [検証](../sketch/2026-11-03-extern-binding-verification.md)） |
| [generic-instantiation-cycles](2026-11-03-generic-instantiation-cycles.md) | Recursive generic calls must not grow a type argument (P2-5) | 採用（[sketch: p2-5-generic-emission-verification](../sketch/2026-11-03-p2-5-generic-emission-verification.md) で検証） |
| [gist-cli-host-boundary](2026-11-03-gist-cli-host-boundary.md) | Gist CLI as an executable Gom integration use case（一部を [go-interface-assignment-and-fields](2026-11-03-go-interface-assignment-and-fields.md) で置き換え） | 採用 |
| [go-error-alias-results](2026-11-03-go-error-alias-results.md) | Go の error alias は error 戻り値規約を引き継ぐ | 採用 |
| [go-interface-assignment-and-fields](2026-11-03-go-interface-assignment-and-fields.md) | Go interface assignments and read-only exported struct fields | 採用 |
| [go-types-mapping](2026-11-03-go-types-mapping.md) | go/types → Gom type mapping and where boundary conversions live（一部を [go-collections-and-generics](2026-11-04-go-collections-and-generics.md)、[nary-go-results](2026-11-18-nary-go-results.md) で置き換え） | 採用（P1-9 の `internal/goimport` が実装・検証した — `strconv.Atoi`/`Itoa`・`os.LookupEnv`・`bytes.Buffer` メソッドが E2E で動く） |
| [gom-fix-explain-schema](2026-11-03-gom-fix-explain-schema.md) | gom fix / explain / schema: wire shapes and the fix-application policy (P4-4) | 採用 |
| [gom-test-message-stream](2026-11-03-gom-test-message-stream.md) | `gom test` message stream and `go test` execution granularity | 採用 |
| [import-go-loading-mechanics](2026-11-03-import-go-loading-mechanics.md) | How `import go` loads Go packages: go/types + go/importer over `go list -export` | 採用（P1-9 の `internal/goimport` が実装・検証した — E2E で `strconv`/`bytes`/`os`/`fmt` の呼び出しが生成コードの build・run まで通る） |
| [inference-witness-oracle](2026-11-03-inference-witness-oracle.md) | Inference witness oracle: generator-side wanted types vs `check`'s inference | 採用 |
| [list-literal-spread](2026-11-03-list-literal-spread.md) | Spread element in list literals `[x, ..xs]` | 採用 |
| [pipe-try-segmented-fusion](2026-11-03-pipe-try-segmented-fusion.md) | 明示的 `try` を含む `\|?>` チェーンの分割融合 | 採用（評価器対生成 Go の比較・生成コード検査で確認。[検証レポート](../sketch/2026-11-03-pipe-try-segmented-fusion.md)） |
| [result-pipe-local-boundary](2026-11-03-result-pipe-local-boundary.md) | Result パイプの局所的な制御フロー（一部を [pipe-try-segmented-fusion](2026-11-03-pipe-try-segmented-fusion.md) で置き換え） | 採用 |
| [skill-vendoring-via-symlink](2026-11-03-skill-vendoring-via-symlink.md) | `.devin/skills` への skill 公開は symlink で行う | 採用 |
| [source-location-correspondence](2026-11-03-source-location-correspondence.md) | Source-location correspondence: anchor table shape and Go-position restore（[gotool-position-inverse](2026-11-06-gotool-position-inverse.md) で置き換え） | 採用 |
| [static-function-alias-declarations](2026-11-03-static-function-alias-declarations.md) | Static function aliases use named canonical function wrappers | 採用 |
| [stdlib-packaging](2026-11-03-stdlib-packaging.md) | stdlib packaging: .gomi-driven exports, builtin module tables, leaf layering | 採用 |
| [test-file-emission-layout](2026-11-03-test-file-emission-layout.md) | `@test` helper とテスト関数の出力先 | 採用 |
| [top-level-let-type-variable-scope](2026-11-03-top-level-let-type-variable-scope.md) | Top-level monomorphic lets cannot capture declaration type variables | 採用 |
| [tutorial-dependency-tracking](2026-11-03-tutorial-dependency-tracking.md) | Track executable tutorial inputs and compiler dependencies | 採用 |
| [tutorial-go-module-inputs](2026-11-03-tutorial-go-module-inputs.md) | Track actual Go module inputs of tutorial subprocesses | 採用 |
| [void-go-call-results](2026-11-03-void-go-call-results.md) | Zero-result Go calls are statements followed by Gom Unit | 採用 |
| [builtin-chan-task-rt](2026-11-04-builtin-chan-task-rt.md) | `Chan`/`Task` ship as compiler-owned member tables backed by rt | 採用（P5-1 で実装・検証した — [検証](../sketch/2026-11-04-p5-1-concurrency-verification.md)） |
| [chan-direction-go-boundary](2026-11-04-chan-direction-go-boundary.md) | Channel direction narrows implicitly only at Go-call boundaries | 採用（P5-1 で実装・検証した — [検証](../sketch/2026-11-04-p5-1-concurrency-verification.md)） |
| [diagnostic-json-schema](2026-11-04-diagnostic-json-schema.md) | 診断 JSON は独自スキーマを維持する | 採用 |
| [eval-concurrency-compiled-only](2026-11-04-eval-concurrency-compiled-only.md) | The evaluator keeps concurrency constructs compiled-only | 採用（P5-1 で実装・検証した — [検証](../sketch/2026-11-04-p5-1-concurrency-verification.md)） |
| [fn-main-entrypoint](2026-11-04-fn-main-entrypoint.md) | `fn main () -> Unit` in `package main` is the Go entrypoint | 採用（`cmd/gom.TestEndToEnd_BuildAndRun` が shim なしで `gom build` → `go build` → 実行まで検証） |
| [formatter-blank-lines](2026-11-04-formatter-blank-lines.md) | `gom fmt` はブロック内の空行を保持する | 採用 |
| [fuzz-failures-file-issues](2026-11-04-fuzz-failures-file-issues.md) | Fuzz failures file `fuzz-finding` issues automatically | 採用 |
| [go-collections-and-generics](2026-11-04-go-collections-and-generics.md) | []T → List boundary copies, Go.Slice/Go.Map, and callable generic Go functions | 採用（P3-3 が実装・検証した — [検証](../sketch/2026-11-04-p3-3-go-collections-verification.md)） |
| [goconv-gotypes-oracle](2026-11-04-goconv-gotypes-oracle.md) | `Go.conv` legality: delegate to `go/types`, recheck after metas solve | draft |
| [goconv-list-slice-copies](2026-11-04-goconv-list-slice-copies.md) | `Go.conv` の `Go.Slice T ↔ List T` はコピーする | 採用（実装・検証した — `Go.conv` のコピー化は testdata/golden/go_conv と testdata/gocall の freeze/thaw/bump で固定、`Go.Slice` 操作面は [検証](../sketch/2026-11-05-go-slice-ops-verification.md)。spec.md §8.4/§8.5 へ反映済み） |
| [gomi-conformance-in-gom-test](2026-11-04-gomi-conformance-in-gom-test.md) | `gom test` でも `.gomi` 適合検査を走らせる | 採用 |
| [mutable-sharing-lint](2026-11-04-mutable-sharing-lint.md) | Mutable-sharing lint: what W0701/W0702 check and where they run | 採用（P5-2 で実装・検証した — [検証](../sketch/2026-11-04-p5-2-mutable-lint-verification.md)） |
| [result-pipe-step-must-return-result](2026-11-04-result-pipe-step-must-return-result.md) | `\|?>` の右辺は `Result` を返す関数に限る | 採用 |
| [select-arm-choice](2026-11-04-select-arm-choice.md) | `select` の腕は Go と同じくランダムに選ぶ | 採用 |
| [structural-equality-emission](2026-11-04-structural-equality-emission.md) | Structural `==`/`!=` emission: `rt.Equal` except provably comparable scalars（一部を [generated-equality-comparators](2026-11-05-generated-equality-comparators.md) で置き換え） | draft |
| [try-no-auto-wrap](2026-11-04-try-no-auto-wrap.md) | `try` は `GoError` を自動ラップしない | 採用 |
| [aggregate-function-bindings](2026-11-05-aggregate-function-bindings.md) | Aggregate-bound function values become named wrappers; residual initialization cycles are rejected | 採用（P2-2c の実装・検証: [検証レポート](../sketch/2026-11-05-aggregate-function-bindings-verification.md)） |
| [boundary-mutation-contract](2026-11-05-boundary-mutation-contract.md) | Boundary mutability contract: Gom guarantees hold inside Gom; the generated Go surface does not defend | 採用（文言契約 — 生成コードは変えない。実測との照合は [検証](../sketch/2026-11-05-boundary-mutation-contract-verification.md)。spec.md §3.1/§7/§8.5/§8.7 へ反映済み） |
| [deferred-member-application](2026-11-05-deferred-member-application.md) | Deferred member application: `x.M(args)` on an unresolved receiver | 採用 |
| [eq-comparator-budget-and-names](2026-11-05-eq-comparator-budget-and-names.md) | Comparator minting is bounded and file-unique; ctor lets keep the declared interface | draft |
| [error-pair-ok-payload](2026-11-05-error-pair-ok-payload.md) | `(error, error)` の Ok ペイロード — 派生ビューは `Option`、never-nil は宣言して境界で検査 | 採用（実装・検証した — [検証](../sketch/2026-11-05-error-pair-ok-payload-verification.md)。spec.md §8.3/§8.4 へ反映済み） |
| [error-result-bindings](2026-11-05-error-result-bindings.md) | `error` 単独の戻り値に対する宣言ビューと標準バインディングの置き場所 | 採用（実装・検証した — [検証](../sketch/2026-11-05-error-result-bindings-verification.md)。spec.md §8.3/§8.4 へ反映済み） |
| [errors-as-target-lint](2026-11-05-errors-as-target-lint.md) | `errors.As` の target 契約 — 型付きバインディングではなく警告リント | 採用（実装・検証した — [検証](../sketch/2026-11-05-errors-as-target-lint-verification.md)。spec.md §8.4 へ反映済み） |
| [eval-int-width-aware-ops](2026-11-05-eval-int-width-aware-ops.md) | eval の整数演算は演算位置の静的型の幅で計算する（VInt は幅を持たない） | 採用（実装・検証した — [検証](../sketch/2026-11-05-eval-int-width.md)） |
| [exported-value-vs-type-name](2026-11-05-exported-value-vs-type-name.md) | Exported `let foo` vs `type Foo`: type names claim first | draft（prototype verified — [sketch: V-6 residual verification](../sketch/2026-11-05-v6-residual-verification.md)） |
| [for-over-go-slice](2026-11-05-for-over-go-slice.md) | `for` iterates `Go.Slice a` — the checker admits what `ForList` already lowers | 採用（実装・検証した — [検証](../sketch/2026-11-05-for-over-go-slice.md)。spec.md §1.1/§8.3 と SKILL.md へ反映済み） |
| [generated-code-benchmark-harness](2026-11-05-generated-code-benchmark-harness.md) | Generated-code benchmarks live beside the artifacts they measure（一部を [generated-code-bench-pairs](2026-11-29-generated-code-bench-pairs.md) で置き換え） | 採用（実装・計測は [sketch: P5-3 generated-code perf](../sketch/2026-11-05-p5-3-generated-code-perf.md)） |
| [generated-equality-comparators](2026-11-05-generated-equality-comparators.md) | Generated per-type comparators for `==`/`!=`/`assert_eq` (core.Equal + File.EqDecls)（[eq-comparator-budget-and-names](2026-11-05-eq-comparator-budget-and-names.md)、[result-equality-active-payload](2026-12-06-result-equality-active-payload.md) で置き換え） | 採用 |
| [go-map-ops](2026-11-05-go-map-ops.md) | `Go.Map` operations: `Go.Map.<op>` member table backed by `rt` | 採用（実装・検証した — [検証](../sketch/2026-11-05-p3-7-interop-ops-verification.md)。spec.md §8.3/§8.5 へ反映済み） |
| [go-mutation-warning](2026-11-05-go-mutation-warning.md) | W0501: warn on Unit-result Go calls that copy a `List` argument | 採用（実装・検証した — [検証](../sketch/2026-11-05-p3-7-interop-ops-verification.md)。spec.md §8.5 へ反映済み） |
| [go-slice-ops](2026-11-05-go-slice-ops.md) | `Go.Slice` operations: `Go.Slice.<op>` read-only member table backed by `rt` | 採用（実装・検証した — [検証](../sketch/2026-11-05-go-slice-ops-verification.md)。spec.md §8.3/§8.5 へ反映済み） |
| [goconv-slice-list-element-mismatch](2026-11-05-goconv-slice-list-element-mismatch.md) | `Go.conv` between `Go.Slice T` and `List U` requires equal element types | 採用（実装・検証した — [検証](../sketch/2026-11-05-goconv-slice-list-element-mismatch.md)。testdata/spec/E0507_go_conv_slice_elem_mismatch で 4 件の拒否を固定。spec.md §8.4 へ反映済み） |
| [gom-implementation-import-cycles](2026-11-05-gom-implementation-import-cycles.md) | `.gom` implementation imports must be acyclic (E0606) | draft（prototype verified — [sketch: V-6 residual verification](../sketch/2026-11-05-v6-residual-verification.md)） |
| [gom-test-go-test-flags](2026-11-05-gom-test-go-test-flags.md) | `gom test` passes the arguments after `--` through to `go test` | 採用（prototype verified — [sketch](../sketch/2026-11-05-gom-test-go-test-flags.md)） |
| [gom-test-panic-stack](2026-11-05-gom-test-panic-stack.md) | `gom test` renders panic stacks with `.gom` positions and keeps the raw Go trace | 採用 |
| [gomi-conformance-in-gom-fix](2026-11-05-gomi-conformance-in-gom-fix.md) | `gom fix` で `.gomi` 適合検査を走らせる（見送り） | 不採用（定期再評価は終了 — interface診断へのsafe fix追加時のみ再検討） |
| [gomtest-multifile-cases](2026-11-05-gomtest-multifile-cases.md) | Multi-file spec cases: directory cases in internal/gomtest（一部を [gomtest-golden-dir-cases](2026-11-06-gomtest-golden-dir-cases.md) で置き換え） | 採用（実装・検証した — [検証](../sketch/2026-11-05-gomtest-multifile-cases-verification.md)） |
| [int-literal-range-check](2026-11-05-int-literal-range-check.md) | Integer and float literals must fit their static type's range | 採用（実装・検証した — [検証](../sketch/2026-11-05-int-literal-range-check.md)。testdata/spec/E0417_int_lit_range と ok_int_lit_boundaries で固定。spec.md §3.3 と problems/2026-11-05-int-literal-range-check へ反映済み） |
| [interface-failure-withholds-output](2026-11-05-interface-failure-withholds-output.md) | `gom build` withholds a failed package's generated output | draft（prototype verified — [sketch: V-6 residual verification](../sketch/2026-11-05-v6-residual-verification.md)） |
| [numeric-arithmetic-per-operation](2026-11-05-numeric-arithmetic-per-operation.md) | 数値演算は演算ごとの機械演算（定数畳み込みは意味に含めない） | 採用（実装・検証した — [検証](../sketch/2026-11-05-numeric-arithmetic-per-operation.md)） |
| [package-compilation-unit](2026-11-05-package-compilation-unit.md) | The package compilation unit: shared top-level scope and .gomi imports | 採用（[sketch: multifile package verification](../sketch/2026-11-05-multifile-package-verification.md) — V-6 vertical slice verified end to end） |
| [package-initialization-order](2026-11-05-package-initialization-order.md) | Package initialization order: Go's dependency analysis over the whole unit | 採用（prototype で検証済み — [sketch](../sketch/2026-11-05-package-initialization-order-verification.md)。spec.md §5.1 へ反映済み） |
| [pkg-type-ctor-spelling](2026-11-05-pkg-type-ctor-spelling.md) | `pkg.Type.Ctor`: a per-type constructor table for imported types | draft（prototype verified — [sketch: V-6 residual verification](../sketch/2026-11-05-v6-residual-verification.md)） |
| [post-arg-selector-binding](2026-11-05-post-arg-selector-binding.md) | Post-argument selector binding: `x.M(1).N(2)` chains like Go | 採用 |
| [ptr-ops-surface](2026-11-05-ptr-ops-surface.md) | `Ptr` module: an explicit operation surface for `Ptr T` | 採用（実装・検証した — [検証](../sketch/2026-11-05-p3-7-interop-ops-verification.md)。spec.md §8.3/§8.6 へ反映済み） |
| [result-pipe-wrap-frame](2026-11-05-result-pipe-wrap-frame.md) | `\|?>` 自動ラップの文言とフレーム表現 | 採用（実装・検証した — [検証](../sketch/2026-11-05-error-result-bindings-verification.md)。spec.md §9.2 へ反映済み） |
| [test-name-file-tag](2026-11-05-test-name-file-tag.md) | Same-named `test` blocks in sibling files take a file tag | draft（prototype verified — [sketch: V-6 residual verification](../sketch/2026-11-05-v6-residual-verification.md)） |
| [test-performance](2026-11-05-test-performance.md) | テストを10倍速くするための設計と実施事項 | 採用（10倍の目標は未達） |
| [variant-field-assert-owning-ctor](2026-11-05-variant-field-assert-owning-ctor.md) | バリアントの名前付きペイロード読み取りは所有者バリアントをアサートする | 採用（実装・検証した — [検証](../sketch/2026-11-05-variant-field-assert-owning-ctor.md)） |
| [any-hole-deferred-pin](2026-11-06-any-hole-deferred-pin.md) | A consumer pin on a deferred `any`-hole result is a valid narrowing | 採用（実装・検証した — [検証](../sketch/2026-11-06-check-residuals-verification.md)） |
| [eval-init-ready-order](2026-11-06-eval-init-ready-order.md) | Eval initialization: Go's ready-in-declaration-order frontier | 採用（prototype で検証済み — [sketch](../sketch/2026-11-06-eval-init-ready-order-verification.md)） |
| [eval-package-unit](2026-11-06-eval-package-unit.md) | Multi-file evaluation: the evaluator takes the package unit | 採用（prototype で検証済み — [sketch](../sketch/2026-11-06-eval-package-unit-verification.md)） |
| [generated-import-bound-name-alias](2026-11-06-generated-import-bound-name-alias.md) | Always emit the bound import name as a generated alias | 採用（実装・検証した — [検証](../sketch/2026-11-06-generated-import-bound-name-alias-verification.md)。spec.md §5 へ反映済み） |
| [go-any-conformance-materialize](2026-11-06-go-any-conformance-materialize.md) | `Go.Any` への適合はボックスを物質化する — 宣言結果・exported let・コンテナ要素まで一経路 | 採用（検証済み — [検証](../sketch/2026-11-06-go-any-conformance-verification.md)。spec.md §8.3 へ反映済み） |
| [go-any-spellable](2026-11-06-go-any-spellable.md) | `Go.Any` の綴り — 型式の書けるすべての位置で `Go.Any` を認める。裸の `any` は型変数のまま | 採用（検証済み — [検証](../sketch/2026-11-06-go-any-spellable-prototype.md)。spec.md §8.3 へ反映済み。下流の残ギャップは implementation-gaps.md / TODO.md へ） |
| [go-nullary-fn-value-application](2026-11-06-go-nullary-fn-value-application.md) | Go zero-parameter function *values* apply as `f ()` — the `()` is a call marker | 採用（実装・検証した — [検証](../sketch/2026-11-06-check-residuals-verification.md)。spec.md §8.1 へ反映済み） |
| [gom-import-alias-and-gomi-imports](2026-11-06-gom-import-alias-and-gomi-imports.md) | Define `import alias "path"` and `.gomi` imports in the spec（一部を [generated-import-bound-name-alias](2026-11-06-generated-import-bound-name-alias.md)、[iface-import-cycle-e0606](2026-11-06-iface-import-cycle-e0606.md) で置き換え） | 採用（実装・検証した — [検証](../sketch/2026-11-06-import-alias-and-gomi-imports-verification.md)） |
| [gomtest-golden-dir-cases](2026-11-06-gomtest-golden-dir-cases.md) | Golden directory cases: one `.golden.go` per generated file | 採用（実装・検証した — [検証](../sketch/2026-11-06-gomtest-golden-dir-cases-verification.md)） |
| [gomtest-tests-option](2026-11-06-gomtest-tests-option.md) | The `case.json` `tests` option: test-mode generation in golden cases | 採用（実装・検証した — [検証](../sketch/2026-11-06-gomtest-tests-option-verification.md)） |
| [gotool-position-inverse](2026-11-06-gotool-position-inverse.md) | Go-position inverse: anchor-table candidate enumeration and the ambiguity fallback | 採用（実装・検証した — [検証](../sketch/2026-11-06-gotool-inverse-verification.md)） |
| [iface-import-cycle-e0606](2026-11-06-iface-import-cycle-e0606.md) | Report .gomi-only import cycles as E0606 with the cycle path | 採用（実装・検証した — [検証](../sketch/2026-11-06-iface-import-cycle-e0606-verification.md)。spec.md §7 へ反映済み） |
| [label-args-into-returned-functions](2026-11-06-label-args-into-returned-functions.md) | 返り値関数のパラメータを指すラベル引数 — カリー鎖をまたいだ並べ替え・充填を採用 | 採用（実装・検証した — [検証](../sketch/2026-11-06-label-args-into-returned-functions.md)。spec.md §2 へ反映済み） |
| [lsp-package-unit](2026-11-06-lsp-package-unit.md) | LSP package compilation unit: overlay gather, per-member diagnostics（[lsp-withdrawn](2026-11-19-lsp-withdrawn.md) で置き換え） | 採用 |
| [lsp-v1-scope](2026-11-06-lsp-v1-scope.md) | LSP v1 scope: single-open-file hover + pushed diagnostics over stdio JSON-RPC（[lsp-withdrawn](2026-11-19-lsp-withdrawn.md) で置き換え） | 採用 — compile-unit 部分は [2026-11-06-lsp-package-unit](2026-11-06-lsp-package-unit.md) が Supersede する（package 単位に拡張） |
| [nilable-iface-pair-ok-payload](2026-11-06-nilable-iface-pair-ok-payload.md) | `(NamedIface, error)` / `(any, error)` の Ok ペイロード — メソッド持ち interface は派生 `Option`、nil-able 宣言ゲートを interface 全般へ | 採用（実装・検証した — [検証](../sketch/2026-11-06-nilable-iface-pair-ok-payload.md)。spec.md §8.3/§8.4 へ反映済み） |
| [ptr-t-default](2026-11-06-ptr-t-default.md) | `*T` の既定マッピング — 派生ビュー・extern ともに `Ptr T`、`Option (Ptr T)` は宣言による上書き | 採用（検証済み — [検証](../sketch/2026-11-06-ptr-t-default-prototype.md)。spec.md §8.3/§8.6 へ反映済み） |
| [self-import-path-module-derived](2026-11-06-self-import-path-module-derived.md) | SelfImportPath is the input's module-relative package path | 採用（実装・検証した — [検証](../sketch/2026-11-06-self-import-path-module-derived-verification.md)） |
| [shared-static-alias-classification](2026-11-06-shared-static-alias-classification.md) | Share the static-alias classification between lower and eval's init graph | 採用（prototype で検証済み — [sketch](../sketch/2026-11-06-shared-static-alias-classification-verification.md)） |
| [spec-suite-root-bare-gomi](2026-11-06-spec-suite-root-bare-gomi.md) | A bare .gomi at the spec-suite root is a load error | 採用（実装・検証した — [検証](../sketch/2026-11-06-spec-suite-root-bare-gomi-verification.md)） |
| [spec-suite-root-bare-side-files](2026-11-06-spec-suite-root-bare-side-files.md) | A bare side file at the spec-suite root is a load error | 採用（実装・検証した — [検証](../sketch/2026-11-06-spec-suite-root-bare-side-files-verification.md)） |
| [tree-sitter-gom-grammar](2026-11-06-tree-sitter-gom-grammar.md) | tree-sitter grammar for Gom (tree-sitter-gom/) | 採用（実装・検証した — editor 向けの決定で spec.md / design.md の更新対象はなし） |
| [gomtest-flat-tests-golden](2026-11-08-gomtest-flat-tests-golden.md) | Flat golden cases pin their `tests` output to `<name>_test.golden.go` | 採用（実装・検証した — [検証](../sketch/2026-11-08-gomtest-flat-tests-golden-verification.md)） |
| [stdlib-gomi-type-members](2026-11-08-stdlib-gomi-type-members.md) | Stdlib `.gomi` type members register like imported-package ones | 採用（実装・検証した — [検証](../sketch/2026-11-08-stdlib-gomi-type-members-verification.md)） |
| [byte-type](2026-11-17-byte-type.md) | `byte`/`uint8` → `Byte` を組み込み型として公開する | draft |
| [cli-gotool-invocation](2026-11-17-cli-gotool-invocation.md) | go tool の実起動は `gom build -go`（CLI 面） | 採用 |
| [func-interop](2026-11-17-func-interop.md) | Gom の関数値を Go の func 型として渡す(typed adapter `Go.funcN`)（一部を [nary-go-results](2026-11-18-nary-go-results.md) で置き換え） | draft |
| [lsp-gotool-invocation](2026-11-17-lsp-gotool-invocation.md) | `gom lsp` の go-tool 診断は opt-in フラグ + per-change 同期起動（[lsp-withdrawn](2026-11-19-lsp-withdrawn.md) で置き換え） | 採用 |
| [named-int-arith](2026-11-17-named-int-arith.md) | Named Go 整数型の算術・比較（`30 * time.Second` が `Duration` を生む） | accepted |
| [sourcemap-repin](2026-11-17-sourcemap-repin.md) | 生成行ごとの `//line` 再置き（per-line re-pin）で drift を消す | accepted |
| [struct-construction](2026-11-17-struct-construction.md) | Go struct の構築・書き込みは Go 側の factory 関数に限る | 採用 |
| [structural-constraints](2026-11-17-structural-constraints.md) | Go ジェネリック関数の構造制約（`~[]E`・`~map[K]V`・基本型 union）を公開する | 採用 |
| [build-vet-flag](2026-11-18-build-vet-flag.md) | `gom build -vet` — `go vet` の実起動経路 | 採用 |
| [concat-extern](2026-11-18-concat-extern.md) | concat を @extern buffer loop 化する | 採用（wave19 lane 3 で実装。根拠: [sketch](../sketch/2026-11-18-concat-buffer-impl.md)） |
| [cons-buffer-array-extern-impl](2026-11-18-cons-buffer-array-extern-impl.md) | Cons 構築の buffer 化: `Array` 操作面 + `@extern fn` extern-impl 機構（一部を [concat-extern](2026-11-18-concat-extern.md)、[array-make-init](2026-11-21-array-make-init.md) で置き換え） | 採用（prototype 検証済み — docs/sketch/2026-11-18-cons-buffer-verification.md） |
| [cons-recursion-specialization](2026-11-18-cons-recursion-specialization.md) | lower の cons-recursion 特殊化: match-cons 蓄積形を buffer loop に変換する | 採択 |
| [ctor-typeargs-authoritative](2026-11-18-ctor-typeargs-authoritative.md) | `CtorApp`/`CtorRef` の `TypeArgs` は optional-but-authoritative（[ctor-typeargs-removed](2026-11-19-ctor-typeargs-removed.md) で置き換え） | 採用（wave21 lane 1 で実装・検証した — `TestCtorTypeArgs` が合法・違反の両形を pin。[検証](../sketch/2026-11-18-ctor-typeargs-verify.md)） |
| [external-gom-imports](2026-11-18-external-gom-imports.md) | 外部モジュールの Gom パッケージの import | 採用 |
| [flat-fn-params](2026-11-18-flat-fn-params.md) | >=2 本矢印の宣言パラメータは flat 表現（呼出側 uncurry） | 採用（wave20 lane 2 で実装・検証した — ベンチと生成コード差分は [sketch/2026-11-18-flat-fn-params-verify.md](../sketch/2026-11-18-flat-fn-params-verify.md)、全ゲート緑） |
| [fn-interop](2026-11-18-fn-interop.md) | `Go.FuncN` 値を Gom 側から適用する(逆変換 `Go.fnN`) | 採用（実装・検証した — `Go.fn2`/`fn0`/`fn1` の変換+呼出、int/int64 境界、`func() error` と `func(A) (T, error)` の `Result` materialize が `gom check`/`build`→`go build`→実行まで通る。testdata/spec/ok_go_fn_adapter・E0510_go_fn_{arity,non_fn}、testdata/golden/go_fn_adapter で固定。spec.md §8.8 へ反映済み） |
| [golist-export-cache](2026-11-18-golist-export-cache.md) | `go list -export` の process 越し file cache | 採用（実装・検証した — `TestExportCacheSecondLoaderSkipsGoList`（2 台目の Loader は `go list` 0 回）・`TestExportCacheSourceEditInvalidates`（ソース編集で invalidation）・`TestExportCacheDisabled`（NOCACHE 素通り）。実測: `gom check` で `go list` 3 回 ~253ms → cache hit 時 ~7ms に） |
| [gom-run](2026-11-18-gom-run.md) | `gom run` サブコマンド: go build + temp バイナリ実行（一部を [module-external-run-init](2026-11-27-module-external-run-init.md)、[runtime-panic-position-display](2026-12-03-runtime-panic-position-display.md) で置き換え） | 採択 |
| [gomi-poly-let](2026-11-18-gomi-poly-let.md) | .gomi の多相 let | 採用 |
| [incremental-build-cache](2026-11-18-incremental-build-cache.md) | インクリメンタルビルドキャッシュ（[build-cache-line-layout-fingerprint](2026-12-06-build-cache-line-layout-fingerprint.md) で置き換え） | 採用 |
| [lint-callee-alias](2026-11-18-lint-callee-alias.md) | lint の callee 照合は let の値エイリアスを辿る | 採用 |
| [list-view](2026-11-18-list-view.md) | List 由来の読み取り専用 View 型 | 採用 |
| [nary-go-results](2026-11-18-nary-go-results.md) | N-ary Go 結果（3 個以上）の写像 — Tuple および `Result (Tuple) GoError` | 採用（wave20 lane 1 で実装・検証した — `testdata/goiface/nary.go` のフィクスチャと `testdata/golden/nary_results.gom` が全経路の生成コードを pin する） |
| [parallel-dir-compile](2026-11-18-parallel-dir-compile.md) | dir グループの並列コンパイルと Loader の共有境界 | 採用 |
| [stdlib-conv-placement](2026-11-18-stdlib-conv-placement.md) | stdlib 変換関数の配置 — 下層モジュール名・上層パッケージ実装 | 採用（wave21 lane 2 で実装・検証した — spec fixture・golden・ |
| [ad-hoc-poly-dict-passing](2026-11-19-ad-hoc-poly-dict-passing.md) | 型クラス相当の抽象は明示的辞書渡しで書く | adopted |
| [ctor-typeargs-removed](2026-11-19-ctor-typeargs-removed.md) | `CtorApp`/`CtorRef` の `TypeArgs` を廃止し `Typ` の `Con.Args` を唯一の正にする | 採用（wave24 lane A で実装） |
| [deriving-declined](2026-11-19-deriving-declined.md) | deriving（コンパイラ mint の辞書生成）— `Ord` のための導入は見送り | adopted |
| [errors-as-nested-ptr-lint](2026-11-19-errors-as-nested-ptr-lint.md) | `errors.As` target の `Ptr (Ptr E)` — 証明可能な要素側違反を W0502 に足す | 採用（wave22 prompts で podhmo 採択済み。実装・検証した — spec.md §8.4 と fixture を更新済み） |
| [flat-partial-eval](2026-11-19-flat-partial-eval.md) | flat 宣言パラメータの部分適用 — eval 側を遅延させて divergence を消す | 採用（wave22 prompts で podhmo 採択済み。実装・検証した — `TestEagerFnChunkTiming` を新仕様に更新、spec.md §1.3 の注記を解消） |
| [lambda-param-annotation](2026-11-19-lambda-param-annotation.md) | ラムダパラメータの `(x: T)` 型注釈 | adopted |
| [lsp-withdrawn](2026-11-19-lsp-withdrawn.md) | LSP は未対応に戻す — `gom lsp` と `internal/lsp` を除去 | adopted |
| [noncons-accum-policy](2026-11-19-noncons-accum-policy.md) | 非 cons 蓄積 quadratic の救済方針: β 誘導 + γ 警告 lint、α/δ は先送り | adopted（podhmo 採択 2026-11-19 —「検出の実装を実験してみるというのはあっても良いかもな。warningとか出ると良い。迂闊でもマシになるコードを目指したい」「コンパイル時じゃなくても良い。vet的なものでも良い」「実装が手軽な方で良い。実装箇所に制限は設けない」「α は今は未対応で良いかな」） |
| [ptr-meta-defer](2026-11-19-ptr-meta-defer.md) | メンバー選択の遅延を「受け手に未解決メタを含む型」まで拡張（`Ptr ?m`） | adopted |
| [ref-members](2026-11-19-ref-members.md) | `Ref a` のメンバー面: `Ref.new`/`get`/`set`（rt-backed builtin module）（一部を [ref-as-ptr](2026-12-17-ref-as-ptr.md) で置き換え） | 採用 |
| [reserved-name-escape](2026-11-19-reserved-name-escape.md) | トップレベル宣言の `init`/`main` 予約名は codegen で `_` 退避 | adopted |
| [stdlib-cmp-module](2026-11-19-stdlib-cmp-module.md) | stdlib に Eq/Ord 辞書を取る cmp モジュールを追加する | adopted |
| [struct-construction-options](2026-11-19-struct-construction-options.md) | Go struct 構築機構の選択肢の固定（採否は未決） | draft（採否は部分決着: (b) 採用・(a) 先延ばし — |
| [struct-field-write](2026-11-19-struct-field-write.md) | Go struct の構築は `Ptr` 経由の field 書き込みを採用（composite literal は先延ばし） | adopted |
| [array-make-init](2026-11-21-array-make-init.md) | `Array.make` は初期値を必須引数にする | 採用（実装・検証した — `Array.make n init` が `[]A` に n 個の init コピーを emit し、`Array (Option T)` も `None` で初期化できる。stdlib/list の利用と testdata/spec/ok_array_ops を機械移行済み。spec.md §8.3 へ反映済み） |
| [go-iface-impl](2026-11-21-go-iface-impl.md) | Gom record が Go interface を実装する宣言 — 設計 | adopted（2026-11-22 podhmo 採択 — wave30 lane C で実装済み） |
| [named-func-types](2026-11-21-named-func-types.md) | named func 型(`context.CancelFunc` など)を `Go.FuncN` として読む | 採用（実装・検証した — testdata/spec/ok_go_named_fn・E0507_go_named_fn_conv・E0510_go_named_fn_method、testdata/golden/go_named_fn で固定。spec.md §8.8 へ反映済み） |
| [record-single-field-defined-type](2026-11-21-record-single-field-defined-type.md) | 1 フィールド record を Go の defined type として emit する | 採用 |
| [record-spread-arg](2026-11-21-record-spread-arg.md) | record の spread 引数 `f ~..opts` | 採用 |
| [scoped-cleanup](2026-11-21-scoped-cleanup.md) | defer 相当: 明示的スコープハンドルによる cleanup 登録（案） | 採用（SC-1 で実装・検証した — [sketch](../sketch/2026-11-21-defer-survey.md)。SC-2 / SC-3 は TODO） |
| [shared-go-type-ptr-lint](2026-11-21-shared-go-type-ptr-lint.md) | 共有前提の Go 型を指す `Ptr` は可変共有 lint の対象外 | 採用（実装・検証した — testdata/spec/ok_shared_go_ptr で固定。spec.md §10 へ反映済み） |
| [type-alias-adopt](2026-11-21-type-alias-adopt.md) | 型エイリアス構文 `type alias X = T` の採用 | 採用 |
| [type-alias-syntax](2026-11-21-type-alias-syntax.md) | `type X = T` エイリアス構文 — 採否の推薦（[type-alias-adopt](2026-11-21-type-alias-adopt.md) で置き換え） | Superseded — [2026-11-21-type-alias-adopt](2026-11-21-type-alias-adopt.md) |
| [e0404-gom-call-domain](2026-11-22-e0404-gom-call-domain.md) | E0404 は Go 呼出し専用とし、E0401 に未適用ラベルの文言を載せる | 採用・実装済み（wave32 lane B、[round](../sketch/2026-11-22-wave32-round.md)。2026-12-05 棚卸しで再確認） |
| [imported-record-literal](2026-11-22-imported-record-literal.md) | 未注釈 record リテラルと import 先 record — 既に解決済み、曖昧候補集合は現状維持 | 採択（2026-11-22 wave32 prompts インタビュー — 案 A 現状維持） |
| [sc3-native-defer](2026-11-22-sc3-native-defer.md) | SC-3: `Scope` 登録を native Go `defer` へ lowering | adopted |
| [scope-escape-check](2026-11-22-scope-escape-check.md) | Scope 値の脱出の静的検査（SC-2） | 採用（実装・検証済み — `gom check` が E0419 を出す） |
| [strict-mode](2026-11-22-strict-mode.md) | `--strict` / 診断フィルタ — 調査と採否 | adopted（2026-11-22 調査結果 — wave30 lane D） |
| [bit-operators](2026-11-23-bit-operators.md) | ビット演算子の提供形 — 三重字演算子 `&&&` `\|\|\|` `^^^` `<<<` `>>>` | 採択（2026-11-24 wave38 インタビュー。実装は wave38 lane B） |
| [emit-name-collision-check](2026-11-23-emit-name-collision-check.md) | emit 名衝突は codegen 台帳で検出し W0601/W0602 で警告する（一部を [verbatim-dup-error](2026-11-23-verbatim-dup-error.md) で置き換え） | adopted（verbatim 二重請求の警告化は [verbatim-dup-error](2026-11-23-verbatim-dup-error.md) に supersede — wave36 lane A でエラー E0608 + 出力 withhold へ変更。suffix 追い出し W0602 と検出器の形はこの決定のまま） |
| [extern-let-embed](2026-11-23-extern-let-embed.md) | `@extern let` と `//gom:embed` の提供形 | verified（実装済み — spec §8.10） |
| [go-abi-stability](2026-11-23-go-abi-stability.md) | 生成 Go の API 安定方針（Go ABI） | 採択（案 B、2026-11-23 wave35 開始前インタビュー） |
| [gomi-monomorphic](2026-11-23-gomi-monomorphic.md) | `.gomi` が実装より単相の場合の許容 | 採択（案 B — 厳格一致維持、明示的な単相ラッパ） |
| [goslice-gom-elem](2026-11-23-goslice-gom-elem.md) | `Go.Slice`/`Go.Map` 要素に Gom 宣言型 — `~` 制約の Gom 側一致 | 採択（2026-11-24 wave38 インタビュー。実装は wave38 lane D） |
| [labeled-arg-relaxation](2026-11-23-labeled-arg-relaxation.md) | ラベル付き引数の制限緩和の調査 | adopted |
| [labeled-run-order-equality](2026-11-23-labeled-run-order-equality.md) | ラベル付き引数の並びは型同値で宣言順に比較する | adopted |
| [local-let-polymorphism](2026-11-23-local-let-polymorphism.md) | ローカル let の多相化 | 採択（案 A、2026-11-23 wave35 開始前インタビュー） |
| [nil-spelling](2026-11-23-nil-spelling.md) | nil の綴り — `Go.nil` ユニバーサル builtin | 実装済み（2026-11-24 wave38 lane C） |
| [pipe-try-wording](2026-11-23-pipe-try-wording.md) | `\|?>` 自動ラップの文言カスタマイズ | 採択（案 C — 現状維持 + 回避経路の文書化） |
| [result-taint-gomi-export](2026-11-23-result-taint-gomi-export.md) | result-taint flag + .gomi export（案 B 拡張） | adopted |
| [scope-cleanup-extension](2026-11-23-scope-cleanup-extension.md) | scoped cleanup 拡張: エラー合流の一般化と取得+登録糖衣（案） | 採択（案 D、2026-11-23 wave35 開始前インタビュー） |
| [scope-result-leak](2026-11-23-scope-result-leak.md) | 結果経由の Scope リーク（non-escaping 引数の生産物がクロージャを運ぶ） | 採択（案 A — 案 B への拡張余地あり、wave34 lane A で実装） |
| [user-mutable-structures](2026-11-23-user-mutable-structures.md) | ユーザー宣言の可変構造 | 採用（調査の結果、宣言型の推移展開は実装済みと判明。残る隙間は「実装が見えない宣言型」— extern 裏付け型と abstract export で不透明化した Gom パッケージ型 — `.gomi` の `//gom:mutable` directive を採択） |
| [verbatim-dup-error](2026-11-23-verbatim-dup-error.md) | emit 名の verbatim 二重請求はエラー E0608 で出力を withhold する | adopted |
| [display-composite-gomshow](2026-11-24-display-composite-gomshow.md) | production の `display`/文字列補間は `gomShowN` 機構を再利用する | 採用 |
| [go-any-extraction](2026-11-24-go-any-extraction.md) | `Go.Any` からの取り出し — comma-ok の `Option` 返りを唯一の面とする | 採択（wave39 lane A として実施） |
| [goany-arg-passthrough](2026-11-24-goany-arg-passthrough.md) | `any` 引数位置の Go 型の値は `any(x)` に box せず素通しする | adopted |
| [goimport-subprocess-batching](2026-11-24-goimport-subprocess-batching.md) | `go list -export` の prefetch 一括化と key/srcStat の memoize | 採用（実装・検証した — `TestPrefetchBatchesGoList`（2 import の miss が `go list` 1 回で温まる）。実測: `gom check` on sandbox/selfish で cold 0.86s → 0.17s、warm 0.11s → 0.05s） |
| [gom-list-external](2026-11-24-gom-list-external.md) | `gom list -external` — 外部 Gom パッケージの列挙 | 採用（wave41 lane C で実装） |
| [gom-list-external-vendor](2026-11-24-gom-list-external-vendor.md) | `gom list -external` — vendor mode の列挙 | 採用（wave42 lane D で実装） |
| [literal-declared-assignable](2026-11-24-literal-declared-assignable.md) | 数値リテラルの宣言型への代入可能性（一部を [scalar-literal-declared](2026-11-24-scalar-literal-declared.md) で置き換え） | adopted |
| [match-type-test-arms](2026-11-24-match-type-test-arms.md) | `Go.Any` への `match` 型テスト腕 — `p : T` 腕 + `_` 必須 | 採択（wave40 lane B、2026-11-24） |
| [method-emit-name-verbatim](2026-11-24-method-emit-name-verbatim.md) | `@method(GoName)` — verbatim emit name for Go interface methods（一部を [lowercase-go-method-emit](2026-12-30-lowercase-go-method-emit.md) で置き換え） | 採用（実装・検証した — wave38 lane G） |
| [multiline-application](2026-11-24-multiline-application.md) | 複数行のカリー適用 — NL-2 は変えず、`\|>` か `( )` で括る | 採用（wave44 lane G で調査・採択） |
| [onefield-record-tilde](2026-11-24-onefield-record-tilde.md) | 1 フィールド record の `~` 制約受理 — defined type の underlying 一致 | 採択（wave40 lane D の調査結果。実装は wave41 lane A） |
| [partial-app-pin-params](2026-11-24-partial-app-pin-params.md) | 部分適用の残余パラメータも want に向けて pin する | 採用 |
| [partial-application-lint](2026-11-24-partial-application-lint.md) | 部分適用の握り潰し — `ignore` / `_` 束縛で捨てられた関数値を警告する | 採択（wave40 lane A、2026-11-24） |
| [record-field-struct-tag](2026-11-24-record-field-struct-tag.md) | record フィールドの Go struct tag — フィールド行の verbatim バッククォートタグ | draft（wave39 lane B として実施） |
| [scalar-literal-declared](2026-11-24-scalar-literal-declared.md) | String / Char / Bool リテラルの宣言型への代入可能性 | adopted |
| [sum-comparable-panic](2026-11-24-sum-comparable-panic.md) | sum 型の `comparable` 制約 — interface 表現の実行時 panic 面 | 採択（wave40 lane E の調査結果。実装は wave41 lane B） |
| [wide-tuple-anon-struct](2026-11-24-wide-tuple-anon-struct.md) | 8 要素超の spelled tuple — 匿名 struct で emit | 採用（wave43 lane A で実装） |
| [eval-float32-width-aware](2026-11-25-eval-float32-width-aware.md) | eval の float 値を幅正規化する（float32 対応） | 採用 |
| [go-named-scalar-display](2026-11-25-go-named-scalar-display.md) | named Go scalar の表示は underlying scalar に揃える | 採用 |
| [gom-info-stdlib-inspection](2026-11-25-gom-info-stdlib-inspection.md) | `gom info` の stdlib 短名 inspection | 採用 |
| [gomi-extern-directive-carry](2026-11-25-gomi-extern-directive-carry.md) | extern メンバの escape directive は `.gomi` 再生成で引き継ぐ | 採用 |
| [method-iface-width-exact](2026-11-25-method-iface-width-exact.md) | @method の interface 適合判定を raw 幅で行う | 採用 |
| [nary-result-ptr-verbatim](2026-11-25-nary-result-ptr-verbatim.md) | n-ary Result の pointer payload は verbatim のまま — Option は後包みか extern で選ぶ | 採用 |
| [splice-display-type-driven](2026-11-25-splice-display-type-driven.md) | splice 表示は静的型駆動 — scalar 束縛の宣言型も record 形で描く | 採用 |
| [test-snapshots-go-cmp](2026-11-25-test-snapshots-go-cmp.md) | テストスナップショットと go-cmp 差分 | 採用 |
| [type-erased-runtime-display](2026-11-25-type-erased-runtime-display.md) | type-erased composite 表示は runtime representation canonical にする | 採用 |
| [uint-first-class](2026-11-25-uint-first-class.md) | `Uint` / `Uint64` を第一級整数型にする | 採用 |
| [write-failure-e0003](2026-11-25-write-failure-e0003.md) | write 失敗は E0003 診断（exit 2 → 1） | 採用 |
| [writeoperand-type-driven](2026-11-25-writeoperand-type-driven.md) | nested operand の括弧判定は静的型駆動にする | 採用 |
| [gomi-abstract-private-carry](2026-11-26-gomi-abstract-private-carry.md) | `.gomi` の abstract / private 意図は directive で再生成に引き継ぐ（[gom-info-new-helper-private-default](2026-11-29-gom-info-new-helper-private-default.md)、[gomi-legacy-directive-retire](2027-01-02-gomi-legacy-directive-retire.md) で置き換え） | 採用 |
| [module-local-transitive-emit](2026-11-26-module-local-transitive-emit.md) | `gom build` / `gom run` は module-local の `.gom` dependency を推移的に emit する（一部を [gom-run-file-input-package-unit](2027-01-02-gom-run-file-input-package-unit.md) で置き換え） | 採用（prototype 検証済み） |
| [string-byte-surface](2026-11-26-string-byte-surface.md) | 文字列操作は stdlib package の byte 面に置く | 採用（prototype 検証済み） |
| [agent-skill-tool-inventory](2026-11-27-agent-skill-tool-inventory.md) | agent skill の inventory はツール問い合わせへ寄せる | 採用 |
| [callback-result-record-propagation](2026-11-27-callback-result-record-propagation.md) | callback result への record expectation propagation | 採用（実装・検証した — [検証](../sketch/2026-11-27-wave53-lane-a-callback-record-verify.md)） |
| [continuation-line-diagnostics](2026-11-27-continuation-line-diagnostics.md) | 継続行らしき字下げ行の誤パース診断 | 採用（実装・検証した — [検証](../sketch/2026-11-28-wave55-lane-b-continuation-hint-verify.md)） |
| [diagnostic-coverage-positive-assertions](2026-11-27-diagnostic-coverage-positive-assertions.md) | 診断 coverage positive assertion 規約 | 採用（実装・検証した — [検証](../sketch/2026-11-27-wave52-lane-c-positive-assertions-verify.md)） |
| [diagnostic-direction-e0204-e0704-e0503](2026-11-27-diagnostic-direction-e0204-e0704-e0503.md) | E0204/E0704/E0503 の診断方向 | 採用（実装・検証した — [検証](../sketch/2026-11-27-wave52-lane-e-diagnostics-verify.md)） |
| [diagnostic-labels-details](2026-11-27-diagnostic-labels-details.md) | diagnostic labels/details wire | 採用（実装・検証した — [検証](../sketch/2026-11-27-wave50-lane-c-diagnostic-wire-verify.md)） |
| [diagnostic-ux-next-step](2026-11-27-diagnostic-ux-next-step.md) | 診断 UX の次段実装候補 | 採用（実装・検証した — [検証](../sketch/2026-11-28-wave55-lane-c-provenance-verify.md)） |
| [dmmf-boundary-guide](2026-11-27-dmmf-boundary-guide.md) | DMMF boundary guide | 採用（文書化 — [guide](../ja/dmmf-boundary-guide.md)） |
| [e0301-text-missing-patterns](2026-11-27-e0301-text-missing-patterns.md) | E0301 の text 出力へ不足パターンを出す（一部を [diagnostic-labels-details](2026-11-27-diagnostic-labels-details.md) で置き換え） | 採用（実装・検証した — [検証](../sketch/2026-11-27-wave49-lane-d-e0301-text-verify.md)） |
| [init-failure-atomicity](2026-11-27-init-failure-atomicity.md) | `gom init` の failure atomicity | 採用（実装・検証した — [検証](../sketch/2026-11-27-wave53-lane-b-init-atomicity-verify.md)） |
| [init-standalone-checksum](2026-11-27-init-standalone-checksum.md) | `gom init` の standalone checksum | 採用（実装・検証した — [検証](../sketch/2026-11-27-wave52-lane-b-init-checksum-verify.md)） |
| [labeled-lambda-record-seeding](2026-11-27-labeled-lambda-record-seeding.md) | labeled lambda の record seeding / structural record | 採用（label-erased seeding を実装・検証した。structural record は不採用） |
| [logical-shortcircuit-lowering](2026-11-27-logical-shortcircuit-lowering.md) | `&&` / `\|\|` は短絡評価し、complex な右辺は Core IR の分岐へ閉じ込める | 採用（実装・検証した — [検証](../sketch/2026-11-27-wave49-lane-a-shortcircuit-verify.md)） |
| [match-nested-narrowing](2026-11-27-match-nested-narrowing.md) | nested match の same-scrutinee narrowing | 採用（実装・検証した — [検証](../sketch/2026-11-27-wave51-lane-b-match-narrowing-verify.md)） |
| [module-external-run-init](2026-11-27-module-external-run-init.md) | module 外 `gom run` / `gom init`（一部を [init-standalone-checksum](2026-11-27-init-standalone-checksum.md) で置き換え） | 採用（prototype 検証済み） |
| [record-ambiguity-secondary-mismatch](2026-11-27-record-ambiguity-secondary-mismatch.md) | record 未解決時の二次 mismatch suppression | 採用（実装・検証した — [検証](../sketch/2026-11-28-wave55-lane-a-quiet-recovery-verify.md)） |
| [record-contextual-inference](2026-11-27-record-contextual-inference.md) | record literal の文脈推論（一部を [labeled-lambda-record-seeding](2026-11-27-labeled-lambda-record-seeding.md) で置き換え） | 採用（実装・検証した — [検証](../sketch/2026-11-27-wave50-lane-e-record-context-verify.md)、[pipe recovery 検証](../sketch/2026-11-27-wave51-lane-d-record-pipe-verify.md)） |
| [record-type-prefixed-literal](2026-11-27-record-type-prefixed-literal.md) | record 型名前置 literal | 採用（実装・検証した — [検証](../sketch/2026-11-27-wave49-lane-b-record-type-literal-verify.md)） |
| [stdlib-result-traverse](2026-11-27-stdlib-result-traverse.md) | stdlib の Result traverse helpers — sequence / traverse_result | 採用（実装・検証した — [検証](../sketch/2026-11-27-wave49-lane-c-result-traverse-verify.md)） |
| [bare-constructor-shadowing](2026-11-28-bare-constructor-shadowing.md) | bare constructor typo candidate の owner shadowing filter | 採用・実装済み（wave60 lane B） |
| [dependency-gomi-diagnostic-path](2026-11-28-dependency-gomi-diagnostic-path.md) | dependency `.gomi` diagnostic path: module-relative 化は採用しない | 採用（現行の host path を維持） |
| [diagnostic-details-and-snippets](2026-11-28-diagnostic-details-and-snippets.md) | diagnostic details 昇格と近接 snippet 統合の扱い | 採用（調査済み・いずれも汎用機構は見送り） |
| [e0201-bare-name-typo-candidates](2026-11-28-e0201-bare-name-typo-candidates.md) | E0201 typo 候補の第二段: bare value name を優先する | 採用（wave57 lane B で実装済み） |
| [e0201-ctor-fallback-candidates](2026-11-28-e0201-ctor-fallback-candidates.md) | E0201 constructor fallback typo candidates | 採用・実装済み（wave59 lane B） |
| [e0201-member-typo-candidates](2026-11-28-e0201-member-typo-candidates.md) | E0201 module member typo 候補表示 | 採用（実装・検証した — [検証](../sketch/2026-11-28-wave56-lane-b-member-typo-verify.md)） |
| [e0201-member-typo-kind-policy](2026-11-28-e0201-member-typo-kind-policy.md) | E0201 member typo 候補の参照位置 kind policy | 採用（wave57 lane C で実装済み） |
| [e0201-unimported-stdlib-candidates](2026-11-28-e0201-unimported-stdlib-candidates.md) | E0201 未 import Gom stdlib module 候補: 限定的に採用する | 採用（wave58 lane A で実装） |
| [e0401-call-argument-provenance](2026-11-28-e0401-call-argument-provenance.md) | E0401 call argument provenance | 採用・実装済み（wave59 lane C） |
| [e0401-provenance-expansion](2026-11-28-e0401-provenance-expansion.md) | E0401 expected type provenance の拡張範囲 | 採用（wave57 lane A で実装済み） |
| [goroutine-panic-reporting-policy](2026-11-28-goroutine-panic-reporting-policy.md) | goroutine panic reporting policy: observer-only で採用する | 採用・実装済み（wave59 lane A） |
| [import-addition-safe-fix](2026-11-28-import-addition-safe-fix.md) | import 追加 safe fix | 採用・実装済み（wave62 lane A） |
| [record-ambiguity-candidates](2026-11-28-record-ambiguity-candidates.md) | ambiguous record literal の候補表示 | 採用（実装・検証した — [検証](../sketch/2026-11-28-wave56-lane-a-record-candidates-verify.md)） |
| [compile-fuzz-oracle-boundary](2026-11-29-compile-fuzz-oracle-boundary.md) | compile fuzz oracle の package / `@extern` 境界 | 採用 |
| [diagnostic-text-sanitization](2026-11-29-diagnostic-text-sanitization.md) | diagnostic free text の terminal control sanitization | 採用（DIAG-4 として実装済み） |
| [e0401-generic-record-field-provenance](2026-11-29-e0401-generic-record-field-provenance.md) | generic record field の E0401 provenance | 不採用（現時点。複合 provenance は将来の条件付き方向） |
| [examples-remaining-freshness](2026-11-29-examples-remaining-freshness.md) | examples の残 freshness audit と modernization 境界 | 採用 |
| [extern-backing-validation-boundary](2026-11-29-extern-backing-validation-boundary.md) | `@extern` backing validation boundary | 採用 |
| [generated-code-bench-pairs](2026-11-29-generated-code-bench-pairs.md) | generated code benchmark pair を bench/ に置く | 採用 |
| [generated-code-next-benchmark-workload](2026-11-29-generated-code-next-benchmark-workload.md) | generated code benchmark の次 workload は match constructor matrix | 採用 |
| [generated-go-placement-boundary](2026-11-29-generated-go-placement-boundary.md) | generated `.go` placement / ephemeral build 境界 | 採用 |
| [gom-info-new-helper-private-default](2026-11-29-gom-info-new-helper-private-default.md) | `gom info` 再生成の新規 lowercase value は private default にする（一部を [gomi-positive-only-regeneration](2026-12-17-gomi-positive-only-regeneration.md) で置き換え） | 採用 |
| [runtime-value-shape](2026-11-29-runtime-value-shape.md) | 値表示・幅丸め・structural equality を rt.Shape へ集約する | 採用 |
| [tutorial-examples-freshness](2026-11-29-tutorial-examples-freshness.md) | tutorial/examples freshness audit と更新方針 | 採用（監査済み・wave61 lane A–E として採択済み） |
| [tutorial-html-generation](2026-11-29-tutorial-html-generation.md) | tutorial HTML 化は small Go generator 方式にする | 採用 |
| [case-based-visibility-not-adopted](2026-11-30-case-based-visibility-not-adopted.md) | Go 式 case-based visibility は Gom の値名へ導入しない | 採用 |
| [d3-d4-split-boundary](2026-11-30-d3-d4-split-boundary.md) | D-3 README 最終化と D-4 module 配置整理の分割境界 | 採用 |
| [dist-guide-and-builtin-index](2026-11-30-dist-guide-and-builtin-index.md) | 配布版 guide は binary embedded resource、compiler-registered 索引は `gom info` に置く | 採用 |
| [gom-info-canonical-formatting](2026-11-30-gom-info-canonical-formatting.md) | `gom info` の `.gomi` 出力は `gom fmt` の canonical form に合わせる | 採用 |
| [gom-info-default-scope-unchanged](2026-11-30-gom-info-default-scope-unchanged.md) | `gom info` の新規 member private default は lowercase 単一名 value に限定したままにする（一部を [gomi-positive-only-regeneration](2026-12-17-gomi-positive-only-regeneration.md) で置き換え） | 採用 |
| [gomi-type-export-visibility](2026-11-30-gomi-type-export-visibility.md) | `.gomi` 未記載の型は generated Go でも package-private にする（一部を [gomi-positive-only-regeneration](2026-12-17-gomi-positive-only-regeneration.md) で置き換え） | 採用（方針決定。実装は後続 lane） |
| [guide-dist-split](2026-11-30-guide-dist-split.md) | gom-agent-guide の配布対象と repo 専用記述の分離 | 採用 |
| [invalid-variant-lazy-error](2026-11-30-invalid-variant-lazy-error.md) | invalid variant panic は遅延 format の error 値にする | 採用 |
| [local-toolchain-bootstrap](2026-11-30-local-toolchain-bootstrap.md) | local development binary の toolchain bootstrap は source checkout replace にする | 採用（prototype 検証済み） |
| [metadata-attribute-directive-boundary](2026-11-30-metadata-attribute-directive-boundary.md) | `@`-attribute と `//gom:` directive の選択基準 | 採用 |
| [module-layout-example-placement](2026-11-30-module-layout-example-placement.md) | module boundary example は examples に project-template 型で置く（一部を [v010-project-template-and-module-layout](2026-12-02-v010-project-template-and-module-layout.md) で置き換え） | 採用 |
| [module-publish-workflow-boundary](2026-11-30-module-publish-workflow-boundary.md) | module publish workflow は Go module proxy 前提の versioned dependency にする（[generated-line-path-stability](2026-12-05-generated-line-path-stability.md) で置き換え） | 採用 |
| [panic-capture-boundary-adapter](2026-11-30-panic-capture-boundary-adapter.md) | panic capture boundary adapter は project-local `@extern` を正とし、`Go.funcN` は広げない | 採用 |
| [toolchain-release-preparation](2026-11-30-toolchain-release-preparation.md) | 初回 toolchain release は手動 runbook + 既存 CI freshness gate で行う | 採用 |
| [tutorial-pages-deployment](2026-11-30-tutorial-pages-deployment.md) | tutorial HTML は GitHub Pages artifact deploy で公開する（一部を [tutorial-pages-nested-url](2026-11-30-tutorial-pages-nested-url.md) で置き換え） | 採用 |
| [tutorial-pages-nested-url](2026-11-30-tutorial-pages-nested-url.md) | tutorial HTML は `/` landing と `/tutorial/` 配下へ分ける | 採用 |
| [unknown-gom-directive-diagnostics](2026-11-30-unknown-gom-directive-diagnostics.md) | unknown `//gom:` directive の診断方針 | 採用 |
| [why-idiomatic-separation](2026-11-30-why-idiomatic-separation.md) | why Gom と idiomatic-gom の責務分離 | 採用 |
| [any-partial-application-lint](2026-12-01-any-partial-application-lint.md) | `any` 引数経由で Go へ渡る関数値の partial application lint | 採用 |
| [docs-only-ci-lightweight](2026-12-01-docs-only-ci-lightweight.md) | docs-only PR では generated docs sync だけの軽量 CI を走らせる | 採用 |
| [error-wrapping-ergonomics](2026-12-01-error-wrapping-ergonomics.md) | 汎用 error wrapping ergonomics | 採用 |
| [explain-fragment-examples](2026-12-01-explain-fragment-examples.md) | `gom explain` fragment exampleの検証方針 | 採用 |
| [go-func-generic-nary-nilable-payload](2026-12-01-go-func-generic-nary-nilable-payload.md) | generic N-ary result payload も interface payload の `Option` 落ちを拒否する | 採用（prototype 検証済み） |
| [go-func-generic-nilable-payload](2026-12-01-go-func-generic-nilable-payload.md) | generic `Go.FuncN` inference は interface payload の `Option` 落ちを拒否する | 採用（prototype 検証済み） |
| [goimport-cold-export-data-cost](2026-12-01-goimport-cold-export-data-cost.md) | goimport の cold export-data compile cost は Go build cache へ委ねる | 採用 |
| [gom-ide-vertical-slice](2026-12-01-gom-ide-vertical-slice.md) | `gom ide hover/peek-def` exact-position vertical slice（一部を [gom-inspect-command-name](2026-12-03-gom-inspect-command-name.md) で置き換え） | 採用 |
| [instantiated-go-methodset-oracle](2026-12-01-instantiated-go-methodset-oracle.md) | instantiated named Go type の method-set は go/types instantiation で判定し、不明と反証を分ける（一部を [go-generic-named-use](2026-12-29-go-generic-named-use.md) で置き換え） | 採用（prototype 検証済み） |
| [open-questions-archive-sweep](2026-12-01-open-questions-archive-sweep.md) | resolved open questions は archive へ移し live 台帳を未決だけにする | 採用 |
| [postinstantiation-nilable-payload-validation](2026-12-01-postinstantiation-nilable-payload-validation.md) | post-instantiation nilable payload validation | 採用 |
| [stack-error-ergonomics](2026-12-01-stack-error-ergonomics.md) | stack を持つ error 値生成は stdlib helper ではなく extern recipe を案内する | 採用（prototype 検証済み） |
| [type-test-gom-methodset-oracle](2026-12-01-type-test-gom-methodset-oracle.md) | declared Gom type の type-test implementability は一元化した method-set oracle で判定する | 採用（prototype 検証済み） |
| [generated-code-benchmark-methodology](2026-12-02-generated-code-benchmark-methodology.md) | generated code benchmark methodologyはnoise-firstで安定化する | 採用 |
| [go-func-container-nilable-payload-validation](2026-12-02-go-func-container-nilable-payload-validation.md) | generic container-exposed nilable payload validation は拡張しない | 採用 |
| [gom-ide-dependency-gomi-definition](2026-12-02-gom-ide-dependency-gomi-definition.md) | `gom ide` dependency `.gomi` definition（一部を [gom-inspect-command-name](2026-12-03-gom-inspect-command-name.md) で置き換え） | 採用 |
| [public-docs-latest-only](2026-12-02-public-docs-latest-only.md) | 公開 documentation site は latest-only とする | 採用 |
| [v010-project-template-and-module-layout](2026-12-02-v010-project-template-and-module-layout.md) | v0.1.0では `gom init` を project template の正とし module-layout は参照例とする | 採用 |
| [w0501-refset-precision](2026-12-02-w0501-refset-precision.md) | W0501 `Ref.set` precision | 採用 |
| [adt-adapter-metadata-layer](2026-12-03-adt-adapter-metadata-layer.md) | ADT adapter support は compiler-generated metadata layer に置く | 採用（wave78 lane M1で実装） |
| [adt-constructor-metadata-overlay](2026-12-03-adt-constructor-metadata-overlay.md) | ADT constructor metadata は schema registration と concrete-use overlay に分ける | 採用（wave78 lane M1で実装） |
| [adt-metadata-unit-emission](2026-12-03-adt-metadata-unit-emission.md) | ADT constructor metadata overlayはunit集約し、metadata literalは複数行でemitする | 採用（prototype 検証済み、検証: [sketch](../sketch/2026-12-03-wave81-lane-f-adt-metadata-emit-verify.md)） |
| [builtin-inspect-implementation-embedding](2026-12-03-builtin-inspect-implementation-embedding.md) | builtin module の implementation jump は `.gom` implementation も toolchain binary に embed する | 採用（prototype 検証済み、検証: [sketch](../sketch/2026-12-03-wave81-lane-b-builtin-jump-verify.md)） |
| [context-support-boundary](2026-12-03-context-support-boundary.md) | `context.Context` は専用言語機能を足さず Go interop / concurrency surface でサポートする | 採用（prototype 検証済み、検証: [sketch](../sketch/2026-12-03-wave81-lane-a-context-audit-verify.md)） |
| [driver-gotool-diagnostic-positions](2026-12-03-driver-gotool-diagnostic-positions.md) | driver / Go tool 診断の位置と text 詳細表示 | 採用・実装済み（wave80 lane A1、検証: [sketch](../sketch/2026-12-03-wave80-lane-a1-pos-ux-eval-verify.md)） |
| [error-recovery-phase-boundary](2026-12-03-error-recovery-phase-boundary.md) | resolve/type error後のcross-phase recoveryは広げずphase-local recoveryを維持する（一部を [error-recovery-suppression-matrix](2026-12-04-error-recovery-suppression-matrix.md) で置き換え） | 採用（調査済み、検証: [sketch](../sketch/2026-12-03-wave82-lane-d-error-recovery-verify.md)） |
| [external-test-package-boundary](2026-12-03-external-test-package-boundary.md) | Goのexternal test package相当はwave82では実装せずblack-box testは別directory packageで書く | 採用（調査済み、検証: [sketch](../sketch/2026-12-03-wave82-lane-c-external-test-verify.md)） |
| [generated-code-performance-suite-scope](2026-12-03-generated-code-performance-suite-scope.md) | generated-code performance suiteは現行の小さいpair benchmarkのまま維持する | 採用 |
| [go-compatible-declaration-surface](2026-12-03-go-compatible-declaration-surface.md) | Go互換宣言面は `.gom` へ広げず adapter 層へ置く | 採用 |
| [go-primitive-surface-ownership](2026-12-03-go-primitive-surface-ownership.md) | Go primitive surface は compiler-owned boundary と adapter に分ける | 採用 |
| [goast-mutation-control-runtime-split](2026-12-03-goast-mutation-control-runtime-split.md) | goast mutation/control/runtime論点は個別化し、record field mutationは採用しない | 採用 |
| [goimport-decode-sharing](2026-12-03-goimport-decode-sharing.md) | goimportのdecoded export dataはmodule pool単位に留めprocess-wide共有は採用しない | 採用（prototype計測済み、検証: [sketch](../sketch/2026-12-03-wave82-lane-e-goimport-decode-sharing-verify.md)） |
| [gom-inspect-command-name](2026-12-03-gom-inspect-command-name.md) | exact-position inspection command は `gom inspect` とする | 採用 |
| [gom-inspect-next-vertical-slice](2026-12-03-gom-inspect-next-vertical-slice.md) | `gom inspect` の次 vertical slice は cross-package implementation jump | 採用・実装済み（wave79 lane A） |
| [gom-inspect-reference-index-boundary](2026-12-03-gom-inspect-reference-index-boundary.md) | `gom inspect` はreference indexを持たずforward navigation scopeを維持する | 採用（prototype/dogfood検証済み、検証: [sketch](../sketch/2026-12-03-wave82-lane-a-inspect-dogfood-verify.md)） |
| [imported-adt-type-only-overlay](2026-12-03-imported-adt-type-only-overlay.md) | imported generic ADTのtype-only useも `.gomi` owner shapeからconstructor overlayへ載せる | 採用（prototype検証済み、検証: [sketch](../sketch/2026-12-03-wave82-lane-b-imported-adt-overlay-verify.md)） |
| [inspect-type-and-pattern-hit-model](2026-12-03-inspect-type-and-pattern-hit-model.md) | `gom inspect` のtype/pattern hit modelはtyped expression優先・resolved syntax overlay併用とする | 採用（prototype 検証済み、検証: [sketch](../sketch/2026-12-03-wave81-lane-d-inspect-hit-model-verify.md)） |
| [panic-raising-surface-not-adopted](2026-12-03-panic-raising-surface-not-adopted.md) | formatted panic送出surfaceは需要不足のため採用しない | 採用（panic送出surfaceは非採用） |
| [platform-constrained-gom-files](2026-12-03-platform-constrained-gom-files.md) | platform 条件付き `.gom` ファイル名は unsupported とし、platform 固有処理は Go 側へ書くよう導く | 採用・実装済み（wave79 lane B） |
| [recursive-function-type-via-onefield-record](2026-12-03-recursive-function-type-via-onefield-record.md) | cyclic function type は 1 フィールド関数 record で表し、alias 例外は入れない | 採用（compiler change なし） |
| [runtime-panic-position-display](2026-12-03-runtime-panic-position-display.md) | runtime panic 表示の `.gom` file:line:col 化 | 採用・実装済み（wave80 lane A0、検証: [sketch](../sketch/2026-12-03-wave80-lane-a0-rt-pos-ux-verify.md)） |
| [test-only-gom-file-names](2026-12-03-test-only-gom-file-names.md) | `_test.gom` ファイル名は unsupported とし、test-only boundary は `test` / `@test` に限定する（[test-only-gom-file-semantics](2026-12-03-test-only-gom-file-semantics.md) で置き換え） | 採用・実装済み（wave80 lane A、検証: [sketch](../sketch/2026-12-03-wave80-lane-a-test-gom-verify.md)） |
| [test-only-gom-file-semantics](2026-12-03-test-only-gom-file-semantics.md) | `_test.gom` は file-level test-only source とし、compiler-internal test half は `__internal_test.go` とする | 採用・実装済み（wave80 lane A review 修正、検証: [sketch](../sketch/2026-12-03-wave80-lane-a-test-gom-verify.md)） |
| [utf16-position-helper-removal](2026-12-03-utf16-position-helper-removal.md) | UTF-16 diagnostic position helper は残さず削除する | 採用・実装済み（wave78 lane U） |
| [builtin-ctor-definition-source](2026-12-04-builtin-ctor-definition-source.md) | builtin `Option` / `Result` の constructor・type symbol に compiler-owned logical declaration source を definition として持たせる | 採用（prototype検証済み、検証: [sketch](../sketch/2026-12-04-wave83-lane-b-option-ctor-def-verify.md)） |
| [builtin-type-inspect-doc](2026-12-04-builtin-type-inspect-doc.md) | declarationを持たないbuiltin typeにはinspect hoverの説明だけを出す | 採用（prototype検証済み、検証: [sketch](../sketch/2026-12-04-wave84-lane-d-primitive-type-definition.md)） |
| [compile-fuzz-package-context-target](2026-12-04-compile-fuzz-package-context-target.md) | compile fuzzにimmutable package-context targetを追加する | 採用（実装済み — [検証](../sketch/2026-12-05-wave89-lane-c-fuzz-package-context-verify.md)） |
| [debugger-profiler-source-map-usefulness](2026-12-04-debugger-profiler-source-map-usefulness.md) | generated Go↔Gom source対応のdebugger/profilerでの有用性 | 採用（現行の`//line`対応は有用と確認。追加実装は見送り） |
| [error-recovery-suppression-matrix](2026-12-04-error-recovery-suppression-matrix.md) | error recovery suppression matrixを採用しresolve/checkからpatternまで回復する | 採用（prototype検証済み、検証: [sketch](../sketch/2026-12-04-wave84-lane-a-error-recovery-verify.md)） |
| [error-unit-independent-lower](2026-12-04-error-unit-independent-lower.md) | errorを含むunitでは宣言単位のlower/codegenを行わない | 不採用（調査済み、検証: [sketch](../sketch/2026-12-04-wave85-lane-a-independent-lower-verify.md)） |
| [eval-repl-not-public-v1](2026-12-04-eval-repl-not-public-v1.md) | v1 では `gom eval` / REPL を公開しない | 採用（wave86 lane C の調査で決定、検証: [sketch](../sketch/2026-12-04-wave86-lane-c-eval-repl-investigation.md)） |
| [explain-concept-catalog-design](2026-12-04-explain-concept-catalog-design.md) | `gom explain` に小さい concept catalog/search を追加する | 採用（wave89 lane Aで実装 — [検証](../sketch/2026-12-05-wave89-lane-a-explain-concepts-verify.md)） |
| [field-owner-wiring](2026-12-04-field-owner-wiring.md) | field symbolにowner typeを配線しimplementation jumpを曖昧性から復元する（一部を [variant-payload-ctor-identity](2026-12-04-variant-payload-ctor-identity.md) で置き換え） | 採用（prototype検証済み、検証: [sketch](../sketch/2026-12-04-wave84-lane-e-field-owner-wiring.md)） |
| [gomi-alias-carry-parameterized-method](2026-12-04-gomi-alias-carry-parameterized-method.md) | parameterized aliasと`@method`付き宣言のalias spelling carry | 採用（prototype検証済み、検証: [sketch](../sketch/2026-12-04-wave87-lane-a-alias-carry-extension-verify.md)） |
| [gomi-durable-private-type-claim](2026-12-04-gomi-durable-private-type-claim.md) | `//gom:private type T` をdurable private-name claimとして扱う | 採用（prototype検証済み、検証: [sketch](../sketch/2026-12-04-wave86-lane-b-durable-private-type-verify.md)） |
| [gomi-prior-alias-spelling-carry](2026-12-04-gomi-prior-alias-spelling-carry.md) | prior `.gomi` の transparent alias spellingを再生成draftへcarryする（一部を [gomi-alias-carry-parameterized-method](2026-12-04-gomi-alias-carry-parameterized-method.md) で置き換え） | 採用（prototype検証済み、検証: [sketch](../sketch/2026-12-04-wave86-lane-a-alias-spelling-carry-verify.md)） |
| [gomi-value-durable-private-claim-deferred](2026-12-04-gomi-value-durable-private-claim-deferred.md) | `fn` / `let` のname-only durable private claimは現時点で導入しない | 採用（調査済み、検証: [sketch](../sketch/2026-12-04-wave87-lane-b-value-durable-private-claim-investigation.md)） |
| [inspect-discoverability-explain-guidance](2026-12-04-inspect-discoverability-explain-guidance.md) | `gom inspect` 発見性は `gom explain` entryのcurated案内に載せる | 採用（実装・検証した — [検証](../sketch/2026-12-04-wave88-lane-a-inspect-explain-guidance-verify.md)） |
| [inspect-field-hit-model](2026-12-04-inspect-field-hit-model.md) | record literal・pattern の field名 occurrence を `gom inspect` の forward navigation hit に加える（一部を [field-owner-wiring](2026-12-04-field-owner-wiring.md) で置き換え） | 採用（prototype検証済み、検証: [sketch](../sketch/2026-12-04-wave83-lane-c-field-hit-verify.md)） |
| [match-narrowing-next-target-root-as-alias](2026-12-04-match-narrowing-next-target-root-as-alias.md) | match narrowingの次対象はroot-level `as` aliasだけに絞る | 採用（wave89 lane Bで実装 — [検証](../sketch/2026-12-05-wave89-lane-b-root-as-narrowing-verify.md)） |
| [qualified-builtin-type-inspect-doc](2026-12-04-qualified-builtin-type-inspect-doc.md) | qualified builtin typeのinspect hover説明を出す | 採用（検証: [sketch](../sketch/2026-12-04-wave85-lane-d-qualified-builtin-hover-verify.md)） |
| [report-format-env](2026-12-04-report-format-env.md) | `GOM_REPORT_FORMAT` でcompiler reportの既定formatを切り替える | 採用（実装・検証した — [検証](../sketch/2026-12-04-wave87-lane-e-report-format-env-verify.md)） |
| [required-labeled-args-why-doc](2026-12-04-required-labeled-args-why-doc.md) | required labeled argumentsの言語価値はdocs/why.mdへ書く | 採用（doc反映済み、検証: [sketch](../sketch/2026-12-04-wave85-lane-e-required-labeled-args-docs.md)） |
| [stale-test-gom-artifact-cleanup](2026-12-04-stale-test-gom-artifact-cleanup.md) | `_test.gom` 移行のstale generated artifactはgom testが削除する | 採用（prototype検証済み、検証: [sketch](../sketch/2026-12-04-wave85-lane-g-stale-test-artifact-verify.md)） |
| [variant-payload-ctor-identity](2026-12-04-variant-payload-ctor-identity.md) | named variant payload slotにconstructor identityを配線する | 採用（prototype検証済み、検証: [sketch](../sketch/2026-12-04-wave85-lane-c-variant-payload-ctor-identity.md)） |
| [ci-test-cache-race-boundary](2026-12-05-ci-test-cache-race-boundary.md) | CI test cache導入を先に設計し race対象分割は保守的な機械判定まで保留する | 採用（wave92 lane B調査 + wave93 lane B input tracking実装 + wave94 lane A workflow反映。[wave92検証](../sketch/2026-12-05-wave92-lane-b-ci-cache-race-verify.md)、[wave93検証](../sketch/2026-12-05-wave93-lane-b-test-cache-inputs-verify.md)、[wave94検証](../sketch/2026-12-05-wave94-lane-a-pr-test-cache-verify.md)） |
| [compile-only-go-types-boundary](2026-12-05-compile-only-go-types-boundary.md) | compile-only検査は単一packageのgenerated outputへ限定してgo/typesを使う | 採用（wave94 lane C調査 + restricted prototype、[検証](../sketch/2026-12-05-wave94-lane-c-compile-only-go-types-verify.md)） |
| [complex-match-scrutinee-style](2026-12-05-complex-match-scrutinee-style.md) | complexな`match` scrutineeは`let`で名付けるstyle ruleにする | 採用 |
| [concept-discovery-evidence-criteria](2026-12-05-concept-discovery-evidence-criteria.md) | concept導線はcurated explanation優先を維持しcatalog入替は頻度実証とguide coverageで行う | 採用（wave92 lane A調査 — 実装なし、[検証](../sketch/2026-12-05-wave92-lane-a-concept-guidance-verify.md)） |
| [diagnostic-concept-auto-guidance](2026-12-05-diagnostic-concept-auto-guidance.md) | compile error textからconcept自動提示は行わず `gom explain` のcurated説明に留める | 採用（wave91 lane C調査 — 実装なし、[検証](../sketch/2026-12-05-wave91-lane-c-concept-auto-guidance-verify.md)） |
| [fuzz-advisory-frequency](2026-12-05-fuzz-advisory-frequency.md) | fuzz advisoryはmain pushと週次scheduleへ絞りPRごとの実行をやめる | 採用（wave94 lane D調査 + wave95 lane A workflow反映、[検証](../sketch/2026-12-05-wave94-lane-d-fuzz-frequency-verify.md)） |
| [generated-artifact-review-noise](2026-12-05-generated-artifact-review-noise.md) | generated artifact review noiseはcompiler出力ではなくreviewer toolingで扱う | 採用（wave94 lane H調査 — compiler出力変更なし、[検証](../sketch/2026-12-05-wave94-lane-h-artifact-review-noise-verify.md)） |
| [generated-line-path-stability](2026-12-05-generated-line-path-stability.md) | generated Go の `//line` path を module root 基準で安定化する（[output-relative-line-path](2026-12-16-output-relative-line-path.md) で置き換え） | 採用 |
| [gom-install-v1-scope](2026-12-05-gom-install-v1-scope.md) | v1では`gom install`を公開せず`go install`向けartifact契約を優先する | 採用（wave92 lane C調査 — 実装なし、[検証](../sketch/2026-12-05-wave92-lane-c-gom-install-verify.md)） |
| [gomi-contradictory-private-claim-warning](2026-12-05-gomi-contradictory-private-claim-warning.md) | contradictory private claim は `gom info` が W0006 で報告する | 採用 |
| [gomi-private-claim-repair-boundary](2026-12-05-gomi-private-claim-repair-boundary.md) | exact private claim repairはstructured diagnosticと`gom info -o -`の境界に置く（[gomi-private-claim-repair-assistant](2026-12-06-gomi-private-claim-repair-assistant.md) で置き換え） | 採用 |
| [gomi-stale-private-claim-warning](2026-12-05-gomi-stale-private-claim-warning.md) | stale exact private claim は `gom info` が W0005 で報告する（一部を [gomi-contradictory-private-claim-warning](2026-12-05-gomi-contradictory-private-claim-warning.md)、[gomi-positive-only-default-rollout](2026-12-30-gomi-positive-only-default-rollout.md) で置き換え） | 採用 |
| [inspect-coverage-minimal-guide](2026-12-05-inspect-coverage-minimal-guide.md) | gom inspect紹介はconcept/guideの最小補強で足りる | 採用 |
| [nonempty-list-local-record](2026-12-05-nonempty-list-local-record.md) | nonempty list invariantはproject-local recordで表す | 採用（調査済み、検証: [sketch](../sketch/2026-12-05-wave90-lane-b-nonempty-list-verify.md)） |
| [option-traverse-result](2026-12-05-option-traverse-result.md) | Option.traverse_result を stdlib に追加する | 採用 |
| [race-target-ast-registry](2026-12-05-race-target-ast-registry.md) | race対象判定はAST signal registryで完全性を保つ | 採用（wave94 lane B prototype、[検証](../sketch/2026-12-05-wave94-lane-b-race-target-ast-verify.md)） |
| [stdlib-str-surface-expansion-deferred](2026-12-05-stdlib-str-surface-expansion-deferred.md) | stdlib `str` の走査/fold系と安全なrange操作の拡張は現時点で追加しない | 不採用（調査済み。需要が集まったら再検討 — [調査](../sketch/2026-12-05-wave89-lane-d-str-surface-investigation.md)） |
| [build-cache-line-layout-fingerprint](2026-12-06-build-cache-line-layout-fingerprint.md) | build cache line-layout fingerprint | 採用（wave95 lane B、[検証](../sketch/2026-12-06-wave95-lane-b-cache-line-layout-verify.md)） |
| [cmd-gom-test-cache-split-rejected](2026-12-06-cmd-gom-test-cache-split-rejected.md) | `cmd/gom` test cache分割とsharding重み付けはbenefit不足のため採用しない | 採用（wave98 lane C計測 — 分割・grouping・重み付けは不採用、[検証](../sketch/2026-12-06-wave98-lane-c-cmd-gom-test-cache-verify.md)） |
| [go-named-basic-equality-native](2026-12-06-go-named-basic-equality-native.md) | Go named basic typeのequalityをnative comparisonへ下ろす | 採用（wave99 lane E調査・実装。[検証](../sketch/2026-12-06-wave99-lane-e-named-primitive-equality-verify.md)） |
| [gomi-existing-public-private-reference-error](2026-12-06-gomi-existing-public-private-reference-error.md) | 既存public memberがprivate typeを参照するときはdraft生成をerrorで止める | 採用（wave98 lane A調査[検証](../sketch/2026-12-06-wave98-lane-a-non-type-private-refs-verify.md)、wave99 lane A実装[検証](../sketch/2026-12-06-wave99-lane-a-private-reference-error-verify.md)） |
| [gomi-private-claim-repair-assistant](2026-12-06-gomi-private-claim-repair-assistant.md) | exact private claim repairはexplicit flag付きassistantで行う（一部を [gomi-positive-only-default-rollout](2026-12-30-gomi-positive-only-default-rollout.md) で置き換え） | 採用（wave95 lane G調査[検証](../sketch/2026-12-06-wave95-lane-g-private-support-verify.md)、wave96 lane B実装[検証](../sketch/2026-12-06-wave96-lane-b-repair-private-verify.md)） |
| [gomi-private-reference-draft-suppression](2026-12-06-gomi-private-reference-draft-suppression.md) | private memberを参照するpublic draftは出力せずwarningで明示修復させる（[gomi-positive-only-default-rollout](2026-12-30-gomi-positive-only-default-rollout.md) で置き換え） | 採用（wave95 lane G調査[検証](../sketch/2026-12-06-wave95-lane-g-private-support-verify.md)、wave96 lane A実装[検証](../sketch/2026-12-06-wave96-lane-a-private-reference-suppression-verify.md)） |
| [inspect-batch-declaration-boundary](2026-12-06-inspect-batch-declaration-boundary.md) | `gom inspect`はdeclaration hitとbatch exact-position inspectへ広げ、reference searchはwrapperへ残す | 採用（wave98 lane D調査[検証](../sketch/2026-12-06-wave98-lane-d-navigation-boundary-verify.md)、wave99 lane B実装[検証](../sketch/2026-12-06-wave99-lane-b-inspect-batch-verify.md)） |
| [pr-test-cache-deterministic-checkout-mtimes](2026-12-06-pr-test-cache-deterministic-checkout-mtimes.md) | PR test cacheのcheckout mtimeをcontent-derived deterministic値へ正規化する | 採用（wave99 lane C調査・実装。[検証](../sketch/2026-12-06-wave99-lane-c-test-cache-population-verify.md)） |
| [pr-test-cache-immutable-pr-key](2026-12-06-pr-test-cache-immutable-pr-key.md) | PR test cacheはPR番号keyのimmutable cacheとして保存する（[pr-test-cache-results-only](2026-12-06-pr-test-cache-results-only.md) で置き換え） | 採用（[wave96検証](../sketch/2026-12-06-wave96-lane-c-pr-cache-population-verify.md)） |
| [pr-test-cache-results-only](2026-12-06-pr-test-cache-results-only.md) | PR test cacheはtest result entriesだけ保存しbuild artifactsはmain seedへ寄せる | 採用（wave98 lane B調査・実装[検証](../sketch/2026-12-06-wave98-lane-b-pr-test-cache-quota-verify.md)） |
| [race-target-split-rejected](2026-12-06-race-target-split-rejected.md) | race対象分割は計測benefit不足のため採用しない | 採用（wave95 lane C計測 — 分割そのものは不採用、[検証](../sketch/2026-12-06-wave95-lane-c-race-split-verify.md)） |
| [result-equality-active-payload](2026-12-06-result-equality-active-payload.md) | Result equalityはtagとactive payloadだけで比較する | 採用（wave99 lane E review修正） |
| [application-selector-negative-literal-paren-hints](2026-12-16-application-selector-negative-literal-paren-hints.md) | application-selectorとnegative literalの括弧hintを診断へ出す | 採用（wave105 lane A実装、[検証](../sketch/2026-12-16-wave105-lane-a-precedence-hint-verify.md)） |
| [collection-conversion-mismatch-provenance](2026-12-16-collection-conversion-mismatch-provenance.md) | collection conversion mismatch で外側 collection pair を診断へ残す | 採用（wave104 lane B実装、[検証](../sketch/2026-12-16-wave104-lane-b-collection-provenance-verify.md)） |
| [defined-func-implicit-conversion](2026-12-16-defined-func-implicit-conversion.md) | raw `Go.FuncN` から method-less defined func type への implicit conversion | 採用（wave102 lane D1実装、[検証](../sketch/2026-12-16-wave102-lane-d1-defined-func-conv-verify.md)） |
| [explain-concept-search-zero-hit](2026-12-16-explain-concept-search-zero-hit.md) | concept search zero-hitをsummary拡張とtext stderrで表す | 採用（wave106 lane D実装、[検証](../sketch/2026-12-16-wave106-lane-d-concept-zero-hit-verify.md)） |
| [extern-go-package-unit-scope](2026-12-16-extern-go-package-unit-scope.md) | `extern go` overrideのscopeはpackage unit（一部を [test-extern-override-visibility](2026-12-16-test-extern-override-visibility.md) で置き換え） | 採用（wave103 lane A1実装、[検証](../sketch/2026-12-16-wave103-lane-a1-extern-shared-verify.md)） |
| [extern-named-collection-views](2026-12-16-extern-named-collection-views.md) | extern signature viewでのnamed Go collection equivalence | 採用（wave106 lane A実装、[検証](../sketch/2026-12-16-wave106-lane-a-extern-named-collection-verify.md)） |
| [go-slice-empty](2026-12-16-go-slice-empty.md) | `Go.Slice.empty ()` を空で非nilなslice constructorにする | 採用（wave102 lane E1実装、[検証](../sketch/2026-12-16-wave102-lane-e1-go-slice-empty-verify.md)） |
| [gom-init-test-dependency-resolution](2026-12-16-gom-init-test-dependency-resolution.md) | `gom init` は test dependency を事前取得せず、`gom test` は module を自動変更しない | 採用（wave103 lane D audit、[監査](../sketch/2026-12-16-wave103-lane-d-init-testdep-audit-verify.md)） |
| [list-named-collection-chain-conversion](2026-12-16-list-named-collection-chain-conversion.md) | `List` から named Go slice type への chain conversion | 採用（wave104 lane A1実装、[検証](../sketch/2026-12-16-wave104-lane-a1-list-named-chain-verify.md)） |
| [named-collection-implicit-conversion](2026-12-16-named-collection-implicit-conversion.md) | unnamed compositeからnamed Go collection typeへのimplicit conversion | 採用（wave103 lane C1実装、[検証](../sketch/2026-12-16-wave103-lane-c1-named-collection-conv-verify.md)） |
| [newline-concept-catalog-replacement](2026-12-16-newline-concept-catalog-replacement.md) | newline-and-block-separationをrecord-spread-argumentsと入れ替えてconcept catalogへ入れる | 採用（wave106 lane E実装、[検証](../sketch/2026-12-16-wave106-lane-e-newline-concept-verify.md)） |
| [nil-and-empty-values-concept](2026-12-16-nil-and-empty-values-concept.md) | `nil-and-empty-values` conceptをcatalogへ追加する | 採用（wave105 lane B1実装、[検証](../sketch/2026-12-16-wave105-lane-b1-nil-empty-concept-verify.md)） |
| [nonconstant-format-e0001-note](2026-12-16-nonconstant-format-e0001-note.md) | non-constant format stringのE0001へfmt.Fprint/constant format noteを付ける | adopted |
| [nonconstant-format-note-expansion](2026-12-16-nonconstant-format-note-expansion.md) | non-constant format noteをfmt.Printf/fmt.Sprintfへcounterpart付きで拡大する | 採用（wave106 lane F実装、[検証](../sketch/2026-12-16-wave106-lane-f-format-note-verify.md)） |
| [ordinary-assertions-test-only](2026-12-16-ordinary-assertions-test-only.md) | ordinary codeのassertionはtest-onlyのまま禁止する | 採用（wave103 lane B1決定、[検証](../sketch/2026-12-16-wave103-lane-b1-ordinary-assertions-verify.md)） |
| [output-relative-line-path](2026-12-16-output-relative-line-path.md) | generated Go の `//line` path を generated file 基準の relative path にする | 採用（wave102 lane A実装、[検証](../sketch/2026-12-16-wave102-lane-a-linepath-verify.md)） |
| [test-extern-override-visibility](2026-12-16-test-extern-override-visibility.md) | `_test.gom`のextern overrideはtest-only参照へ限定する | 採用（wave105 lane G実装、[検証](../sketch/2026-12-16-wave105-lane-g-test-extern-visibility-verify.md)） |
| [test-helper-assertions](2026-12-16-test-helper-assertions.md) | `@test` helper内のassertionとtest context伝播 | 採用（wave102 lane F1実装、[検証](../sketch/2026-12-16-wave102-lane-f1-test-helper-assert-verify.md)） |
| [gomi-positive-only-regeneration](2026-12-17-gomi-positive-only-regeneration.md) | `.gomi` の再生成は既存のインターフェースを尊重する positive-only に寄せる | 採用（wave109 lane Eで`gom info --positive-only`、lane Fで`gom info --drop-private-claims`をopt-in実装。検証: [lane E](../sketch/2026-12-29-wave109-lane-e-positive-only-verify.md) / [lane F](../sketch/2026-12-29-wave109-lane-f-private-claim-migration-verify.md)） |
| [ref-as-ptr](2026-12-17-ref-as-ptr.md) | `Ref.as_ptr`: `Ref` から `Ptr` への明示的な共有変換 | 採用 |
| [export-data-version-diagnostic](2026-12-29-export-data-version-diagnostic.md) | export data version mismatchをE0203診断へ変換する | 採用（wave107 lane L実装、[検証](../sketch/2026-12-29-wave107-lane-l-export-data-diag-verify.md)） |
| [float32-first-class](2026-12-29-float32-first-class.md) | `Float32`を第一級の固定幅数値型として公開する | 採用（wave108 lane C prototype、[検証](../sketch/2026-12-29-wave108-lane-c-float32-verify.md)） |
| [go-alias-emission-spelling](2026-12-29-go-alias-emission-spelling.md) | Go type aliasのcanonical identityとemission spellingを分ける（一部を [go-alias-spelling-late-resolution](2026-12-30-go-alias-spelling-late-resolution.md) で置き換え） | 採用（wave110 lane A prototype、[検証](../sketch/2026-12-29-wave110-lane-a-alias-emission-spelling-verify.md)） |
| [go-generic-named-use](2026-12-29-go-generic-named-use.md) | instantiated generic named Go typeとgeneric methodのuse side（一部を [go-alias-emission-spelling](2026-12-29-go-alias-emission-spelling.md) で置き換え） | 採用（wave107 lane M prototype、[検証](../sketch/2026-12-29-wave107-lane-m-generic-named-use-verify.md)） |
| [go-int-boundary-type](2026-12-29-go-int-boundary-type.md) | `Go.Int`をboundary-only scalarとして公開する | 採用（wave108 lane B prototype、[検証](../sketch/2026-12-29-wave108-lane-b-go-int-constraint-verify.md)） |
| [go-typeparam-union-constraint](2026-12-29-go-typeparam-union-constraint.md) | type parameterを含むunion constraintの限定評価（一部を [go-union-forward-inference](2026-12-30-go-union-forward-inference.md) で置き換え） | 採用（wave108 lane A prototype、[検証](../sketch/2026-12-29-wave108-lane-a-typeparam-union-verify.md)） |
| [guide-generated-copy-update](2026-12-29-guide-generated-copy-update.md) | `gom guide -o` generated copyをmanifest確認付きupdateにする | 採用（wave107 lane R実装、[検証](../sketch/2026-12-29-wave107-lane-r-guide-update-verify.md)） |
| [w0501-slice-nonmutating-contract](2026-12-29-w0501-slice-nonmutating-contract.md) | W0501へcallee側slice non-mutating contractを入れる | 採用（wave108 lane D prototype、[検証](../sketch/2026-12-29-wave108-lane-d-w0501-contract-verify.md)） |
| [go-alias-spelling-late-resolution](2026-12-30-go-alias-spelling-late-resolution.md) | unexported/internal Go alias targetのemission spellingをsession snapshotから遅延解決する | 採用（wave111 lane B。検証: [lane B検証](../sketch/2026-12-30-wave111-lane-b-alias-determinism-verify.md)） |
| [go-intrinsic-info-inspection](2026-12-30-go-intrinsic-info-inspection.md) | `gom info`のGo intrinsic inspectionをrow schemaで狭く公開する | 採用（wave114 lane C prototype、[検証](../sketch/2026-12-30-wave114-lane-c-go-intrinsic-info-verify.md)） |
| [go-surface-inventory](2026-12-30-go-surface-inventory.md) | compiler-owned structured Go surface inventoryを`gom surface`のdeterministic JSONで公開する | 採用（wave115 lane A prototype、[検証](../sketch/2026-12-30-wave115-lane-a-surface-inventory-verify.md)） |
| [go-surface-reparse-oracle](2026-12-30-go-surface-reparse-oracle.md) | generated Go reparseを`gom surface -check-generated`のintegration oracleにする（一部を [handwritten-surface-capture](2027-01-02-handwritten-surface-capture.md) で置き換え） | 採用（wave115 lane B prototype、[検証](../sketch/2026-12-30-wave115-lane-b-reparse-oracle-verify.md)） |
| [go-union-forward-inference](2026-12-30-go-union-forward-inference.md) | exact type-parameter union constraintからの限定的なforward inference（一部を [deferred-gofunc-seed](2027-01-01-deferred-gofunc-seed.md) で置き換え） | 採用（wave112 lane A prototype、[検証](../sketch/2026-12-30-wave112-lane-a-callback-inference-verify.md)） |
| [gomi-positive-only-default-rollout](2026-12-30-gomi-positive-only-default-rollout.md) | positive-only regeneration を default にし、private claim migration は release 後に段階 rollout する（一部を [gomi-legacy-directive-retire](2027-01-02-gomi-legacy-directive-retire.md) で置き換え） | 採用（wave111 lane A。検証: [lane A検証](../sketch/2026-12-30-wave111-lane-a-positive-only-default-verify.md)） |
| [gomi-role-method](2026-12-30-gomi-role-method.md) | `.gomi` のmethod契約をrole-method directiveで表現する | 採用（wave112 lane B prototype、[検証](../sketch/2026-12-30-wave112-lane-b-role-method-verify.md)） |
| [lowercase-go-method-emit](2026-12-30-lowercase-go-method-emit.md) | lowercase / unexported Go methodをimplementation-onlyでemitする | 採用（wave113 lane B prototype、[検証](../sketch/2026-12-30-wave113-lane-b-lowercase-method-verify.md)） |
| [string-literal-pattern-normalization](2026-12-30-string-literal-pattern-normalization.md) | string literal patternをdecode後の値で正規化する | 採用（wave114 lane B prototype、[検証](../sketch/2026-12-30-wave114-lane-b-string-literal-pattern-verify.md)） |
| [w0501-contract-propagation-boundary](2026-12-30-w0501-contract-propagation-boundary.md) | W0501 contract伝播をdirect implementation scopeに固定する | 採用（wave112 lane C、[検証](../sketch/2026-12-30-wave112-lane-c-w0501-propagation-verify.md)） |
| [anonymous-record-types-rejected](2026-12-31-anonymous-record-types-rejected.md) | anonymous record type は名前的型システムと合わないため拒否する | 採用（現行実装の決定を文書化） |
| [directive-metadata-warnings](2026-12-31-directive-metadata-warnings.md) | malformed/misplaced directiveはwarning、連続attributeはerrorにする | 採用（wave116 lane G prototype、[検証](../sketch/2026-12-31-wave116-lane-g-directive-warnings-verify.md)） |
| [invalid-go-member-diagnostics](2026-12-31-invalid-go-member-diagnostics.md) | invalid generated Goとなる型メンバ衝突とnon-nilable Option method payloadを前段診断にする | 採用（wave116 lane A prototype、[検証](../sketch/2026-12-31-wave116-lane-a-invalid-go-verify.md)） |
| [non-leading-label-style](2026-12-31-non-leading-label-style.md) | 非先頭引数はlabel化し、pipeline dataは末尾positionalに残す | 採用（idiomatic-gom規範。stdlib signature migrationは[2027-01-01 stdlib surface labels](2027-01-01-stdlib-surface-labels.md)で実施） |
| [ascii-byte-constants](2027-01-01-ascii-byte-constants.md) | ASCII/control byte constantsを`ascii` stdlib moduleへ置く | 採用（wave120 lane C prototype、[検証](../sketch/2027-01-01-wave120-lane-c-ascii-byte-constants-verify.md)） |
| [build-cache-trust-model](2027-01-01-build-cache-trust-model.md) | build cache hit時の信任modelとmodule file mutation方針 | 採用（wave118 lane A decision、[検証](../sketch/2027-01-01-wave118-lane-a-cache-trust-verify.md)） |
| [deferred-gofunc-seed](2027-01-01-deferred-gofunc-seed.md) | deferred member applicationの`Go.funcN` conversionをreplay時に検査する | 採用（wave117 lane A prototype、[検証](../sketch/2027-01-01-wave117-lane-a-deferred-seed-verify.md)） |
| [editor-surface-inventory](2027-01-01-editor-surface-inventory.md) | Emacs `gom-mode`へsurface inventoryのread-only browserを追加する | 採用（wave119 lane C prototype、[検証](../sketch/2027-01-01-wave119-lane-c-editor-surface-verify.md)） |
| [fd-narrow-bridge](2027-01-01-fd-narrow-bridge.md) | `os.File.Fd`だけをsmall integer handleとして公開するnarrow bridge | 採用（wave120 lane B prototype、[検証](../sketch/2027-01-01-wave120-lane-b-fd-narrow-bridge-verify.md)） |
| [go-surface-diff-gate](2027-01-01-go-surface-diff-gate.md) | generated Go surface diff / compatibility gateを`gom surface diff`として提供する | 採用（wave119 lane B prototype、[検証](../sketch/2027-01-01-wave119-lane-b-surface-diff-verify.md)） |
| [gomi-malformed-directive-preserve](2027-01-01-gomi-malformed-directive-preserve.md) | malformed known directiveをdiagnostic付きでregeneration保持する | 採用（wave117 lane D prototype、[検証](../sketch/2027-01-01-wave117-lane-d-malformed-directive-verify.md)） |
| [malformed-directive-scanner-semantics](2027-01-01-malformed-directive-scanner-semantics.md) | malformed directiveのscanner消費をwarning semanticsへ合わせる | 採用（wave118 lane B prototype、[検証](../sketch/2027-01-01-wave118-lane-b-malformed-directive-scanner-verify.md)） |
| [method-int-width-result](2027-01-01-method-int-width-result.md) | `@method` resultのmachine-width integer conversionを明示する | 採用（wave117 lane B decision、[検証](../sketch/2027-01-01-wave117-lane-b-method-int-width-verify.md)） |
| [stdlib-migration-codemod](2027-01-01-stdlib-migration-codemod.md) | stdlib public surface migrationの有限codemod | 採用（wave119 lane A prototype、[検証](../sketch/2027-01-01-wave119-lane-a-migration-codemod-verify.md)） |
| [stdlib-surface-labels](2027-01-01-stdlib-surface-labels.md) | stdlibのhelper公開面とnon-leading label migration | 採用（wave118 lane D prototype、[検証](../sketch/2027-01-01-wave118-lane-d-stdlib-surface-verify.md)） |
| [temp-receiver-pointer-method](2027-01-01-temp-receiver-pointer-method.md) | temporary receiverのpointer method callをW0503で警告する（一部を [w0503-indirect-coverage](2027-01-01-w0503-indirect-coverage.md) で置き換え） | 採用（wave117 lane C prototype、[検証](../sketch/2027-01-01-wave117-lane-c-temp-receiver-verify.md)） |
| [w0503-indirect-coverage](2027-01-01-w0503-indirect-coverage.md) | W0503をmethod value / alias経由callへ広げる | 採用（wave118 lane C prototype、[検証](../sketch/2027-01-01-wave118-lane-c-w0503-indirect-verify.md)） |
| [extern-audit-user-integration](2027-01-02-extern-audit-user-integration.md) | extern callback auditは`gom extern audit`のproject-local registry形式で公開する | 採用（wave126 lane C prototype、[検証](../sketch/2027-01-02-wave126-lane-c-extern-audit-verify.md)） |
| [extern-callback-audit-scanner](2027-01-02-extern-callback-audit-scanner.md) | extern callback metadataはAST retention signal scannerとreviewed registryで監査する（一部を [extern-audit-user-integration](2027-01-02-extern-audit-user-integration.md) で置き換え） | 採用（wave125 lane B prototype、[検証](../sketch/2027-01-02-wave125-lane-b-extern-callback-audit-verify.md)） |
| [gom-method-cross-package-call-surface](2027-01-02-gom-method-cross-package-call-surface.md) | cross-packageの`@method` call surfaceは`.gomi`のpositive declarationとする | 採用（wave122 lane D prototype、[検証](../sketch/2027-01-02-wave122-lane-d-method-call-surface-verify.md)） |
| [gom-method-pointer-underlying](2027-01-02-gom-method-pointer-underlying.md) | `@method` receiverのpointer underlyingはE0420で前段診断する | 採用（wave123 lane B。検証: [lane B検証](../sketch/2027-01-02-wave123-lane-b-pointer-underlying-verify.md)） |
| [gom-run-file-input-package-unit](2027-01-02-gom-run-file-input-package-unit.md) | `gom run`のfile inputはrun package member指定でありcompile unitはpackage directory | 採用（wave121 lane B prototype、[検証](../sketch/2027-01-02-wave121-lane-b-gom-run-file-input-verify.md)） |
| [gomi-diff-noise-positive-only](2027-01-02-gomi-diff-noise-positive-only.md) | `.gomi` diff noiseはpositive-only regenerationで分離済みとする | 採用（wave123 lane C audit、[検証](../sketch/2027-01-02-wave123-lane-c-gomi-noise-audit.md)） |
| [gomi-legacy-directive-retire](2027-01-02-gomi-legacy-directive-retire.md) | legacy `.gomi` directive `abstract` / `private` を retired tombstone として drop する | 採用（wave123 lane A。検証: [lane A検証](../sketch/2027-01-02-wave123-lane-a-directive-retire-verify.md)） |
| [handwritten-surface-capture](2027-01-02-handwritten-surface-capture.md) | handwritten additive surfaceにmethodとtype/callable shapeを載せる | 採用（wave125 lane A prototype、[検証](../sketch/2027-01-02-wave125-lane-a-handwritten-surface-verify.md)） |
| [impact-analysis-readonly-prototype](2027-01-02-impact-analysis-readonly-prototype.md) | impact analysis prototypeはread-onlyな`gom.impact.v1` reportを出す（[impact-scan-root-discovery](2027-01-02-impact-scan-root-discovery.md) で置き換え） | 採用（wave125 lane C prototype、[検証](../sketch/2027-01-02-wave125-lane-c-impact-analysis-verify.md)） |
| [impact-batch-simulation](2027-01-02-impact-batch-simulation.md) | impact batch simulationはbaselineへ戻る独立candidate検査として実装する | 採用（wave128 lane B prototype、[検証](../sketch/2027-01-02-wave128-lane-b-impact-batch-verify.md)） |
| [impact-mutation-dsl](2027-01-02-impact-mutation-dsl.md) | impact mutation DSLはbaseline `.gomi`の最小byte rewriteとして実装する | 採用（wave128 lane A prototype、[検証](../sketch/2027-01-02-wave128-lane-a-impact-mutation-verify.md)） |
| [impact-scan-root-discovery](2027-01-02-impact-scan-root-discovery.md) | impact analysis prototypeはsingle module scan rootと保守的なtarget推論を持つ | 採用（wave127 lane B prototype、[検証](../sketch/2027-01-02-wave127-lane-b-impact-scan-root-verify.md)） |
| [import-unavailable-inference-suppression](2027-01-02-import-unavailable-inference-suppression.md) | import-unavailable provenanceでsignature依存の推論診断だけを抑止する | 採用（wave127 lane A prototype、[検証](../sketch/2027-01-02-wave127-lane-a-import-unavailable-verify.md)） |
| [onefield-method-receiver-representation](2027-01-02-onefield-method-receiver-representation.md) | 1フィールドrecordの`@method` receiver表現は現行制約を維持する | 採用（wave122 lane E prototype、[検証](../sketch/2027-01-02-wave122-lane-e-onefield-method-receiver-verify.md)） |
| [stdlib-migration-diagnostic-hint](2027-01-02-stdlib-migration-diagnostic-hint.md) | stdlib label migration前のE0401へcodemod導線を出す | 採用（wave126 lane A prototype、[検証](../sketch/2027-01-02-wave126-lane-a-migration-recovery-verify.md)） |
<!-- END GENERATED -->
