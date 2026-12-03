# 未決事項と future work

決着したら [decisions/](decisions/) に 1 件 1 ファイルで記録し、[spec.md](spec.md) / [design.md](design.md) を更新してから、この一覧から消す。`[x]` になった項目は [open-questions-archive.md](open-questions-archive.md) へ移し、一部だけ残る論点は `[ ]` の live 項目へ分ける。決まっていて作業するだけのものは [../TODO.md](../TODO.md) に移す。

## 未決事項

### 言語機能

- [ ] stdlib `str` の最小面を超える文字列操作を広げるか: wave48 lane E で byte length/index/range と `runes` は stdlib package `str` に決着したが、`fold_chars` 相当の中間 List を作らない走査、panic しない slice、Unicode 一般処理は未提供。PR #256 F1 の組み込み `String` module 案自体は採用済み decision と競合するため戻さない（[decision](decisions/2026-11-26-string-byte-surface.md)、[audit](sketch/2026-11-26-wave48-lane-g-owner-ideas-audit.md)）
- [ ] Option を Result へ畳む traverse 系 helper を追加するか: wave49 lane C では `Result.sequence` / `List.traverse_result` の採用が決まり、配置も `Result.sequence` を compiler-owned forwarding member にする方向へ絞った。Option 側 helper は需要と命名が弱く今回は見送り（[prompts](sketch/2026-11-27-wave49-prompts.md)）
- [ ] match narrowing の残りの精度化をどこまで入れるか: same-scrutinee root constructor narrowing 以外に、guard 条件解析、literal/field path narrowing、複数 partial payload alternative の合成、interprocedural な絞り込み、alias 解釈を扱うか。contextual E0302 への移行時期・コード、進化検知を促す match スタイル支援も別 decision が要る（[lane D 検証](sketch/2026-11-27-wave50-lane-d-match-precision-verify.md)、[wave51 lane B 検証](sketch/2026-11-27-wave51-lane-b-match-narrowing-verify.md)）

### テスト / パッケージ構成

- [ ] Go の external test package（同じディレクトリに `package foo_test` を置く black-box test）へ対応するか: wave80 lane Aで `_test.gom` をfile-level test-only sourceとして受け入れたが、現行modelは「1 directory = 1 Gom package」のまま。Goの `foo_test` package相当を許すには package grouping、`.gomi`、generated Go、dependency/import解決の設計が必要。需要とblack-box testの価値を評価して採否を決める（PR #516 review）

### 開発体験 / 診断

- [ ] resolve/type error 後のエラー回復をどこまで広げるか: 未定義名を error type として check に通す、pattern を宣言単位で走らせると 1 回の check で見える情報は増えるが、連鎖診断の抑止と fixture 設計が未決（PR #256 U5、[audit](sketch/2026-11-26-wave48-lane-g-owner-ideas-audit.md)）
- [ ] `gom eval` / REPL を利用者へ公開するか: `internal/eval` は oracle としてあるが、Go interop や並行のカバー範囲が compiled より狭い。eval で返す式と compiled へ落とす式の境界、表示方法、REPL の需要が未決（PR #256 U9、[audit](sketch/2026-11-26-wave48-lane-g-owner-ideas-audit.md)）

- [ ] compile fuzz の mutation coverage を structured package-context target で増やすか: wave62 lane B では `FuzzCompile` を single-file oracle のまま維持し、multi-file/dependency emit/extern backing を deterministic integration/spec/tutorial test の責務と決めた。それ以上の mutation coverage が必要になった場合、immutable package context を持つ別 fuzz target を設計する（[lane B 検証](sketch/2026-11-29-wave62-lane-b-fuzz-oracle-boundary-verify.md)）
- [ ] `gom explain` に concept catalog / concept search を広げるか: wave69 lane D では曖昧 record literal の当事者が見る E0407 へ type-prefixed literal の note を足し、error code catalog の範囲で閉じた。構文 concept 自体を検索できる面はない。需要が出たら concept entry の分類と error code catalog との関係を決める（[lane D 検証](sketch/2026-11-30-wave69-lane-d-record-literal-discovery-verify.md)）

### Go 相互運用

