# `.gomi` のmethod契約をrole-method directiveで表現する

- 状態: 採用（wave112 lane B prototype、[検証](../sketch/2026-12-30-wave112-lane-b-role-method-verify.md)）
- 日付: 2026-12-30

## 文脈

`@method` implementationは、Gomから呼べる普通の関数と、receiverを除去したGo methodの両方を生成する。たとえば`MarshalText`なら、Gom-facingなpackage-level functionと、`encoding.TextMarshaler`を満たすGo method adapterが出る。

現在の`.gomi`では、positiveな`@method` declarationを書くとpackage-level functionのvisibilityとreceiver typeのmethod contractが同時に入る。逆にdeclarationを書かなければ、generated Go methodが残っていてもGom importerはreceiver typeのmethod setを知らず、Go interface boundaryでinterface satisfactionを失う。

selfish#52で観測されたように、「Go interfaceのためにmethod contractは必要だが、package-level functionとしてはGom consumerへ見せたくない」ケースがある。`encoding.TextMarshaler` / `encoding.TextUnmarshaler` / `fmt.Stringer` / `http.RoundTripper`のようなrole interface向けmethodが典型である。positive-only regeneration後はabsenceがvisibilityの正なので、この2能力を分ける表現が必要だった。

## 決定

`.gomi`の`@method` declarationへ、次のauthor-written directiveを付けられるようにする。

```gom
//gom:role-method marshal_text as encoding.TextMarshaler or a similar role
@method(MarshalText)
fn (value: Kind) marshal_text () -> Result (List Byte) GoError
```

`//gom:role-method <name> [note]`は、直上の contiguous comment/attribute runに続く`@method` declarationにだけ意味を持つ。効果は次のとおりである。

- receiver typeのmethod contractにはdeclarationが残る。imported Gom typeは従来どおりGo interface satisfaction判定へ使える
- `<name>`のpackage-level functionはGom import visibilityへ入らない。consumerから`pkg.marshal_text`は見えない
- generated Goのphysical surfaceは変えない。implementationが生成するpackage-level functionとexported Go methodは残る
- `@method`ではないdeclaration、未知member、`<name>`を欠くlineでは効果を持たない。directiveはcommentなので、stale lineはcompile errorにしない

`<name>`は対象のGom関数名であり、必須である。directiveはdeclarationへ直結しているため対象特定だけなら不要だが、`//gom:abstract <name>`と同様、手編集や再生成でcommentが別declarationへ寄ったときのstale guardとして残す。名前が一致しなければ効果を持たない。

`[note]`は任意の人間向け注記である。`as encoding.TextMarshaler or a similar role`のように、開発者が意図したrole interfaceを示す用途を推奨するが、compilerはnoteをresolveせず、interface implementationを名前的な契約としてenforceもしない。Go interface implementationはstructuralであり、同じmethod形状を持つ任意のinterfaceを満たすため、interface名を意味論へ入れない。noteはpositive-only regenerationでdirectiveとともに保持する。

`gom info`の初回maximal draftはintentを推測できないためdirectiveを自動生成しない。既存`.gomi`にdirectiveがある場合、positive-only regenerationは同名の`@method` declarationへdirectiveを保持する。`gom info --drop-private-claims`のbefore/after検査では、method contract visibilityを変えるdirective差分もmigration差分として扱う。noteだけの差分はimporter semanticsを変えないためmigration差分にしない。

## 理由

method contractは型についてのmetadataであり、package-level function visibilityとは別の能力である。directiveを導入しないと、Go interface経由で使うmethodを持つtypeは、使わせたくないpackage-level functionまでGom consumerへ公開するしかない。逆にfunctionを隠すとconsumer側のinterface satisfactionが壊れる。

`role-method`という名前は、methodがrole-likeなGo interfaceを構成するentryであるという意図を示す。`implements`単体や`implements-for <interface>`にしなかったのは、Goのinterface implementationがnominalではなくstructuralだからである。`fmt.Stringer`のような名前はあくまで開発者の意図を示すnoteであり、compilerが意味付けする対象ではない。

新しいattributeや構文ではなく`//gom:` directiveにしたのは、この情報がimplementationの意味ではなくinterface file上のvisibility/method contract metadataだからである。外部依存`.gomi`では未知directiveがforward-compatibleに無視される既存規則とも一致する。generated Go physical surfaceの隠蔽やlowercase method emitは別の公開面設計であり、このdecisionには入れない。

## 適用範囲

このdecisionは`.gomi`経由でimportされるGom packageのimported typeのmethod contract表現にだけ適用する。次は変更しない。

- `@method` implementationが生成するGo package-level function
- exported/unexported Go method名のemit規則
- same-package内での普通のGom関数呼び出し
- generated Go physical surfaceのreportやfacade運用

## 検証計画

- directive付きmethodがreceiver typeのmethod contractへ残り、Go interface引数へ渡せるspec fixture
- 同じmethodのpackage-level functionがconsumerから見えずE0201になるspec fixture
- `.gomi`再生成でdirectiveとnoteが保持されるCLI fixture
- private claim migrationのmetadata比較でdirective差分を検出し、note差分を無視するunit test

検証結果は[wave112 lane B検証](../sketch/2026-12-30-wave112-lane-b-role-method-verify.md)へ記録する。
