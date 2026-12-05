# wave90 lane B: nonempty list invariant調査

- 日付: 2026-12-05
- 対象: [nonempty list invariantはproject-local recordで表す](../decisions/2026-12-05-nonempty-list-local-record.md)

## 結論

stdlibへのnonempty list追加は現時点で不採用。`{ first: a, rest: List a }`のproject-local record方針をguide化した。

## 調査

stage3の`experiments/goast/parser/parser.gom`では`ExprList1 = { first: ast.Expr, rest: List ast.Expr }`が次の用途だけに使われている。

- `parse_expr_list1`が先頭要素を必ずparseし、残りを`List`として返す
- `first` / `rest`を直接分解してstatement kindやrange lhs arityを分岐する
- boundaryでは`[xs.first, ..xs.rest]`で通常の`List`へ戻す

repo内を`first`/`rest`のsame-shape recordや`NonEmpty`命名で検索したが、独立した第二の利用は見つからなかった。したがってstdlibが固定すべき操作集合と名前の evidence は1件だけである。

generic local recordが現行compilerで成立することを確認した。

```gom
type NonEmpty a = { first: a, rest: List a }
fn to_list (xs: NonEmpty a) -> List a = [xs.first, ..xs.rest]
fn head (xs: NonEmpty a) -> a = xs.first
```

`gom check`は`{"ok":true}`だった。nonempty invariantの核心である「empty armを書かずにfirstへアクセスする」ことはrecord fieldで直接表現でき、stdlibなしでも到達不能caseを型から除外できる。

## 反映

- `skills/idiomatic-gom/SKILL.md`: small local recordによるinvariant保持とnonempty例を追加
- `docs/open-questions.md`: 該当項目をclose
- implementation変更なし

## 検証

- 上記generic snippetを`go run ./cmd/gom check`で確認: PASS
- `go test ./skills -count=1`: lane branchの最終検証で確認

## 境界

stdlib APIを追加しないため、project間で同じrecordを書く重複は残る。独立した利用が増え、`map`/conversion/failure表現の共通化需要が具体化した場合は再検討する。
