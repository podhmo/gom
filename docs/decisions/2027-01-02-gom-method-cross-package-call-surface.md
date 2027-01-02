# cross-packageの`@method` call surfaceは`.gomi`のpositive declarationとする

- 状態: 採用（wave122 lane D prototype、[検証](../sketch/2027-01-02-wave122-lane-d-method-call-surface-verify.md)）
- 日付: 2027-01-02

## 文脈

`@method` implementationは、receiverを含む普通のGom functionと、receiverを除去したforwarding Go methodの両方を生成する。same packageでは`file_path c name`のように普通のfunctionとして呼べる。一方、cross-packageではgenerated Go methodがあっても、Gomにはreceiver expressionへ対するmethod call構文がない。

wave101 lane Hのevidence matrixでは、「cross-packageから呼ぶ方法がまったくない」は正確ではないと確認した。`.gomi`に`@method` fnのordinary signatureをpositive declarationとして書けば、consumerは`pkg.file_path c name`で呼べる。初回`gom info` draftもpositive-only regenerationでは`@method` declarationを出す。残る論点は、exported Gom functionを自動生成するoption、receiver expressionに対するmethod call構文、`.gomi`でmethodを公開する仕組みのどれをcanonicalにするかだった（[gom#673](https://github.com/podhmo/gom/issues/673)、[evidence matrix](../sketch/2026-12-16-wave101-lane-h-go-interop-evidence-matrix.md)）。

prototype前の調査で、`.gomi`の仕組みには1つの穴があった。receiver typeをabstract `type T`として公開するpackageでは、`.gomi`に`@method` declarationを書くとE0420になった。checkがinterface file内でもreceiverへconcrete record bodyを要求し、method contractをabstract typeへ載せられなかったためである。またmethod contractがあっても、consumer側のmethod-set oracleはabstract typeを「sealed interfaceかもしれない未知の表現」として扱い、Go interface適合へ使えなかった。

## 決定

cross-package Gom call surfaceは、`.gomi`のpositiveな`@method` declarationが公開するordinary package-level functionとする。receiver expressionに対するmethod call構文は導入せず、exported Gom functionの自動生成や自動公開も導入しない。

1. consumerのcanonicalな呼び方は`pkg.file_path c name`のようなfunction-call styleである。`c.file_path name`のようなreceiver method call構文はGomへ追加しない。
2. `.gomi`のpositiveな`@method` declarationは、従来どおりpackage-level function visibilityとreceiver typeのmethod contractの両方を表す。`//gom:role-method <name> [note]`を付けたdeclarationはmethod contractだけを残し、package-level functionを隠す。declarationがなければconsumerへはどちらも公開しない。
3. `.gomi`では、abstract typeを`@method` receiverへ使える。これはrepresentationを公開しないまま「implementationはこのreceiverに対応するrecordであり、このmethod契約を持つ」ことを示すinterface contractである。non-genericであること、`Ptr T` receiver、`Result` payload、interface-underlying 1-field recordの実装側制約は従来どおりである。
4. abstract receiverにmethod contractがある場合、consumer側はそのtypeをGo interface satisfactionではconcrete record implementorとして扱う。ただし`.gomi`のmethod contractはvisible lower boundであり、generated Goのphysical method setがそれだけであることの証拠ではない。private methodは`.gomi`へ出さずにimplementationへ残せるため、type-test impossibility（E0307）のexact oracleには使わない。abstract typeとimported Gom typeはtype-testではunprovenとしてpossible側へ残す。method contractのないabstract typeは従来どおり表現不明であり、Go interface適合を推測しない。
5. generated Go physical surfaceは変えない。implementationが生成するpackage-level functionとGo method、lowercase verbatim method emit、`internal/` layoutによるGo API隠蔽は別の公開面である。
6. surface inventoryでは`method_impl` rowの`gomi.function`と`gomi.method_contract`を見て、direct call visibilityとinterface satisfaction用contractを分けてreviewする。

## 理由

### `.gomi`はすでにvisibilityとmethod contractの正である

positive-only regeneration以後、Gom consumerへ何を見せるかは`.gomi`のpresenceが決める。`@method` implementationがphysicalにpackage-level functionを生成していても、それだけでconsumerのcall surfaceになるわけではない。cross-package call surfaceも同じinterface fileで決めるほうが、他のfunction visibilityと一致する。

`role-method` decisionで、positive `@method` declarationは「package-level function visibility」と「receiver method contract」の2つの能力を持つと整理済みである。cross-package direct callを許すかは前者、Go interface satisfactionへ使えるかは後者である。この2つを分ける仕組みはすでにあるため、新しい公開構文を足さずに三状態を表せる。

- positive `@method`: direct callとmethod contractの両方を公開する
- `//gom:role-method`付き`@method`: method contractだけを公開する
- declarationなし: どちらも公開しない

### receiver method call構文は別の言語 surfaceを増やす

Gomのmethod implementationはfirst-classなcurried functionでもあり、same packageでは普通のfunctionとして呼べる。receiver expressionへのmethod call構文を足すと、record field / module member / method contractという近いselector surfaceが増え、型付けと診断の境界を複雑にする。direct callの表現力はfunction-call styleで足りるため、構文追加のbenefitは小さい。

また、`@method`の本来の役割はGo interface適合のためにgenerated Go methodをemitすることである。Gom内のobject-orientedな呼び方を一般化する仕組みではない。lowercase method emit decisionが切り分けたとおり、physical method surfaceとcross-package Gom call surfaceは別の問題である。

### abstract receiverを許さないとcanonical仕組みが使えない

libraryがrepresentation hidingのために`type T`を選ぶのは普通の公開設計である。そのままでは`@method` declaration自体がinvalidなら、positive `.gomi`をcanonicalにしても abstract packageでは使えない。ordinary signatureだけを書くworkaroundではmethod contractが消え、Go interface satisfactionを失う。

`.gomi`の`@method` declarationはimplementationをrequireするcontractであり、abstract typeのrepresentationを露出しない。methodが存在することは公開するが、fieldやconstructorは公開しない。implementation適合検査は同名`@method`のmethod名とsignatureを従来どおり比較し、implementation側のreceiver制約は実装compileが検査する。したがってabstract receiverをinterface contractへ載せても、abstract typeのhiding意味は壊れない。

## 却下案

- **exported Gom functionを自動生成・自動公開する**: `@method` implementationはすでにpackage-level functionを生成する。追加のgenerated wrapperや自動publicationは、authorが`.gomi`で選ぶvisibilityを弱め、`role-method`で隠したmethodへ広い公開経路を作る。visibility設計を巻き戻すため不採用
- **receiver expressionに対するmethod call構文を導入する**: function-call styleで表現できる。selector構文、record field namespace、Go value method callとの衝突・診断を増やし、`@method`をGo interface adapter以上の一般的なOO surfaceへ広げるため不採用
- **`.gomi`に専用のmethod-only surfaceを新設する**: `role-method`がすでにmethod contract onlyを表す。direct call可能なordinary functionとmethod contractを別々の新構文へ分けると、positive-only regenerationとmember arity/signature契約を二重化する。現行declarationの三状態で足りる
- **docsだけでfunction-call styleをcanonicalとし、abstract receiverを禁止したままにする**: transparent recordでは説明で足りるが、representation hidingを使うpackageでcanonical仕組みが成立しない。interface contractとしてabstract receiverを許すprototypeは小さいため実装する
- **abstract typeを常にconcrete implementorとみなす**: method contractのないabstract typeはsum/sealed interfaceかもしれない。推測でinterface適合を許すとgenerated Goで失敗しうるため、positiveなmethod contractがある場合だけconcrete扱いにする

## 影響

- `.gomi`のabstract `type T`をreceiverとする`@method` declarationはE0420ではなくなる
- consumerはpositive declarationを持つmethodを`pkg.name receiver args...`でcross-package callできる
- positive / role-methodいずれのdeclarationでも、abstract receiverのmethod contractをGo interface satisfactionへ使える。method contractはinterface satisfaction用のlower boundであり、E0307のexact method-set oracleではない
- receiver method call構文は追加されず、Gom valueに対するselector method callは従来どおりE0502である
- cross-package callのためだけにwrapperを量産する必要はない。direct callも必要な場合はpositive declaration、method contractだけが必要な場合は`//gom:role-method`を使う

## 検証観点

- abstract receiverの`@method` declarationを持つ`.gomi`がcompileでき、implementation適合検査を通る
- positive declarationでcross-package direct callが通る
- positive declarationでabstract receiverがGo interface boundaryへ渡せる
- role-method declarationではdirect callがE0201になり、Go interface boundaryには渡せる
- transparent receiver、lowercase verbatim method、generic receiver、interface-underlying 1-field recordの既存制約が変わらない
- `.gomi`へ出ないhidden physical methodを持つabstract receiverがtype-test armでE0307にならない

検証結果は[wave122 lane D検証](../sketch/2027-01-02-wave122-lane-d-method-call-surface-verify.md)へ記録する。
