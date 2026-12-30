# lowercase / unexported Go methodをimplementation-onlyでemitする

- 状態: 採用（wave113 lane B prototype、[検証](../sketch/2026-12-30-wave113-lane-b-lowercase-method-verify.md)）
- 日付: 2026-12-30
- Supersedes: [method-emit-name-verbatim](2026-11-24-method-emit-name-verbatim.md) のうち「`@method(GoName)` の引数は uppercase identifier だけを受ける」制限

## 文脈

`@method`は、Gom recordにGo interface適合用のmethodを持たせる仕組みである。implementationは通常のpackage-level functionと、receiverを除去したforwarding Go methodの両方を生成する。verbatim名を指定する`@method(GoName)`はこれまでuppercase identifierだけを受け、lowercaseはE0101だった。

残っていた問いは、implementation-onlyのlowercase verbatim emitを許すかである。需要は2層に分かれる。

1. unexported methodを持つGo interfaceを実装したい
2. exported typeのhelper methodをGoの公開APIから外したい

wave113 lane Aのsurface auditでは、generated Go methodのvisible surfaceが一方向ではないことを確認した。goparserの`Pos`/`End`は`.gomi`のpackage-level function visibilityを隠しつつexported methodとして残す意図的なGo APIであり、selfishの`fakeTransport.RoundTrip`はhidden receiverでもexported methodが必要なpublic interface実装である。したがって「`.gomi`から隠したmethodはlowercaseにする」のような自動規則は成立しない。lowercase emitはmethodごとのexplicit opt-inに限る。

## Go probe

Goのunexported methodはpackage identityを持つ。小さいprobeでは次を確認した。

- 同じpackageにある`type I interface { m() }`と`func (T) m()`は適合する
- 別packageの`p.I`に対し、consumer packageで`func (T) m()`を定義しても適合しない。compile errorは`T does not implement p.I (unexported method m)`である
- `go/types`ではexported method `M`のidentityが`M`なのに対し、unexported method `m`は`example.com/p.m`のようにpackage pathを含む

したがって、外部packageがunexported methodを要求するinterfaceは、Gom以前にGoでも別packageから実装できない。lowercase emitがinterface適合に寄与するのは、handwritten Go interfaceとgenerated Gom implementationを同じGo packageへ混ぜる場合である。

## 決定

lowercase / unexported Go methodをimplementation-onlyでemitできるようにする。

1. `@method(GoName)`の引数はuppercase / lowercaseのGo identifierを受ける。lowercaseもverbatimにemitする。引数を省略した場合は従来どおり`core.ExportName`由来のexported method名である
2. lowercase method emitはgenerated Go physical surfaceだけを変える。Gom source上の呼び方、package-level function visibility、cross-package method call surfaceは変えない
3. interface conformance oracleはcross-package boundary専用とする。oracleに見えるrequired methodがunexportedなら、同名のGom methodがあっても適合しないと判定する。package identityを名前だけで照合しない
4. same-packageのhandwritten Go interfaceへの適合はGom oracleの対象外とし、generated Goを含むpackageを最終的にtypecheckするGo compilerへ委ねる
5. `.gomi`はlowercase verbatim argumentをroundtripできる。ただしunexported method行はcross-package interface contractを意味しない。package-level function visibilityとrole-methodの意味は従来どおりである

この設計では、fullなpackage identity対応は入れない。`InterfaceMethod`へdeclaring packageを載せ、Gom typeの所属packageと比較する仕組みは、same-package handwritten interfaceをGom oracleへ入れる将来設計が出たときだけ検討する。

## 理由

### same-package interface需要は小さいが物理的には実在する

外部packageのunexported methodはGoでも実装できないため、cross-package interface適合の能力は増えない。一方、generated Gom implementationとhandwritten Go shim/interfaceを同じGo packageへ混ぜる配置は既存のextern shim運用と相性がよい。この場合、lowercase methodをemitできれば、handwritten shim側でinterface assertionやdirect callを書ける。

従来も同じshimへforwarding methodを手書きできた。ただしそのwrapperはimplementationのforwarding規則を handwritten codeへ複写する。compilerがすでに生成しているforwarding methodと同じものを、名前だけ変えて人手で書く必要はない。

### helper methodの物理surfaceを狭められる

exported typeのhelper methodをGo APIから外したい場合、private package-level functionへ下ろすだけでも隠蔽はできる。しかしmethod shapeが欲しい場合、uppercase-onlyだとGo interfaceへ適合するつもりのないhelperまでexported methodとしてmethod setへ入る。Goではmethod setがstructural interface適合そのものなので、これは`go doc`の見た目だけの問題ではない。

lowercase verbatim emitなら、receiver methodの形を保ちながら、外部packageから見えるpublic interface適合surfaceから外せる。逆にmethod shapeが不要なら、従来どおりprivate package-level functionの方が単純である。どちらも残す。

### conservativeなoracleでfalse positiveを避けられる

現行のinterface conformanceはmethod名を文字列で照合する。lowercase methodを足すと、外部packageがsealingのために持つ`m`を、別packageのlocal method`m`で満たしたかのようなfalse positiveになりうる。

ただしGomの`import go` oracleに見えるinterfaceはcross-package interfaceである。same-package handwritten interfaceはGom sourceから通常の依存型として見えない。したがって現行oracleでは、required unexported methodを一律に適合不可としても表現力を失わない。これはGoのpackage identityを近似する保守的な境界であり、name-only照合より安全である。fullなpackage identity照合を実装しなくても、false positiveだけは防げる。

### lane Aのsurface evidenceと矛盾しない

lowercase emitはvisibilityから推測しない。goparserのようにpackage-level functionを隠してmethodをexportedのまま残す選択、selfishのようにhidden receiverへexported methodを持たせる選択はどちらも残る。lowercaseはauthorがmethodごとに書くexplicit physical surfaceだけである。

## 却下案

- **lowercase emitを入れずworkaroundだけにする**: private package-level functionやhandwritten forwarding methodで代替できるが、method shapeが欲しい場合にcompilerが知っているemit規則を手書きへ複写する。implementation costが小さいため不採用
- **`.gomi` visibilityやreceiver type visibilityからlowercase emitを推測する**: goparserとselfishの例で誤りである。hidden package-level functionでもexported methodが必要なことがあり、hidden receiverでもpublic interfaceへ適合させたいことがある
- **method名だけを比較し、外部interfaceのunexported methodも同名で適合させる**: Goのpackage identityと矛盾する。sealed interfaceを壊すfalse positiveになるため論外
- **full package identity照合まで今回実装する**: 現行oracleはcross-packageだけなので、required unexported methodのconservative rejectionで足りる。same-package handwritten interfaceをoracleへ入れる設計とは別問題である
- **lowercase methodをcross-package method contractへ昇格する**: unexported methodはcross-package contractにならない。method call syntaxやexternal interfaceのmethod set全般とは切り分ける
- **method call syntaxとセットで導入する**: cross-package Gom call surfaceは別の未決事項である。lowercase emitはphysical surfaceの問題として独立に決められる

## 影響

`@method(serve)`のようなlowercase verbatim argumentはE0101ではなくなる。E0101は整数 literalやGo keywordなどmethod名として使えない引数へ残る。生成されるGo method名だけがlowercaseになり、package-level implementation functionやGom側の呼び方は変わらない。

外部packageのinterfaceがunexported methodを要求する場合、そのinterfaceはGom typecheckerからは引き続き実装不可である。same-package handwritten interfaceへ適合させる場合は、generated Goと同じpackageでGo compilerが確認する。surface report implementationやcross-package method call syntaxは別lane/open questionのままである。
