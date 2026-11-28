# E0201 constructor fallback typo candidates

- 状態: 採用・実装済み（wave59 lane B）
- 日付: 2026-11-28

## 決定

`T.Ctor` / module/type fallback constructor の typo を E0201 候補表示へ含める。対象は次の 2 経路に限定する。

1. `Option.Som` のように、module member miss 後に same-named type の constructor table へ fallback する経路
2. `Shape.Circl` / `pkg.Shape.Circl` のように、直接 type-qualified constructor として解決する経路

候補は、その参照で実際に fallback / lookup に使われる owning type の constructor table だけから取る。module member table と constructor table の両方がある場合は、exact resolution と同じく module member table を先に見る。ある候補名が module member table に存在するなら、その名前については constructor fallback を suppress する — module member が参照位置で使えない kind でも、同じ spelling へ修正すると constructor ではなく module member に解決されるため、隠れた constructor を提案しない。残った候補は同名 dedup のうえ OSA 距離 1・距離昇順・名前昇順・最大 3 件を保つ。`data.candidates` の shape `{ "name": string, "edit_distance": number }` は変えない。

constructor ownership/shadowing metadata はこの実装には導入しない。qualified form では resolver が既に使う `sc.lookupType` / `ctorTable` と同じ owning type を候補 source に使うため、local type shadowing を別途推測する必要がない。bare constructor typo（`Som` → `Some`）と、local type shadowing 下で builtin constructor を候補から外す問題は別 open question のままとする。

## 理由

`Option.Some` / `Result.Ok` は builtin module と type が同名で、constructor fallback は利用頻度の高い正式構文である。typo した場合に現行は候補なしの `has no member` / `has no constructor` だけになり、最も修正しやすい事例で導線が欠ける。

false positive は module 全体や importable package 全体を探索する場合より小さい。constructor table は owning type に限定され、kind filter により value position / constructor pattern でだけ constructor candidate が出る。variant 名が距離 1 で多数衝突する type では最大 3 件に切り詰めるが、それは実際に紛らわしい名前集合なので候補を出さない理由にはしない。

## 対象外

- bare constructor typo candidate の ownership/shadowing 精密化
- constructor 名の type-scoped 化など name resolution 自体の変更
- safe fix / 自動修正
- `Go` type。Go type は Gom constructor を持たない

検証記録: [調査](../sketch/2026-11-28-wave58-lane-d-ctor-fallback-candidates-verify.md)、[実装検証](../sketch/2026-11-28-wave59-lane-b-ctor-fallback-verify.md)。
