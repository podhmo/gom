# 1フィールドrecordの`@method` receiver表現は現行制約を維持する

- 状態: 採用（wave122 lane E prototype、[検証](../sketch/2027-01-02-wave122-lane-e-onefield-method-receiver-verify.md)）
- 日付: 2027-01-02
- 関連: [record-single-field-defined-type](2026-11-21-record-single-field-defined-type.md)、[go-compatible-declaration-surface](2026-12-03-go-compatible-declaration-surface.md)、[gom-method-cross-package-call-surface](2027-01-02-gom-method-cross-package-call-surface.md)、[gom#669](https://github.com/podhmo/gom/issues/669)

## 決定

interface underlyingへ潰れる1フィールドrecordの`@method` receiver制約を仕様として維持する。非genericな1フィールドrecordは、フィールド型がinterface underlyingでも従来どおりGo defined type `type X F`としてemitし、そのreceiverに`@method`は付けられない。canonicalな回避策はmulti-field record wrapperであり、第2フィールドが実データとしてない場合は意図を示すmarker fieldを使う。generated Go APIのexact shapeが重要な境界では、Gom coreとは別にhandwritten Go adapterを置く。

利用者向けの改善として、E0420のこのcaseにはmulti-field wrapper workaroundをmessageとstructured dataへ載せる。foreign abstract typeをunderlyingに持つ1フィールドrecordでは、implementation compileでもhidden representationがinterfaceかどうかを証明できない。このcaseもconservativeにE0420へ寄せ、invalid generated Goをemitしない。

## 理由

1. **representationは宣言だけから決まる必要がある**。`@method`の有無で1フィールドrecordのemitを変えると、private methodや`.gomi`へ出さないmethodまでgenerated representationへ影響する。transparent recordのconsumerは`.gomi`のrecord declarationからconstruction / field access / conversionを生成するため、hidden methodに依存するrepresentationはimport oracleとimplementationでずれうる。
2. **interface-underlyingだけstruct wrapperへ変える案もbreakが大きい**。既存のdefined type conversion、`Go.conv`、literal/materialization、equality/show lowering、physical Go APIを変える。さらにabstract typeをフィールドに持つ場合、consumer側ではhidden implementationがinterfaceかどうか分からないので、同じ`.gomi`からrepresentationを一意に推論できない。これを解くには`.gomi`へrepresentation bitを足すかabstract型の取り扱いを保守化する必要があり、dummy field回避の benefitに対してsurface complexityが大きい。現行representationを維持する代わりに、foreign abstract underlyingでは`@method`のreceiver validity自体を証明できないため、そのcaseはconservativeに拒否する。same-package abstract declarationはimplementation compileがconcrete bodyを見るので対象外である。
3. **1フィールドrecordのdefined type化はnewtype表現として採用済み**である。interface値を包むcaseだけstructへ戻すと、record declarationの形が同じでもフィールドのGo種別でrepresentationが変わり、Go API reviewと`gom surface diff`の読み方が難しくなる。
4. exact 1-field struct representationのための宣言面追加は既に[go-compatible-declaration-surface](2026-12-03-go-compatible-declaration-surface.md)で退けている。今回の需要はexact Go API compatibilityそのものではないが、adapter layerへ逃がすという境界は同じである。

## 却下した案

- **interface underlyingへ潰れる1フィールドrecordを常にnamed record wrapper（struct）としてemitする**: methodを付けられるようになるが、generated Go APIの互換breakが大きく、abstract field経由では`.gomi`からrepresentationを一意に決められない。
- **`@method` receiver用途だけwrapper化する**: method visibilityやprivate implementation detailへrepresentationが依存し、`.gomi` conformanceとconsumer codegenを不安定にする。method追加がbreaking representation changeになる。
- **新しいemit optionや型属性を足す**: exact APIのための宣言面拡張は既存decisionで退けた方向であり、adapterで代替できる実害に対し公開仕様を増やす。

## 影響

- `type Transport = { w: io.Writer }`のような1フィールドadapterは、methodを持たせるなら`{ w: io.Writer, marker: Bool }`のようなmulti-field recordにする。markerを公開したくないpackageでは、実装を`internal/`側へ置き、必要ならhandwritten Go facade / adapterで外形を整える
- E0420はrepresentation変更を案内しない。代わりに`workaround` dataとmessageでmulti-field record wrapperを示す。foreign abstract underlyingのcaseは`underlying_kind=abstract`を持ち、generated Goだけが壊れる穴を前段診断へ寄せる
- 1フィールドrecord representation全般、pointer underlyingなどinterface以外のGo receiver制約、cross-package call surfaceはこのdecisionのscope外である
