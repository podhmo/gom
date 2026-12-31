# 仕様・実装・文書のずれ

このリポジトリで見つけた「こことここがずれている」を残す台帳。
セッションをまたいで使う。仕様と実装だけでなく、文書同士、評価器と
生成コード、説明とテストのずれも含む。この台帳自体は規範ではない。

## 使い方

- 見つけたら末尾に `- [ ] **短い説明**` と該当箇所へのリンクを足すだけでよい。
  原因・優先度・修正方針・担当・番号付けは登録の条件にしない。
  未確認なら「未確認」と書いて登録してよい。既存項目があれば追記する。
- 解消したら `[x]` にし、「何を合わせたか」と検証・変更へのリンクを1行足す。
  作業中という理由だけでは解消扱いにしない。`[x]` 項目は定期的に
  [implementation-gaps-archive.md](implementation-gaps-archive.md) へ移し、live 台帳には未解消だけを残す。
- ここで正しい側を決めない。規範の所在は [AGENTS.md](../AGENTS.md) に従う。
  決定が必要なら decisions の draft → prototype → 検証の手順を使う。
- 実装する作業は [TODO.md](../TODO.md)、詳しい懸念・検証は problems / sketch に置き、
  台帳からリンクする。同じ説明を長く複製しない。台帳だけのメモでもよい。
- 未解消だけを探すときは `rg '^- \[ \]' docs/implementation-gaps.md`。

追記例: `- [ ] **短い説明**: A にはこう書かれているが、B ではこうなっている。`
次の行に `[仕様](spec.md)`、`[実装](../internal/goimport/mapping.go)` などの参照を足す。

## 記録

以下は実装・実行検証で発見、または関連資料から確認したもの。
未解消項目は網羅的な未実装機能一覧ではない。

- [x] **`//gom:role-method`のguard崩れがvisibilityを静かに反転させる**: `<name>` typo、payloadなし、非`@method`への付着はscannerが無視し、package-level functionが公開されたままになるうえ、known headなので再生成時にwarningなく消えうる（[監査](sketch/ja/2026-12-31-modifier-directive-consistency-audit.md)、[scanner](../internal/iface/rolemethod.go)）
  - 解消: 3形態をmain module / 明示入力の`.gomi`でW0011 warningへし、`gom info`のprior interface読み込みでも報告するようにした（[decision](decisions/2026-12-31-directive-metadata-warnings.md)、[検証](sketch/2026-12-31-wave116-lane-g-directive-warnings-verify.md)）
- [x] **登録済みdirectiveのmisplacement / malformed payloadとembed head overmatchが静かに無視または二重診断される**: `.gom`へ置かれた`.gomi`専用directive、detached directive、payload typoは効かずに無視され、`//gom:embedded`はembed prefix扱いとunknown W0004へ二重に乗る。連続する2個目のattributeはgenericな「attribute applies only to fn/let」errorだった（[監査](sketch/ja/2026-12-31-modifier-directive-consistency-audit.md)、[parser](../internal/syntax/parser.go)、[formatter](../internal/format/items.go)）
  - 解消: file kind / attachment / target mismatchをW0009、payloadやguard mismatchをW0010、embed headをtoken境界で判定し、2個目のattributeを専用E0101 messageへ揃えた（[decision](decisions/2026-12-31-directive-metadata-warnings.md)、[検証](sketch/2026-12-31-wave116-lane-g-directive-warnings-verify.md)）
- [ ] **stdlib private helperが`.gomi`公開面に残っている**: `stdlib/list/list.gom`は`length_go` / `sum_go` / `sumi_go`を`// --- private helpers ---`の下に置くが、`stdlib/list/list.gomi`は3つとも公開している。`stdlib/cmp/cmp.gomi`も`fold_min` / `fold_max` / `list_eq_loop` / `list_lt_loop`を公開しており、意図したpublic APIか初期draft残存かは未確認（[audit](sketch/2026-12-31-stdlib-signature-label-audit.md)）
- [x] **record field / variant payload / `@method` の型メンバ名衝突が invalid Go を成功扱いで生成する**: `foo_bar`と`fooBar`はどちらも`FooBar`へemitされるが、collision ledgerはpackage-scope中心で、record field同士、variant payload field同士、同一receiverの`@method`同士、fieldとmethodの衝突を前段診断しない。`gom check`/`gom build`はexit 0でもgenerated Goは`FooBar`重複やfield/method同名でcompileできず、`gom surface -check-generated`もmultiplicityを落として`match`を返す（[audit](sketch/ja/2026-12-31-consistency-confidence-audit.md)、[codegen](../internal/codegen/gen.go)、[method checker](../internal/check/method.go)）
  - 解消: 型メンバ衝突をE0421でcompile-time diagnosticへ寄せ、surface reparse oracleもduplicate declarationをunexpectedへ返すようにした（[検証](sketch/2026-12-31-wave116-lane-a-invalid-go-verify.md)）
