# parameterized aliasと`@method`付き宣言のalias spelling carry

- 状態: 採用（prototype検証済み、検証: [sketch](../sketch/2026-12-04-wave87-lane-a-alias-carry-extension-verify.md)）
- 日付: 2026-12-04
- Supersedes: [gomi-prior-alias-spelling-carry](2026-12-04-gomi-prior-alias-spelling-carry.md) のうち「parameterized aliasは対象外」「attributeを持つ`fn`はcarryしない」という制限

## Problem

wave86 lane Aは同じpackageのarity-0 transparent aliasだけをcarry対象にした。しかし`type alias Box a = a`のようなparameterized aliasもtransparent aliasであり、expanded typeが同じなら同じ安全条件を適用できる。また`.gomi`で有効な`@method`付き宣言は、attributeが`FnDecl.Sp`の外にあるためcarry対象から外れていた。

一方imported aliasは、expanded typeへ直すとそのimport自体がdraft出力へ残らないことがある。spellingのためだけにimportを残すか、implementationの依存をどこまで根拠にするかは未決定だった。

## Decision

`gom info`のprior `.gomi` spelling carryを次の範囲へ広げる。

- 同じpackageのtransparent aliasは、type parameterを持つものも対象にする。carry条件はarity-0と同じく、prior/implementationのtyped surfaceが同じcontractであり、使っているalias宣言の型パラメータ数とbody typed equalityが変わっていないこととする
- `@method`付き`fn`はattribute行を落とさない形でcarry対象にする。attributeと`fn` keywordの間にあるcomment/directiveは宣言textへ含めず、unknown directiveは既存のpositional preservation、compiler-managed directiveは既存の再推論/引き継ぎへ任せる
- `@extern`はinterface fileで有効なattributeではないので対象にしない
- imported aliasは現状維持で対象外とする。expanded renderingではspellingのためだけのimportが消え、carryには「implementationが同じpathへ直接依存しているか」「interfaceだけの依存を足してよいか」「qualified spellingがtransparent aliasだったか」をtyped surfaceの外で別途確かめる必要がある。このlaneでは安全性を型とtestで示せる狭いscopeと言えない

alias spellingは引き続きdocumentationであり、conformance上の意味へ格上げしない。compiler coreへalias provenanceも足さない。

## 採らなかった案

### imported aliasもqualified spellingだけを見てcarryする

不採用。typed surfaceはtransparent alias展開後の型だけを持ち、そのqualified spellingがaliasだったかを直接は示さない。またimplementationがexpanded typeだけを使う場合、`.gomi`へspelling専用の依存を残すことになり、パッケージ依存グラフと循環の意味を変え得る。

### attribute gapをbyte sliceでそのままcarryする

不採用。`@method`と`fn`の間に`//gom:` directiveやcommentがあると、directiveのpositional preservationや再推論による出力と二重になる。attribute文法だけを読み、宣言本文と連結する。

## 影響

`Box Int`のようなparameterized alias spellingと、`@method`付き公開メソッド署名内のsame-package alias spellingが、expanded meaningが変わらない限り`gom info`再生成で保たれる。imported aliasは従来どおりexpanded spellingへ戻る。`gom check` / conformanceの意味は変わらない。

## Verification

wave87 lane Aとして、red fixture先行でparameterized aliasと`@method`付き宣言のspelling喪失を確認し、carry・parameterized alias target driftでの不carry・attribute gapのunknown directive非重複を`cmd/gom` testsで確認した。詳細は[検証レポート](../sketch/2026-12-04-wave87-lane-a-alias-carry-extension-verify.md)。
