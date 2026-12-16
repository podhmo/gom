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

以下は 2026-11-03 の実装・実行検証で発見、または関連資料から確認したもの。
未解消項目は網羅的な未実装機能一覧ではない。

- [x] **incremental build cacheがposition-only editでgenerated `//line`を更新しない**: design/decisionはcanonical token hashからcomment・blank・位置情報を除くが、generated artifactは`//line file:N`に位置情報を含む。comment追加だけではcache hitになり、artifact freshnessとdebug位置が次のsemantic regenerationまで古いままになる。wave94 lane Hで確認（[検証](sketch/2026-12-05-wave94-lane-h-artifact-review-noise-verify.md)）。
  [設計](design.md) / [decision](decisions/2026-11-18-incremental-build-cache.md) / [実装](../cmd/gom/buildcache.go)
  解消: `.gom` input fingerprintへ実tokenの開始/終了行だけを並べたline-layout fingerprintを追加し、行を動かすposition-only editで再生成するようにした。columnや同じ行内のcomment/formattingではcache hitを維持する（[decision](decisions/2026-12-06-build-cache-line-layout-fingerprint.md)、[検証](sketch/2026-12-06-wave95-lane-b-cache-line-layout-verify.md)）。
- [x] **W0007 suppressionがnew draftではなく既存public type/aliasにも適用され、fn/letには適用されない**: specとwave96 decisionは「新しく公開面へ出すtype declaration」を対象とするが、実装はprior public type/aliasも抑止し、prior public fn/letはwarningなしでinvalid宣言を残す。wave98 lane Aで既存public memberはerrorで止める方針をdecision。
  [spec](spec.md) / [実装](../internal/iface/draft.go) / [decision](decisions/2026-12-06-gomi-existing-public-private-reference-error.md) / [検証](sketch/2026-12-06-wave98-lane-a-non-type-private-refs-verify.md)
  解消: existing public memberのhidden type参照をE0006で止め、new public type draftだけをW0007 suppressionへ限定した。type/type alias/fn/let/@method fn、stdout/write modeをCLI testで固定（[検証](sketch/2026-12-06-wave99-lane-a-private-reference-error-verify.md)）。
- [x] **複数名を束縛するtop-level `let`ではexact private claimがmember単位で適用されない**: interface生成は`let (a, b)`を`a`/`b`ごとの`let` memberへ展開するが、regenerationのprivate claim判定は単一名`let`だけを見る。E0006のrepairで参照memberを隠す場合、複数名`let`は単一`let`へ分けるか参照先typeを公開する必要がある。wave99 lane AではE0006検出だけをmember単位へ修正。
  [spec](spec.md) / [実装](../internal/iface/draft.go) / [検証](sketch/2026-12-06-wave99-lane-a-private-reference-error-verify.md)
  解消: 複数名`let`のregenerationをbound member単位へ分け、exact private claim・prior spelling・private reference conflict判定をmemberごとに適用するようにした。write/stdout modeとE0006 repair形をCLI testで固定（[検証](sketch/2026-12-15-wave100-lane-a-multi-let-private-claim-verify.md)）。
- [x] **all-native `Result`のnative struct equalityがinactive payloadまで比較する**: specのstructural equalityでは`Ok`/`Err`のactive payloadだけが意味を持つが、生成コードはflat structの`Value`と`Error`両方を`==`で比較し、Go callerがinactive fieldを変えたvalid `Result`で不一致になりえた。wave99 lane E reviewで確認。
  [spec](spec.md) / [実装](../internal/lower/equal.go) / [decision](decisions/2026-12-06-result-equality-active-payload.md)
  解消: builtin `Result`はpayloadが全てnativeでもgenerated comparatorへ下ろし、tagとactive payloadだけを比較するようにした。stdlib generated artifactsを再生成（[検証](sketch/2026-12-06-wave99-lane-e-named-primitive-equality-verify.md)）。
- [x] **phantom type argumentにだけ現れるimportを使うprior alias spellingが無効な`.gomi`を再生成する**: same-package transparent aliasの型引数がalias展開で消える場合、expanded signatureはそのimportを必要としない。prior declaration spellingだけをcarryすると、修飾子のimportがない無効なinterfaceになる。wave100 lane Aのreviewで確認。
  [実装](../internal/iface/draft.go) / [既存scopeメモ](sketch/2026-12-04-wave87-lane-a-alias-carry-extension-verify.md)
  解消: carry前にprior declaration textのimport qualifierがregeneration後のimport tableへ残ることを確認し、残らない場合はexpanded spellingへfallbackするようにした。builtin pseudo-package `Go`はimport不要、imported alias `Go`はimport必須として区別し、qualifier scanはcomment/string literalをskipする。複数名`let`のmemberでregression testを固定（[検証](sketch/2026-12-15-wave100-lane-a-multi-let-private-claim-verify.md)）。
