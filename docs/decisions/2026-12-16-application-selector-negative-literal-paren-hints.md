# application-selectorとnegative literalの括弧hintを診断へ出す

- 状態: 採用（wave105 lane A実装、[検証](../sketch/2026-12-16-wave105-lane-a-precedence-hint-verify.md)）
- 日付: 2026-12-16
- 関連: [wave104 sandbox ergonomics evidence matrix](../sketch/2026-12-16-wave104-lane-c-sandbox-ergonomics-evidence-matrix.md)

## 文脈

`Err e.Error ()`は`Err`への引数が0引数Go methodの値`e.Error`になり、続く`()`が`Err`の結果へのover-applicationとして読まれる。`assert_eq x -1`はnegative literalの引数ではなく、`assert_eq x`から`1`を引くbinary minusとして読まれる。どちらも括弧1箇所で直るが、現行のE0407/E0401またはE0801/E0401はparse上の取り違えを示さず、初回利用者が修正方向へ辿りにくい。

## 決定

2つのexact parse/type shapeに限り、E0401へ人間向けのrepair noteを付ける。error codeは増やさず、自動fixも付けない。

1. application-selector shapeでは、over-applied positional argumentがunit literal `()`、その直前の positional argumentが0引数function typeを持つselector、calleeのresidual result typeがそのfunction typeをproperに含む場合に限り、over-application mismatchのE0401へ次のnoteを付ける。直前はsurface source orderで見る。それより前にrecord spreadがありtyped argument数が変わっていても、対象の2引数自体がpositionalならshapeを保つ。

   `the () after a selector argument belongs to the outer application; wrap the selector call in parentheses, for example f (x.M ())`

   residual result typeへの含有条件は、method値そのものを正しく受け取れたcallへnoteを出さないための絞り込みである。`Err e.Error ()`では`Err`のtype argumentへselectorのfunction typeが入り、`Result ? ( -> String)`へ残る。

2. negative literal shapeでは、binary minusの左辺がapplication、右辺がpositive numeric literal、かつ`-`の直前が空白1 byte・直後が空白なしの`f x -1`形で、左辺typeがfunction typeへ解決してnumeric constraintに失敗する場合に限り、E0401へ次のnoteを付ける。

   `a negative literal cannot start an application argument; wrap it in parentheses, for example f x (-1)`

   同じ形がtest body全体でE0801になるときは、test bodyのtyped shapeがfunction typeのbinary minusである場合に限り、E0801にも同じnoteを付ける。`f x - 1`のようにminusのあとへ空白を置いたordinary subtractionや、application結果が数値でsubtraction自体は成立するcaseには付けない。

## 境界

1. 対象はこの2 shapeに限る。general precedence redesign、parserのapplication規則変更、自動fixer、E0401 provenance全体の再設計には入らない。
2. noteはhintであって型判断を変えない。over-applicationやnumeric constraintが成立する場合は診断もnoteも出ない。
3. 機械可読な`data`は増やさない。既存のexpected/actual型が正で、noteはtext rendererでも読める人間向けの修復方向だけを持つ。
4. negative literal shapeは空白位置まで限定する。`f x  -1`のような複数空白、`f x- 1`や`f x - 1`のようなsubtraction spelling、`(f x)-1`のような明示的なsubtraction spellingは対象外または保証外とし、noiseを増やさない。

## 実装方針

application-selector側はexact surface shapeをapplication checking時にqueueし、inference後にselector argument自身の型とresidual result typeを再判定して、同じspanに残ったover-application mismatchへだけnoteを追加する。deferred memberのstanding metaはuse siteに先へ束縛されることがあるため、member resolutionで得た実signatureをhint判定へ使う。negative literal側はleft operand typeがまだmetaのことがあるため、meta constraint recordへ候補フラグを残し、constraint failure時にfinal typeがfunction typeの場合だけnoteへ昇格する。E0801側はsyntax shapeとtyped body shapeの両方が合うときだけ同じnoteを足す。

## 却下した形

- **application/selectorのprecedence自体を変える**: 既存コードの意味が変わり、wave105のscopeを大きく超える。
- **fixを出す**: どの括弧が意図かは文脈依存で、特にmethod値を渡す合法形と区別しにくい。安全なfix applicabilityを付けられるほど狭くない。
- **新しいerror codeを増やす**: 失敗自体は通常の型不一致で、括弧の解釈は付加情報にすぎない。
- **すべてのover-applicationやbinary minusへnoteを出す**: 通常の型エラーへのnoiseが大きく、negative literalやselector callの意図がある形に限らないと誤誘導になる。
