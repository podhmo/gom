# wave59 lane B: constructor fallback typo candidates 実装検証

- 日付: 2026-11-28

## red-first

実装前の `TestCombinedMemberCtorTypoCandidatesSuppressesModuleMember` は `undefined: combinedMemberCtorTypoCandidates` で失敗した。同時に 5 件の spec fixture を先に置き、expected JSON 未作成の red を確認してから実装した。

## 実装面

- `combinedMemberCtorTypoCandidates` が module member table と owning type constructor table の候補を同名 dedup で合并し、OSA 距離 1・距離昇順・名前昇順・最大 3 件を保つ
- module table に同じ spelling がある候補は constructor fallback から外す。kind が参照位置に合わなくても exact resolution が module member へ行くためである
- `Option.Som` / pattern の `Option.Som` では module member miss 後の fallback で使う same-named type constructor tableを候補 source に足す
- `Shape.Circl` / `pkg.Shape.Circl` では direct type-qualified constructor miss の `noSuchCtor` が実際の `ctorTable(tsym)` から候補を出す
- Go type / `Go.Map` / `Go.Slice` の既存診断経路は変えない

## fixture / test

- `E0201_ctor_fallback_option_positive.gom`: `Som` → `Some` が note/data に出る
- `E0201_ctor_fallback_pattern_positive.gom`: constructor pattern でも同じ候補が出る
- `E0201_ctor_fallback_type_positive.gom`: local `Shape.Circl` → `Circle`
- `E0201_ctor_fallback_qualified_type_positive.gom`: imported `foreignpkg.Shape.Circl` → `Circle`
- `E0201_ctor_fallback_negative.gom`: 距離 2 の `Smx` には `candidates` が出ない
- `TestCombinedMemberCtorTypoCandidatesSuppressesModuleMember`: module member 同 spelling が constructor candidate を隠し、他の constructor candidate は残る

text renderer でも `go run ./cmd/gom check -format text` で次を確認した。

- `Option.Som`: `= note: did you mean \`Some\`?`
- local/imported `Shape.Circl`: `= note: did you mean \`Circle\`?`
- 距離 2 の `Option.Smx`: note なし

## 境界

bare constructor typo（`Som` → `Some`）の ownership/shadowing metadata、safe fix、constructor 名の type-scoped 化は対象外。qualified form では exact resolution と同じ `sc.lookupType` / `ctorTable` を使うため、今回は ownership metadata を導入しない。
