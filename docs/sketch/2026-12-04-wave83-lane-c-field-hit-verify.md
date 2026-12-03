# wave83 lane C: record literal field名のinspect hit model

- 日付: 2026-12-04
- lane: wave83 C
- decision: [inspect-field-hit-model](../decisions/2026-12-04-inspect-field-hit-model.md)

## 調査

「型推論済み record literal のどの表現に field identity を載せるか」という問いに対する答え: **既に載っていた**。checker は record literal の field を record type へ名前解決し、`check.FieldInit.Sym`（KindField symbol、Def は type declaration 内の `syntax.Field` node）を持つ。pattern 側も `check.FieldPat.Sym` が同じ表現で、constructor pattern の named payload slot も同じ `fieldPatOf` 経路。欠けていたのは field名 occurrence の span だけで、`FieldInit` / `FieldPat` は entry 全体（`name = value`）の span しか持たなかった。

## 実装

- `check.FieldInit` / `check.FieldPat` に `NameSp` を追加。non-punned field では surface の名 ident span、pun では zero（pun occurrence は variable reference/binder であり field名 occurrence ではない、という decision を表現层に固定）
- inspect hit 走査: `scanExprs` の `*check.RecordLit` case で field hit を合成（`check.Var` + field symbol + field型）。`walkInspectPat` の `RecordPat` / `CtorPat` でも同様。minimum-span 規則で field名位置は literal/pattern 全体より小さい field hit が勝つ
- imported field の implementation jump: `matchImplField` が implementation `.gom` の record body / sum variant payload を走査し、package 内でその field名を宣言する type が一意のときだけ jump。曖昧（`name` 級の凡庸名が複数 type にある場合）は `.gomi` declaration へ fallback し wrong record へ飛ばない
- `inspectDefSpan` は `*syntax.Field` の名/label spanを返す（local field definition が field entry 全体ではなく名を指すように）

## 検証

1. red: `TestInspectHoverRecordLitFieldName` / `TestInspectHoverRecordPatternFieldName` を先に追加し、実装を stash した状態で fail（symbol nil、outer expression型だけ）を確認
2. green: 実装を戻すと PASS。cross-package の `dep.ScanOptions { scan_comments = true, ... }` の `scan_comments` 位置が kind: field・型 `Bool`・hit span はfield名のみで、definition は implementation `dep.gom` の field declaration へ jump。`peek-def` も exit 0
3. pun: `Config { scan_comments, }` のpun位置は variable hit（kind: var）のまま — 変更前と同じ振る舞いを pin
4. record pattern `{ scan_comments = sc, .. }` のfield名も hit になり、unit内の field declaration へjump
5. 回帰: `go test ./cmd/gom -count=1` PASS

## 残件

- field symbol に owner type は持たせていない。曖昧な field名（package 内で複数の type が同名 field を持つ）の implementation jump は `.gomi` fallback のまま。goast 級の具体的コードで wrong/missing jump が実害になったら owner wiring を再検討する
- reverse navigation（field への参照列挙）は reference index の scope で、wave82 lane A decision どおり対象外
- `with` 更新や ctor payload の field hit は表現を共有しているため入ったが、dogfood による実用確認はしていない

## 結論

field occurrence は forward navigation に入れる。field identity の表現は新設ではなく既存の typed `FieldInit.Sym` / `FieldPat.Sym` を使い、名 occurrence の span 配線と hit 合成だけの小さい実装で済んだ。