- [ ] ADT constructor metadata overlayの残り制限をどこまで解消するか: wave78 lane M1の残件。(1) imported Gom packageのgeneric ADTがtype declaration fieldにだけ現れconstructor useがない場合、unit内でowner variant payload shapeを再構成できずoverlayを出せない（schemaはdefining packageのregistrationから見える）、(2) 同じconcrete instantiationの複数file重複emit、(3) metadata行が長い1行のgenerated expressionでreadabilityが低い。goast適用結果ではmetadata駆動reverse adapterが成立し55件の手書きvariant tableを消せた一方、(2) `Option Expr` / `Option ObjectDecl` の重複emitと(3) 最大約4.7k文字の1行registrationが実害として観測された。(1)はconcrete `Option` instantiationが同unit内にあったため未観測（[goast適用結果](https://github.com/podhmo/gom/blob/bdcf03592d5f9202bb1c5d118bd6e86eea4a1767/docs/sketch/ja/2026-12-03-goast-main-update-fit.md)）。wave81 lane Fとして採択済み（[wave81 prompts](sketch/2026-12-03-wave81-prompts.md)）
- [ ] Go `context.Context` を全ユースケースでどこまでサポートするか: podhmo指定「goのcontext.Contextを全ユースケースでサポートするのが結構大切なんじゃないか」。`Context` / `CancelFunc` / deadline / cancellation / `Done` channel / `errgroup` / HTTP handlerなど、現行Go interopとconcurrency surfaceで書ける範囲、compiler/runtime/stdlib拡張が要る領域、guideと`@extern` recipeで足りる領域の分類が未決。wave81 lane Aとして採択済み（[wave81 prompts](sketch/2026-12-03-wave81-prompts.md)）


### 最適化

- [ ] goimport の stdlib export data decode を process 内で共有できるか: module pool ごとの再 decode は大きな build で hotspot になりうるが、`importer.ForCompiler` の lookup は `*types.Package` ではなく export data reader を返す。decode 済み型 identity を保つ共有構成を prototype で確かめるまで実装不可（PR #256 P1、Devin Review 指摘、[audit](sketch/2026-11-26-wave48-lane-g-owner-ideas-audit.md)）


### ツール

- [ ] `gom test` pre-run failureのtext出力をどう見せるか: wave80 lane A1で診断UX位置表示残件(b)-(d)を評価し、E0004 file-head span、E0001/E0003のcause detail、Go compiler continuation line集約を採用。driver診断への一律spanと `//line` column付与は不採用。残るscope-outは、pre-run failure（`go test failed before running tests`）で `--format text` がraw outputを見せず、ほぼ空のerror headerになる点。`output` detailとして出すかの設計が未決。wave81 lane Eとして採択済み（[lane A1検証](sketch/2026-12-03-wave80-lane-a1-pos-ux-eval-verify.md)、[wave81 prompts](sketch/2026-12-03-wave81-prompts.md)）

- [ ] `gom inspect` を reference index / rename / workspace search / registry doc searchへ広げるか: dependency `.gomi` definitionはwave75 lane Iでproduction統合済み。cross-package implementation jumpはwave79 lane Aで実装済み。wave80 lane Bのdogfoodではforward navigationには有効だったが、reverse navigationの頻度は示せずreference indexの採否を変える材料は得られなかった。renameは前提不足、workspace fuzzy searchはripgrepへの優位が見えず、registry doc searchは基盤欠如のまま。まずimplementation jumpの3 gap（builtin module cwd依存、generalized `let` fallback、type/pattern位置未到達）を修正してから再評価する。gap側はwave81 lane B/C/Dとして採択済み（[lane B検証](sketch/2026-12-03-wave80-lane-b-inspect-jump-dogfood-verify.md)、[wave81 prompts](sketch/2026-12-03-wave81-prompts.md)）

- [ ] `gom fix` でも `.gomi` 適合検査を走らせるか（`gom check`/`build`/`test` は走らせると決定済み — [decision](decisions/2026-11-04-gomi-conformance-in-gom-test.md)。`info`/`dump` は対象外）。2026-11-05 に検討して見送り: 適合診断は fix 候補プールに加わるだけ・ゲート無し・診断非表示という形が妥当だが、現状 E0601/E0603/E0604 に safe fix がなく観測差ゼロのため先送り。interface 診断に safe fix が付くなど価値が具体化した時点で再検討する（[検討の記録](decisions/2026-11-05-gomi-conformance-in-gom-fix.md)）。2026-11-24 wave43 lane E で再確認 — 状況不変、保留を維持


## Future work（v1 では扱わないと決めたもの）

- 省略可能引数とデフォルト値 → defaults record + `{base with x = v}` パターンで代替する方針に収束（2026-11-19、[sketch](sketch/2026-11-19-labeled-args.md)）。record→ラベル引数の spread は wave29 lane C で実装済み（`f ~..opts`、[decision](decisions/2026-11-21-record-spread-arg.md)、spec 3 章）
- `|?>` の自動ラップの文言を設定可能にする — 案 C（現状維持 + 回避経路の文書化）を採択（2026-11-23、[decision](decisions/2026-11-23-pipe-try-wording.md)）。文言を変えたい消費側は `*rt.StepError.Step` の読み出し・`rt.StepErr` + `Result.map_err`・`try`+`match` で足りる（spec 9.2 節）。書式指定やステップごとの構文（案 A/B）は需要が出た時点で再検討

- ローカル let 多相 — v1 は単相のまま維持（案 A 現状維持、2026-11-23 採択 — [decision](decisions/2026-11-23-local-let-polymorphism.md)）。障壁は relaxed value restriction ではなく Go 側の emission（ローカル generics が存在しない）
- `List` のハイブリッド表現（chunked / unrolled list、所有権フラグ付きの反転ストレージなど）。先頭追加を償却 O(1) に戻す案。P0-3 でスライス表現（`type List[A] []A`）を採用したが、ユーザーレベルの `x :: acc` 型の逐次構築が支配的なワークロードで再検討する余地がある（[sketch: P0-3](sketch/2026-11-02-p0-3-list-representation.md)）
- vendoring 関連（wave42 lane D/E で解消）: (1) ~~Go 1.22+ の workspace vendoring（`<workroot>/vendor`、`go work vendor`）~~ — wave42 lane E で loader が `<workroot>/vendor` を module vendor より優先して見るように（`vendorDir()`、workspace では `-mod=readonly` リトライ）(2) ~~`gom list` 外部列挙への module 側 `vendor/` walk の追加~~ — wave42 lane D で実装: vendor mode 有効時に `<modRoot>/vendor` 配下の `.gomi` 所在を vendored パスで列挙（dirOf の vendor 優先解決と同じ規則）
- チャネルで送れる値を型で制限する仕組み（Rust の `Send` 相当）
- `Char` ↔ `Int32` の暗黙の橋渡しを許すか: Go の `rune` 引数 API には `Int32` を渡す必要があり `Char` 値は `Go.conv` を通す。両者の Go 表現は同じ `rune` なので機械的に相互変換可能だが、暗黙変換や専用組み込みを足すかは未決 — v1 は `Go.conv` 明示のまま、ユースケースが集まってから再検討（[problem](problems/2026-11-06-rune-char-correspondence.md)、wave20 lane4 で台帳化判定）
- `deriving` 相当の自動生成（辞書渡しの辞書値をコンパイラが合成する方向）— `Ord` 限定導入は見送り決定（[decision](decisions/2026-11-19-deriving-declined.md)）。対象が広がり十分便利になるなら再考の余地あり
- scoped cleanup（[decision](decisions/2026-11-21-scoped-cleanup.md)）の拡張: 案 D 現状維持 + 代替経路の文書化を採択（2026-11-23、[decision](decisions/2026-11-23-scope-cleanup-extension.md)）— `GoError` 以外への合流は `run_result` → `Result.map_err`、取得+登録はユーザー helper で足りる（文書化は wave35 lane B で実施済み）。案 A–C は将来の余地として残す。result-leak 検査の案 B（result-taint flag + `.gomi` export）は wave35 lane E で採択・wave36 lane C/D で実装済み（[decision](decisions/2026-11-23-result-taint-gomi-export.md)）
- `iota` 流の Go 定数セット宣言 — sum type や `let` 定数で代替になるが、Go API の定数群を gom 側から作る面はない（sandbox 探索 — [sketch](sketch/2026-11-23-sandbox-missing-features.md)）。wave47 では見送り（2026-11-25、[prompts](sketch/2026-11-25-wave47-prompts.md)）
- nominal bitflag type: go/ast parser の `type alias Mode = Int` は bit flag を unnamed `Int` として通す。誤ったbitや他の`Int`を型で区別したい需要はあるが、v0.1では既存bit演算で足りるため将来検討（[wave76 lane G1監査](sketch/2026-12-03-wave76-lane-g1-goast-audit.md)）
- platform conditional compilation（build tag / GOOS・GOARCH 条件付き file）: v0.1/v1 は platform independent package を維持し、constraint 付き `.gom` ファイル名は unsupported として拒否する方針（wave78 lane T、[decision](decisions/2026-12-03-platform-constrained-gom-files.md)）。platform dependent `.gomi` を含む全体設計の需要が集まれば再検討
- cgo、`unsafe`、`reflect` の本格的な扱い
- `gom install` — 書き換え後の selfish リポジトリのような gom 製バイナリをリポジトリ指定でインストールする経路（`go install` 相当）。module-local な依存の推移的 emit は wave48 lane C で解消済み。残りは外部 module / install 先 / cache との関係の設計（podhmo 要望、2026-11-24、wave43 lane F）
- セルフホスト（コンパイラを Gom で書き直す）

エフェクトシステム、高度な所有権型、独自 GC は急いで導入しない。型クラスは不採用（明示的辞書渡し — [decision](decisions/2026-11-19-ad-hoc-poly-dict-passing.md)）。
