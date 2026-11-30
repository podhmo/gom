# declared Gom type の type-test implementability は一元化した method-set oracle で判定する

- 状態: 採用（prototype 検証済み）
- 日付: 2026-12-01

## 文脈

`match x { v : T -> ... }` の type-test arm では、subject が named Go interface のとき concrete な `T` がその interface を implement できなければ Go 自体が case を拒否する。checker は imported/builtin Go type について boundary oracle に委ねていたが、declared Gom type は「unproven」として常に possible とみなしていた。そのため `@method` を持たない record や、メソッドシグネチャが boundary spelling で一致しない record まで通り、生成 Go の type switch または interface conversion で失敗する false negative が残っていた。

method-set の知識も分散していた。user record の `@method` 表、builtin `Result` / `List` の hand-written Go method、`Option` / user sum の sealed-interface 表現、pointer の method-set rule が別々の仮定として扱われていた。

## 決定

checker に `gomMethodSetOf` として method-set oracle を一元化する。

- user record: 宣言済み `@method` 表を使う。bare `T` は value receiver method、`Ptr T` は value/pointer receiver methodの両方を持つ
- builtin `Result`: hand-written struct表現の `Tag` / `IsOk` / `Unwrap` を持つ
- builtin `List`: hand-written named slice表現の `Head` / `Tail` / `ToSlice` を持つ
- builtin `Option` と user sum: sealed interfaceなので concrete implementor としての method-set判定はしない。type-test targetとしては interface targetの規則どおり possible
- pointer-to-pointer、および interface-defined typeへの pointer: Goの ruleどおり empty method set
- method signature の適合は Gom viewではなく method boundaryの raw spellingで判定する。root の `List T` は `[]T`、root の `Int` / `Uint` は `int` / `uint`、コンテナ内部では int/uint系は emitted representation（`int64` / `uint64`）に従う

type-test implementability はこの oracle で判定し、implementできない concrete target は E0307 とする。interface targetは従来どおり「動的型が両方を implementしうる」ので possible とみなす。

## 却下した案

- declared Gom typeを unproven のまま残す: false negative が残り、生成 Goまでエラーが出ない
- go/types の `InterfaceAssignable` だけに寄せる: 生成対象パッケージの declared typeと `@method` 表を goimport側では完全には再構成できない
- Gom viewの structural equalityで判定する: `List` / `Go.Slice` の boundary 同一性や `int` / `int64` widthを正確に表せない

## 検証

[wave70 lane C verification](../sketch/2026-12-01-wave70-lane-c-type-test-methodset-oracle-verify.md)。methodなし recordの impossible armが E0307 になり、`Go.Slice` / `List` boundary spelling・宣言順・builtin Result・Option/user sum・pointerの positive caseが通ることを spec fixtureで確認した。
