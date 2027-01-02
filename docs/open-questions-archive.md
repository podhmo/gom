# 未決事項と future work archive

解消済み (`[x]`) の open question を保管する。live 台帳は
[open-questions.md](open-questions.md)。ここは規範ではなく履歴であり、
追記時は live 台帳から項目本文を移す。見出しは元の分類を写す。

## 記録

## 未決事項

### 言語機能

- [x] Byte ergonomics — **決着**: byte literalや`Byte` ordering/arithmeticは変えず、ASCII/control byte constantsを`ascii` stdlib moduleへ追加する。名前はcanonical ASCII名とし、Enter / Backspace keyのsemantic aliasは持たない（wave120 lane C、[decision](decisions/2027-01-01-ascii-byte-constants.md)、[検証](sketch/2027-01-01-wave120-lane-c-ascii-byte-constants-verify.md)）

- [x] ordinary codeでのassertion意味論 — **決着**: `assert`/`assert_eq`はtest oracle専用とし、ordinary codeではE0803のまま禁止する。validationは`Result`、未実装の穴は`todo`、contract failureはGo boundaryのpanicに寄せる（wave103 lane B1、[decision](decisions/2026-12-16-ordinary-assertions-test-only.md)、[検証](sketch/2026-12-16-wave103-lane-b1-ordinary-assertions-verify.md)）。panic semantics実装（B2）は不採択
- [x] `.gomi` private claim の exact representation drift をどう扱うか — **決着**: exact claim driftはfail-openで公開面へ戻し、`gom info`がW0005 warningを出す（wave90 lane A、[decision](decisions/2026-12-05-gomi-stale-private-claim-warning.md)）
- [x] nonempty list invariantをstdlibへ入れるか — **決着**: 現時点ではstdlibへ入れず、project-local small recordで表す（wave90 lane B、[decision](decisions/2026-12-05-nonempty-list-local-record.md)）
- [x] OptionをResultへ畳むtraverse系helperを追加するか — **決着**: `Option.traverse_result`を追加（wave90 lane G、[decision](decisions/2026-12-05-option-traverse-result.md)）
- [x] 同じ値のstring literalを異なるescape spellingで書いた場合のpattern normalization — **決着**: escape decode後の意味値で正規化し、written spellingの違いはcoverage keyを分けない。`"\n"`と`"\u{A}"`は同じpattern、`"\012"`はNUL + `"12"`で`"\u{0}12"`と同じpattern。escape規則やchar / byte literal追加は変更しない（wave114 lane B、[decision](decisions/2026-12-30-string-literal-pattern-normalization.md)、[検証](sketch/2026-12-30-wave114-lane-b-string-literal-pattern-verify.md)）

### 最適化

- [x] Go named primitive typeのequality fallback — **決着**: underlyingがGo basic typeのnamed Go typeだけnative `==`へ下ろす（wave99 lane E、[decision](decisions/2026-12-06-go-named-basic-equality-native.md)、[検証](sketch/2026-12-06-wave99-lane-e-named-primitive-equality-verify.md)）。non-basic/unknown typeは`rt.Equal`のまま

### Go 相互運用 / generated Go API

- [x] `@method` 操作の cross-package Gom call — **決着**: cross-package call surfaceは`.gomi`のpositive `@method` declarationが公開するordinary package-level functionとし、receiver method call構文と自動公開は導入しない。abstract receiverをmethod contractへ載せ、method contractはGo interface satisfaction用のvisible lower boundとして使い、type-test exact oracleへは使わない（wave122 lane D、[decision](decisions/2027-01-02-gom-method-cross-package-call-surface.md)、[検証](sketch/2027-01-02-wave122-lane-d-method-call-surface-verify.md)）
- [x] 1 フィールド record の `@method` receiver 表現 — **決着**: interface underlyingへ潰れる1フィールドrecordの`@method` receiver制約をrepresentation契約として維持し、wrapper化は採用しない。canonical workaroundはmulti-field record wrapper。foreign abstract underlyingはimplementation compileでもrepresentationを証明できないためconservativeにE0420へ寄せる（wave122 lane E、[decision](decisions/2027-01-02-onefield-method-receiver-representation.md)、[検証](sketch/2027-01-02-wave122-lane-e-onefield-method-receiver-verify.md)）

- [x] fd / narrow unsigned integer bridgeの公開面 — **決着**: fd取得だけを`os.File.Fd` exact shapeへ限定し、Gom view `Int` / compiler-internal raw `Go.Uintptr`のnarrow bridgeとして公開する。general `uintptr` / `uint32`公開、file-mode bridge、unsafe相当はscope外（wave120 lane B、[decision](decisions/2027-01-01-fd-narrow-bridge.md)、[検証](sketch/2027-01-01-wave120-lane-b-fd-narrow-bridge-verify.md)）

- [x] type parameterを含むunion constraint — **決着**: exact termかつslice/pointer/non-variadic func/instantiated named type/generic aliasの組み合わせに限り、type argument確定後のconstraint代入検査を採用。go/typesで再構成できる引数は出力Go型identity、Gom宣言型を含む引数は同一Gom型のみを認めるsoundなfallbackで判定し、`List`はnamed `list.List`として匿名`[]T` exact termへ適合させない。近似項、map/chan/array/struct/interface内のtype parameter、variadic/generic func、自己参照、交叉、type set評価全般は非公開のまま（wave108 lane A、[decision](decisions/2026-12-29-go-typeparam-union-constraint.md)、[検証](sketch/2026-12-29-wave108-lane-a-typeparam-union-verify.md)）
- [x] instantiated generic named Go typeとgeneric methodの公開面 — **決着**: instantiated generic named typeをtype argument込みのopaque nominal typeとしてimportし、exact arity、instantiated method/field lookup、generic methodのdeclared-order inferenceとconstraint validation、unmappable receiverのE0501、generic aliasのpublic spelling保持を採用（wave107 lane M、[decision](decisions/2026-12-29-go-generic-named-use.md)、[検証](sketch/2026-12-29-wave107-lane-m-generic-named-use-verify.md)）。constrained constructorの直接適用、boundary再構成できないtype argumentのmethod set一般化、public target/alias混在の遡及正規化は残件
- [x] `extern go` overrideのscope — **決着**: signature viewはpackage unitで共有し、import aliasだけをfile-localに残す。重複overrideは同じ綴りでもE0202とする（wave103 lane A1、[decision](decisions/2026-12-16-extern-go-package-unit-scope.md)、[検証](sketch/2026-12-16-wave103-lane-a1-extern-shared-verify.md)）。file-local明記（A2）は不採択
- [x] unnamed compositeからnamed Go collection typeへの推論・conversion — **決着**: unnamed `Go.Slice`/`Go.Map`とunderlying全体の一致するnamed Go collection typeを値位置でimplicit conversionする。reverse directionも対象、container covarianceは入れず、method-bearing collectionはcollectionのデータ表現として対象とし、interface expected typeへの連鎖はしない（wave103 lane C1、[decision](decisions/2026-12-16-named-collection-implicit-conversion.md)、[検証](sketch/2026-12-16-wave103-lane-c1-named-collection-conv-verify.md)）。explicit `Go.conv`方針（C2）は不採択
- [x] imported Go unnamed slice（`List`）からnamed Go collectionへの変換連鎖 — **決着**: `List T`からunderlying全体が`[]T`に一致するnamed Go slice typeへの一方向chain conversionを採用。conversionはboundary copyとraw→named conversionの合成で、reverse chain、covariance、数値幅変換、interface chainingは入れない（wave104 lane A1、[decision](decisions/2026-12-16-list-named-collection-chain-conversion.md)、[検証](sketch/2026-12-16-wave104-lane-a1-list-named-chain-verify.md)）。explicit `Go.conv`方針（A2）は不採択
- [x] Go alias emission spellingのcomplete determinism — **決着**: import順reproがあったため、unexported/internal target occurrenceのtype handleにsessionのcopy-on-write alias snapshotを読むimmutable lookupを持たせ、alias packageを後から読んでもemission時に同じpublic spellingへ解決する。direct alias spelling、first-seen選択、canonical identityは不変。global discovery / public target canonicalization / Gom側alias意味変更はscope外（wave111 lane B、[decision](decisions/2026-12-30-go-alias-spelling-late-resolution.md)、[検証](sketch/2026-12-30-wave111-lane-b-alias-determinism-verify.md)）
- [x] nested collection conversion mismatchのdiagnostic provenance — **決着**: E0401のmain messageと`expected`/`actual`は内側の失敗pairのままにし、named/raw collection conversion比較では外側pairを`expected_collection`/`actual_collection`と`collection conversion context` noteへ出す（wave104 lane B、[decision](decisions/2026-12-16-collection-conversion-mismatch-provenance.md)、[検証](sketch/2026-12-16-wave104-lane-b-collection-provenance-verify.md)）

- [x] `@method` resultのinteger width narrowing semantics — 現行写像を維持し、result conversionのtarget width依存性をspecへ明記する（[decision](decisions/2027-01-01-method-int-width-result.md)、[prompts](sketch/2026-12-31-wave117-prompts.md)）
- [x] temporary receiverへのpointer method呼び出しの意味 — 現行semanticsを維持し、Unit-result pointer methodのtemporary receiver呼び出しをW0503で警告する（[decision](decisions/2027-01-01-temp-receiver-pointer-method.md)、[prompts](sketch/2026-12-31-wave117-prompts.md)）
- [x] malformed known directiveのregeneration preservation — payload / guard / 付着 / 対象宣言が壊れた登録済みinterface directiveをwarning付きでpositional verbatim保存する。file kind不一致directiveは保持しない（[decision](decisions/2027-01-01-gomi-malformed-directive-preserve.md)、[prompts](sketch/2026-12-31-wave117-prompts.md)）

### ツール

