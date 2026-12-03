# ADT adapter support は compiler-generated metadata layer に置く

- 状態: 採用（wave78 lane M1で実装）
- 日付: 2026-12-03

## Problem

goast reverse adapter は Go interface の dynamic type から Gom sum variant wrapper へ写すため、Expr/Stmt/Spec/Decl/Node の全件 variant table を手書きしている。さらに `Option Expr` / `Option Stmt` は Go reflection が generic instantiation を作れないため、`option.Option_Some[...]` / `None` を手動で instantiate している。ADT宣言を変えるたびに compiler が既に知っている constructor/payload 情報を adapter 側へ写し直す必要があり、table drift が保守性問題になっている。

## Decision

generated adapter を支える層は **compiler-generated metadata** とする。compiler は generated package と一緒に ADT の構造 metadata を出し、小さい `rt` registry へ登録する。adapter はこの metadata を使って owner sum type ごとの variant 一覧、constructor名、payload/field shape、monomorphic constructor factory を引く。domain-specific な Go struct mapping、nil/identity policy、object resolution semantics は adapter に残す。

metadata は少なくとも次を持つ設計を後続実装 lane で詰める。

- owner sum type と variant representation type
- constructor名と positional/named payload shape
- payload/field の reflect type
- compiler が concrete instantiation を知っている値については typed constructor closure。特に record/ADT field に現れる `Option T` の Some/None construction を含め、goast の manual `Option Expr` / `Option Stmt` instantiation を消せるようにする

generic ADT は schema metadata を持てても、未知の type argument で runtime instantiate できるとは限らない。Go reflection には generic type/function の `Instantiate` API がないため、任意 instantiation の construction は保証しない。monomorphic adapter support がこの metadata の主対象で、generic instantiation は compiler が concrete instantiationを生成・登録できる範囲に限る。

既存の show metadata（`rt.RegisterShowVariant`）は constructor/field spelling registry として近いが、generic typeを `[any]` schema で登録し、owner grouping や construction factory を持たない。表示用 metadata をそのまま adapter support に流用せず、adapter metadata は別の contract として設計する。

## 採らなかった案

### typed adapter generation

Go側 struct との対応、object-resolution fields をコピーしない判断、nil identity、exact API 互換の境界は goast adapter の domain logicで、compiler は知らない。compiler が conversion本体まで生成すると、adapter policy を言語/compiler APIへ固定し、goast以外では複雑な mapping DSL が要る。今回採るのは constructor/type shape の生成であり、conversion policy の生成ではない。

### runtime reflection support

runtime reflection support 単体では足りない。Go reflection は type 列挙も generic instantiation も提供しないため、`Option Expr` のような concrete generic valueを runtime type だけから作れない。`rt` registry は metadata layer の substrate として使うが、Gomへ一般的な `reflect` 機能を足す話とは分ける。

## 影響

- reverse adapter の全件 variant table は、compiler metadata の variant enumeration と payload type 情報で生成できる。外部 Go struct ↔ Gom record の mapping が残る場合でも、compiler が既に持つADT shape の二重管理は消せる
- compiler生成の typed constructor closure により、少なくとも monomorphic `Option T` instantiation は手書き不要にできる
- adapter の reflection-based struct copy自体は残る。これは `reflect` 本格対応ではなく、generated adapter の保守性改善に限定する
- 実装は wave77 scope 外。後続 lane で metadata schema、registration timing、generic instantiation境界、binary size/initialization costを決める

## Verification

wave77 lane R2 の調査として、goast reverse adapter の table規模、既存 show metadata、Go reflection capabilityを確認した。詳細は [検証レポート](../sketch/2026-12-03-wave77-lane-r2-adt-metadata-verify.md)。wave78 lane M1で runtime schema / concrete constructor overlay として実装し、[M1検証レポート](../sketch/2026-12-03-wave78-lane-m1-adt-metadata-verify.md)で確認した。
