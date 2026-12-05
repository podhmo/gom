# nonempty list invariantはproject-local recordで表す

- 状態: 採用（調査済み、検証: [sketch](../sketch/2026-12-05-wave90-lane-b-nonempty-list-verify.md)）
- 日付: 2026-12-05

## Problem

goast parserの`parseExprList`相当は、error recoveryを含めても少なくとも1要素を返す。しかし`List a`はemptyを含むため、このinvariantを戻り値型へ書けず、stage3は`ExprList1 = { first: ast.Expr, rest: List ast.Expr }`へ迂回した。同種の需要をstdlibの再利用可能なnonempty listで受けるか、local record方針にするかが未決だった。

## Decision

現時点ではstdlibへnonempty list型を追加しない。必要なprojectでは小さいlocal record、またはgenericなproject-local helperで表す。

```gom
type NonEmpty a = { first: a, rest: List a }

fn to_list (xs: NonEmpty a) -> List a = [xs.first, ..xs.rest]
fn head (xs: NonEmpty a) -> a = xs.first
```

parserのように意味がparser固有なら`ExprList1`のようなdomain名を使ってよい。algorithm内部ではnonempty recordを保ち、emptyを受け入れるboundaryでのみ`to_list`へ変換する。

## 理由

- stage3で必要な操作は`first`/`rest`分解と`[first, ..rest]`へのconversionだけで、3行のlocal recordで正確に表せる
- repo内に独立した第二の利用箇所がなく、stdlibが採るべき名前（`NonEmpty` / `List1` / module配置）と基本操作集合の需要がまだ分からない
- stdlibへ入れるとpublic APIとして命名と操作集合を保守する必要がある。`map`/`append`/`fold`の意味、emptyからのconversion失敗表現、builtin `List`との同化を1件のparser需要から決めるのは早い
- local recordでもexhaustive `match`の到達不能empty armを避けられる。型でinvariantを持つ目的自体はstdlibなしに達成できる

再検討条件は、独立した2つ以上のproject/packageで同じshapeとconversion operationが必要になり、名前・操作集合の共通化が局所定義の重複より明確に安いことである。

## 採らなかった形

### stdlib `list`へnonempty型を追加する

現時点では不採用。`head`/`tail`/`to_list`だけなら小さいが、利用者が期待する操作は`map`、append、fold、pattern conversionへ広がりやすい。利用実績がないままAPIを固定しない。

### 言語へrefinement型やspecial list typeを追加する

不採用。型システムの大きな拡張であり、recordで表現できるinvariantには釣り合わない。

## 影響

compiler、stdlib、specは変わらない。`open-questions`のnonempty list項目はこのdecisionへ閉じ、idiomatic guideにproject-local recordの推奨形を追加する。

## Verification

wave90 lane Bとして調査。stage3の`ExprList1`利用形とrepo内需要を確認し、generic local recordが現行compilerでtypecheckすることを確認した。詳細は[検証レポート](../sketch/2026-12-05-wave90-lane-b-nonempty-list-verify.md)。