- [x] `.gomi` diffのpublic/private noise分離 — **決着**: positive-only regenerationが分離機構であり、section分離や外部summary toolは追加しない。`.gomi`はpublic contractとconsumer-visible metadataだけを残し、private implementation reviewは`.gom` / generated `.go`側で行う（wave123 lane C、[decision](decisions/2027-01-02-gomi-diff-noise-positive-only.md)、[audit](sketch/2027-01-02-wave123-lane-c-gomi-noise-audit.md)）
- [x] positive-only regenerationのdefault化とprivate claim migrationのrollout — **決着**: bare `gom info`は既存`.gomi`に対してpositive-onlyをdefaultとし、初回生成はmaximal seedを維持する。`--positive-only`はscript互換flag、`//gom:private`はlegacy互換入力とし、migrationはgom repository内dogfood → selfish → gom-usecases/goparserの順で行う。legacy claim読み込みはpositive-only release publish、first-party migration merge、scan zero、runbook/release note告知を条件に別waveで終える（wave111 lane A、[decision](decisions/2026-12-30-gomi-positive-only-default-rollout.md)、[検証](sketch/2026-12-30-wave111-lane-a-positive-only-default-verify.md)）
- [x] `gom guide -o`のgenerated copy更新 — **決着**: manifest確認付きの`--update`を採用し、copy先rootの`.gom-guide-manifest.json`で以前生成したbytesと現在bytesが一致するfileだけを上書きする。pre-manifest generated copyの移行だけ`--update --adopt`を使い、default拒否・symlink拒否・ユーザー編集file保護は維持する（wave107 lane R、[decision](decisions/2026-12-29-guide-generated-copy-update.md)、[検証](sketch/2026-12-29-wave107-lane-r-guide-update-verify.md)）。embed対象から消えたfile削除とstale entry掃除はscope外
- [x] concept searchのzero-hit UX — **決着**: zero-hitはsuccessful queryのまま、JSON Lines summaryへ`concept_search.queries` / `concept_search.results`を追加し、textではstderrへ`gom explain: no matching concepts`を出す。warning diagnostic化や`ok:false`化は不採用（wave106 lane D、[decision](decisions/2026-12-16-explain-concept-search-zero-hit.md)、[検証](sketch/2026-12-16-wave106-lane-d-concept-zero-hit-verify.md)）
- [x] `gom init`のtest dependency取得方針 — **決着**: `gom init`は`rt/testutil`/go-cmpを事前取得せず、`gom test`もgo.mod/go.sumを自動変更しない。初回testのmissing dependencyはwave101 lane Bのexact command diagnosticとdocs導線で回復する（wave103 lane D、[decision](decisions/2026-12-16-gom-init-test-dependency-resolution.md)、[監査](sketch/2026-12-16-wave103-lane-d-init-testdep-audit-verify.md)）
- [x] 長い関数適用をdirectな`match` scrutineeに置いたときのformatter layoutをどうするか — **決着**: formatterは変えず、complex scrutineeを`let`で名付けるstyle rule（wave90 lane D、[decision](decisions/2026-12-05-complex-match-scrutinee-style.md)）。その後goast feedbackでfrictionが残ることが確認され、wave93 lane Fで再評価することが採択された（[prompts](sketch/2026-12-05-wave93-prompts.md)）
- [x] generated Goの`//line` pathをinvocation cwd/argumentから独立させるか — **決着**: 最も近いGo module root基準のstable pathを採用（wave90 lane C、[decision](decisions/2026-12-05-generated-line-path-stability.md)）
- [x] `gom inspect` subcommand紹介のcoverageは足りているか — **決着**: 発見経路は足りる。concept summaryとdiagnostics guideへ役割差と`compile_ok` caveatを最小補強（wave90 lane I、[decision](decisions/2026-12-05-inspect-coverage-minimal-guide.md)）
- [x] exact private claim driftの運用コストをどう下げるか: goparserではtype-assertion (11件), struct-field (5), typeparam (5), param-ellipsis (5), interface-field (1) のdriftが観測され、internal refactorごとにexact claimの手動canonical更新が必要で、`.gomi`の手動修復はsubstring事故まで起きた。`fn`/`let` name-only durable claimは解決策**ではない**（wave87/90 decision維持）。候補: W0005 structured dataへのcanonical replacement同梱、`gom info` dry-run/reportモード、repair tooling。wave90 decisionの再検討条件（drift noiseが観測されたら）はgoparser証拠で満たされた（[例](https://github.com/podhmo/gom-usecases/blob/main/docs/sketch/ja/2026-12-05-goparser-param-ellipsis.md)） — **決着**: W0005/W0006 structured dataの`declaration`をcanonical replacementとし、read-only inspectionは既存の`gom info -o -`を使う。専用dry-run/report mode、repair tooling、`fn`/`let` name-only durable claimは追加しない（wave94 lane F、[decision](decisions/2026-12-05-gomi-private-claim-repair-boundary.md)）

### 言語機能 / 開発体験

- [x] match narrowing の残りの精度化をどこまで入れるか: same-scrutinee root constructor narrowing 以外に、guard 条件解析、literal/field path narrowing、複数 partial payload alternative の合成、interprocedural な絞り込み、alias 解釈を扱うか。contextual E0302 への移行時期・コード、進化検知を促す match スタイル支援も別 decision が要る（[lane D 検証](sketch/2026-11-27-wave50-lane-d-match-precision-verify.md)、[wave51 lane B 検証](sketch/2026-11-27-wave51-lane-b-match-narrowing-verify.md)）。wave88 lane Cとして採択し、特定候補へ先入観を置かず実害例と実装費用の証拠優先で調査する（[prompts](sketch/2026-12-04-wave88-prompts.md)）


### 開発体験 / 診断 — **決着**: root-level `as` aliasだけを次対象に選び、他候補は不採用（wave88 lane C、[decision](decisions/2026-12-04-match-narrowing-next-target-root-as-alias.md)）
- [x] compile fuzz の mutation coverage を structured package-context target で増やすか: wave62 lane B では `FuzzCompile` を single-file oracle のまま維持し、multi-file/dependency emit/extern backing を deterministic integration/spec/tutorial test の責務と決めた。それ以上の mutation coverage が必要になった場合、immutable package context を持つ別 fuzz target を設計する（[lane B 検証](sketch/2026-11-29-wave62-lane-b-fuzz-oracle-boundary-verify.md)）。wave88 lane Dとして採択し、multi-file同一package、dependency emit/import関係、extern backing/Go interopを再評価する（[prompts](sketch/2026-12-04-wave88-prompts.md)） — **決着**: immutable context + mutable callerの別target追加方向で決着（wave88 lane D、[decision](decisions/2026-12-04-compile-fuzz-package-context-target.md)
- [x] `gom explain` に concept catalog / concept search を広げるか: wave69 lane D では曖昧 record literal の当事者が見る E0407 へ type-prefixed literal の note を足し、error code catalog の範囲で閉じた。構文 concept 自体を検索できる面はない。需要が出たら concept entry の分類と error code catalog との関係を決める（[lane D 検証](sketch/2026-11-30-wave69-lane-d-record-literal-discovery-verify.md)）。wave88 lane Bとして採択し、LLM/agentが構文概念を正確に引く機械可読な導線を優先して調査する（[prompts](sketch/2026-12-04-wave88-prompts.md)） — **決着**: 小さいconcept card catalogを`gom explain`へ additive に足す方向で決着（wave88 lane B、[decision](decisions/2026-12-04-explain-concept-catalog-design.md)
- [x] `gom inspect` の利用を `gom explain` や compile error messageから案内できるか: exact-position型確認は `gom inspect hover --loc FILE:LINE:COL --json` にあるが、利用者が存在に気づきにくい。どのerror code / explain entry / message detailに案内を載せるとnoiseなく発見できるかを決める（podhmo、2026-12-04。wave87では不採用、wave88 lane Aとして採択）。scopeは監査と候補error codeの`gom explain` entryへのcurated案内prototypeまでに固定し、compile error textへの直接案内やexact `--loc`自動提示は行わない（[prompts](sketch/2026-12-04-wave88-prompts.md)） — **決着**: 候補error codeの`gom explain` entryへのcurated案内として実装（wave88 lane A、[decision](decisions/2026-12-04-inspect-discoverability-explain-guidance.md)

### 型システム

- [x] 実装の型がインターフェースより一般的な場合（実装が多相、`.gomi` が単相）を許すか — 許さない（厳格一致維持、案 B 採択・2026-11-23）。狭めたい場合は明示的な単相ラッパを書く（[decision](decisions/2026-11-23-gomi-monomorphic.md)）

- [x] 可変性: `Ref a` と可変配列 `Array a` 以外に可変構造を許すか — 可変構造の入口は builtin 集合のまま、宣言型はフィールド推移律で導出（`containsMutable` は tyCons 展開済み）。残る隙間は実装がパッケージ境界の向こうに隠れた型（extern 裏付け・abstract export 不透明化の両方）で `.gomi` の `//gom:mutable` directive を採択（wave36 lane G、[decision](decisions/2026-11-23-user-mutable-structures.md)）。**2026-11-24 実装済み** — wave39 lane D（spec §10）。`Ref` のメンバー面は wave25 で実装済み（[decision](decisions/2026-11-19-ref-members.md)）

### 言語機能

- [x] panic送出の最小surfaceを持つか — 需要不足のため非採用でclose（2026-12-03、wave77 lane C1）。goastでは`scanner_panic_size` 1箇所だけで、project-local `@extern`で足りる。`Panic.install` observer-only方針とrecover非採用は不変（[decision](decisions/2026-12-03-panic-raising-surface-not-adopted.md)、[検証](sketch/2026-12-03-wave77-lane-c1-panic-surface-verify.md)）

- [x] ADT variant metadata / generated adapter supportをどの層へ置くか — 決着（2026-12-03、wave77 lane R2）: compiler-generated metadata layerを採用。typed adapter generationはdomain policy固定、runtime reflection support単体はgeneric instantiation不能のため不採用。実装は後続lane（[decision](decisions/2026-12-03-adt-adapter-metadata-layer.md)、[検証](sketch/2026-12-03-wave77-lane-r2-adt-metadata-verify.md)）

- [x] cyclic function typeを自己参照的なvisitor/callbackのために許すか — 決着（2026-12-03、wave77 lane R1）: compiler changeなし。1フィールド関数 record `{ visit: Option Node -> Option Visitor }` が Go defined func typeへemitされる canonical spelling。transparent aliasの cyclic exceptionは不採用（[decision](decisions/2026-12-03-recursive-function-type-via-onefield-record.md)、[検証](sketch/2026-12-03-wave77-lane-r1-cyclic-fn-verify.md)）

- [x] ビット演算子の提供形: `|`/`&`/`^`/shift がなく、Go のフラグ合成（`os.O_APPEND|os.O_CREATE|os.O_WRONLY`）を `+` で代用するしかない。`<<`/`>>` は関数合成に使用済みで名称の余地が狭い（[problem](problems/2026-11-01-operator-coverage.md)、sandbox 探索 jot で再観測 — [sketch](sketch/2026-11-23-sandbox-missing-features.md)）。wave37 lane B で decision 化 — 三重字 `&&&`/`|||`/`^^^`/`<<<`/`>>>`（+`&&^`）を推薦（[decision](decisions/2026-11-23-bit-operators.md)、[prompts](sketch/2026-11-23-wave37-prompts.md)）。**2026-11-24 採択・実装済み** — wave38 lane B で `&&&`/`&&^`/`|||`/`^^^`/`<<<`/`>>>` として実装

- [x] nil の綴り: wave37 lane C — decision [2026-11-23-nil-spelling](decisions/2026-11-23-nil-spelling.md)（`Go.nil` ユニバーサル builtin）。**2026-11-24 採択** — 実装は wave38 lane C

- [x] 部分適用・`Unit` 残りの関数値が値位置に流れたときの lint: `fmt.Println` 等に残りパラメータを持つ関数値を渡すとエラーにならず `0x...` が印字される（同 sketch、probes/method の `string i` 事例）。wave39 lane C で調査 → [decision](decisions/2026-11-24-partial-application-lint.md) 採択: `ignore`・`_` 束縛・match `_` 腕の 3 面で `*types.Func` の捨てを警告（`//gom:allow` の warning 拡張が前提）。実装は wave40 lane A。**残問**: `any` 引数経由で Go へ渡る関数値は対象外（decision で明示的に open のまま。run 2 の recheck/partapp でも `fmt.Println f` が無警告で `0x...` 表示になることを再確認 — [log](sketch/ja/2026-11-24-sandbox-explorer2-log.md)）

- [x] record literal の文脈推論を型名前置 literal 以降も広げるか: wave49 lane B では `ValidatedOrder { id = 1, ... }` の型名前置 literal を第一案として採択した。expected type / field type を使う一般推論は **wave50 lane E として採択**（2026-11-27、[prompts](sketch/2026-11-27-wave50-prompts.md)）。scope は型名前置 literal 優先、静的に分かる expected type のみ使用、後続使用からの逆推論なし、`List.fold` probe 必須。**2026-11-27 実装済み** — wave50 lane E（[decision](decisions/2026-11-27-record-contextual-inference.md)、[検証](sketch/2026-11-27-wave50-lane-e-record-context-verify.md)）。ad hoc accumulator shape 自体を作る匿名 record 型は対象外

- [x] match の到達不能 arm / nested match の網羅性精度をどこまで上げるか: **wave50 lane D で decision**（2026-11-27、[decision](decisions/2026-11-27-match-nested-narrowing.md)）。same-scrutinee root constructor narrowing は採択し、実装は wave51 以降。contextual E0302 の移行、guard 条件解析、進化検知スタイル支援は別 decision（[検証](sketch/2026-11-27-wave50-lane-d-match-precision-verify.md)、[gap](implementation-gaps.md)）

- [x] Go 式の大文字 export / lowercase unexported を Gom の値名に導入し、`.gomi` 所有モデルを簡略化できるか: **不採用で close**（2026-11-30、[decision](decisions/2026-11-30-case-based-visibility-not-adopted.md)、[wave64 lane E 調査](sketch/2026-11-30-wave64-lane-e-case-visibility-verify.md)）。`.gomi` の役割は visibility list だけでは残り、uppercase constructor/type convention と lowercase public surface の移行 cost が大きいため現行モデルを維持する

- [x] `@`-attribute と `//gom:` directive の使い分け基準を決めるか: **決着**（2026-11-30、wave66 lane D、[decision](decisions/2026-11-30-metadata-attribute-directive-boundary.md)）。author-written declaration semantics / codegen contract は `@`、interface metadata・machine-written facts・diagnostic policy・file-scope metadata は `//gom:`。`//gom:embed` は生成する Go directive の mirror なので例外とする

- [x] `.gomi` 未記載の型を exported Go 名で出す現行挙動の正: **`.gomi` を Go 側 type visibility の正にする方針で決着**（2026-11-30、wave69 lane C、[decision](decisions/2026-11-30-gomi-type-export-visibility.md)）。未記載型は generated Go でも package-private にし、透明/abstract sum の variant visibility も `.gomi` に従わせる。実装は後続 lane

- [x] DMMF fit example は現在の言語機能でどこまで更新できるか: **wave52 lane D として採択・調査済み**（2026-11-27、[prompts](sketch/2026-11-27-wave52-prompts.md)、[検証](sketch/2026-11-27-wave52-lane-d-dmmf-fit-verify.md)）。`experiments/dmmf-fit` を nested match narrowing / constructor payload inference / labeled lambda seeding の probe 付きで更新し、generic pipe lambda 内の無名 record literal など残課題を分類した。調査 lane なので実作業 TODO には登録しない（[fit report](sketch/ja/2026-11-26-dmmf-order-taking-fit.md)）

- [x] generic higher-order pipe の lambda 内 record literal へ expected type をどこまで伝えるか: **wave53 lane A として採択・実装済み**（2026-11-27、[prompts](sketch/2026-11-27-wave53-prompts.md)、[decision](decisions/2026-11-27-callback-result-record-propagation.md)、[検証](sketch/2026-11-27-wave53-lane-a-callback-record-verify.md)）。callback 本体の結果位置にある無名 record literal へ前向き propagation する。二次 E0401 の一般抑制は backward inference 事例と混ざるため入れず、wave53 closeout で別の open question として登録

### テスト / パッケージ構成

- [x] `@test` helper 内 assertion — helper内で `assert` / `assert_eq` を許す場合の失敗位置と table-driven test のcanonical patternが課題だった（[gom#671](https://github.com/podhmo/gom/issues/671)、[evidence matrix](sketch/2026-12-16-wave101-lane-h-go-interop-evidence-matrix.md)、[review](https://github.com/podhmo/gom/pull/685#discussion_r4936774857)）。**決着**: test-only helperへcallerのtest contextをimplementation-onlyなhidden parameterで伝え、failure primary positionはhelper内assertion、messageの `called from:` はcaller chainとする。`snapshot`はtest名namespaceのためtest block専用、function declarationにならないtop-level `@test let` initializerのcontext captureはE0804として残す（wave102 lane F1、[decision](decisions/2026-12-16-test-helper-assertions.md)、[検証](sketch/2026-12-16-wave102-lane-f1-test-helper-assert-verify.md)）
- [x] Go の external test package（同じディレクトリに `package foo_test` を置く black-box test）へ対応するか: wave80 lane Aで `_test.gom` をfile-level test-only sourceとして受け入れたが、現行modelは「1 directory = 1 Gom package」のまま。Goの `foo_test` package相当を許すには package grouping、`.gomi`、generated Go、dependency/import解決の設計が必要。需要とblack-box testの価値を評価して採否を決める。wave82 lane Cで不採用と決定（PR #516 review、[wave82 lane C検証](sketch/2026-12-03-wave82-lane-c-external-test-verify.md)、[decision](decisions/2026-12-03-external-test-package-boundary.md)）

### 開発体験 / 診断

- [x] cross-phase error recoveryの suppression matrix と fixture規約を設計するか — wave83 lane Dで設計完了、damage分類・suppression matrix・fixture規約を作成（[設計](sketch/2026-12-04-wave83-lane-d-suppression-matrix-design.md)）
- [x] error recovery suppression matrix（phase横断の回復とcascade抑制）を採用するか — wave84 lane Aで採用。resolve/check→patternまでの診断回復に限定し、lower/codegenはerror時gate維持（[decision](decisions/2026-12-04-error-recovery-suppression-matrix.md)、[検証](sketch/2026-12-04-wave84-lane-a-error-recovery-verify.md)）

- [x] UTF-16 diagnostic position helper の dead API を残すか — **削除で決着・実装済み**（2026-12-03、wave78 lane U）。production caller 0件、LSP 復帰 decision なし、internal package で互換制約もなく再実装 cost がほぼゼロのため残さない（[decision](decisions/2026-12-03-utf16-position-helper-removal.md)、[検証](sketch/2026-12-03-wave78-lane-u-utf16-helper-verify.md)）

- [x] 継続行らしき字下げ行の誤パースを専用診断に畳み込むか: **wave54 lane F として採択・調査済み**（2026-11-27、[prompts](sketch/2026-11-27-wave54-prompts.md)、[decision](decisions/2026-11-27-continuation-line-diagnostics.md)、[検証](sketch/2026-11-27-wave54-lane-f-continuation-diag-verify.md)）。専用診断への畳込みは見送り、先頭の E0402 が関数型かつ後続行が深い字下げのときだけ pipe/parens の note を付ける方針。実装済み（[検証](sketch/2026-11-28-wave55-lane-b-continuation-hint-verify.md)）

- [x] `diag.Diagnostic` に汎用 `labels` / `details` を足すか: wave49 lane D では E0301 の `missing_patterns` を text 出力へ出す限定修正を先に行った。汎用 wire shape は **wave50 lane C で実装**（2026-11-27、[decision](decisions/2026-11-27-diagnostic-labels-details.md)）。代表利用は E0401 の let/return 注釈由来を示す副 span まで。if/match 腕や呼出し引数への伝播、typo 候補と error recovery は対象外（[problem](problems/2026-11-02-text-format-detail-block.md)）

- [x] 診断に出る dependency `.gomi` の絶対パスを相対化するか: **wave58 lane C で module-relative 化は不採用**。`span.file` は compiler が実際に読んだ host path を internal span / JSON / text で共有し、fixture portability は harness 側で扱う。external module の owner/version/replace 解決を失わず、editor/script がその環境で開ける実 path を残す方を優先する（[decision](decisions/2026-11-28-dependency-gomi-diagnostic-path.md)、[調査](sketch/2026-11-28-wave58-lane-c-gomi-diagnostic-path-verify.md)）

- [x] E0401 provenance を呼出し引数へ広げるか: **wave58 lane E で bounded 実装を採用**。statically resolved な Gom `fn` / constructor、明示かつ type parameter を含まない parameter annotation に限定し、flattened parameter index `pi` で provenance を引く。curried/labeled はこの index domain で扱い、Go callee・function value・`@method` call・generic parameter は v1 対象外（[decision](decisions/2026-11-28-e0401-call-argument-provenance.md)、[調査](sketch/2026-11-28-wave58-lane-e-call-argument-provenance-verify.md)）。実装は TODO DIAG-3 で **wave59 lane C として採択**（2026-11-28、[prompts](sketch/2026-11-28-wave59-prompts.md)）

- [x] E0401 provenance を generic record field へ広げるか: **wave60 lane C で現時点の実装は不採用**。単一 label は field declaration / type argument / use site のどこに付けても偽または不完全で、複合 provenance が必要。ただし `types.Type` が type argument span を持たず、alias expansion と call boundary をまたぐ substitution provenance model が未設計なので non-label を維持する。将来実装するなら field declaration + type argument 出現位置の複合 provenance に限定する（[decision](decisions/2026-11-29-e0401-generic-record-field-provenance.md)、[調査](sketch/2026-11-29-wave60-lane-c-generic-record-provenance-verify.md)）

- [x] 未 import Gom stdlib module candidate を出すか: **wave57 lane E で採用**。`list`/`option`/`result`/`cmp`/`str` に限定し、exact match は import 忘れ、OSA 距離 1 は typo candidate とする。short-name index は `gomimport` に残し、`build.Options` → `resolve.Config` へ注入する。alias は提案せず default short-name import を案内し、safe fix と Go package 探索は対象外（[decision](decisions/2026-11-28-e0201-unimported-stdlib-candidates.md)、[調査](sketch/2026-11-28-wave57-lane-e-stdlib-candidates-verify.md)）。実装は TODO 登録済みで **wave58 lane A として採択**（2026-11-28、[prompts](sketch/2026-11-28-wave58-prompts.md)）

- [x] local type shadowing 下の builtin constructor candidate をどう絞るか: **wave59 lane E で owner metadata 採用**。constructor symbol が owner type symbol を持ち、bare candidate は owner type が参照位置で visible な場合だけ残す。qualified candidate は wave59 lane B の table 選択に委ねる（[decision](decisions/2026-11-28-bare-constructor-shadowing.md)、[調査](sketch/2026-11-28-wave59-lane-e-ctor-shadowing-verify.md)）

- [x] module/type fallback constructor を E0201 typo 候補へ混ぜるか: **wave58 lane D で採用**。module member miss 後の same-named type fallback（`Option.Som`）と direct type-qualified constructor miss（`Shape.Circl`）に限定し、実際の resolution path が使う owning type constructor table から候補を取る。ownership/shadowing metadata は qualified form では不要。bare constructor typo と builtin constructor shadowing は別問題（[decision](decisions/2026-11-28-e0201-ctor-fallback-candidates.md)、[調査](sketch/2026-11-28-wave58-lane-d-ctor-fallback-candidates-verify.md)）。実装は TODO E0201-3 で **wave59 lane B として採択**（2026-11-28、[prompts](sketch/2026-11-28-wave59-prompts.md)）

- [x] E0204/E0503/E0704 は実装を足すか文書・コード表を直すか: **wave52 lane E として採択**（2026-11-27、[prompts](sketch/2026-11-27-wave52-prompts.md)）。E0204/E0704 は実装側へ寄せ、E0503 は retired にする。wave52 lane E で実装済み（[decision](decisions/2026-11-27-diagnostic-direction-e0204-e0704-e0503.md)、[検証](sketch/2026-11-27-wave52-lane-e-diagnostics-verify.md)、[gap](implementation-gaps.md)）

- [x] 診断 UX の次段をどの論点へ絞るか: **wave53 lane C として採択・調査済み**（2026-11-27、[prompts](sketch/2026-11-27-wave53-prompts.md)、[decision](decisions/2026-11-27-diagnostic-ux-next-step.md)、[検証](sketch/2026-11-27-wave53-lane-c-diagnostic-ux-verify.md)）。実装候補は E0401 expected type provenance の if/match 腕への伝播。実作業は closeout で TODO DIAG-2 へ登録

- [x] record 未解決に伴う二次 E0401 をどこまで抑制するか: **wave54 lane C として採択・調査済み**（2026-11-27、[prompts](sketch/2026-11-27-wave54-prompts.md)、[decision](decisions/2026-11-27-record-ambiguity-secondary-mismatch.md)、[検証](sketch/2026-11-27-wave54-lane-c-secondary-e0401-verify.md)）。field-set resolution 失敗時の recovery type を quiet meta へ寄せ、backward inference が必要な形で出る `got Unit` の二次 mismatch を抑制する方針。実装済み（[検証](sketch/2026-11-28-wave55-lane-a-quiet-recovery-verify.md)）

- [x] 診断 coverage meta-test は positive/negative assertion を区別するか: **wave52 lane C として採択**（2026-11-27、[prompts](sketch/2026-11-27-wave52-prompts.md)）。例外表が指名した test には承認済み positive assertion 形を要求する。wave52 lane C で実装済み（[decision](decisions/2026-11-27-diagnostic-coverage-positive-assertions.md)、[検証](sketch/2026-11-27-wave52-lane-c-positive-assertions-verify.md)）


- [x] resolved open questions archive sweep の基準と形式を決めるか: **実施済み**（wave71 lane E、[decision](decisions/2026-12-01-open-questions-archive-sweep.md)、[検証](sketch/2026-12-01-wave71-lane-e-openq-archive-verify.md)）。`[x]` は archive へ移し、埋め込まれた残問だけ liveへ分離する

- [x] resolve/type error 後のエラー回復をどこまで広げるか: 未定義名を error type として check に通す、pattern を宣言単位で走らせると 1 回の check で見える情報は増えるが、連鎖診断の抑止と fixture 設計が未決。wave82 lane Dでcross-phase recovery非採用と決定（PR #256 U5、[audit](sketch/2026-11-26-wave48-lane-g-owner-ideas-audit.md)、[wave82 lane D検証](sketch/2026-12-03-wave82-lane-d-error-recovery-verify.md)、[decision](decisions/2026-12-03-error-recovery-phase-boundary.md)）

### examples / 教材

- [x] module publish workflow を実例へ落とす境界を決めるか: **決着**（2026-11-30、wave66 lane F、[decision](decisions/2026-11-30-module-publish-workflow-boundary.md)）。実 publish は Go module proxy が解決する versioned dependency を正とし、toolchain release 前提・artifact freshness・local `replace` 除去・consumer update の runbook 方針を決めた。実際の初回 tag / release automation / docs 配置は後続作業

- [x] idiomatic-gom 的な設計・意思決定 skill を作るか: **作成済み**（2026-11-30、wave66 lane B、[skill](../skills/idiomatic-gom/SKILL.md)、[検証](sketch/2026-11-30-wave66-lane-b-idiomatic-skill-verify.md)）。domain modeling、error/nil boundary、Go interop ownership、mutation/concurrency、performance measurement を扱う。実使用レビューでの改善は別途

- [x] idiomatic-gom の実使用レビューと内容分離をどう進めるか: **決着**（2026-11-30、wave68 lane A、[decision](decisions/2026-11-30-why-idiomatic-separation.md)）。why/adoption fit は user-facing `docs/why.md` と README 導線、post-adoption design judgment は `skills/idiomatic-gom` に分離。DMMF-1 の 3 アーム実験（[PR #415](https://github.com/podhmo/gom/pull/415)）で idiomatic-gom の実効は確認済みなので、同じ実使用レビューはやり直さない

- [x] examples に library/module boundary の実用例を追加するか: **examples に project-template 型で追加する方針を採択**（2026-11-30、[decision](decisions/2026-11-30-module-layout-example-placement.md)、[wave64 lane F 調査](sketch/2026-11-30-wave64-lane-f-library-example-verify.md)）。初版 scope は publishable Gom library、Gom/Go consumer、最小 `@extern` shim に限定し、third-party dependency と multi-package application は含めない。実装は wave65 lane B。なお project-template 型という位置づけは wave74 lane D で supersede され、v0.1.0では `gom init` を templateの正、`examples/module-layout` を参照例とする（[decision](decisions/2026-12-02-v010-project-template-and-module-layout.md)）

### Go 相互運用

- [x] `gom fix` の sibling `.gom` resolution は build tag や条件付き package 構成をどう扱うか — 決着（2026-12-03、wave78 lane T）: constraint 付き `.gom` ファイル名は unsupported として拒否する方向を採用。`gom fix` の write allowlist / name resolution scope は広げない。conditional compilation は platform dependent `.gomi` を含む別設計（[decision](decisions/2026-12-03-platform-constrained-gom-files.md)、[検証](sketch/2026-12-03-wave78-lane-t-build-tag-boundary-verify.md)）

- [x] generic `(T, error)` の interface payload で落ちる `Option` 情報をどう復元するか: **復元せず拒否**（wave70 lane B、[decision](decisions/2026-12-01-go-func-generic-nilable-payload.md)）。`ProtectResult[T](func() (T,error))` に `Result (Option GoError) GoError` thunk を渡すと raw view では `T=GoError` に bind され、nil 成功値が `Ok None` ではなく nil を抱えた `Ok` に見える。instantiate 後の結果写像を再適用するか、raw 化で情報が落ちる推論を拒否するかを決める（wave69 lane A review で発見、[gap](implementation-gaps.md)。**wave70 lane B として採択**）

- [x] declared Gom type target の type-test implementability oracle を作るか: **作る**（wave70 lane C、[decision](decisions/2026-12-01-type-test-gom-methodset-oracle.md)）。builtin / imported Go concrete target は E0307 を出せるが、declared Gom type は `@method` conformance を `Go.Slice Int` のような boundary spelling まで exact に評価できず unproven のまま。builtin `Result`/`Option`/user sum/record/pointer の method-set 表現を一か所に寄せる設計が要る（wave69 lane B review で発見、[gap](implementation-gaps.md)。**wave70 lane C として採択**）

- [x] 未 import stdlib module candidate から import 追加 safe fix を出すか: **wave59 lane D で採用、wave62 lane A で実装済み**。comment-aware insertion、canonical sort、`gom fix` の duplicate/ordering ownership を条件に実装した（[decision](decisions/2026-11-28-import-addition-safe-fix.md)、[調査](sketch/2026-11-28-wave59-lane-d-import-safe-fix-verify.md)、[実装検証](sketch/2026-11-29-wave62-lane-a-import-safe-fix-verify.md)）

- [x] goroutine panic reporting policy を用意するか: **wave58 lane B で observer-only policy を採用**。gom が生成する `go {}` / `Task.spawn` の root で uncaught panic を structured report として同期観測し、必ず rethrow する。default は no-op、policy は process 初期化時に install、JSON Lines は encoder 例。`Task` capture 時に 1 回報告し `await` rethrow は marking で二重報告しない。Go library 内部の raw goroutine と fatal runtime error は対象外（[decision](decisions/2026-11-28-goroutine-panic-reporting-policy.md)、[調査](sketch/2026-11-28-wave58-lane-b-panic-reporting-verify.md)）。**wave59 lane A で実装済み**（2026-11-28、[実装検証](sketch/2026-11-28-wave59-lane-a-panic-reporting-verify.md)）

- [x] panic capture の boundary adapter を用意するか: **決着**（2026-11-30、wave68 lane F、[decision](decisions/2026-11-30-panic-capture-boundary-adapter.md)、[調査](sketch/2026-11-30-wave68-lane-f-panic-adapter-verify.md)）。言語 `recover`、arbitrary `Result` を通す `Go.funcN` 拡張、stdlib/rt/toolchain 生成の汎用 adapter はいずれも採用しない。現行の正は external dependency 境界に置く project-local の薄い `@extern` adapter とし、`Unit` → `func(struct{})` backing を Go が受ける。shape-matched generic helper を阻む `Go.FuncN` parameter 内 type argument inference だけは compiler bug TODO として分離する

- [x] Go ABI の方針: 生成される Go の API（型名・関数のシグネチャ・バリアントの struct 名）を、Gom のバージョンをまたいでどこまで安定させるか — 案 B 採択（決定的 emit の保証 + emit 名の衝突検出、名前の安定保証はしない — [decision](decisions/2026-11-23-go-abi-stability.md)）。衝突検出器は wave35 lane C で実装済み（emit 台帳 + W0601/W0602 + `gom dump -phase=emit` — [decision](decisions/2026-11-23-emit-name-collision-check.md)）

- [x] Gom の型が Go の interface を実装できるようにするか（v1 ではできない）。できるなら、どう宣言するか — wave25 lane D で実現可能性を調査済み、wave29 lane D で post-defined-type 世界の設計を decision まで固め（`@method` 属性 + 規約命名、.gomi は fn リスト、`InterfaceMethods` oracle — [decision](decisions/2026-11-21-go-iface-impl.md)）、2026-11-22 に採択。実装は wave30 lane C（[prompts](sketch/2026-11-22-wave30-prompts.md)）

- [x] `Go.Any` の検査面（型アサーション相当）— **wave38 lane F（調査→decision）として採択**: `Go.conv` では具象型へ取り出せない（E0507 — spec が明示的に拒否する設計）が、代替の面がないため `json.Unmarshal` で `any` に decode した値を触れない。panic 式 / `Option` 返り / `match` 拡張のどれで供給するか（[decision](decisions/2026-11-24-go-any-extraction.md) 採択 — comma-ok の `Option` 返り `Go.try_as` を唯一の面とする。**wave39 lane A で実装済み** — `Go.try_as x : Option T`（E0514））

- [x] `Go.Slice` の要素に Gom 宣言型を置けるか: wave37 lane D — decision [2026-11-23-goslice-gom-elem](decisions/2026-11-23-goslice-gom-elem.md)（`~` 制約の要素一致を Gom 側 `types.Equal` で見る案）。**2026-11-24 採択** — 実装は wave38 lane D

- [x] `Go.Slice` の gom 側コンストラクタ — **解消**: `let gs : Go.Slice T = xs`（`xs : List T`）の ascription で `List` → `Go.Slice` が通る。check の `conformExpr` → `sliceConv` が `ConvSliceToGo` を返し、lower が `.ToSlice()` コピーを emit する（run 2 の recheck は「面がない」として登録したが、レビュー指摘で発見・実測確認。`Go.conv` の明示キャストは gom 要素型で E0507、`Array` は `~[]E` を満たさず E0401 のまま）。コピーのため gom 側の `List` 本体は変わらないが、`slices.Sort`（順序のある要素）や `slices.SortFunc`（record — `Go.func2` 比較器）の結果は `Go.Slice` 側から読める — 用途は足りる（run 2 — [log](sketch/ja/2026-11-24-sandbox-explorer2-log.md)）

- [x] `%w` error wrapping の第一級サポート: 生成 `fmt.Errorf` が引数を box するため vet が `%w` を弾き、`wrap`/`wrapf` は `@extern` shim 退避。`Result` がある分第一級にしたい（selfish 移植 — [sketch](sketch/ja/2026-11-24-selfish-port.md)、wave43 lane F）— **wave44 lane A で解消**: Go 呼び出しの `any` 引数位置で Go 型の引数は `any(x)` に box せず素通しする emit に変更（`fmt.Errorf("%w", e)` が vet を通る。declared `Go.Any` 位置は従来どおり box）— [decision](decisions/2026-11-24-goany-arg-passthrough.md)、[検証](sketch/2026-11-24-goany-arg-passthrough.md)

- [x] `@method` の `Result` 返り許可（E0420 緩和）: `encoding.TextUnmarshaler` 系など error を返す Go interface を gom 型に実装できない。現状は同パッケージ `shim.go` に Go で書く回避（selfish 移植 — 同上 sketch、実装の制約: [implementation-gaps.md](implementation-gaps.md)）— **wave44 lane C で実装**: `Result T GoError` を許容し `(T, error)` に unwrap emit。非 `GoError` payload は引き続き E0420

- [x] `Result (Option T, U)` の payload Option を呼出し側でも宣言できるか: メソッド直呼びの n-ary result は verbatim 固定で `Ptr.to_option` の後包みが要る（selfish 移植 stage 4 — 同上 sketch）— **決着（wave45 lane G）**: verbatim 維持。nil ガードは後包み（pointee コピー）、同一性が要るときは `Ptr.is_nil` — [decision](decisions/2026-11-25-nary-result-ptr-verbatim.md)

- [x] スカラーリテラルの meta bind 遅延: 共有メタを持つ部分適用で供給リテラルが `?b` を先に builtin へ commit し want 側の宣言型に materialize できない（`pair "x"` の E0401 誤拒否、#215 escalate）。数値リテラルの pendingLit 式遅延をスカラーへ広げるか、部分適用の conform 順序を want-aware にするか — **解消（wave44 lane B）**: pendingLit 式の bind 遅延ではなく、静的に決まる fill の残余パラメータを want に pin する方式を採用 — [decision](decisions/2026-11-24-partial-app-pin-params.md)

- [x] `@extern` backing の Go implementation を gom toolchain が検査するか: **wave63 lane D で Go compiler boundary 維持 + generated type witness 追加を採択**（2026-11-29、[decision](decisions/2026-11-29-extern-backing-validation-boundary.md)、[調査](sketch/2026-11-29-wave63-lane-d-extern-validation-verify.md)）。`gom check` は handwritten Go を parse/typecheck しない。参照される backing の drift は現行どおり `go build` / `go test` が報告し、unused backing の穴は将来 generated `.go` の type witness で埋める。wave63 lane D は調査専用で witness 実装は TODO


- [x] N-ary `(T, U, ..., error)` payloadでも generic nilable payload inference の写像落ちを拒否するか: **拒否する**（wave71 lane A、[decision](decisions/2026-12-01-go-func-generic-nary-nilable-payload.md)、[検証](sketch/2026-12-01-wave71-lane-a-nary-payload-verify.md)）。trailing-error payload の各要素について、generic Go callee type argument が method-bearing interfaceへ bindされる raw-view inferenceを E0510 で拒否する
- [x] instantiated named Go type の method-set を type-test oracle へ載せるか: **載せる**（wave71 lane B、[decision](decisions/2026-12-01-instantiated-go-methodset-oracle.md)、[検証](sketch/2026-12-01-wave71-lane-b-methodset-oracle-verify.md)）。`types.Named.Origin()` + `types.Instantiate` で exact に判定し、不明と反証を分ける。公開 surface は generic named typeを隠す現行のまま変えない
- [x] stack を持つ error 値生成を stdlib helperへ入れるか、project-local shim recipeに留めるか: **extern recipeを案内する**（wave71 lane C、[decision](decisions/2026-12-01-stack-error-ergonomics.md)、[検証](sketch/2026-12-01-wave71-lane-c-stack-error-verify.md)）。stdlib helperや compiler special caseは入れない

- [x] imported Gom packageのgeneric ADTがtype-only useだけに現れる場合のconstructor metadata overlayを出せるようにするか: wave78 lane M1の残件。type declaration fieldにだけ現れconstructor useがない場合、unit内でowner variant payload shapeを再構成できずoverlayを出せない（schemaはdefining packageのregistrationから見える）。同じconcrete instantiationのproduction重複emitと長い1行registrationはwave81 lane Fで解消。goastではtype-only不足はconcrete `Option` instantiationが同unit内にあったため未観測（[goast適用結果](https://github.com/podhmo/gom/blob/bdcf03592d5f9202bb1c5d118bd6e86eea4a1767/docs/sketch/ja/2026-12-03-goast-main-update-fit.md)、[wave81 lane F検証](sketch/2026-12-03-wave81-lane-f-adt-metadata-emit-verify.md)）。wave82 lane Bで採用・実装済み（[wave82 lane B検証](sketch/2026-12-03-wave82-lane-b-imported-adt-overlay-verify.md)、[decision](decisions/2026-12-03-imported-adt-type-only-overlay.md)）

- [x] variadic defined function type への暗黙変換 — **決着**: raw `Go.FuncN`からmethod-less defined func typeへのimplicit conversionを値位置へ実装。variadic要素・通常引数・annotation/binding・record field・returnを対象にし、container型自体はinvariant、method-bearing defined func typeはexplicit `Go.conv`に残す（wave102 lane D1、[decision](decisions/2026-12-16-defined-func-implicit-conversion.md)、[検証](sketch/2026-12-16-wave102-lane-d1-defined-func-conv-verify.md)）

- [x] 空で非 nil な `Go.Slice` の生成 API — **決着**: `Go.Slice.empty ()` を採用。element typeは`Go.Map.make ()`と同じく期待型から推論し、capacity指定とempty literal構文は持たない（wave102 lane E1、[decision](decisions/2026-12-16-go-slice-empty.md)、[検証](sketch/2026-12-16-wave102-lane-e1-go-slice-empty-verify.md)）

### 最適化

- [x] multi-module buildでgoimport decode costを実測するか — wave83 lane Eで実測完了。8 module fixtureでmoduleあたり数ms・線形でhotspotなし、process-wide共有は見送り維持（[検証](sketch/2026-12-04-wave83-lane-e-decode-profile-verify.md)）

- [x] generated-code performance suite を小さい pair benchmark から広げるか — close（2026-12-03、wave78 lane E3）。rotation/allocation中心の再測定では `n8p1rotate` 1.11x〜1.12xが再現したが約0.29ns/op・1.2x未満で、allocation workloadのB/op/allocs/op ratioは1.00x。大規模suite・memory profile・shape限定tuningは不採用、現行小さいpair benchmark維持（[decision](decisions/2026-12-03-generated-code-performance-suite-scope.md)、[検証](sketch/2026-12-03-wave78-lane-e3-bench-reevaluation-verify.md)）

- [x] 生成コード特殊化ポリシー（curried HOF 側）: 呼出側 uncurry（flat fn params）を採択 — 宣言 >=2 本矢印パラメータを flat `func(T1',...,Tk') R'` にし、`Fold` の要素ごと確保を解消（~12×）。wave20 lane 2、[decision](decisions/2026-11-18-flat-fn-params.md)、[検証](sketch/2026-11-18-flat-fn-params-verify.md)。コピーしない共有スライス型（View）の案は [problems](problems/2026-11-04-shared-slice-view-type.md)

- [x] `concat` の O(k) スタック: `@extern fn` で `Concat` を impl.go の buffer loop へ — 総長 prealloc の 1 回コピー、O(1) スタック・O(n)・1 alloc（k=512 で 1.51ms → 21µs、~72×）。wave19 lane 3、[sketch](sketch/2026-11-18-concat-buffer-impl.md)

- [x] 独立 dir 並列コンパイルの実測ベンチ: wave21 lane3 で Kahn 層 + GOMAXPROCS ワーカー化済み（[decision](decisions/2026-11-18-parallel-dir-compile.md)）だが wall-clock の効果は未計測。複数 dir・dep 連鎖 fixture での計測は wave22 候補（prompts 草案 案4） → wave22 lane1 で実測: serial 比約 2.8 倍（単一プロセス化が支配的）、層内並列でさらに -22〜-32%（[sketch](sketch/2026-11-18-wave22-parallel-bench.md)）

- [x] generated match の payload extraction 由来の inline cost をさらに下げるか: **wave67 lane A で調査・修正済み**（[検証](sketch/2026-11-30-wave67-lane-a-payload-inline-verify.md)）。narrowed subject copy と single-use payload projection の 2 段 copy emission を削り、`scoref2p1` inline cost 54→34、`scoref2p2` 80→50。handwritten との残差は payload extraction ではなく invalid variant fallback 側。CI benchmark / regression threshold は引き続きなし

- [x] goimport の stdlib export data decode を process 内で共有できるか: module pool ごとの再 decode は大きな build で hotspot になりうるが、`importer.ForCompiler` の lookup は `*types.Package` ではなく export data reader を返す。decode 済み型 identity を保つ共有構成を prototype で確かめるまで実装不可。wave82 lane Eでprocess-wide共有は不採用と決定（PR #256 P1、Devin Review 指摘、[audit](sketch/2026-11-26-wave48-lane-g-owner-ideas-audit.md)、[wave82 lane E検証](sketch/2026-12-03-wave82-lane-e-goimport-decode-sharing-verify.md)、[decision](decisions/2026-12-03-goimport-decode-sharing.md)）

### ツール

- [x] `gom info` がprior `.gomi` の透明alias spellingを公開面で保持できるか — wave86 lane Aで採用・実装（[decision](decisions/2026-12-04-gomi-prior-alias-spelling-carry.md)、[検証](sketch/2026-12-04-wave86-lane-a-alias-spelling-carry-verify.md)）。同packageのarity-0 transparent aliasに限定し、expanded signature/type bodyが変わらない範囲でcarryする。parameterized/imported aliasとattribute付き宣言は別open question
- [x] durableな短いprivate-name claimを導入するか — wave86 lane Bで `//gom:private type T` を採用・実装（[decision](decisions/2026-12-04-gomi-durable-private-type-claim.md)、[検証](sketch/2026-12-04-wave86-lane-b-durable-private-type-verify.md)）。`fn`/`let` name-only形は別open question、auto-generated exact claimは現行維持

- [x] `--strict` / 診断フィルタ → 採用・実装済み（[decisions/strict-mode](decisions/2026-11-22-strict-mode.md)）: リラックスは `//gom:allow CODE` ディレクティブで relaxable コードのみ（初期 E0301/E0302）、厳格方向は warnings→errors の exit code（`-strict` / `-strict=CODES`、wave32 PR #129）

- [x] `gom init` が workspace で解決した依存の checksum をどう扱うか: **wave52 lane B として standalone checksum 必須を採択**（2026-11-27、[prompts](sketch/2026-11-27-wave52-prompts.md)）。init 先の module だけで解決できない依存を成功扱いにしない。wave52 lane B で実装済み（[decision](decisions/2026-11-27-init-standalone-checksum.md)、[検証](sketch/2026-11-27-wave52-lane-b-init-checksum-verify.md)、[gap](implementation-gaps.md)）

- [x] `gom init` 失敗時に新規作成した project file をどこまで rollback するか: **wave53 lane B として採択・実装済み**（2026-11-27、[prompts](sketch/2026-11-27-wave53-prompts.md)、[decision](decisions/2026-11-27-init-failure-atomicity.md)、[検証](sketch/2026-11-27-wave53-lane-b-init-atomicity-verify.md)）。失敗時は init が作成・変更した `go.mod` / `go.sum` / `main.gom` をすべて rollback する。non-overwrite 契約とユーザー既存ファイルは変えず、directory 作成自体は rollback 対象外

- [x] ~~`gom run`（`go run` 相当の実行経路）~~ → wave19 で採用・実装済み: compile → temp dir への `go build -o` → 子プロセス exec（引数 passthrough・exit code 保全・signal kill は 128+signal）。実行中の出力は対象プログラムが stdout/stderr を所有し、gom の JSON message stream は失敗時のみ（[decision](decisions/2026-11-18-gom-run.md)）

- [x] compile fuzz oracle を package unit / `@extern` backing 対応へ拡張するか: **wave62 lane B で現行 single-file oracle 維持を採択**。package-unit input model と synthetic `@extern` backing は入れず、multi-file/dependency emit/extern backing は deterministic integration/spec/tutorial test の責務とする。fixed dependency backing 自体は `testdata/spec/foreignpkg` 型で利用可能。structured package-context fuzz は需要が具体化した時点で別 decision（[decision](decisions/2026-11-29-compile-fuzz-oracle-boundary.md)、[調査](sketch/2026-11-29-wave62-lane-b-fuzz-oracle-boundary-verify.md)）

- [x] `gom info` が新規 implementation helper を public interface へ追加する default でよいか: **wave63 lane C で再生成時の新規 lowercase value private default を採択**（2026-11-29、[decision](decisions/2026-11-29-gom-info-new-helper-private-default.md)、[検証](sketch/2026-11-29-wave63-lane-c-gom-info-default-verify.md)）。`.gomi` のない初回 draft は従来どおり全メンバ公開の起点、同じ package directory の既存 `.gomi` を種にした再生成では public declaration にも `//gom:private` claim にもない新規 `fn` / 単一名 `let` を公開せず private claim として書く。型宣言と複数名 `let` は対象外

- [x] `gom info` 再生成で uppercase/type/multi-name `let` の default も見直すか: **現行範囲維持で決着**（2026-11-30、wave66 lane E、[decision](decisions/2026-11-30-gom-info-default-scope-unchanged.md)）。uppercase value は実質的な事故経路を確認できず、型と複数名 `let` の安全な private default には interface generation semantics の拡張が要るため、lowercase `fn` / 単一名 `let` 限定のままにする

- [x] unknown `//gom:` directive を診断するか: **決着**（2026-11-30、wave67 lane B、[decision](decisions/2026-11-30-unknown-gom-directive-diagnostics.md)）。main module の `.gom` / `.gomi` では warning、external module dependency の `.gomi` では forward compatibility のため無視。file-scope / declaration-attached では分けず、`gom info` の再生成では未知 directive を解釈せず保持する方針

- [x] generated `.go` の配置と ephemeral build の境界をどうするか: **wave63 lane B で beside-source emit 維持を採択**（2026-11-29、[decision](decisions/2026-11-29-generated-go-placement-boundary.md)、[調査](sketch/2026-11-29-wave63-lane-b-generated-placement-verify.md)）。out-of-tree overlay/cache は v1 の既定にせず、commit/ignore は利用境界で分ける。main module 内 app/tutorial は generated output ignore を許し、external module から使う library は `.gomi` と generated `.go` を artifact として publish する。clean checkout lint は生成順序または scoped lint 注記で扱う

- [x] 配布版の skill/docs を利用者へどう届けるか: **決着**（2026-11-30、wave67 lane G、[decision](decisions/2026-11-30-dist-guide-and-builtin-index.md)、[調査](sketch/2026-11-30-wave67-lane-g-dist-index-verify.md)）。dist guide の正は binary embedded resource + `gom guide` とし、`gom init` による SKILL.md 生成・module 同梱・upstream link は正にしない。実装は TODO の `gom guide` タスクで行う

- [x] compiler-registered メンバ（`Go.Map`/`Go.Slice`/`Ptr`/`Go.conv` 等）の署名索引をどう提供するか: **決着**（2026-11-30、wave67 lane G、[decision](decisions/2026-11-30-dist-guide-and-builtin-index.md)、[調査](sketch/2026-11-30-wave67-lane-g-dist-index-verify.md)）。compiler-owned member table の署名索引は `gom info` の read-only inspection 拡張に置き、`gom explain` や static reference の exhaustive table には置かない。`Go.conv` の変換関係や `os.Args` の型写像は semantics/reference の責務


- [x] `gom ide` の名前と発見導線は sufficient か: **`gom inspect` へ rename し、root help / `gom info -h` / embedded skill の cross-reference を入れて決着**（wave76 lane D、2026-12-03、[decision](decisions/2026-12-03-gom-inspect-command-name.md)、[検証](sketch/2026-12-03-wave76-lane-d-gom-inspect-verify.md)）。v0.1.0 は初リリースなので `gom ide` alias は残さない。`gom info` は package interface inspection、`gom inspect` は exact source-position inspectionという分担

- [x] moonbit `moon ide` 相当の inspection/search 面を gom toolingへ提供するか: **調査済み**（wave71 lane D、[調査](sketch/2026-12-01-wave71-lane-d-moon-ide-survey.md)）。最小候補は single-unit `gom ide hover/peek-def --loc --json`。registry/wildcard doc search、workspace fuzzy symbols、references/rename、codelensは現時点では過剰

- [x] `gom ide` exact-position inspectionの single-unit vertical sliceを実装するか: **実装する**（wave72 lane B として採択、2026-12-01、[prompts](sketch/2026-12-01-wave72-prompts.md)）。残りの scope 確認: wave71 lane Dの最小候補は `hover` / `peek-def` の `--loc FILE:LINE:COL --json`。reference index、rename、workspace fuzzy search、registry doc searchは含めない（[lane D調査](sketch/2026-12-01-wave71-lane-d-moon-ide-survey.md)）


- [x] `any` 引数経由で Go へ渡る関数値にも partial application lint を広げるか: **lintしないで決着**（wave72 lane C、2026-12-01、[decision](decisions/2026-12-01-any-partial-application-lint.md)）。raw Go `any` は値受け渡し境界であり、accidental partial applicationと deliberate function-value passingを静的に区別できない

- [x] `gom explain` の fragment example をどう検証するか: **fragment種別を formalize**（wave72 lane E、2026-12-01、[decision](decisions/2026-12-01-explain-fragment-examples.md)）。exampleは self-contained programではなく diagnostic-trigger fragmentで、coverage meta-test/compile validationの対象外

- [x] generic nilable payloadの post-instantiation validationを行うか: **provenance-based validationを採用**（wave72 lane A、2026-12-01、[decision](decisions/2026-12-01-postinstantiation-nilable-payload-validation.md)）。実装は TODO W72-A。direct `T` / trailing-error `Result` payloadを先に扱う

- [x] `%w` や project独自 frameを扱う汎用 error wrapping ergonomicsを用意するか: **汎用helperは作らない**（wave72 lane G、2026-12-01、[decision](decisions/2026-12-01-error-wrapping-ergonomics.md)）。`fmt.Errorf` `%w`、標準 `errors`、`rt.StepError`、extern re-viewで十分

- [x] docs-only変更のCIを軽量化するか: **generated docs syncだけの軽量CIを採用**（wave73 lane B、2026-12-01、[decision](decisions/2026-12-01-docs-only-ci-lightweight.md)）。workflow triggerは変えず、job内で conservative allowlistを判定し、docs-only PRでは error-codes/decisions index sync testだけを走らせる。main pushとmixed PRは従来どおりfull check/fuzz

- [x] goimport が要求する compiled export data の cold build cache cost をどこまで許容・低減するか: **Go build cacheへ委ねて許容**（wave73 lane E、2026-12-01、[decision](decisions/2026-12-01-goimport-cold-export-data-cost.md)）。cold compileは toolchain dependency compileであり、subprocess batching/file cache/decoded type共有の境界は維持するが、source-based loader・追加並列化・prewarmは採用しない


- [x] plain multi-result direct tuple要素を post-instantiation nilable payload validationへ含めるか: **含める**（wave74 lane Aとして採択、2026-12-02、[prompts](sketch/2026-12-01-wave74-prompts.md)）。`(T, int64)` の direct tuple要素は single-result `T` と同じ bare nil interface露出として拒否する。`([]T, error)` のcontainer内露出は未決のまま live open questionへ残す

- [x] post-instantiation validationの container内 nested result shapeをどこまで扱うか: **拡張しない**（wave75 lane A2、2026-12-02、[decision](decisions/2026-12-02-go-func-container-nilable-payload-validation.md)、[検証](sketch/2026-12-02-wave75-lane-a2-container-nilable-payload-verify.md)）。container要素内の explicit `Option` は `Go.funcN` raw representationを持たず validation以前に E0510 で拒否され、intentionalなbare nested elementには落とすべき provenanceがない。direct payload shape限定の現行scopeを維持する

- [x] 公開docs siteを versioned documentation にするか: **latest-only**（wave74 lane Cとして採択、2026-12-02、[prompts](sketch/2026-12-01-wave74-prompts.md)）。公開Pagesは main由来 latest/unversioned入口に確定し、v0.1.0固定版やhybrid versioning基盤は作らない。版付きdocs基盤はv0.2以降の roadmap判断へ残す

- [x] Go `context.Context` を全ユースケースでどこまでサポートするか: **専用言語機能を足さず Go interop / concurrency surface でサポートする**（wave81 lane A、2026-12-03、[decision](decisions/2026-12-03-context-support-boundary.md)、[検証](sketch/2026-12-03-wave81-lane-a-context-audit-verify.md)）。`Context` / cancellation / deadline / `Done` / `errgroup` / HTTP handlerは現行surfaceとguide/`@extern` recipeで足りると分類した

- [x] `gom test` pre-run failureのtext出力をどう見せるか: **`go test output` detailとして出す**（wave81 lane E、2026-12-03、[検証](sketch/2026-12-03-wave81-lane-e-gomtest-prerun-output-verify.md)）。pre-run stderrを `--format text` で主spanのあとに表示する

- [x] `gom inspect` を reference index / rename / workspace search / registry doc searchへ広げるか: dependency `.gomi` definitionはwave75 lane Iでproduction統合済み。cross-package implementation jumpはwave79 lane Aで実装済み。wave80 lane Bのdogfoodではforward navigationには有効だったが、reverse navigationの頻度は示せずreference indexの採否を変える材料は得られなかった。renameは前提不足、workspace fuzzy searchはripgrepへの優位が見えず、registry doc searchは基盤欠如のまま。implementation jumpの3 gap（builtin module cwd依存、generalized `let` fallback、type/pattern位置未到達）はwave81 lane B/C/Dで解消したので、次は修正後のinspectをdogfoodしてreference indexの採否を再評価する。wave82 lane Aで現行forward navigation scope維持と決定（[lane B検証](sketch/2026-12-03-wave80-lane-b-inspect-jump-dogfood-verify.md)、[wave82 lane A検証](sketch/2026-12-03-wave82-lane-a-inspect-dogfood-verify.md)、[decision](decisions/2026-12-03-gom-inspect-reference-index-boundary.md)）

- [x] 同一type内の複数variantが同名payload slotを持つとき、inspect implementation jumpにvariant identityを配線するか: **wave85 lane Cで配線を採用・実装**。実害例ではfallbackではなくwrong targetだったため、named variant payload slotへdeclaring constructor identityを載せ、implementation jumpはそのvariantだけを走査する（[decision](decisions/2026-12-04-variant-payload-ctor-identity.md)、[検証](sketch/2026-12-04-wave85-lane-c-variant-payload-ctor-identity.md)）

- [x] `Go.Slice` / `Go.Map` / `Go.Any` などqualified builtin typeにもinspect hover説明を出すか: **wave85 lane Dで採用・実装**。definitionは捏造せず、`Go.Slice` / `Go.Map` / `Go.Any` はspec 8.3、`Go.FuncN` はspec 8.8への短いポインタをhover `doc` へ出す（[decision](decisions/2026-12-04-qualified-builtin-type-inspect-doc.md)、[検証](sketch/2026-12-04-wave85-lane-d-qualified-builtin-hover-verify.md)）

- [x] `_test.gom` 移行で残った古い `<base>_test_test.go` artifactを検出・除去できるか: **wave85 lane Gで自動削除を採用・実装**。gom generated markerを持つ旧layout artifactは `gom test` が削除し、markerのない手書きfileは触れない（[decision](decisions/2026-12-04-stale-test-gom-artifact-cleanup.md)、[検証](sketch/2026-12-04-wave85-lane-g-stale-test-artifact-verify.md)）

- [x] errorを含むunitで独立した宣言だけlower/codegenへ進めるか: **wave85 lane Aで不採用**。宣言依存graphとfiltered lower/codegen unitの設計費用に対し、`.gomi` output withholdingとpackage main artifact価値の薄さから現行unit gateを維持する（[decision](decisions/2026-12-04-error-unit-independent-lower.md)、[検証](sketch/2026-12-04-wave85-lane-a-independent-lower-verify.md)）

- [x] prior `.gomi` alias spelling carryを parameterized/imported alias や attribute 付き宣言へ広げるか: **same-package parameterized aliasと`@method` carryは採用、imported alias carryは見送り**（wave87 lane A、2026-12-04、[decision](decisions/2026-12-04-gomi-alias-carry-parameterized-method.md)、[検証](sketch/2026-12-04-wave87-lane-a-alias-carry-extension-verify.md)）。`@extern`は`.gomi`では無効なのでcarry対象になり得ない

- [x] `fn` / `let` にname-only durable private claimを導入するか: **導入しない**（wave87 lane B、2026-12-04、[decision](decisions/2026-12-04-gomi-value-durable-private-claim-deferred.md)、[調査](sketch/2026-12-04-wave87-lane-b-value-durable-private-claim-investigation.md)）。exact canonical claimを維持し、drift noiseと明確なkind semanticsが観測されたら再検討する

- [x] `gom fix` でも `.gomi` 適合検査を走らせるか: **走らせない現行を維持し、定期再評価を終了**（wave87 lane C、2026-12-04、[decision](decisions/2026-11-05-gomi-conformance-in-gom-fix.md)、[調査](sketch/2026-12-04-wave87-lane-c-fix-gomi-conformance-recheck.md)）。interface診断にsafe fixが入ったときだけ再検討する

- [x] generated GoとGom source位置の対応をdebugger/profilerへ活かすか: **現行の`//line`対応は有用と確認し、追加実装は見送り**（wave87 lane D、2026-12-04、[decision](decisions/2026-12-04-debugger-profiler-source-map-usefulness.md)、[probe](sketch/2026-12-04-wave87-lane-d-sourcemap-debug-profiler-probe.md)）。Delveのbreakpoint/source/stepping/局所変数とpprofの`.gom`行帰属を確認した

- [x] stdlib `str` の最小面を超える文字列操作を広げるか: **現時点では広げない**（wave89 lane D、2026-12-05、[decision](decisions/2026-12-05-stdlib-str-surface-expansion-deferred.md)、[調査](sketch/2026-12-05-wave89-lane-d-str-surface-investigation.md)）。走査/fold系・panicしないslice/range操作ともに repo内需要と計測根拠がなく、`length/get/slice/runes`の最小面を維持する。Unicode一般処理は従来どおり対象外

- [x] complex `match` scrutineeのformatter layoutをgoast feedbackで再評価する: **現行style rule維持で決着**（wave93 lane F、2026-12-05、[decision](decisions/2026-12-05-complex-match-scrutinee-style.md)、[検証](sketch/2026-12-05-wave93-lane-f-match-scrutinee-layout-verify.md)）。`let`で名付けるruleがgoast feedbackと一致した。`match`専用layoutは式layoutの一貫性を下げ、head overflow時だけ`=`後で落とすlayoutはcontrol head幅のlookaheadまたは広いcanonical churnが必要なため採用しない

- [x] `float32`の公開面 — **決着**: `Float32`を第一級の固定幅数値型として公開し、`float32`のparameter/result/variadic element/exact union termをbridgeなしで扱う。`Float`との暗黙混合は入れず、`Go.conv`で幅変換する。bare float literalのdefaultは従来どおり`Float`で、generic type argumentを`float32`へ選ぶには型付き値または明示conversionを使う（wave108 lane C、[decision](decisions/2026-12-29-float32-first-class.md)、[検証](sketch/2026-12-29-wave108-lane-c-float32-verify.md)）

### 開発基盤（CI / テスト）

- [x] compile-only の検査を子プロセス `go build` からインプロセスの `go/types` 検査へ寄せるか: **wave94 lane Cで限定採用**（2026-12-05、[decision](decisions/2026-12-05-compile-only-go-types-boundary.md)、[検証](sketch/2026-12-05-wave94-lane-c-compile-only-go-types-verify.md)）。単一packageでlink/実行/Go diagnostic foldingを必要としないgenerated-output testに限りgo/typesを使う。workflow変更なし

- [x] generated `.go` artifactのreview noiseを減らせるか: **wave94 lane Hでclose**（2026-12-05、[decision](decisions/2026-12-05-generated-artifact-review-noise.md)、[検証](sketch/2026-12-05-wave94-lane-h-artifact-review-noise-verify.md)）。compiler側の安い勝ちはなく、per-line `//line`維持・metadata分離なし。review noiseはgenerated-file collapseとline-number正規化で扱う

- [x] fuzz (advisory) を PR ごとに回すか: **wave94 lane Dで頻度削減を採択**（2026-12-05、[decision](decisions/2026-12-05-fuzz-advisory-frequency.md)、[検証](sketch/2026-12-05-wave94-lane-d-fuzz-frequency-verify.md)）。既定実行はmain push + 週次scheduleに絞り、PRでは実行しない。workflow実装は別作業

- [x] CI で `go test` の結果キャッシュを使うか: 現状は `-count=1` で毎回全テストを実行し、テストが子プロセスで回す `go test` にも `-count=1` を付けている（再利用するのはビルド成果物だけ）。永続 GOCACHE は入ったので、`-count=1` を外せば入力が変わらないパッケージは `(cached)` で即終了し、小さい PR では test job がほぼビルド時間だけになる。ただし `-count=1` には経緯がある: コンパイラのテストは、Go の test cache から見て入力が変わっていなくても結果が変わりうる。子プロセス（`gom` バイナリ、生成 Go の `go build`/`go run`）が読むファイルや、生成 Go だけが使う runtime/stdlib は追跡されず、実際に stdlib を壊しても tutorial が cached 成功した（[TODO-archive](../TODO-archive.md) の tutorial runtime/stdlib 追跡 bug、[wave81 round](sketch/2026-12-03-wave81-round.md) の「codegen 変更後は `-count=1`」）。外すなら前提として、`tutorial/tutorial_test.go` の `trackGoInputs` のように入力をテストプロセス側で読んで登録する規約を全 E2E に広げ、漏れを検出する仕組み（例: main push だけは `-count=1`）も要る。漏れると古い成功が再生される — wave92 lane Bで **`-count=1`は現状維持、child process input tracking共通化後に再評価** と決着し、wave93 lane Bでtracking実装後に **PR側は外せるがmain push側はaudit用に残す** と再評価（[decision](decisions/2026-12-05-ci-test-cache-race-boundary.md)、[wave92検証](sketch/2026-12-05-wave92-lane-b-ci-cache-race-verify.md)、[wave93検証](sketch/2026-12-05-wave93-lane-b-test-cache-inputs-verify.md)）

- [x] race 検出器を全パッケージに掛け続けるか: 温まった状態のスイートは CPU 律速で、race 計装はインプロセスのコンパイラ実行を 2〜5 倍遅くする（race なし 38s / あり 43s だがパッケージ単位の CPU は数倍）。「全パッケージ race なし + goroutine を使うパッケージ（cmd/gom の並列 compile、goimport の loader、build の worker 群、fuzzutil の sandbox）だけ race あり」に分ければ CPU 時間は大きく減る。前提は「どのパッケージが並行性を持つか」を機械的に保つ方法（並行コードを足したら race 対象に入れ忘れない仕組み） — wave92 lane Bで **race対象分割はASTベースの機械判定ができるまで保留** と決着（[decision](decisions/2026-12-05-ci-test-cache-race-boundary.md)、[検証](sketch/2026-12-05-wave92-lane-b-ci-cache-race-verify.md)）

### Go 相互運用 / generated Go API

- [x] lowercase / unexported Go method の `@method` emit — 現行 `@method(GoName)` は uppercase 限定で、unexported method を emit できない。需要は 2 層ある: (1) unexported method を持つ Go interface の実装（実害は handwritten Go interface と generated Gom 実装を同じ package に混ぜる場合に限定される）、(2) exported type の helper method を Go の公開 API から外す（Go では定石だが、現行は method を諦めて private package-level function に下ろす workaround しかない）。implementation-only の lowercase verbatim emit を許すか、workaround に留めるかは未決。same-package 混在を仮定しなければ引数で受け取る unexported function で足りるので、論点は隠蔽ではなく private な手続きにも method 構文を使いたいかという表現方針に収斂する。導入するなら external interface の unexported method を同名 local method と誤照合しない package identity 処理が前提になる。wave113 lane Bとして採択 — **決着**: lowercase verbatim emitをimplementation-onlyで採用し、generated Go physical surfaceだけを変える。cross-package interface oracleではrequired unexported methodを常に不適合とし、same-package handwritten interface適合はGo compilerへ委ねる。Go keywordはverbatim名として受理しない（[decision](decisions/2026-12-30-lowercase-go-method-emit.md)、[検証](sketch/2026-12-30-wave113-lane-b-lowercase-method-verify.md)）

### ツール

- [x] Go API inventory / surface report — `go doc -all` 相当の generated Go 公開面を compiler の emit inventory 拡張（`gom dump -phase=emit` は現在 package-scope identifier だけで method/field が出ない）から出すか、generated Go の再解析で出すか。receiver type の公開性・package-level function・`.gomi` method set・generated Go method の matrix を review 可能にする方針は visibility exploration の提案参照。wave110 audit L、wave111 audit H、wave112 audit Gは不採択だが、wave113 lane Aとして採択 — **決着**: canonical outputはcompiler-owned structured emit inventoryのdeterministic JSONとし、generated Go reparseはintegration oracleとhandwritten additive検出に限定する。type / record-field / package-level member / method / generated-internal rowを分けるmatrixにする。schemaと最小CLI surfaceはimplementation laneで確定し、`GOSURFACE-INVENTORY-1` / `GOSURFACE-REPARSE-ORACLE-1`としてTODO管理へ移す（[audit](sketch/2026-12-30-wave113-lane-a-surface-report-audit.md)）
- [x] intrinsic inspection surfaceの均一化 — `gom info Go.Map`などは出るが`gom info Go`や`Go.Func1`は`stat ... no such file or directory`になり、`Go.funcN`/`Go.fnN` adapterのdiscoveryに失敗する。pseudo-packageやgenerated intrinsicをinfo surfaceに載せるかは未決。wave105 audit J、wave106 audit H、wave107 audit I、wave108 audit N、wave109 audit M、wave110 audit O、wave111 audit K、wave112 audit J、wave113 audit Iは今回不採択。wave114 lane Cとしてnarrow implementationを採択 — **決着**: `gom info Go`のnamespace indexと`Go.FuncN` / `Go.funcN` / `Go.fnN`（N=0..3）の最小detailを、`row <kind> <name> - <summary>`のcompiler inventory annotationとしてread-only表示する。structured inventory統合、JSON schema、`gom inspect`拡張、compiler intrinsic全般catalogはscope外（wave114 lane C、[decision](decisions/2026-12-30-go-intrinsic-info-inspection.md)、[検証](sketch/2026-12-30-wave114-lane-c-go-intrinsic-info-verify.md)）

### stdlib

- [x] 公開surface / signatureのnon-leading label migration — wave118 lane Dでdecision・実装（[decision](decisions/2027-01-01-stdlib-surface-labels.md)、[検証](sketch/2027-01-01-wave118-lane-d-stdlib-surface-verify.md)）。内部helper 7個は非公開化し、直接候補と`List.append`をlabel migration、`List.rev_append`はaccumulator shapeとして維持する

### Go 相互運用 / generated Go API

- [x] W0503のmethod value / alias経由coverage — wave118 lane Cでdecision（[decision](decisions/2027-01-01-w0503-indirect-coverage.md)、[検証](sketch/2027-01-01-wave118-lane-c-w0503-indirect-verify.md)）。temporary receiverから作られたmethod valueのwhole-symbol alias経由callを警告し、parameter / callback / aggregate経由は対象外とする

### ツール

- [x] build cache hit時の信任model — wave118 lane Aでdecision（[decision](decisions/2027-01-01-build-cache-trust-model.md)、[検証](sketch/2027-01-01-wave118-lane-a-cache-trust-verify.md)）。generated outputはbyte hash一致時だけ信用し、warning replayはせず、compile-time Go resolutionは`-mod=mod`をreadonlyへ寄せる

### ツール

- [x] stdlib public surface migrationのcodemod / upgrade guide — wave119 lane Aでdecision・実装（[decision](decisions/2027-01-01-stdlib-migration-codemod.md)、[検証](sketch/2027-01-01-wave119-lane-a-migration-codemod-verify.md)）。`gom fix -migration=stdlib-labels`へfinite rewriteを載せ、manual upgrade guideも追加する
- [x] generated Go surface diff / compatibility gate — wave119 lane Bでdecision・実装（[decision](decisions/2027-01-01-go-surface-diff-gate.md)、[検証](sketch/2027-01-01-wave119-lane-b-surface-diff-verify.md)）。snapshot diffはsurface factsを返し、baseline管理はexplicit file運用、logical signatureはadditive fieldへ載せる

### ツール

- [x] `gom run`のfile inputとlink unitのずれ — **決着**: file inputはrun packageの1 member指定とし、compile unitをdirect `.gom` siblingへ補完してdirectory link unitへ揃える。Go-style file-list linkは採らず、独立probeは別directoryへ置く。`helper.gom`指定でも同じpackageの`fn main`を実行する（wave121 lane B、[decision](decisions/2027-01-02-gom-run-file-input-package-unit.md)、[検証](sketch/2027-01-02-wave121-lane-b-gom-run-file-input-verify.md)）

### Go 相互運用 / generated Go API

- [x] extern callback auditのuser-facing統合 — wave126 lane Cで`gom extern audit`、project-local `extern-callback-audit.txt`、`gom.externaudit.v1`、compiler同梱`slices.SortFunc` allowを決定・実装した（[decision](decisions/2027-01-02-extern-audit-user-integration.md)、[検証](sketch/2027-01-02-wave126-lane-c-extern-audit-verify.md)）

### ツール

- [x] import解決の致命的失敗後のdiagnostic cascade整理 — wave126 lane Bのauditで、file-wide suppressionを避けてimport-unavailable provenanceでsignature依存のE0407 / E0510だけを抑制し、import diagnosticへ`dependent_inference="unavailable"`とnoteを付けるdecision候補を得た。summaryはemit済み診断の集計に留める（[audit](sketch/2027-01-02-wave126-lane-b-import-cascade-audit.md)、[gom#853](https://github.com/podhmo/gom/issues/853)）

- [x] import-unavailable inference suppressionのprototype境界 — wave127 lane Aで、resolverがload失敗したmoduleをcheckerへ公開し、unavailable module member由来のprovisional application / member chain / `Go.funcN` conversionへimport-unavailable provenanceを伝播させることを決定・実装した。inline lambda内の独立errorは残し、import cycle E0606も同じunavailable provenanceへ含める。summaryのsuppressed countは入れない（[decision](decisions/2027-01-02-import-unavailable-inference-suppression.md)、[検証](sketch/2027-01-02-wave127-lane-a-import-unavailable-verify.md)）

## Future work（v1 では扱わないと決めたもの）

- [x] ~~ラベル付き引数の制限の緩和~~ → 調査済み、unlabeled→labeled の一方向 introduction を採択・実装済み（2026-11-23、[decision](decisions/2026-11-23-labeled-arg-relaxation.md)、wave36 lane B）。meta へのラベル制約の後送りと位置引数の labeled 充填は reject

- [x] ~~`fn ~x -> x` のラムダラベル構文~~ → 実装済み（2026-11-23、wave36 lane F）。`fn ~x -> e` / `fn (~x: T) -> e` — `fn` 宣言の `(~x: T)` と対称の形

- [x] インクリメンタルビルドのキャッシュ — wave18 lane 2 で実装済み（[decision](decisions/2026-11-18-incremental-build-cache.md)）。依存 fingerprint の compile 時観測は wave48 lane B で修正済み

- [x] Core 検証器で Go 呼び出しの関数引数の表現を検査する — wave34 lane D で実装済み: `CallGo.FlatArgs` に宣言型由来のスロット arity を載せ、`core.Validate` が emitted repr（`callbackArity`）と照合して E0901。宣言型（rigid）を読む点が要 — instantiated 型は型変数下の関数型で arity が広がる（`internal/core/validate.go`、`TestCallGoCtorRefCallbackArity`）

- [x] W0502 `lintErrorsAsTarget` の `Ptr (Ptr E)` ケース: `**int` は `*int` が error 非実装かつ非 interface なので panic が証明可能（wave9 error-tail レビュー nit） → wave22 lane2 で実装済み: E が unnamed/interface 表現なら warn、named Go 型・record・abstract・メタは沈黙維持（[decision](decisions/2026-11-19-errors-as-nested-ptr-lint.md)）

- [x] `CtorApp`/`CtorRef` の `TypeArgs` を廃止して `Typ` の `Con.Args` を唯一の正にするか: podhmo 判定 (b) 採用（廃止）→ wave24 lane A で実装済み — `Typ` の `Con.Args` が唯一の正（[decision](decisions/2026-11-19-ctor-typeargs-removed.md)、元 [decision](decisions/2026-11-18-ctor-typeargs-authoritative.md)、棚卸し [sketch](sketch/2026-11-19-ctor-targs-b-inventory.md)）

- [x] `gom list` の列挙対象を外部 Gom パッケージまで広げる — wave41 lane C で `gom list -external` として実装: main module + `go list -m all` の build list 内 `.gomi` 所在を import パスで列挙（vendor 列挙は別項目のまま future work）

- [x] Go slice/map/string/unicode/strconv の primitive surface を stdlib/compiler へどこまで足すか — wave76 lane G2で compiler-owned boundary / compiler-owned操作 / stdlib・direct Go API / adapter の分担を決定（[decision](decisions/2026-12-03-go-primitive-surface-ownership.md)）

- [x] Go 互換 API を `.gom` から直接宣言する面をどこまで広げるか — wave76 lane G3で direct declaration surfaceは広げず adapter層へ置くと決定（[decision](decisions/2026-12-03-go-compatible-declaration-surface.md)）

- [x] immutable record と段階的構築/in-place rewrite の境界をどう設計するか — wave76 lane G4で general record field mutation / core in-place rewrite /専用bracket構文は採用せず、`Ref`・immutable rebuild・adapter層で扱うと決定（[decision](decisions/2026-12-03-goast-mutation-control-runtime-split.md)）
- [x] cyclic function type、ADT variant metadata の runtime discovery、panic/recover 相当を個別に扱うか — wave76 lane G4で個別化済み。cyclic function type、ADT metadata/adapter generation、panic送出surfaceをlive open questionへ分け、recover相当は非採用候補に留めた（[decision](decisions/2026-12-03-goast-mutation-control-runtime-split.md)）
- [x] goast/parser探索で得られた Gom/toolchain gotchasをどう分類し導線・機能・roadmapへ反映するか — wave74で分類、wave75 lane G2で導線とW0501 precision、wave75 lane Rでv0.1.0判断、wave76 G1〜G4でgoast移植入力のroadmap/decision反映を済ませたためclose（[wave76 round](sketch/2026-12-03-wave76-round.md)）

- [x] `.gomi`で既存public fn/let/type aliasがprivate化されたtypeを参照する場合のrepair境界 — wave98 lane Aで、type/type alias/fn/letを問わずprior public memberはauto-private/auto-publishせず専用errorで再生成を止めると決定（[decision](decisions/2026-12-06-gomi-existing-public-private-reference-error.md)）。実装はTODO化管理

- [x] PR test cacheのquota containment — wave98 lane Bで、full build cacheはcross-PR/main seedからrestoreし、PR cacheには抽出したtest result entriesだけを保存すると決定・実装（[decision](decisions/2026-12-06-pr-test-cache-results-only.md)、[検証](sketch/2026-12-06-wave98-lane-b-pr-test-cache-quota-verify.md)）
- [x] PR test cacheのpopulation率低下 — wave99 lane Cで、Go test cacheがfile inputをcontentではなくmtime/mode/sizeで追うためfresh checkoutのmtime差が主因と特定し、PR checkoutのmtimeをcontent-derived deterministic値へ正規化すると決定・実装（[decision](decisions/2026-12-06-pr-test-cache-deterministic-checkout-mtimes.md)、[検証](sketch/2026-12-06-wave99-lane-c-test-cache-population-verify.md)）。shard内並行干渉は別残件
- [x] `cmd/gom` test packageの長時間化とtest cache粒度 — wave98 lane Cで、同package内のtest groupingはtest binary単位cacheにより粒度を細かくできず、package分割とsharding重み付けもbenefit不足として不採用（[decision](decisions/2026-12-06-cmd-gom-test-cache-split-rejected.md)、[検証](sketch/2026-12-06-wave98-lane-c-cmd-gom-test-cache-verify.md)）
- [x] 大きなfileでのsymbol definition/reference navigation改善 — wave98 lane Dで、compiler nativeにはdeclaration名hitとbatch exact-position inspectだけを入れ、workspace search/references/queryはwrapperへ残すと決定（[decision](decisions/2026-12-06-inspect-batch-declaration-boundary.md)、[検証](sketch/2026-12-06-wave98-lane-d-navigation-boundary-verify.md)）。実装はTODO化管理

- [x] application precedence / negative literalのdiagnostic hint — **決着**: application-selector chainのover-applied unit literalと、空白位置まで限定したnegative literal applicationの2 shapeだけへ括弧noteを付ける。general precedence redesign、自動fixer、E0401 provenance全体の再設計は入れない（wave105 lane A、[decision](decisions/2026-12-16-application-selector-negative-literal-paren-hints.md)、[検証](sketch/2026-12-16-wave105-lane-a-precedence-hint-verify.md)）

- [x] format/string assemblyの導線 — **決着**: interpolation済み文字列には`fmt.Fprint`、formatを使うならconstant format+argsをcanonical recipeとしてguideへ追加し、exact message `non-constant format string in call to fmt.Fprintf`のE0001へ同じnoteを付ける。言語側format機能、`String + String`演算子、printf-like stdlib helperは入れない（wave105 lane E、[decision](decisions/2026-12-16-nonconstant-format-e0001-note.md)、[検証](sketch/2026-12-16-wave105-lane-e-format-guide-verify.md)）

- [x] concept discovery の `nil` / empty slice coverage — **決着**: `nil-and-empty-values` conceptを1件追加し、`nil` / `null` / `empty slice` / `nil slice` / `zero value`からcanonical docsへ繋げる。zero-hit warningは別live項目へ分ける（wave105 lane B1、[decision](decisions/2026-12-16-nil-and-empty-values-concept.md)、[検証](sketch/2026-12-16-wave105-lane-b1-nil-empty-concept-verify.md)）

- [x] raw Go `int`のgeneric constraint適合 — **決着**: `Go.Int`をboundary-only scalarとして公開し、`Go.conv`でraw `int`を明示選択する。integer literal既定・算術・orderingへは含めず、generic constraint検査は従来どおり出力Go型identityで行う。`Int`は`int64`、exact `int` termには`Go.Int`が適合する（wave108 lane B、[decision](decisions/2026-12-29-go-int-boundary-type.md)、[検証](sketch/2026-12-29-wave108-lane-b-go-int-constraint-verify.md)）
- [x] W0501のcallee側mutation契約 — **決着**: Go関数・methodのdoc commentにある`//gom:slice-nonmutating <param>...`をcallee側契約として読み、指定parameterへcopied sliceが渡るW0501だけを抑制する。parameterは名前指定でfail-closedに解決し、`.gomi` directiveとownership transfer一般契約はscope外。caller側`//gom:allow W0501`はthird-partyやcopy mutationが意図の場合に残す（wave108 lane D、[decision](decisions/2026-12-29-w0501-slice-nonmutating-contract.md)、[検証](sketch/2026-12-29-wave108-lane-d-w0501-contract-verify.md)）