- [x] **build cacheのrt/stdlib ABI keyがimporting module contextで解決されていない**: `cacheKey()`のコメントは`go list`がimporting moduleのbuild listでrt/stdlibを解決すると説明するが、`exec.Command`に`cmd.Dir`がなく、keyもinvocation全体で1値である。別moduleのcwdからの実行や複数module入力では、compile時のmodule-awareなloader解決とcache keyの前提がずれる（[audit](sketch/ja/2026-12-31-consistency-confidence-audit.md)、[実装](../cmd/gom/buildcache.go)）
  - 解消: ABI / Go env keyをpackage dirのmodule contextで評価し、Go loader pool単位でmemoizeするようにした。resolution failureもkeyへ畳み込む（[検証](sketch/2026-12-31-wave116-lane-d-cache-module-abi-verify.md)）
- [ ] **`@method` resultの`Int`/`Uint`→`int`/`uint` narrowingの意味論がspecにない**: specは`Int`/`Uint`を64-bitとし、method boundaryではroot `Int`→`int` / `Uint`→`uint`とするが、generated result conversion `int(v)` / `uint(v)`が32-bit targetで値を変えうること、およびそれを許す意味論なのかは書かれていない。正しい側（許容して明記、`Go.Int`系へ寄せる、32-bitで拒否等）は未決定（[audit](sketch/ja/2026-12-31-consistency-confidence-audit.md)、[spec](spec.md)、[codegen](../internal/codegen/decl.go)）
- [x] **panic policyのinstall timing契約がruntime docとspecの読み取りやすさでずれている**: runtimeは`InstallPanicPolicy`を「before spawning goroutines」と要求し、generated `go` rootは開始時にpolicy有無を見てdeferを置くが、specは「初期化時に登録する」とだけ述べ、開始済みgoroutineへ遡及しないことを明示しない。さらに`Task.spawn`はpanic時に現在のpolicyを読むため、契約外の遅れinstallでは`go`とobservable behaviorが違う（[audit](sketch/ja/2026-12-31-consistency-confidence-audit.md)、[spec](spec.md)、[runtime](../rt/panic.go)、[task runtime](../rt/task.go)）
  - 解消: spec §10へ「installはいかなる`go` / `Task.spawn`の開始より前に完了しなければならず、開始済みgoroutineへ遡及しない」ことを明記した（[検証](sketch/2026-12-31-wave116-lane-f-modifier-docs-verify.md)）
- [x] **anonymous record typeは実装が拒否するがspec/problemsは未決定のまま**: `fn f (p: { x: Int }) -> Int`は実装が`anonymous record types are not supported`で拒否する一方、`docs/problems/2026-11-01-record-type-syntax.md`はinline record typeの可否を未解決とし、specにも禁止が明文化されていない（[audit](sketch/ja/2026-12-31-consistency-confidence-audit.md)、[checker](../internal/check/typenv.go)、[problem](problems/2026-11-01-record-type-syntax.md)）
  - 解消: 現行拒否をdecision化し、spec §3 / §3.2とproblemをnamed record必須へ揃えた（[decision](decisions/2026-12-31-anonymous-record-types-rejected.md)、[検証](sketch/2026-12-31-wave116-lane-f-modifier-docs-verify.md)）
- [x] **文書の正の説明が後続決定へ追従していない箇所がある**: `docs/grammar.ebnf`はrecord type syntaxを「spec never defines」とする古いPROVISIONAL注記や現行に合わないspec節番号参照を残し、`internal/eval/doc.go`はlabeled parameter runsのreorderを`types.Equal`が許すと現行spec/types.Equalと逆に説明している（[audit](sketch/ja/2026-12-31-consistency-confidence-audit.md)、[grammar](grammar.ebnf)、[eval doc](../internal/eval/doc.go)、[type equality](../internal/types/equal.go)）
  - 解消: grammarのrecord関連PROVISIONAL注記とspec節参照を現行仕様へ更新し、eval docをlabeled parameter orderがtype identityの一部という現行`types.Equal`契約へ揃えた（[検証](sketch/2026-12-31-wave116-lane-f-modifier-docs-verify.md)）
- [ ] **deferred member applicationで`Go.funcN` inline lambdaの期待型seedが効かない**: 直接呼び出しでは`runner.New ().Do (Go.func1 (fn n -> ()))`が通るが、`fn x -> x.Do (...)`を後から`runner.New ()`へ適用する形ではE0510/E0407になる（[監査](sketch/ja/2026-12-31-go-boundary-consistency-audit.md)、[spec](spec.md)、[実装](../internal/check/apply.go)）
- [x] **`@method`のnon-nilable `Option` payloadがgenerated Go compile errorになる**: `Result (Option Int) GoError`を返す`@method`を`gom build`は通すが、生成された`T(nil)`変換が`go build`で失敗する（[監査](sketch/ja/2026-12-31-go-boundary-consistency-audit.md)、[spec](spec.md)、[check](../internal/check/method.go)、[codegen](../internal/codegen/decl.go)）
  - 解消: `@method`の`Result` payloadでも`Go.funcN`と同じnilability検査を行い、non-nilable `Option T`をE0420で拒否するようにした（[検証](sketch/2026-12-31-wave116-lane-a-invalid-go-verify.md)）
