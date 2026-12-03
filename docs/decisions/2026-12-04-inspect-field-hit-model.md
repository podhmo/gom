# record literal・pattern の field名 occurrence を `gom inspect` の forward navigation hit に加える

- 状態: 採用（prototype検証済み、検証: [sketch](../sketch/2026-12-04-wave83-lane-c-field-hit-verify.md)）
- 日付: 2026-12-04

## Problem

`{ scan_comments = true, ... }` の `scan_comments` 位置が outer record 型だけを返し、field symbol/definition へ進めなかった（wave82 lane A の dogfood で観測）。現行 hit model は value レベルの binder/expression と type 名 occurrence を対象とし、field occurrence を対象にしていなかった。record literal field名は型推論なしには解釈できない位置（surface 上は単なる ident）だが、wave82 時点では「型推論済み record literal のどの表現に field identity を載せるか」が未調査だった。

## 調査結果

field identity は既に typed AST に載っていた。checker は record literal の各 field を record type へ名前解決し、`check.FieldInit.Sym`（KindField symbol、定義は type declaration 内の `syntax.Field` node）を持つ。pattern 側も `check.FieldPat.Sym` が同じ表現を持ち、constructor pattern の named payload slot も同じ `FieldPat` 経路である。欠けていたのは **field名 occurrence の位置** だけで、typed `FieldInit` / `FieldPat` は entry 全体（`name = value`）の span しか持たなかった。

## Decision

record literal・record update・record pattern・constructor pattern の **non-punned field名 occurrence** を forward navigation の hit に加える。hit は field symbol（kind: field）で、型はその位置の field 型、definition は field の declaration（type declaration 内の field）へ jump する。imported record の field も `.gomi` definition から implementation `.gom` 内の対応 field declaration へ jump する — ただし field symbol は owner type を持たないため、implementation jump は package 内でその field名を宣言する type が **一意** の場合に限り、曖昧なら `.gomi` の declaration へ fallback する（wrong record への jump を避ける）。

**punned field（`{ x, }` / `{ name }`）は field hit を持たない。** pun の occurrence は first-class には variable reference（expression側）または binder（pattern側）であり、field名として書かれたわけではない。1 position = 1 hit の model では variable/binder の意味を優先し、typed AST 側でも punned field の `NameSp` は zero のままにする。field への navigation は non-punned で書かれた隣接 occurrence か、record type 経由で行う。

reference index（field への全参照の列挙）は対象外のまま（wave82 lane A decision どおり）。

## 採らなかった案

### field occurrence を hit に加えない

surface の field名はどの record type にも属しうるため hit model が複雑になる、という理由で現状維持する案。しかし調査の結果、field identity は typed AST に既にあり、欠けていたのは名 occurrence の span だけだった。hit model の拡張は positional な minimum-span 規則の自然な延長で済み、複雑性の言い訳は成立しなかった。

### pun でも field hit を返す

pun 位置で variable ではなく field を優先する案。tie-break規則が必要になり、expression側（variable reference）と pattern側（binder）で意味が違う位置に一律の優先を置くのは歪。pun は「変数を書くところ」という reading を維持した。

### field symbol に owner type を持たせる

implementation jump を owner 情報で exact に解決する案。`Owner` は現在 KindCtor 専用で、variant payload field と record field が同じ `bindFields` 経路を通るため wiring は広範になる。一意性ベースの jump は wrong target に飛ばない健全な fallback を持ち、goast のような実コードでは `scan_comments` 級の名前は package 内で一意なことが多い。owner wiring は曖昧性が実害になった時点で再検討する。

## 影響

- `gom inspect hover` は field名位置で kind: field、field 型、doc（type declaration の doc）を返す。`peek-def` は local では unit 内の field declaration、imported では一意なら implementation `.gom` の field declaration、曖昧なら `.gomi` の declaration へ jump する
- constructor pattern の named payload field（`Circle (r = x)` の `r`）も同じ `FieldPat` 表現なので同様に hit になる
- `{ base with x = v }` の update field は literal と同じ `check.FieldInit` 表現なので同様に hit になる

## Verification

wave83 lane C として実装し、cross-package record literal field（`dep.ScanOptions { scan_comments = ... }`）から implementation `.gom` の field declaration への jump、punned field が variable hit のままであること、record pattern field名の hit を `cmd/gom` の test で確認した。詳細は [検証レポート](../sketch/2026-12-04-wave83-lane-c-field-hit-verify.md)。
