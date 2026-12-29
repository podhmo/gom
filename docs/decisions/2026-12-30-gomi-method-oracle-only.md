# `.gomi` のmethod契約をoracle-onlyで表現する

- 状態: 採用（wave112 lane B prototype、[検証](../sketch/2026-12-30-wave112-lane-b-method-oracle-only-verify.md)）
- 日付: 2026-12-30

## 文脈

`@method` implementationは、Gomから呼べる普通の関数と、receiverを除去したGo methodの両方を生成する。現在の`.gomi`では、positiveな`@method` declarationを書くとpackage-level functionのvisibilityとreceiver typeのmethod contract oracleが同時に入る。逆にdeclarationを書かなければ、generated Go methodが残っていてもGom importerはreceiver typeのmethod setを知らず、Go interface boundaryでinterface satisfactionを失う。

selfish#52で観測されたように、「Go interfaceのためにmethod contractは必要だが、package-level functionとしてはGom consumerへ見せたくない」ケースがある。positive-only regeneration後はabsenceがvisibilityの正なので、この2能力を分ける表現が必要だった。

## 決定

`.gomi`の`@method` declarationへ、次のauthor-written directiveを付けられるようにする。

```gom
//gom:oracle-only fire
@method
fn (s: Shooter) fire (n: Int64) -> Int64
```

`//gom:oracle-only <name>`は、直上の contiguous comment/attribute runに続く`@method` declarationにだけ意味を持つ。効果は次のとおりである。

- receiver typeのmethod contract oracleにはdeclarationが残る。imported Gom typeは従来どおりGo interface satisfaction判定へ使える
- `<name>`のpackage-level functionはGom import visibilityへ入らない。consumerから`pkg.fire`は見えない
- generated Goのphysical surfaceは変えない。implementationが生成するpackage-level functionとexported Go methodは残る
- `@method`ではないdeclaration、未知member、 malformed lineでは効果を持たない。directiveはcommentなので、stale lineはcompile errorにしない

`gom info`の初回maximal draftはintentを推測できないためdirectiveを自動生成しない。既存`.gomi`にdirectiveがある場合、positive-only regenerationは同名の`@method` declarationへdirectiveを保持する。`gom info --drop-private-claims`のbefore/after検査では、method oracle visibilityを変えるdirective差分もmigration差分として扱う。

## 理由

method contractは型についてのoracleであり、package-level function visibilityとは別の能力である。directiveを導入しないと、Go interface経由で使うmethodを持つtypeは、使わせたくないpackage-level functionまでGom consumerへ公開するしかない。逆にfunctionを隠すとconsumer側のinterface satisfactionが壊れる。

新しいattributeや構文ではなく`//gom:` directiveにしたのは、この情報がimplementationの意味ではなくinterface file上のvisibility/oracle metadataだからである。外部依存`.gomi`では未知directiveがforward-compatibleに無視される既存規則とも一致する。generated Go physical surfaceの隠蔽やlowercase method emitは別の公開面設計であり、このdecisionには入れない。

## 適用範囲

このdecisionは`.gomi`経由でimportされるGom packageのtype/method oracleにだけ適用する。次は変更しない。

- `@method` implementationが生成するGo package-level function
- exported/unexported Go method名のemit規則
- same-package内での普通のGom関数呼び出し
- generated Go physical surfaceのreportやfacade運用

## 検証計画

- directive付きmethodがreceiver typeのmethod oracleへ残り、Go interface引数へ渡せるspec fixture
- 同じmethodのpackage-level functionがconsumerから見えずE0201になるspec fixture
- `.gomi`再生成でdirectiveが保持されるCLI fixture
- private claim migrationのmetadata比較でdirective差分を検出するunit test

検証結果は[wave112 lane B検証](../sketch/2026-12-30-wave112-lane-b-method-oracle-only-verify.md)へ記録する。
