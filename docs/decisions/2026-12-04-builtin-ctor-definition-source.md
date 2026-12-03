# builtin `Option` / `Result` の constructor・type symbol に compiler-owned logical declaration source を definition として持たせる

- 状態: 採用（prototype検証済み、検証: [sketch](../sketch/2026-12-04-wave83-lane-b-option-ctor-def-verify.md)）
- 日付: 2026-12-04

## Problem

`gom inspect` で `Some` / `None` / `Ok` / `Err` の expression・pattern 位置を調べると、constructor symbolkind と型は返るが definition がなく、`peek-def` は exit 1 になる（wave82 lane A の dogfood で観測、implementation-gaps 登録済み）。spec §3.1 は `Option a` / `Result a e` を「標準ライブラリで定義された通常の sum type」と説明し、§3.2 は `type Option a = | Some a | None` という宣言形を canonical な例として示す。しかし実際にはこれらは compiler-registered builtin であり、どこにも宣言を持たないため、implementation jump の対象 declaration が存在しなかった。

`List.map` など stdlib module の member は embedded `.gomi` / `.gom` source identity を持ち、wave81 lane B で implementation jump が cwd-independent に効く。constructor だけが navigation 面から落ちるのは、全言語で最も頻繁に現れる constructor（goast dogfood で `Some` は 153 件）に対する一貫性の欠如だった。

## Decision

compiler-owned の logical declaration source `stdlib/prelude.gom` を toolchain binary に embed し、`Option` / `Result` の type symbol と `Some` / `None` / `Ok` / `Err` の constructor symbol の `Def` にその parse 済み declaration node（TypeDecl / Variant）を設定する。file-declared sum と同じ node 種なので、inspect の definition 表示・implementation jump・doc comment は既存経路のまま動く。

prelude は compile される package ではない。builtin type は compiler が登録するものであって、この file が型を作るわけではない。declaration の形（positional payload の `Some a` / `Ok a` / `Err e`）は spec §3.2 の表記をそのまま写したもので、正は spec であり prelude はその source identity 上の具現にすぎない。doc comment は user 向けの hover 表示を持たせるために prelude 側へ書く。

logical path は embedded stdlib implementation（`stdlib/list/list.gom` など）と同じく host path ではない source identity で、`stdlib/prelude.gom` とする。bytes は `resolve.BuiltinPreludeSource` が返し、diagnostic rendering と inspect は embedded stdlib source と同じ noting 経路で解決する。

## 採らなかった案

### definition なしを仕様化する

compiler-owned representation に source identity がないことを spec §12 の hit model の例外として明記する案。実装 cost はゼロだが、最も頻出する constructor の navigation が恒久的に exit 1 になる。spec が「標準ライブラリで定義された通常の sum type」と説明する以上、declaration の *形* は canonically 存在しており、それを具現する cost は小さい（embed 1 file + builtin scope の配線 + note 1 行）。inspection 面の一貫性を取った。

### stdlib の `option.gom` / `result.gom` で実際に宣言する

spec の説明どおり普通の sum として stdlib source に書く案。しかし builtin `Option` / `Result` は codegen・lower・eval が representation を hardcode しており、user shadowing（spec §3.1 の file-wide shadowing）や `try` / `|?>` の builtin 要求との関係で compiler-registered であり続ける必要がある。stdlib package 内に同名 type を宣言すると builtin scope との衝突になるうえ、宣言が実装の正ではないというずれは変わらない。型の実体を変える大きな仕事になり、definition 表示のための scope を大きく超える。

### 診断用の合成 position を持たせず、doc だけ特別配線する

hover の doc 表示だけを特別扱いし definition は持たせない案。half-measure で、`peek-def` の exit 1 は残り、hit model の例外が増えるだけだった。

## 影響

- `Some` / `None` / `Ok` / `Err` の hover は doc comment を返し、`peek-def` は `stdlib/prelude.gom` の variant declaration へ jump する。type 名 `Option` / `Result` の type hit も同じ file の type declaration を definition に持つ
- prelude は embedded logical source であり user は edit できない。jump 先は read-only の documentation として機能する。embedded stdlib implementation への jump（wave81 lane B）と同じ性質
- user code が `type Option` などを shadow 宣言した場合の診断は、builtin 側の definition 位置として `stdlib/prelude.gom` を参照しうる。位置が logical source を指すのは embedded stdlib と同じ振る舞い
- prelude の declaration 形と compiler の hardcode された constructor shape（payload arity）は二重管理になるが、spec §3.2 が正であり Option/Result の形は言語の根幹として不変。drift 検知は resolve package の test（prelude parse と variant 配線の panic が出れば broken toolchain）に委ねる

## Verification

wave83 lane B として prototype を実装し、`peek-def` が `Some` から `stdlib/prelude.gom` の variant declaration へ doc 付きで jump することを `TestInspectHoverBuiltinOptionConstructorDefinition` で確認した。詳細は [検証レポート](../sketch/2026-12-04-wave83-lane-b-option-ctor-def-verify.md)。