- [x] **文字列中の`\$`はcheckとgenerated Goで意味がずれる**: `gom check`は`"\$"`を受理するが、generated Goにも`"\$"`が残り、Go compileで`unknown escape sequence`になる。v0.1.0 clean consumer探索で`gom guide -o`の文字列を試して発見。
  [再現](https://github.com/podhmo/gom/pull/667) / [観測](sketch/ja/2026-12-16-sandbox-explorer3-recheck.md)
  解消: string/char literalをGom escapeとしてdecodeしてからGo literalへrequoteし、`\$`・`\0`・`\u{...}`がgenerated Goでvalidになるようにした。evaluatorも同じdecoderを使う（[検証](sketch/2026-12-16-wave101-lane-a-dollar-escape-verify.md)）。
- [x] **`_test.gom`のextern overrideがproduction fileのGo member参照をtest-onlyにする**: `extern go`のsignature viewはpackage unitで共有されるが、overrideを`_test.gom`へ置くとextern symbolがtest-only宣言としてmember tableを占め、production fileの同名Go function参照がE0802になる。externはview調整なので、production側にraw Go memberを残すか、`_test.gom`内externを禁止するかの判断が必要。wave105 lane Gとして採択（[prompts](sketch/2026-12-16-wave105-prompts.md)）。
  [spec](spec.md) / [実装](../internal/resolve/resolve.go) / [再現付きissue](https://github.com/podhmo/gom/issues/702)
  解消: `_test.gom`のextern overrideをtest-only fileからの参照へ限定し、production fileはraw Go member signatureを見るようにした。ordinary `.gom`のoverrideは従来どおりpackage unit全体へ適用する（wave105 lane G、[decision](decisions/2026-12-16-test-extern-override-visibility.md)、[検証](sketch/2026-12-16-wave105-lane-g-test-extern-visibility-verify.md)）。
- [x] **named Go collection conversionがextern signatureのview照合に繋がっていない**: raw `Go.Slice` / `Go.Map`とunderlying一致のnamed collectionは値位置でimplicit conversionされるが、`extern go`の照合ではdefined func typeと違ってcollection equivalenceを考慮しない。raw Go collectionを返す関数をnamed collection resultとして公開するexternはE0509になる。wave106 lane Aとして採択され、compatible conversionとexact/raw-only extern policyのどちらにするかをlane内でdecisionする（[prompts](sketch/2026-12-16-wave106-prompts.md)）。
  [decision](decisions/2026-12-16-named-collection-implicit-conversion.md) / [実装](../internal/goimport/mapping.go) / [再現付きissue](https://github.com/podhmo/gom/issues/703)
  解消: extern parameter/result照合でもunderlying一致のnamed collection↔raw `Go.Slice`/`Go.Map`をcompatibleとし、backing共有のGo型変換をemitするようにした。`List` copy conversionはchainせず、要素invariant違反はE0509のまま（[decision](decisions/2026-12-16-extern-named-collection-views.md)、[検証](sketch/2026-12-16-wave106-lane-a-extern-named-collection-verify.md)）。
- [x] **named collection conversionの新旧記述がspec/guide内で矛盾している**: specのnamed collection conversion節とguide前半は`Go.Slice.empty ()` / `Go.Map.make ()`がnamed collection expected typeへ直接適合すると書くが、specのnil/empty節とguideの`Go.Slice.empty`節にはrawのみへ推論しnamed typeには`Go.conv`が必要という旧記述が残る。実装は新しい方で動く。
  [spec](spec.md) / [guide](../skills/gom-agent-guide/references/go-interop.md) / [issue](https://github.com/podhmo/gom/issues/703)
  解消: specのnil/empty節とguideの`Go.Slice.empty`節をnamed collection expected typeへのdirect inference/conversionに合わせ、raw専用/`Go.conv`必須の旧記述を除去した。あわせて`List`からnamed sliceへのchain conversionも同じ節へ同期した（wave104 lane A1、[検証](sketch/2026-12-16-wave104-lane-a1-list-named-chain-verify.md)、[decision](decisions/2026-12-16-list-named-collection-chain-conversion.md)）。
