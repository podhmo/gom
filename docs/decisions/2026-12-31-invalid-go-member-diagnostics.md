# invalid generated Goとなる型メンバ衝突とnon-nilable Option method payloadを前段診断にする

- 状態: 採用（wave116 lane A prototype、[検証](../sketch/2026-12-31-wave116-lane-a-invalid-go-verify.md)）
- 日付: 2026-12-31

## 文脈

record field、variant payload field、同一 receiver の `@method`、struct 表現の record fieldとmethodは、generated Goでは同じ型のmember namespaceを共有する。しかし従来のcollision ledgerは主にpackage-level宣言を対象にしていたため、`foo_bar`と`fooBar`のように異なるGom名が同じexported Go名`FooBar`へ写っても`gom build`は成功し、生成されたGoだけが重複宣言でcompile errorになった。positional variant payloadが使う`V0` / `V1`も同じ物理名である。

`@method`の`Result (Option T) GoError`も、`None`をGo側のnil相当へ写す必要がある。`T`がnil許容でない場合、generated Goは`T(nil)`を書いてcompile errorになっていた。`Go.funcN`側には同じ境界条件の検査があったが、`@method`側にはなかった。

さらに、`gom surface -check-generated`のreparse oracleは物理surfaceをmapへ入れる際に重複宣言のmultiplicityを落としていた。duplicate declarationを含むgenerated Goでも、inventory rowが1つあればmatchになりうる。

## 決定

型メンバ名はsilent renameしない。record field同士、同一variant内payload field同士、同一receiverの`@method`同士、struct表現のrecord fieldと`@method`が同じGo member名へ写る場合をE0421とする。positional payloadの`V0` / `V1` / ...もphysical member名として扱い、名前付きpayloadのexported spellingとの衝突を検査する。1フィールドrecordがdefined typeとしてemitされ物理fieldを持たない場合はfield-method衝突を報告しない。

`@method`の`Result T GoError`では、`Go.funcN`と同じくdirect payloadとtuple payload elementにある`Option U`を検査し、`U`のraw Go viewがnil許容でない場合をE0420とする。nilability規則そのものはこのdecisionでは広げない。

surface reparse oracleはduplicate declarationをunexpected findingとして返す。対象はpackage-level type / function / variable、struct field、receiver methodである。これはGo type checkerの代替ではなく、oracleがmultiplicityを落とさないための最小修正とする。

## 理由

package-level private declarationにはsuffixによる一意化があるが、Go struct fieldやmethodにはcompilerが安全にrenameできる余地がない。field名やmethod名はgenerated ABIとGom sourceのmember lookupの両方に効くため、暗黙renameはsource-levelの意味を壊す。invalid generated Goを発見する場所はcompilerの前段診断であるべきで、Go compilerまで進めない。

`Option U`のnil写像は`@method`と`Go.funcN`で同じboundary変換である。片方だけを許すと、同じGom型が変換経路によって成功/失敗を変える。まずは既存の`Go.funcN`規則へ揃え、builtin shadowingやuser-declared interface-underlying typeの扱いは別問題として残す。

oracleはcompiler内部inventoryの再出力ではなくphysical surfaceを見るためにある。multiplicityを落とすと、その存在意義であるinvalid physical surfaceの検出を逃すため、duplicateはunexpectedへ明示する。

## 却下案

- **衝突したmember名にもnumeric suffixを付ける**: generated ABIをGom declarationと独立に変え、member lookupとの対応を壊す
- **`@method`の`Option Int`をzero valueへ写す**: `None`とzero valueを区別できず、`Option`の意味を失う
- **oracle duplicateを制限事項として文書化だけする**: oracle自体がinvalid generated Goを見逃し続ける。syntax-levelで容易に検出できる範囲は修正する
- **go/typesによる完全なGo validity oracleへ拡張する**: dependency resolutionとbuild-context評価が必要になり、`-check-generated`のscopeを超える

## 影響

既存のvalidなGom sourceには影響しない。同じGo member名へ写る宣言や、non-nilable `Option` payloadを返す`@method`は、これまでgenerated Go compileで失敗していたものが`gom check` / `gom build`の診断へ前移動する。`gom surface -check-generated`はduplicate declarationを`status=mismatch`で報告する。

## 検証観点

- record field、variant named payload、variant positional payload、method-method、field-methodの衝突がE0421になる
- non-nilable `Option` payloadを持つ`@method`がE0420になる
- nilable interface / pointer payloadを使う既存の`@method` fixtureが通る
- oracleがduplicate fieldとduplicate methodをunexpectedへ報告する
- generated error-code catalogとexplain example分類が同期する
