# stdlibのhelper公開面とnon-leading label migration

- 状態: 採用（wave118 lane D prototype、[検証](../sketch/2027-01-01-wave118-lane-d-stdlib-surface-verify.md)）
- 日付: 2027-01-01

## Context

v0.2.0で公開されたstdlibの`.gomi`には、実装の内部loopに見える関数が残っている。`stdlib/list/list.gom`では`length_go` / `sum_go` / `sumi_go`が`// --- private helpers ---`の下に置かれているのに、`.gomi`はそれらを公開していた。`stdlib/cmp/cmp.gomi`も`fold_min` / `fold_max` / `list_eq_loop` / `list_lt_loop`を公開していた。これらは利用者へ約束したい組合せAPIではなく、accumulatorやraw `lt` / `eq` functionを露出する実装部品である。

一方、[non-leading label style](2026-12-31-non-leading-label-style.md)はstdlib signature migrationを個別に決めるとしていた。auditでは`str.slice` / `List.range` / `List.fold` / `cmp.member` / 辞書合成関数群が直接適用候補、`List.append` / `rev_append`が引数の役割とpipeline orientationを先に決める候補だった。labelは関数型の一部なので、既存公開signatureへの適用はv0.2.0利用者へのbreaking changeになる。ただしlabelを足さないまま公開面を広げ続けると、後で直すほど互換コストが増える。

## Decision

### helper公開面

`length_go` / `sum_go` / `sumi_go` / `fold_min` / `fold_max` / `list_eq_loop` / `list_lt_loop`はstdlibのpublic APIにしない。対応する宣言とdirectiveを`.gomi`から外し、generated Goでもunexportedにする。

利用者向けには、内部loopではなく`List.length` / `List.sum` / `List.sum_int` / `cmp.min` / `cmp.max` / `cmp.list_eq` / `cmp.list_ord`を公開APIとする。positive-only regenerationでは、外した宣言を実装側に残していてもpublic interfaceへ戻さない運用とする。

### label migration

直接適用候補は1回のbreaking surface migrationとしてまとめて適用する。

- `str.slice (lo: Int) (~hi: Int) (s: String)`
- `List.range (lo: Int) (~hi: Int)`
- `List.fold (f: b -> a -> b) (~acc: b) (xs: List a)`
- `cmp.member (e: Eq a) (~x: a) (xs: List a)`
- `cmp.pair_eq (ea: Eq a) (~eb: Eq b)`
- `cmp.pair_ord (oa: Ord a) (~ob: Ord b)`
- `cmp.result_eq (ea: Eq a) (~ee: Eq e)`
- `cmp.result_ord (oa: Ord a) (~oe: Ord e)`

`List.append`は両operandをlabel化し、`fn append (~prefix: List a) (~suffix: List a) -> List a`とする。`prefix`と`suffix`は同じ型で同格であり、pipelineのprincipal dataを一意に決められない。無理に末尾positionalを残すと`xs |> List.append ys`が`ys ++ xs`になり、pipelineの読み順を裏切る。all-labeled APIなので`List.append`は`|`>へ乗らないことを明示する。

`List.rev_append`は現行signatureのまま残す。実利用では第2引数`onto`がreverse順accumulatorであり、末尾positionalのprincipal dataとして説明できる。第1引数`xs`はreverseして載せる入力なので、natural leading argumentを無理に消さない。

migration順序は、公開helper削除とsignature変更を先に行い、repo内consumerをcompile errorに従って更新し、最後にstdlib generated artifactを再生成する。consumer全般の自動migrate toolは作らない。

## 却下した案

- **helperを公開したままlabel化する**: accumulator loopの引数も同じ型が並ぶが、公開する意味がないAPIへmigration costを掛けることになる。内部実装へ互換性の義務を残すほうが悪い。
- **label migrationを小分けにする**: 直接候補だけでも複数のpublic signatureを変える。v0.2.0以降に何度もbreaking surface revisionを分けるより、対象を1回の移行へまとめるほうが利用者が一度に更新できる。
- **`List.append`の引数順だけを逆にする**: 同じ`List a`同士なので、多くのcall siteが型付きのまま意味だけ変わる。silent semantic breakになるため採らない。
- **`List.append`をpositionalのまま残す**: `prefix` / `suffix`の取り違えと、pipelineで見える逆向きの結合を残す。基本操作を全部label化するcostはあるが、同格引数規範をそのまま適用する。
- **`rev_append`も全部label化する**: `onto`をaccumulatorとする実利用ではdata-last shapeが既に成立しており、全部label化はpipeline useだけを失わせる。

## Consequences

- `.gomi`から外したhelperを使うGom codeはE0201になる。generated Goのexported symbolも消えるため、generated stdlib packageを直接使うGo consumerもcompile errorになる。
- 旧call `str.slice lo hi s` / `List.range lo hi` / `List.fold f acc xs` / `cmp.member e x xs` / 辞書合成関数の旧positional callは、label不足によりtype errorまたは部分適用として扱われる。runtime semanticsは変わらない。
- `List.append`の旧callはlabel必須になり、`|`>では使えない。連結は`List.append ~prefix: xs ~suffix: ys`と書く。
- repo内のstdlib test、spec fixture、tutorial、example、experimentは新signatureへ移行した。外部consumerのmigrationはcompile errorに従う手作業であり、自動migrate toolはscope外である。
