# wave87 lane A: alias spelling carry拡張 検証

- 日付: 2026-12-04
- 対象: wave87 lane A（小〜中・調査中心、安全な限定scopeならprototype可）
- 入力: [wave86 lane A検証](2026-12-04-wave86-lane-a-alias-spelling-carry-verify.md)、[wave87 prompts](2026-12-04-wave87-prompts.md)

## 結論

parameterized same-package transparent aliasと`@method`付き`fn`は、狭い安全条件をtyped surfaceとtestで示せるためprototype採用した。imported aliasはspelling専用importの依存意味とalias判定がtyped surfaceだけでは定まらず、現状維持をdecision化した。`@extern`はそもそもinterface fileで有効なattributeではないため対象なしとした。

## red確認

実装前に2件のtestを追加し、両方でredを確認した。

parameterized alias:

```text
package lib

type alias Box a = a

fn unbox (x: Int) -> Int
```

期待するprior spellingは`fn unbox (x: Box Int) -> Int`だが、expanded spellingへ戻っていた。

`@method`付き宣言:

```text
//gom:result-notaint serve_http 0 1
@method(ServeHTTP)
fn (h: Handler) serve_http (mode: Int) -> Unit
```

期待する`mode: Mode`がexpanded spellingへ戻っていた。

## 調査メモ

### parameterized alias

wave86の安全条件はalias declarationの型パラメータ数一致とbody typed equalityを既に要求している。この条件はarity-0へ依存しない。`Box a = a`が変わらず、`Box Int`を使う公開宣言のexpanded typeが実装と同じなら、carryした`Box Int`はdocumentation spellingとして同じ意味になる。compiler coreへprovenanceを足す必要はない。

### `@method` / `@extern`

`.gomi`で有効なattributeは`@method`だけで、`@extern`はinterface fileでは受理されない。したがって拡張対象は`@method`だけだった。`FnDecl.Sp`は`fn` keywordから始まるため、attributeを単純なbyte sliceで足すと`@method`と`fn`の間のcomment/directiveまで宣言textへ入る。unknown directiveは既存のpositional preservationが別途出力し、compiler-managed directiveは再推論/引き継ぎするため、二重出力になる。prototypeではattribute文法（`@name`と任意引数）だけを読み、改行1つで宣言本文へ連結する。

### imported alias

次のprobeでは、implementationもprior `.gomi`も`dep.Mode`を使っていても、現行出力はimport自体を落としてexpanded spellingへ戻る。

```gom
import "example.com/m/dep"

fn parse (mode: dep.Mode) -> Int
```

出力:

```gom
package lib

fn parse (mode: Int) -> Int
```

typed surfaceだけでは`dep.Mode`というspellingがtransparent aliasだったかは分からない。またexpanded typeだけを使うimplementationへspelling専用のimportを残すと、interfaceがimplementationにない依存を足すことになり、依存グラフと循環の意味を変え得る。implementationのdirect importを根拠にする狭いscopeも考えられるが、alias判定・qualifier正規化・依存保存の3点を同時に決める必要があり、このlaneの「安全な限定scope」には入らないと判断した。

## 実装

- `priorTransparentAliases`のarity-0制限を外し、same-packageのparameterized transparent aliasもcarry候補にした
- `FnDecl`のcarry text抽出を`fnDeclText`へ集約し、`@method`付き宣言ではattributeを宣言本文へ連結する
- attributeと`fn` keywordの間にあるcomment/directiveはcarry textへ入れない

## 検証

- `TestInfoCarriesParameterizedAliasSpelling`: `Box Int` spellingがcarryされること。alias targetが`List a`へdriftし、実装signatureがexpanded `Int`のまま同じでもcarryしないこと
- `TestInfoCarriesPriorAliasSpellingInMethodDecl`: `@method(ServeHTTP)`と`mode: Mode`を落とさずcarryすること
- `TestInfoCarriedMethodDeclDoesNotDuplicateInterveningUnknownDirective`: attributeと`fn`の間のunknown directiveが1回だけ出力され、attribute/alias spellingもcarryされること
- `go test ./internal/iface ./cmd/gom -count=1`: pass

## scope外・残件

- imported transparent aliasのspelling carry
- compiler coreへのalias provenance追加（引き続き不採用）
- `@extern`のinterface内carry（interface fileで有効なattributeではない）