- [x] **Go boundaryのbuiltin判定がshadowingに弱い箇所がある**: file-local `type Any`が`Go.func0`のnilability検査をすり抜け、file-local `type Result`が`@method`でbuiltin `Result`としてunwrapされる（[監査](sketch/ja/2026-12-31-go-boundary-consistency-audit.md)、[実装](../internal/check/gofunc.go)、[実装](../internal/check/method.go)）
  - 解消: checker / codegenのGo boundary判定をdeclaration-aware identityへ揃え、file-local `Any` / `Ptr` / `Chan` / `Result` / `List`をbuiltinとして誤認しないようにした。reviewで見つかった`Go.nil`の非修飾`Any` / `Slice` / `Map`、`Ptr` receiver unwrap、`Unit` payload/parameterの残件も同じidentity判定へ寄せた（[検証](sketch/2026-12-31-wave116-lane-b-builtin-identity-verify.md)）
- [ ] **temporary receiverへのpointer method呼び出しの意味がGoとずれる**: `counter.New ().Inc ()`がtemporary変数経由でcompile成功しmutationが捨てられる。`internal/goimport/method.go`の「generated Go compile errorになる」というコメントとも実態が合わない（[監査](sketch/ja/2026-12-31-go-boundary-consistency-audit.md)、[実装](../internal/goimport/method.go)）
- [x] **specのgeneric method表現がGo仕様と合わない**: `docs/spec.md`に「method自身のtype parameterを持つgeneric method」とあるが、Go methodはmethod自身のtype parameterを持てない（[監査](sketch/ja/2026-12-31-go-boundary-consistency-audit.md)、[spec](spec.md)）
  - 解消: 監査の前提はGo 1.27より前の仕様だった。Go 1.27の`MethodDecl`はmethod固有の`TypeParameters`を持ち、repo fixtureもcompileされるため、specは正しく変更しない（[検証](sketch/2026-12-31-wave116-lane-f-modifier-docs-verify.md)）
- [x] **`@tailrec`第一級値禁止の範囲がspecと実装/decisionでずれている**: specは`let g = f`や実引数渡しを広く禁止するが、実装はmarked function自身のbody内だけを検査し、body外の関数値利用は通る。decisionもbody外利用は許可する趣旨（[監査](sketch/ja/2026-12-31-modifier-directive-consistency-audit.md)、[spec](spec.md)、[実装](../internal/lower/tailrec.go)）
  - 解消: spec §1.1をbody内のみ禁止へ限定し、body外利用は証明対象外と明記した（[検証](sketch/2026-12-31-wave116-lane-f-modifier-docs-verify.md)）
- [x] **`@extern`の`let`可否がspec内で矛盾している**: spec §1.1は`@extern`を`let`不可とする一方、§8.10は`@extern let`と`//gom:embed`を定義し、実装も受理する（[監査](sketch/ja/2026-12-31-modifier-directive-consistency-audit.md)、[spec](spec.md)）
  - 解消: spec §1.1を`fn` / `let`双方へ付与可能な現行仕様へ揃え、`@extern let`は§8.10へ委ねることを明記した（[検証](sketch/2026-12-31-wave116-lane-f-modifier-docs-verify.md)）
- [x] **stdlibの`@extern`高階関数の`.gomi`に`noescape`注釈漏れがある**: `List.map` / `List.filter` / `cmp.sort_by`はhandwritten Go実装がcallbackを保持しないように見えるがdirectiveがなく、Scope内の利用がE0419になる。同様の`List.sort_by`や`filter_map`には注釈がある（[監査](sketch/ja/2026-12-31-modifier-directive-consistency-audit.md)、[interface](../stdlib/list/list.gomi)、[interface](../stdlib/cmp/cmp.gomi)）
  - 解消: 3件のhandwritten implementationがcallbackを返却後に保持しないことを確認し、`//gom:noescape ... 0`を`.gomi`へ追加した（[検証](sketch/2026-12-31-wave116-lane-e-stdlib-noescape-verify.md)）
- [ ] **`//gom:abstract`が旧decision/specの説明と違い抽象性保存へ効いていない**: 2026-11-26 decisionはdirectiveでabstract化を表すとするが、現行実装とpositive-only decisionはprior `.gomi`にbare `type T`があればdirectiveなしでも抽象のまま維持する方向で、directiveは主に自分自身を再出力するだけになっている（[監査](sketch/ja/2026-12-31-modifier-directive-consistency-audit.md)、[旧decision](decisions/2026-11-26-gomi-abstract-private-carry.md)、[positive-only](decisions/2026-12-17-gomi-positive-only-regeneration.md)、[実装](../internal/iface/draft.go)）
